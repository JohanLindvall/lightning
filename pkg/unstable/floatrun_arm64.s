#include "textflag.h"

// Constants for parseFloatRunNEON, loaded as two VLD1s: the digit-fold weights (10,1 per
// byte pair; 100,100,1,1 per word), the ADDP cascade's bit weights in reversed order (see
// intrun_arm64.s), the 10^4,1 word weights, the top-digit UDOT weights (0,100,10,1: one
// to three digits in lanes 1-3 of a word), and the doubles 1e8 and 1 that join the two
// eight-digit halves.
DATA frConst<>+0(SB)/8, $0x010a010a010a010a
DATA frConst<>+8(SB)/8, $0x010a010a010a010a
DATA frConst<>+16(SB)/8, $0x0101646401016464
DATA frConst<>+24(SB)/8, $0x0101646401016464
DATA frConst<>+32(SB)/8, $0x0102040810204080
DATA frConst<>+40(SB)/8, $0x0102040810204080
DATA frConst<>+48(SB)/8, $0x0000000100002710
DATA frConst<>+56(SB)/8, $0x0000000100002710
DATA frConst<>+64(SB)/8, $0x010a6400010a6400
DATA frConst<>+72(SB)/8, $0x010a6400010a6400
DATA frConst<>+80(SB)/8, $0x4197d78400000000
DATA frConst<>+88(SB)/8, $0x3ff0000000000000
GLOBL frConst<>(SB), RODATA|NOPTR, $96

// The module's minimum Go version has no mnemonic for some of these instructions. They
// are WORDs, which sveasm derives from the mnemonics; see intrun_arm64.s.

// CASCADE folds the four class compares in t0..t3 (0x00/0xFF per lane) into t0, two ADDP
// steps short of the block's 64-bit mask, with the reversed weights in V10; see
// skipfast_arm64.s. Clobbers t1..t3.
#define CASCADE(t0, t1, t2, t3) \
	VAND  V10.B16, t0, t0  \
	VAND  V10.B16, t1, t1  \
	VAND  V10.B16, t2, t2  \
	VAND  V10.B16, t3, t3  \
	VADDP t1, t0, t0       \
	VADDP t3, t2, t2       \
	VADDP t2, t0, t0

// FRPREP1 and FRPREP2, with the four not-digit compares between them (CMHI of the bytes
// minus '0' against 9, into V12-V15), classify the 64-byte block at address a into two
// bit-reversed masks, lane j at bit 63-j: rD, not a digit, and rC, a comma. The block's
// bytes stay in V0-V3 for the whitespace class. Clobbers V12-V19.
#define FRPREP1(a) \
	VLD1  (a), [V0.B16, V1.B16, V2.B16, V3.B16] \
	VSUB  V4.B16, V0.B16, V12.B16               \
	VSUB  V4.B16, V1.B16, V13.B16               \
	VSUB  V4.B16, V2.B16, V14.B16               \
	VSUB  V4.B16, V3.B16, V15.B16

#define FRPREP2(rD, rC) \
	CASCADE(V12.B16, V13.B16, V14.B16, V15.B16) \
	VCMEQ  V6.B16, V0.B16, V16.B16              \
	VCMEQ  V6.B16, V1.B16, V17.B16              \
	VCMEQ  V6.B16, V2.B16, V18.B16              \
	VCMEQ  V6.B16, V3.B16, V19.B16              \
	CASCADE(V16.B16, V17.B16, V18.B16, V19.B16) \
	VADDP  V12.B16, V16.B16, V16.B16            \
	VREV64 V16.B16, V16.B16                     \
	VMOV   V16.D[1], rD                         \
	VMOV   V16.D[0], rC

// FRPREP2V is FRPREP2 for a window classified ahead: the two masks are parked in V28
// (not-digit in D[1], comma in D[0]). Clobbers V12-V19.
#define FRPREP2V \
	CASCADE(V12.B16, V13.B16, V14.B16, V15.B16) \
	VCMEQ  V6.B16, V0.B16, V16.B16              \
	VCMEQ  V6.B16, V1.B16, V17.B16              \
	VCMEQ  V6.B16, V2.B16, V18.B16              \
	VCMEQ  V6.B16, V3.B16, V19.B16              \
	CASCADE(V16.B16, V17.B16, V18.B16, V19.B16) \
	VADDP  V12.B16, V16.B16, V16.B16            \
	VREV64 V16.B16, V28.B16

// WSPACK finishes the third mask, not whitespace (c > 0x20), from its four compares in
// t0..t3, into rW. v is t0's bare register name.
#define WSPACK(t0, t1, t2, t3, v, rW) \
	CASCADE(t0, t1, t2, t3) \
	VADDP  t0, t0, t0       \
	VREV64 t0, t0           \
	VMOV   v.D[0], rW

// SHORTCONV converts the number at lane R16 of the block at R11 (L1 = R17 integer and L2
// = R14 fraction digits, 15 at most, the sign in R15) and stores it at the out cursor R3,
// which it advances. The (L1, L2) TBL control right-aligns the digits of the sixteen
// bytes at the first digit and drops the '.'; the folds make four 4-digit groups, then
// two 8-digit halves. The top half is below 10^7, so the join is exact and the divide by
// the exact ±10^L2 correctly rounded (Clinger). Clobbers R20, V22-V25.
#define SHORTCONV \
	WORD  $0x3cf06976 /* ldr q22, [x11, x16] */ \
	ADD   R17<<4, R14, R20 \
	WORD  $0x3cf47957 /* ldr q23, [x10, x20, lsl #4] */ \
	VSUB  V4.B16, V22.B16, V22.B16 \
	VTBL  V23.B16, [V22.B16], V22.B16 \
	WORD  $0x4e289ed6 /* mul v22.16b, v22.16b, v8.16b */ \
	VMOVI $0, V24.B16 \
	WORD  $0x6e8996d8 /* udot v24.4s, v22.16b, v9.16b */ \
	WORD  $0x4eab9f18 /* mul v24.4s, v24.4s, v11.4s */ \
	WORD  $0x6ea02b18 /* uaddlp v24.2d, v24.4s */ \
	WORD  $0x6e61db18 /* ucvtf v24.2d, v24.2d */ \
	WORD  $0x6e75df18 /* fmul v24.2d, v24.2d, v21.2d */ \
	WORD  $0x7e70db18 /* faddp d24, v24.2d */ \
	ADD   R15<<4, R14, R20 \
	FMOVD (R10)(R20<<3), F25 \
	FDIVD F25, F24, F24 \
	FMOVD.P F24, 8(R3)

// LONGCONV converts a number of 16 to 19 digits, given SHORTCONV's inputs and its end e
// in R12, and stores it at the out cursor R3, which it advances, falling through to done.
// Its last sixteen digits come from the loads at its first digit and ending at its last
// byte, under a two-register TBL control; the one to three before them are folded by the
// top-digit UDOT. The mantissa is below 10^19 and is converted by Clinger below 2^53 and
// eiselLemire64 above, low-word refinement included, branching to decline exactly where
// eiselLemire64 declines. Its range tests are left out for the reasons given at the amd64
// LONGCONV.
//
// k1e8 holds 10^8. A caller that hands a declined element back parks its start first, as
// R16 is clobbered. Clobbers R12, R14, R16, R17, R20, V22-V27, F30, F31; el, norefine,
// round, refine and done are labels.
#define LONGCONV(decline, el, norefine, round, refine, done, k1e8) \
	WORD  $0x3cf06976 /* ldr q22, [x11, x16] */ \
	ADD   R11, R12, R20 \
	WORD  $0x3cdf0297 /* ldur q23, [x20, #-16] */ \
	ADD   R17<<5, R14, R20 \
	ADD   $160, R20, R20 \
	ADD   R20<<5, R10, R20 \
	VLD1  (R20), [V24.B16, V25.B16] \
	VSUB  V4.B16, V22.B16, V22.B16 \
	VSUB  V4.B16, V23.B16, V23.B16 \
	VTBL  V24.B16, [V22.B16, V23.B16], V24.B16 \
	VTBL  V25.B16, [V22.B16], V25.B16 \
	WORD  $0x4e289f18 /* mul v24.16b, v24.16b, v8.16b */ \
	VMOVI $0, V26.B16 \
	VMOVI $0, V27.B16 \
	WORD  $0x6e89971a /* udot v26.4s, v24.16b, v9.16b */ \
	WORD  $0x6e94973b /* udot v27.4s, v25.16b, v20.16b */ \
	WORD  $0x4eab9f5a /* mul v26.4s, v26.4s, v11.4s */ \
	WORD  $0x6ea02b5a /* uaddlp v26.2d, v26.4s */ \
	VMOV  V27.S[0], R17 \
	VMOV  V26.D[0], R20 \
	VMOV  V26.D[1], R12 \
	MADD  k1e8, R20, R17, R20 \
	MADD  k1e8, R12, R20, R20 \
	LSR   $53, R20, R12 \
	CBNZ  R12, el \
	SCVTFD R20, F24 \
	ADD   R15<<5, R14, R20 \
	ADD   $512, R20, R20 \
	FMOVD (R10)(R20<<3), F25 \
	FDIVD F25, F24, F24 \
	FMOVD.P F24, 8(R3) \
	B     done \
el: \
	CLZ   R20, R16 \
	LSL   R16, R20, R20 \
	ADD   $576, R14, R14 \
	FMOVD R14, F30 \
	MOVD  (R10)(R14<<3), R17 \
	ADD   $20, R14, R12 \
	MOVD  (R10)(R12<<3), R12 \
	SUB   R16, R12, R16 \
	UMULH R17, R20, R12 \
	MUL   R17, R20, R17 \
	AND   $0x1ff, R12, R14 \
	CMP   $0x1ff, R14 \
	BEQ   refine \
norefine: \
	LSR   $63, R12, R14 \
	ADD   R14, R16, R16 \
	ADD   $9, R14, R14 \
	LSR   R14, R12, R14 \
	CBNZ  R17, round \
	TST   $0x1ff, R12 \
	BNE   round \
	AND   $3, R14, R20 \
	CMP   $1, R20 \
	BEQ   decline \
round: \
	AND   $1, R14, R17 \
	ADD   R14>>1, R17, R14 \
	ADD   R16<<52, R14, R14 \
	ORR   R15<<63, R14, R14 \
	MOVD.P R14, 8(R3) \
	B     done \
refine: \
	ADDS  R20, R17, R14 \
	BCC   norefine \
	FMOVD F30, R14 \
	ADD   $40, R14, R14 \
	MOVD  (R10)(R14<<3), R14 \
	FMOVD R15, F31 \
	UMULH R14, R20, R15 \
	MUL   R14, R20, R14 \
	ADDS  R20, R14, R14 \
	CSET  HS, R20 \
	ADDS  R15, R17, R17 \
	ADC   ZR, R12, R12 \
	FMOVD F31, R15 \
	AND   $0x1ff, R12, R14 \
	CMP   $0x1ff, R14 \
	BNE   norefine \
	CMN   $1, R17 \
	BNE   norefine \
	CBNZ  R20, decline \
	B     norefine \
done:

// func parseFloatRunNEON(data []byte, i int, out []float64) (n, p, closed int)
//
// The contract of the amd64 parseFloatRunAVX2 (floatrun_amd64.s). It stops when fewer
// than 80 bytes remain from the block: the conversions load 16 bytes at any of its 64
// lanes.
//
// The block walk is parseIntRunNEON's (intrun_arm64.s), with two differences. Blocks
// whose whitespace class is computed have an element loop of their own (welem), which
// skips leading whitespace unconditionally. And the cursor follows commas: a decimal's
// end takes two runs and a '.' test to find, so each element's measure only has to agree
// with the comma already found, and measures and conversions overlap from element to
// element.
//
// Vector MUL, UCVTF and FDIV share one pipe on Neoverse N2, so the folds keep those to
// four a number.
//
// Registers: R0 data base, R1 len-80 (the last block start), R2 s (the block's absolute
// start), R3 the out cursor, R4 out end, R5 the lane limit (48, or less when out is short
// of slots), R6 b (the element region's lane), R7/R8/R9 the reversed not-digit / comma /
// not-whitespace masks (R19 whether the last is computed, R22 whether the block before
// needed it), R10 floatRunTab, R11 the block's address, R13 the element's comma (or ']')
// lane, R14 L2, R15 the sign, R16 the first digit's lane, R17 L1, R21 set when the
// element ends the array, R23-R25 the next block's masks and R26 its address (0: none),
// R12/R20 temporaries (R20 also names wsCompute's return site). V4-V7 the '0', 9, ',' and
// 0x20 splats, V8-V11 and V20-V21 the constants above, V0-V3/V12-V19 the classification's
// temporaries, V22-V27 the conversion's.
TEXT ·parseFloatRunNEON(SB), NOSPLIT, $0-80
	MOVD  data_base+0(FP), R0
	MOVD  data_len+8(FP), R1
	SUB   $80, R1
	MOVD  i+24(FP), R2
	MOVD  out_base+32(FP), R3
	MOVD  out_len+40(FP), R4
	ADD   R4<<3, R3, R4
	MOVD  $·floatRunTab(SB), R10
	MOVD  $frConst<>(SB), R12
	VLD1  (R12), [V8.B16, V9.B16, V10.B16, V11.B16]
	ADD   $64, R12
	VLD1  (R12), [V20.B16, V21.B16]
	VMOVI $0x30, V4.B16 // '0'
	VMOVI $9, V5.B16
	VMOVI $0x2c, V6.B16 // ','
	VMOVI $0x20, V7.B16 // whitespace is c <= 0x20, SkipWS's rule
	MOVD  ZR, R21
	MOVD  ZR, R19
	MOVD  ZR, R6

block:
	// Classify the block at s: the first one, or a straddle's restart. Its whitespace
	// class is computed on demand.
	CMP   R1, R2
	BGT   done // fewer than 80 bytes from s: the scalar loop takes it from here
	ADD   R0, R2, R11
	FRPREP1(R11)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2(R7, R8)
	MOVD  R19, R22
	MOVD  ZR, R9
	MOVD  ZR, R19

blockAt:
	// At most 24 elements start in the first 48 lanes, being two lanes apart, and a ']'
	// can close one more, so with 25 slots free the walk is unchecked.
	MOVD  $48, R5
	SUB   R3, R4, R12
	CMP   $200, R12
	BLO   capacity

pipeline:
	// Classify the block at s+48 if there is one, its whitespace class too when the
	// previous block needed it (R22), so that the work overlaps the walk. A walk that the
	// capacity limit ends inside this block skips this.
	ADD   $48, R2, R12
	CMP   R1, R12
	BGT   noNext
	ADD   $48, R11, R26
	FRPREP1(R26)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2(R23, R24)
	MOVD  ZR, R25
	CBZ   R22, dispatch
	WORD  $0x6e27340c // cmhi v12.16b, v0.16b, v7.16b
	WORD  $0x6e27342d // cmhi v13.16b, v1.16b, v7.16b
	WORD  $0x6e27344e // cmhi v14.16b, v2.16b, v7.16b
	WORD  $0x6e27346f // cmhi v15.16b, v3.16b, v7.16b
	WSPACK(V12.B16, V13.B16, V14.B16, V15.B16, V12, R25)
	B     dispatch

noNext:
	MOVD  ZR, R26

dispatch:
	CBNZ  R19, welem

elem:
	// The element region at lane b, in a block with no whitespace class: try the compact
	// shape first.
	CMP   R5, R6
	BHS   limit
	LSL   R6, R8, R12       // commas << b
	CBZ   R12, noComma
	CLZ   R12, R13
	ADD   R6, R13, R13      // c: this element's comma
	MOVBU (R11)(R6), R12    // a '-' at b: s = b+1
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16      // s
	LSL   R16, R7, R12      // not-digit << s
	CLZ   R12, R17          // L1: 0 when the byte at s is not a digit
	CBZ   R17, elemWS

elemDigits:
	ADD   R16, R17, R12     // e1: the byte after the integer digits
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   elemNoFrac
	ADD   $1, R12, R12
	LSL   R12, R7, R14      // not-digit << e1+1
	CLZ   R14, R14          // L2
	CBZ   R14, stopElem     // a '.' without digits after it
	ADD   R14, R12, R12     // e: the byte after the number
	CMP   R13, R12
	BNE   wsBeforeComma

convert:
	// The number at s, L1 integer and L2 fraction digits, ends at e (R12) and is
	// delimited at R13 by a comma or, with R21 set, by the array's ']'.
	ADD   R17, R14, R20     // L
	CMP   $15, R20
	BHI   long
	SHORTCONV
	CBNZ  R21, closed
	ADD   $1, R13, R6       // b: just past the comma
	CBZ   R19, elem
	B     welem

elemNoFrac:
	MOVD  ZR, R14
	CMP   R13, R12
	BEQ   convert

wsBeforeComma:
	// e < c: the bytes between must be whitespace. If the first that is not is a ']', the
	// comma is the enclosing container's and this element is the last.
	MOVBU (R11)(R12), R20
	CMP   $0x5d, R20
	BEQ   closeAtE
	CBNZ  R19, wsBeforeCommaAt
	MOVD  $2, R20
	B     wsCompute

wsBeforeCommaAt:
	LSL   R12, R9, R20
	CLZ   R20, R20
	ADD   R12, R20, R20     // the first byte after e that is not whitespace
	CMP   R13, R20
	BEQ   convert
	MOVBU (R11)(R20), R13
	CMP   $0x5d, R13
	BNE   stopElem
	MOVD  R20, R13          // the ']' delimits this, the array's last element
	MOVD  $1, R21
	B     convert

closeAtE:
	MOVD  R12, R13
	MOVD  $1, R21
	B     convert

welem:
	// The element region at lane b, in a block whose whitespace class is computed.
	CMP   R5, R6
	BHS   limit
	LSL   R6, R8, R12       // commas << b
	CBZ   R12, noComma
	CLZ   R12, R13
	ADD   R6, R13, R13      // c

welemAt:
	LSL   R6, R9, R12       // not-whitespace << b
	CLZ   R12, R12
	ADD   R6, R12, R16      // the first byte that is not whitespace (c at most)
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16     // s
	LSL   R16, R7, R12
	CLZ   R12, R17          // L1
	CBNZ  R17, elemDigits
	B     stopElem          // not a number (an empty element among them)

elemWS:
	// Not a digit at s. After a '-' this is not a number; otherwise compute the block's
	// whitespace class and continue in welem.
	CBNZ  R15, stopElem
	MOVD  $1, R20
	B     wsCompute

long:
	CMP   $19, R20
	BHI   stopElem          // 20 digits or more: the scalar loop's
	SUB   R15, R16, R20
	MOVD  R20, (R3)         // parked for elDecline: the element's first byte
	MOVD  $100000000, R6    // b is free until the comma sets it again
	LONGCONV(elDecline, el, elNoRefine, elRound, elRefine, converted, R6)
	CBNZ  R21, closed
	ADD   $1, R13, R6
	CBZ   R19, elem
	B     welem

elDecline:
	// Hand the element back from its first byte, parked in its output slot.
	MOVD  (R3), R16
	MOVD  ZR, R15
	B     stopElem

noComma:
	// No comma left in the block: this is the array's last element if its ']' is in the
	// block, and otherwise the next block restarts at it.
	MOVBU (R11)(R6), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, lastWS

lastDigits:
	ADD   R16, R17, R12     // e1
	CMP   $64, R12
	BHS   straddle          // digits to the block's end
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   lastNoFrac
	ADD   $1, R12, R12
	// A '.' in lane 63 has its digits in the next block, and an LSL by 64 is an LSL by 0.
	CMP   $64, R12
	BHS   straddle
	LSL   R12, R7, R14
	CLZ   R14, R14          // L2
	CBZ   R14, stopElem
	ADD   R14, R12, R12     // e
	CMP   $64, R12
	BHS   straddle
	B     lastTerm

lastNoFrac:
	MOVD  ZR, R14

lastTerm:
	MOVBU (R11)(R12), R13
	CMP   $0x5d, R13
	BNE   lastTermWS
	MOVD  R12, R13          // the ']' right after the number
	MOVD  $1, R21
	B     convert

lastTermWS:
	CBNZ  R19, lastTermAt
	MOVD  $4, R20
	B     wsCompute

lastTermAt:
	LSL   R12, R9, R13
	CLZ   R13, R13
	ADD   R12, R13, R13     // the first byte after e that is not whitespace
	CMP   $64, R13
	BHS   straddle
	MOVBU (R11)(R13), R20
	CMP   $0x5d, R20
	BNE   stopElem
	MOVD  $1, R21
	B     convert

lastWS:
	CBNZ  R15, stopElem
	CBNZ  R19, lastWSAt
	MOVD  $3, R20
	B     wsCompute

lastWSAt:
	LSL   R6, R9, R12
	CLZ   R12, R12
	ADD   R6, R12, R16      // s
	CMP   $64, R16
	BHS   straddle          // whitespace to the block's end
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16
	CMP   $64, R16
	BHS   straddle          // a '-' in lane 63
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, stopElem
	B     lastDigits

wsCompute:
	// Compute the whitespace class of the block at R11 into R9 and set R19. R20 says
	// which site asked.
	VLD1  (R11), [V12.B16, V13.B16, V14.B16, V15.B16]
	WORD  $0x6e273590 // cmhi v16.16b, v12.16b, v7.16b
	WORD  $0x6e2735b1 // cmhi v17.16b, v13.16b, v7.16b
	WORD  $0x6e2735d2 // cmhi v18.16b, v14.16b, v7.16b
	WORD  $0x6e2735f3 // cmhi v19.16b, v15.16b, v7.16b
	WSPACK(V16.B16, V17.B16, V18.B16, V19.B16, V16, R9)
	MOVD  $1, R19
	CMP   $2, R20
	BLO   welemAt
	BEQ   wsBeforeCommaAt
	CMP   $3, R20
	BEQ   lastWSAt
	B     lastTermAt

capacity:
	// Fewer than 25 slots: the lane after the free-th comma at or after b is the limit.
	// Counting the block's commas instead would include those of the document after the
	// array, and stop a target sized to the array short of its end.
	LSR   $3, R12, R12      // free slots
	CBZ   R12, done
	LSL   R6, R8, R20       // commas << b
	MOVD  R6, R5

capLoop:
	CBZ   R20, capAll       // fewer commas than slots: no limit in this block
	CLZ   R20, R16
	ADD   R16, R5, R5
	ADD   $1, R5, R5        // the lane after this comma
	LSL   R16, R20, R20
	LSL   $1, R20, R20
	SUBS  $1, R12, R12
	BNE   capLoop
	CMP   $48, R5
	BHS   capAll
	MOVD  ZR, R26           // the walk ends in this block: no next block to classify
	B     dispatch

capAll:
	MOVD  $48, R5
	B     pipeline

limit:
	// Lane 48 means the element starts in the next block; anything less, that out is
	// full.
	CMP   $48, R6
	BLO   done

step:
	// The element starts in the next block, at lane b-48: make that block the current
	// one.
	CBZ   R26, done         // no next block: the scalar loop takes it from here
	ADD   $48, R2
	SUB   $48, R6
	MOVD  R26, R11
	MOVD  R23, R7
	MOVD  R24, R8
	MOVD  R25, R9           // its whitespace class, if R22 had it computed
	MOVD  R22, R12
	MOVD  R19, R22          // whether this block needed it decides for the next
	MOVD  R12, R19
	B     blockAt

straddle:
	// The element runs past the block: start the next block at its first byte that is not
	// whitespace (its '-' included), or past the block if there is none. At lane 0 that
	// would not move, so stop.
	SUB   R15, R16, R12
	CMP   $64, R12
	BLS   straddleAt
	MOVD  $64, R12

straddleAt:
	CBZ   R12, stopElem
	ADD   R12, R2, R2
	MOVD  ZR, R6
	B     block

stopElem:
	// Resume at the element's first byte that is not whitespace, its '-' included.
	SUB   R15, R16, R6

done:
	ADD   R6, R2, R2
	MOVD  out_base+32(FP), R12
	SUB   R12, R3, R12
	LSR   $3, R12, R12
	MOVD  R12, n+56(FP)
	MOVD  R2, p+64(FP)
	MOVD  ZR, closed+72(FP)
	RET

closed:
	ADD   R13, R2, R2       // p: the ']'
	MOVD  out_base+32(FP), R12
	SUB   R12, R3, R12
	LSR   $3, R12, R12
	MOVD  R12, n+56(FP)
	MOVD  R2, p+64(FP)
	MOVD  $1, R12
	MOVD  R12, closed+72(FP)
	RET

// func parseFloatPointsNEON(data []byte, i int, out []float64, n int) (np, p, closed int)
//
// The contract of the amd64 parseFloatPointsVBMI (floatrun_amd64.s).
//
// Each point gets one window, at the point, classified as a block of the flat walk is,
// and its numbers are measured and converted as there. The inner numbers are delimited by
// commas and the last by the point's ']'.
//
// Each point classifies its successor's window as soon as its own commas are known, at
// the byte after the n-th comma, and keeps the two masks in V28. If the point ends
// anywhere else, that window is classified when it is reached.
//
// Registers as in parseFloatRunNEON, plus R5 n, R21 the numbers left in the point, R22
// the out cursor at the point's start and R23 its region's start (what a hand-back
// restores and returns), R24 the lane of its '[', R25 10^8 for LONGCONV, R26 the offset
// of the window classified ahead (-1: none) and V28 its masks.
TEXT ·parseFloatPointsNEON(SB), NOSPLIT, $0-88
	MOVD  data_base+0(FP), R0
	MOVD  data_len+8(FP), R1
	SUB   $80, R1
	MOVD  i+24(FP), R2
	MOVD  out_base+32(FP), R3
	MOVD  out_len+40(FP), R4
	ADD   R4<<3, R3, R4
	MOVD  n+56(FP), R5
	MOVD  $·floatRunTab(SB), R10
	MOVD  $frConst<>(SB), R12
	VLD1  (R12), [V8.B16, V9.B16, V10.B16, V11.B16]
	ADD   $64, R12
	VLD1  (R12), [V20.B16, V21.B16]
	VMOVI $0x30, V4.B16 // '0'
	VMOVI $9, V5.B16
	VMOVI $0x2c, V6.B16 // ','
	VMOVI $0x20, V7.B16 // whitespace is c <= 0x20, SkipWS's rule
	MOVD  $100000000, R25   // LONGCONV's join
	MOVD  $-1, R26          // no window classified ahead

ppoint:
	// The point whose region starts at s. Its window may be classified already (R26).
	MOVD  R2, R23           // the hand-back position
	MOVD  R3, R22           // and what was written before the point
	CMP   R1, R2
	BGT   pstop             // fewer than 80 bytes from s
	SUB   R3, R4, R12
	CMP   R5<<3, R12
	BLO   pstop             // no room for a whole point
	ADD   R0, R2, R11
	CMP   R26, R2
	BEQ   pahead
	FRPREP1(R11)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2(R7, R8)
	B     pwindow

pahead:
	VMOV  V28.D[1], R7
	VMOV  V28.D[0], R8

pwindow:
	MOVD  ZR, R19
	MOVBU (R11), R12
	CMP   $0x5b, R12
	BNE   plead             // whitespace before the '[', or not a point
	MOVD  ZR, R24           // the '[' in lane 0
	MOVD  $1, R6            // b: past it

pfirst:
	// Classify the next point's window now, so that its latency overlaps this point's
	// numbers. In a ring of points of n numbers, the n-th comma from b is the separator.
	LSL   R6, R8, R12       // commas << b
	MOVD  R5, R21
	MOVD  R6, R13

paheadComma:
	CBZ   R12, paheadNone
	CLZ   R12, R14
	ADD   R14, R13, R13
	ADD   $1, R13, R13      // the lane after this comma
	LSL   R14, R12, R12
	LSL   $1, R12, R12
	SUBS  $1, R21, R21
	BNE   paheadComma
	ADD   R2, R13, R26
	CMP   R1, R26
	BGT   paheadNone
	ADD   R0, R26, R12
	FRPREP1(R12)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2V
	B     paheadDone

paheadNone:
	MOVD  $-1, R26

paheadDone:
	MOVD  R5, R21

pnum:
	CMP   $64, R6
	BHS   pfar
	SUBS  $1, R21, R21
	BEQ   plast
	LSL   R6, R8, R12       // commas << b
	CBZ   R12, pfar
	CLZ   R12, R13
	ADD   R6, R13, R13      // c: an inner number's comma
	MOVBU (R11)(R6), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16      // s
	LSL   R16, R7, R12
	CLZ   R12, R17          // L1
	CBZ   R17, pinWS

pinDigits:
	ADD   R16, R17, R12     // e1
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   pinNoFrac
	ADD   $1, R12, R12
	LSL   R12, R7, R14
	CLZ   R14, R14          // L2
	CBZ   R14, pback
	ADD   R14, R12, R12     // e
	CMP   R13, R12
	BNE   pinWSComma

pinConv:
	ADD   R17, R14, R20     // L
	CMP   $15, R20
	BHI   pinLong
	SHORTCONV
	ADD   $1, R13, R6
	B     pnum

pinLong:
	CMP   $19, R20
	BHI   pback
	LONGCONV(pback, pinEl, pinNoRefine, pinRound, pinRefine, pinDone, R25)
	ADD   $1, R13, R6
	B     pnum

pinNoFrac:
	MOVD  ZR, R14
	CMP   R13, R12
	BEQ   pinConv

pinWSComma:
	// e < c: whitespace up to the comma, or the point has fewer numbers than n.
	CBNZ  R19, pinWSCommaAt
	MOVD  $1, R20
	B     pwsCompute

pinWSCommaAt:
	LSL   R12, R9, R20
	CLZ   R20, R20
	ADD   R12, R20, R20
	CMP   R13, R20
	BEQ   pinConv
	B     pback

pinWS:
	// Not a digit at s: whitespace before the number, or after a '-' not a number.
	CBNZ  R15, pback
	CBNZ  R19, pinWSAt
	MOVD  $2, R20
	B     pwsCompute

pinWSAt:
	LSL   R6, R9, R12
	CLZ   R12, R12
	ADD   R6, R12, R16      // c at most: the comma is not whitespace
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, pback
	B     pinDigits

plast:
	MOVBU (R11)(R6), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16
	CMP   $64, R16
	BHS   pfar
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, plastWS

plastDigits:
	ADD   R16, R17, R12     // e1
	CMP   $64, R12
	BHS   pfar
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   plastNoFrac
	ADD   $1, R12, R12
	CMP   $64, R12
	BHS   pfar
	LSL   R12, R7, R14
	CLZ   R14, R14          // L2
	CBZ   R14, pback
	ADD   R14, R12, R12     // e
	CMP   $64, R12
	BHS   pfar
	B     plastTerm

plastNoFrac:
	MOVD  ZR, R14

plastTerm:
	MOVBU (R11)(R12), R13
	CMP   $0x5d, R13
	BNE   plastTermWS
	MOVD  R12, R13          // r: the point's ']', right after the number

plastConv:
	ADD   R17, R14, R20
	CMP   $15, R20
	BHI   plastLong
	SHORTCONV
	B     psep

plastLong:
	CMP   $19, R20
	BHI   pback
	LONGCONV(pback, plastEl, plastNoRefine, plastRound, plastRefine, psep, R25)

	// The next byte after the point's ']' that is not whitespace must be the ',' before
	// the next point or the ring's ']'.
	ADD   $1, R13, R12
	CMP   $64, R12
	BHS   psepNext
	MOVBU (R11)(R12), R20
	CMP   $0x2c, R20
	BEQ   pcomma
	CMP   $0x5d, R20
	BEQ   pclosed
	CMP   $0x20, R20
	BHI   pback             // neither: not a ring of points
	CBNZ  R19, psepAt
	MOVD  $3, R20
	B     pwsCompute

psepAt:
	LSL   R12, R9, R20
	CLZ   R20, R20
	ADD   R20, R12, R12     // the first byte after the ']' that is not whitespace
	CMP   $64, R12
	BHS   psepNext
	MOVBU (R11)(R12), R20
	CMP   $0x2c, R20
	BEQ   pcomma
	CMP   $0x5d, R20
	BEQ   pclosed
	B     pback

pcomma:
	ADD   R12, R2, R2
	ADD   $1, R2, R2        // the next point's region starts after the ','
	B     ppoint

pclosed:
	ADD   R12, R2, R2       // p: the ring's ']'
	MOVD  out_base+32(FP), R12
	SUB   R12, R3, R12
	LSR   $3, R12, R12
	UDIV  R5, R12, R12
	MOVD  R12, np+64(FP)
	MOVD  R2, p+72(FP)
	MOVD  $1, R12
	MOVD  R12, closed+80(FP)
	RET

psepNext:
	// The rest of the window is whitespace: look for the separator in the windows after
	// it while they hold nothing else. The point stays uncounted until then.
	ADD   $64, R2, R2

psepLoop:
	ADD   $16, R1, R12      // a window read whole: 64 bytes, not 80
	CMP   R12, R2
	BGT   pback
	ADD   R0, R2, R11
	VLD1  (R11), [V0.B16, V1.B16, V2.B16, V3.B16]
	WORD  $0x6e27340c // cmhi v12.16b, v0.16b, v7.16b
	WORD  $0x6e27342d // cmhi v13.16b, v1.16b, v7.16b
	WORD  $0x6e27344e // cmhi v14.16b, v2.16b, v7.16b
	WORD  $0x6e27346f // cmhi v15.16b, v3.16b, v7.16b
	WSPACK(V12.B16, V13.B16, V14.B16, V15.B16, V12, R20)
	CBNZ  R20, psepFound
	ADD   $64, R2, R2
	B     psepLoop

psepFound:
	CLZ   R20, R12
	MOVBU (R11)(R12), R20
	CMP   $0x2c, R20
	BEQ   pcomma
	CMP   $0x5d, R20
	BEQ   pclosed
	B     pback

plastTermWS:
	// Whitespace before the ']', or the point has more numbers than n.
	CMP   $0x20, R13
	BHI   pback
	CBNZ  R19, plastTermAt
	MOVD  $4, R20
	B     pwsCompute

plastTermAt:
	LSL   R12, R9, R13
	CLZ   R13, R13
	ADD   R12, R13, R13     // the first byte after e that is not whitespace
	CMP   $64, R13
	BHS   pfar
	MOVBU (R11)(R13), R20
	CMP   $0x5d, R20
	BNE   pback
	B     plastConv

plastWS:
	CBNZ  R15, pback
	CBNZ  R19, plastWSAt
	MOVD  $5, R20
	B     pwsCompute

plastWSAt:
	LSL   R6, R9, R12
	CLZ   R12, R12
	ADD   R6, R12, R16
	CMP   $64, R16
	BHS   pfar
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16
	CMP   $64, R16
	BHS   pfar
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, pback
	B     plastDigits

plead:
	// Whitespace before the '[', or this is not a point.
	CMP   $0x20, R12
	BHI   pstop
	MOVD  $6, R20
	B     pwsCompute

pleadAt:
	CLZ   R9, R12           // the first byte that is not whitespace
	CMP   $16, R12
	BHS   prewindow         // far into the window: start one at it
	MOVBU (R11)(R12), R20
	CMP   $0x5b, R20
	BNE   pstop
	MOVD  R12, R24
	ADD   $1, R12, R6
	B     pfirst

prewindow:
	// Start the next window at the point's first byte that is not whitespace.
	ADD   R12, R2, R2
	B     ppoint

pfar:
	// The point runs past its window. If whitespace preceded its '[', retry with a window
	// at the '['.
	CBZ   R24, pback
	MOVD  R22, R3
	ADD   R24, R2, R2
	B     ppoint

pwsCompute:
	// Compute the whitespace class of the window at R11 into R9 and set R19. R20 says
	// which site asked.
	VLD1  (R11), [V12.B16, V13.B16, V14.B16, V15.B16]
	WORD  $0x6e273590 // cmhi v16.16b, v12.16b, v7.16b
	WORD  $0x6e2735b1 // cmhi v17.16b, v13.16b, v7.16b
	WORD  $0x6e2735d2 // cmhi v18.16b, v14.16b, v7.16b
	WORD  $0x6e2735f3 // cmhi v19.16b, v15.16b, v7.16b
	WSPACK(V16.B16, V17.B16, V18.B16, V19.B16, V16, R9)
	MOVD  $1, R19
	CMP   $2, R20
	BLO   pinWSCommaAt
	BEQ   pinWSAt
	CMP   $4, R20
	BLO   psepAt
	BEQ   plastTermAt
	CMP   $5, R20
	BEQ   plastWSAt
	B     pleadAt

pback:
	// Forget the point's numbers already written and hand it back from its region's
	// start.
	MOVD  R22, R3

pstop:
	MOVD  out_base+32(FP), R12
	SUB   R12, R3, R12
	LSR   $3, R12, R12
	UDIV  R5, R12, R12
	MOVD  R12, np+64(FP)
	MOVD  R23, p+72(FP)
	MOVD  ZR, closed+80(FP)
	RET

// ---- The same walks as checks, for SkipValueStrict -----------------------------

// func validNumberRunNEON(data []byte, i int) (p, closed int)
//
// parseFloatRunNEON's walk as a check, for SkipValueStrict, with the contract of the
// amd64 validNumberRun. It has no capacity bound and no digit limit: a number delimited
// inside a 64-byte block has fewer than 64 digits, so it cannot overflow. It stops when
// fewer than 64 bytes remain.
TEXT ·validNumberRunNEON(SB), NOSPLIT, $0-48
	MOVD  data_base+0(FP), R0
	MOVD  data_len+8(FP), R1
	SUB   $64, R1           // the last block start with 64 bytes
	MOVD  i+24(FP), R2
	MOVD  $frConst<>(SB), R12
	ADD   $32, R12
	VLD1  (R12), [V10.B16]  // the cascade's bit weights
	VMOVI $0x30, V4.B16 // '0'
	VMOVI $9, V5.B16
	VMOVI $0x2c, V6.B16 // ','
	VMOVI $0x20, V7.B16
	MOVD  ZR, R19
	MOVD  ZR, R6

vblock:
	CMP   R1, R2
	BGT   vdone
	ADD   R0, R2, R11
	FRPREP1(R11)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2(R7, R8)
	MOVD  R19, R22
	MOVD  ZR, R9
	MOVD  ZR, R19

vblockAt:
	ADD   $48, R2, R12
	CMP   R1, R12
	BGT   vnoNext
	ADD   $48, R11, R26
	FRPREP1(R26)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2(R23, R24)
	MOVD  ZR, R25
	CBZ   R22, vdispatch
	WORD  $0x6e27340c // cmhi v12.16b, v0.16b, v7.16b
	WORD  $0x6e27342d // cmhi v13.16b, v1.16b, v7.16b
	WORD  $0x6e27344e // cmhi v14.16b, v2.16b, v7.16b
	WORD  $0x6e27346f // cmhi v15.16b, v3.16b, v7.16b
	WSPACK(V12.B16, V13.B16, V14.B16, V15.B16, V12, R25)
	B     vdispatch

vnoNext:
	MOVD  ZR, R26

vdispatch:
	CBNZ  R19, vwelem

velem:
	CMP   $48, R6
	BHS   vstep
	LSL   R6, R8, R12       // commas << b
	CBZ   R12, vnoComma
	CLZ   R12, R13
	ADD   R6, R13, R13      // c
	MOVBU (R11)(R6), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16      // s
	LSL   R16, R7, R12
	CLZ   R12, R17          // L1
	CBZ   R17, velemWS

vdigits:
	ADD   R16, R17, R12     // e1
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   vnoFrac
	ADD   $1, R12, R12
	LSL   R12, R7, R14
	CLZ   R14, R14          // L2
	CBZ   R14, vstopElem
	ADD   R14, R12, R12     // e
	CMP   R13, R12
	BNE   vwsBeforeComma

vnext:
	ADD   $1, R13, R6       // b: just past the comma
	CBZ   R19, velem
	B     vwelem

vnoFrac:
	CMP   R13, R12
	BEQ   vnext

vwsBeforeComma:
	MOVBU (R11)(R12), R20
	CMP   $0x5d, R20
	BEQ   vcloseAtE
	CBNZ  R19, vwsBeforeCommaAt
	MOVD  $2, R20
	B     vwsCompute

vwsBeforeCommaAt:
	LSL   R12, R9, R20
	CLZ   R20, R20
	ADD   R12, R20, R20     // the first byte after e that is not whitespace
	CMP   R13, R20
	BEQ   vnext
	MOVBU (R11)(R20), R13
	CMP   $0x5d, R13
	BNE   vstopElem
	MOVD  R20, R13          // the ']' ends this, the array's last element
	B     vclosed

vcloseAtE:
	MOVD  R12, R13
	B     vclosed

vwelem:
	CMP   $48, R6
	BHS   vstep
	LSL   R6, R8, R12
	CBZ   R12, vnoComma
	CLZ   R12, R13
	ADD   R6, R13, R13

vwelemAt:
	LSL   R6, R9, R12
	CLZ   R12, R12
	ADD   R6, R12, R16
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBNZ  R17, vdigits
	B     vstopElem

velemWS:
	CBNZ  R15, vstopElem
	MOVD  $1, R20
	B     vwsCompute

vnoComma:
	MOVBU (R11)(R6), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, vlastWS

vlastDigits:
	ADD   R16, R17, R12     // e1
	CMP   $64, R12
	BHS   vstraddle
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   vlastTerm
	ADD   $1, R12, R12
	CMP   $64, R12
	BHS   vstraddle
	LSL   R12, R7, R14
	CLZ   R14, R14
	CBZ   R14, vstopElem
	ADD   R14, R12, R12     // e
	CMP   $64, R12
	BHS   vstraddle

vlastTerm:
	MOVBU (R11)(R12), R13
	CMP   $0x5d, R13
	BNE   vlastTermWS
	MOVD  R12, R13
	B     vclosed

vlastTermWS:
	CBNZ  R19, vlastTermAt
	MOVD  $4, R20
	B     vwsCompute

vlastTermAt:
	LSL   R12, R9, R13
	CLZ   R13, R13
	ADD   R12, R13, R13
	CMP   $64, R13
	BHS   vstraddle
	MOVBU (R11)(R13), R20
	CMP   $0x5d, R20
	BNE   vstopElem
	B     vclosed

vlastWS:
	CBNZ  R15, vstopElem
	CBNZ  R19, vlastWSAt
	MOVD  $3, R20
	B     vwsCompute

vlastWSAt:
	LSL   R6, R9, R12
	CLZ   R12, R12
	ADD   R6, R12, R16
	CMP   $64, R16
	BHS   vstraddle
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16
	CMP   $64, R16
	BHS   vstraddle
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, vstopElem
	B     vlastDigits

vwsCompute:
	VLD1  (R11), [V12.B16, V13.B16, V14.B16, V15.B16]
	WORD  $0x6e273590 // cmhi v16.16b, v12.16b, v7.16b
	WORD  $0x6e2735b1 // cmhi v17.16b, v13.16b, v7.16b
	WORD  $0x6e2735d2 // cmhi v18.16b, v14.16b, v7.16b
	WORD  $0x6e2735f3 // cmhi v19.16b, v15.16b, v7.16b
	WSPACK(V16.B16, V17.B16, V18.B16, V19.B16, V16, R9)
	MOVD  $1, R19
	CMP   $2, R20
	BLO   vwelemAt
	BEQ   vwsBeforeCommaAt
	CMP   $3, R20
	BEQ   vlastWSAt
	B     vlastTermAt

vstep:
	CBZ   R26, vdone
	ADD   $48, R2
	SUB   $48, R6
	MOVD  R26, R11
	MOVD  R23, R7
	MOVD  R24, R8
	MOVD  R25, R9
	MOVD  R22, R12
	MOVD  R19, R22
	MOVD  R12, R19
	B     vblockAt

vstraddle:
	SUB   R15, R16, R12
	CMP   $64, R12
	BLS   vstraddleAt
	MOVD  $64, R12

vstraddleAt:
	CBZ   R12, vstopElem
	ADD   R12, R2, R2
	MOVD  ZR, R6
	B     vblock

vstopElem:
	SUB   R15, R16, R6

vdone:
	ADD   R6, R2, R2
	MOVD  R2, p+32(FP)
	MOVD  ZR, closed+40(FP)
	RET

vclosed:
	ADD   R13, R2, R2
	MOVD  R2, p+32(FP)
	MOVD  $1, R12
	MOVD  R12, closed+40(FP)
	RET

// func validPointsRunNEON(data []byte, i int) (p, closed int)
//
// The points walk (parseFloatPointsNEON) as a check, for SkipValueStrict, with the
// contract of the amd64 validPointsRun512. A point may have any count of numbers, so each
// is delimited by the byte after it (or after whitespace): a ',' goes on to the next
// number, a ']' ends the point. The comma mask serves only the look-ahead (see qfirst).
// It stops when fewer than 64 bytes remain.
TEXT ·validPointsRunNEON(SB), NOSPLIT, $0-48
	MOVD  data_base+0(FP), R0
	MOVD  data_len+8(FP), R1
	SUB   $64, R1
	MOVD  i+24(FP), R2
	MOVD  $frConst<>(SB), R12
	ADD   $32, R12
	VLD1  (R12), [V10.B16]
	VMOVI $0x30, V4.B16
	VMOVI $9, V5.B16
	VMOVI $0x2c, V6.B16     // ',': the comma class is the look-ahead's
	VMOVI $0x20, V7.B16
	MOVD  $-1, R26          // no window classified ahead
	MOVD  ZR, R22           // the previous point's count: none yet

qpoint:
	MOVD  R2, R23           // the hand-back position
	CMP   R1, R2
	BGT   qstop
	ADD   R0, R2, R11
	CMP   R26, R2
	BEQ   qahead
	FRPREP1(R11)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2(R7, R8)
	B     qwindow

qahead:
	VMOV  V28.D[1], R7
	VMOV  V28.D[0], R8

qwindow:
	MOVD  ZR, R19
	MOVBU (R11), R12
	CMP   $0x5b, R12
	BNE   qlead
	MOVD  ZR, R24
	MOVD  $1, R6

qfirst:
	// Classify the next point's window now, guessing that this point has as many numbers
	// as the previous one. If the guess is wrong, that window is classified when it is
	// reached.
	MOVD  $-1, R26
	CBZ   R22, qfirstDone
	LSL   R6, R8, R12       // commas << b
	MOVD  R22, R21
	MOVD  R6, R13

qaheadComma:
	CBZ   R12, qfirstDone
	CLZ   R12, R14
	ADD   R14, R13, R13
	ADD   $1, R13, R13      // the lane after this comma
	LSL   R14, R12, R12
	LSL   $1, R12, R12
	SUBS  $1, R21, R21
	BNE   qaheadComma
	ADD   R2, R13, R26
	CMP   R1, R26
	BGT   qaheadNone
	ADD   R0, R26, R12
	FRPREP1(R12)
	WORD  $0x6e25358c // cmhi v12.16b, v12.16b, v5.16b
	WORD  $0x6e2535ad // cmhi v13.16b, v13.16b, v5.16b
	WORD  $0x6e2535ce // cmhi v14.16b, v14.16b, v5.16b
	WORD  $0x6e2535ef // cmhi v15.16b, v15.16b, v5.16b
	FRPREP2V
	B     qfirstDone

qaheadNone:
	MOVD  $-1, R26

qfirstDone:
	MOVD  ZR, R21           // the numbers in this point so far

qnum:
	CMP   $64, R6
	BHS   qfar
	MOVBU (R11)(R6), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R6, R16
	CMP   $64, R16
	BHS   qfar
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, qnumWS

qdigits:
	ADD   R16, R17, R12     // e1
	CMP   $64, R12
	BHS   qfar
	MOVBU (R11)(R12), R14
	CMP   $0x2e, R14
	BNE   qdelim
	ADD   $1, R12, R12
	CMP   $64, R12
	BHS   qfar
	LSL   R12, R7, R14
	CLZ   R14, R14
	CBZ   R14, qback
	ADD   R14, R12, R12     // e
	CMP   $64, R12
	BHS   qfar
	MOVBU (R11)(R12), R14

qdelim:
	// R14 is the byte at e (R12).
	CMP   $0x2c, R14
	BEQ   qcomma
	CMP   $0x5d, R14
	BEQ   qclose
	CMP   $0x20, R14
	BHI   qback
	CBNZ  R19, qdelimAt
	MOVD  $1, R20
	B     qwsCompute

qdelimAt:
	LSL   R12, R9, R14
	CLZ   R14, R14
	ADD   R14, R12, R12     // the first byte after e that is not whitespace
	CMP   $64, R12
	BHS   qfar
	MOVBU (R11)(R12), R14
	CMP   $0x2c, R14
	BEQ   qcomma
	CMP   $0x5d, R14
	BEQ   qclose
	B     qback

qcomma:
	ADD   $1, R21, R21
	ADD   $1, R12, R6
	B     qnum

qnumWS:
	CBNZ  R15, qback
	CBNZ  R19, qnumWSAt
	MOVD  $2, R20
	B     qwsCompute

qnumWSAt:
	LSL   R6, R9, R12
	CLZ   R12, R12
	ADD   R6, R12, R16
	CMP   $64, R16
	BHS   qfar
	MOVBU (R11)(R16), R12
	CMP   $0x2d, R12
	CSET  EQ, R15
	ADD   R15, R16, R16
	CMP   $64, R16
	BHS   qfar
	LSL   R16, R7, R12
	CLZ   R12, R17
	CBZ   R17, qback
	B     qdigits

qclose:
	// The next byte after the point's ']' that is not whitespace must be the ',' before
	// the next point or the ring's ']'.
	ADD   $1, R21, R22      // its count of numbers, the next point's guess
	ADD   $1, R12, R12
	CMP   $64, R12
	BHS   qsepNext
	MOVBU (R11)(R12), R20
	CMP   $0x2c, R20
	BEQ   qsepComma
	CMP   $0x5d, R20
	BEQ   qclosed
	CMP   $0x20, R20
	BHI   qback
	CBNZ  R19, qsepAt
	MOVD  $3, R20
	B     qwsCompute

qsepAt:
	LSL   R12, R9, R20
	CLZ   R20, R20
	ADD   R20, R12, R12
	CMP   $64, R12
	BHS   qsepNext
	MOVBU (R11)(R12), R20
	CMP   $0x2c, R20
	BEQ   qsepComma
	CMP   $0x5d, R20
	BEQ   qclosed
	B     qback

qsepComma:
	ADD   R12, R2, R2
	ADD   $1, R2, R2
	B     qpoint

qclosed:
	ADD   R12, R2, R2
	MOVD  R2, p+32(FP)
	MOVD  $1, R12
	MOVD  R12, closed+40(FP)
	RET

qsepNext:
	// The rest of the window is whitespace: look for the separator in the windows after
	// it while they hold nothing else.
	ADD   $64, R2, R2

qsepLoop:
	CMP   R1, R2
	BGT   qback
	ADD   R0, R2, R11
	VLD1  (R11), [V0.B16, V1.B16, V2.B16, V3.B16]
	WORD  $0x6e27340c // cmhi v12.16b, v0.16b, v7.16b
	WORD  $0x6e27342d // cmhi v13.16b, v1.16b, v7.16b
	WORD  $0x6e27344e // cmhi v14.16b, v2.16b, v7.16b
	WORD  $0x6e27346f // cmhi v15.16b, v3.16b, v7.16b
	WSPACK(V12.B16, V13.B16, V14.B16, V15.B16, V12, R20)
	CBNZ  R20, qsepFound
	ADD   $64, R2, R2
	B     qsepLoop

qsepFound:
	CLZ   R20, R12
	MOVBU (R11)(R12), R20
	CMP   $0x2c, R20
	BEQ   qsepComma
	CMP   $0x5d, R20
	BEQ   qclosed
	B     qback

qlead:
	CMP   $0x20, R12
	BHI   qstop
	MOVD  $4, R20
	B     qwsCompute

qleadAt:
	CLZ   R9, R12
	CMP   $16, R12
	BHS   qrewindow
	MOVBU (R11)(R12), R20
	CMP   $0x5b, R20
	BNE   qstop
	MOVD  R12, R24
	ADD   $1, R12, R6
	B     qfirst

qrewindow:
	ADD   R12, R2, R2
	B     qpoint

qfar:
	// The point runs past its window. If whitespace preceded its '[', retry with a window
	// at the '['.
	CBZ   R24, qback
	ADD   R24, R2, R2
	B     qpoint

qwsCompute:
	VLD1  (R11), [V12.B16, V13.B16, V14.B16, V15.B16]
	WORD  $0x6e273590 // cmhi v16.16b, v12.16b, v7.16b
	WORD  $0x6e2735b1 // cmhi v17.16b, v13.16b, v7.16b
	WORD  $0x6e2735d2 // cmhi v18.16b, v14.16b, v7.16b
	WORD  $0x6e2735f3 // cmhi v19.16b, v15.16b, v7.16b
	WSPACK(V16.B16, V17.B16, V18.B16, V19.B16, V16, R9)
	MOVD  $1, R19
	CMP   $2, R20
	BLO   qdelimAt
	BEQ   qnumWSAt
	CMP   $3, R20
	BEQ   qsepAt
	B     qleadAt

qback:
qstop:
	MOVD  R23, p+32(FP)
	MOVD  ZR, closed+40(FP)
	RET

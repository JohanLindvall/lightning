#include "textflag.h"

// The bit weights that turn a 0x00/0xFF compare mask into a packed bitmask, one set for
// each 8-lane half.
DATA bitWeights<>+0(SB)/8, $0x8040201008040201
DATA bitWeights<>+8(SB)/8, $0x8040201008040201
GLOBL bitWeights<>(SB), RODATA|NOPTR, $16

// A class fold compares the block's four 16-byte chunks (V6..V9) with splat s and packs
// the result into a 64-bit mask, chunk k at bit 16k. Each compare is ANDed with the bit
// weights, and a four-step ADDP cascade sums each 8-lane half to one byte: P=ADDP(A0,A1),
// Q=ADDP(A2,A3), R=ADDP(P,Q), S=ADDP(R,R). ADDP(Vn,Vm) puts Vn's pairwise sums in the low
// half, so chunk order is kept, and a half sums to at most 255.
//
// CLASS3 stops one step short, leaving R in dst. Clobbers V21-V23.
#define CLASS3(s, dst) \
	VCMEQ s, V6.B16, dst            \
	VAND  V16.B16, dst, dst         \
	VCMEQ s, V7.B16, V21.B16        \
	VAND  V16.B16, V21.B16, V21.B16 \
	VCMEQ s, V8.B16, V22.B16        \
	VAND  V16.B16, V22.B16, V22.B16 \
	VCMEQ s, V9.B16, V23.B16        \
	VAND  V16.B16, V23.B16, V23.B16 \
	VADDP V21.B16, dst, dst         \
	VADDP V23.B16, V22.B16, V22.B16 \
	VADDP V22.B16, dst, dst

// CLASS2 finishes two classes with one shared final ADDP: D[0] is sa's mask, D[1] is
// sb's. Clobbers V17, V20-V23.
#define CLASS2(sa, sb, da, db) \
	CLASS3(sa, V20.B16)             \
	CLASS3(sb, V17.B16)             \
	VADDP V17.B16, V20.B16, V20.B16 \
	VMOV  V20.D[0], da              \
	VMOV  V20.D[1], db

// func maskBlock(b []byte, isArray bool) (quote, bslash, open, close uint64)
//
// Returns the bitmaps of '"', '\\' and the container's open and close brackets ('[' and
// ']' when isArray, else '{' and '}') in b[:64]; bit j is b[j]. The caller guarantees 64
// readable bytes.
TEXT ·maskBlock(SB), NOSPLIT, $0-64
	MOVD  b_base+0(FP), R0
	VMOVI $0x22, V0.B16        // '"'
	VMOVI $0x5c, V1.B16        // '\\'
	MOVBU isArray+24(FP), R1
	CBNZ  R1, arrayBrackets
	VMOVI $0x7b, V2.B16        // '{'
	VMOVI $0x7d, V3.B16        // '}'
	JMP   haveBrackets
arrayBrackets:
	VMOVI $0x5b, V2.B16        // '['
	VMOVI $0x5d, V3.B16        // ']'
haveBrackets:
	MOVD $bitWeights<>(SB), R1
	VLD1 (R1), [V16.B16]

	VLD1 (R0), [V6.B16, V7.B16, V8.B16, V9.B16] // four 16-byte chunks

	CLASS2(V0.B16, V1.B16, R10, R11)  // quote, bslash
	CLASS2(V2.B16, V3.B16, R12, R13)  // open, close

	MOVD R10, quote+32(FP)
	MOVD R11, bslash+40(FP)
	MOVD R12, open+48(FP)
	MOVD R13, close+56(FP)
	RET

// POPCNT64 counts the set bits of rs into rd; arm64 has no general-register popcount.
// Clobbers V24.
#define POPCNT64(rs, rd) \
	FMOVD   rs, F24          \
	VCNT    V24.B8, V24.B8   \
	VUADDLV V24.B8, V24      \
	FMOVD   F24, rd

// func skipBlocks(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64)
//
// The NEON form of the amd64 skipBlocks (skipfast_amd64.s), with the same fast paths.
//
// The prefix XOR is six shifted-register EORs: the mask is in a general register, and the
// round trip to the vector unit for PMULL costs more.
//
// Register map: R0=data base, R1=len-64 (last valid block start), R2=pos,
// R16=data cursor (R0+R2), R3=depth, R4=prevEscaped (0/1), R5=prevInString
// (0/all-ones), R6=evenBits 0x5555...; R10-R13 the block's quote/bslash/open/
// close masks (CLASS2 outputs), R7-R9/R14/R15 scratch. V0-V3 splats, V16 bit
// weights, V6-V9 chunks, V17/V20-V24 scratch.
TEXT ·skipBlocks(SB), NOSPLIT, $0-80
	MOVD data_base+0(FP), R0
	MOVD data_len+8(FP), R1
	SUB  $64, R1
	MOVD pos+24(FP), R2
	MOVD depth+32(FP), R3
	MOVD ZR, R4
	MOVD ZR, R5
	MOVD  $0x5555555555555555, R6
	VMOVI $0x22, V0.B16        // '"'
	VMOVI $0x5c, V1.B16        // '\\'
	MOVBU isArray+40(FP), R7
	CBNZ  R7, arrayBrackets
	VMOVI $0x7b, V2.B16        // '{'
	VMOVI $0x7d, V3.B16        // '}'
	JMP   haveBrackets
arrayBrackets:
	VMOVI $0x5b, V2.B16        // '['
	VMOVI $0x5d, V3.B16        // ']'
haveBrackets:
	MOVD $bitWeights<>(SB), R7
	VLD1 (R7), [V16.B16]
	ADD  R0, R2, R16           // cursor = &data[pos]

blockLoop:
	CMP  R1, R2
	BGT  tailBlock
	VLD1 (R16), [V6.B16, V7.B16, V8.B16, V9.B16]
	CLASS2(V0.B16, V1.B16, R10, R11)  // quote, bslash
	CLASS2(V2.B16, V3.B16, R12, R13)  // open, close

blockBody:
	// escaped (R15): skip the add-carry chain when no backslash in the block and none
	// pending from the previous one.
	ORR  R4, R11, R7
	CBNZ R7, computeEscaped
	MOVD ZR, R15
	JMP  haveEscaped
computeEscaped:
	BIC  R4, R11, R11          // backslash &^= prevEscaped
	LSL  $1, R11, R7
	ORR  R4, R7, R7            // followsEscape = backslash<<1 | prevEscaped
	BIC  R6, R11, R8           // backslash &^ evenBits
	BIC  R7, R8, R8            //   ... &^ followsEscape = oddSequenceStarts
	ADDS R11, R8, R8           // seq = odd + backslash, C = carry out
	ADC  ZR, ZR, R4            // prevEscaped = carry
	LSL  $1, R8, R8            // invertMask = seq << 1
	EOR  R6, R8, R8
	AND  R7, R8, R15           // escaped = (evenBits ^ invertMask) & follows
haveEscaped:
	// inStr (R14): a block with no unescaped quote cannot change the in-string state.
	BIC  R15, R10, R7          // q = quote &^ escaped
	CBNZ R7, computeInStr
	MOVD R5, R14
	JMP  haveInStr
computeInStr:
	EOR  R7<<1, R7, R7
	EOR  R7<<2, R7, R7
	EOR  R7<<4, R7, R7
	EOR  R7<<8, R7, R7
	EOR  R7<<16, R7, R7
	EOR  R7<<32, R7, R7
	EOR  R5, R7, R14           // inStr = prefixXor(q) ^ prevInString
	ASR  $63, R14, R5          // carry: inside-string at byte 63
haveInStr:
	BIC  R14, R12, R12         // op &^= inStr
	BIC  R14, R13, R13         // cl &^= inStr
	ORR  R13, R12, R7          // brackets
	CBZ  R7, nextBlock
	CBZ  R13, onlyOpens
	POPCNT64(R13, R8)          // nc = popcount(cl)
	CMP  R8, R3
	BGT  bulk                  // depth > closes: no crossing possible
	// Walk the brackets in byte order: this block might close the container.
bitLoop:
	CBZ  R7, nextBlock
	RBIT R7, R9
	CLZ  R9, R9                // j = index of the lowest set bit
	LSR  R9, R12, R8
	TBNZ $0, R8, isOpen        // open at j?
	SUB  $1, R3
	CBZ  R3, foundEnd          // depth == 0: the container's close
	JMP  clearBit
isOpen:
	ADD  $1, R3
clearBit:
	SUB  $1, R7, R8
	AND  R8, R7, R7            // brackets &= brackets-1
	JMP  bitLoop
onlyOpens:
	POPCNT64(R12, R8)          // no close: depth += popcount(op)
	ADD  R8, R3
	JMP  nextBlock
bulk:
	POPCNT64(R12, R9)          // depth += popcount(op) - popcount(cl)
	ADD  R9, R3
	SUB  R8, R3
nextBlock:
	ADD  $64, R2
	ADD  $64, R16
	JMP  blockLoop

tailBlock:
	// Fewer than 64 bytes are left from pos. Classify the buffer's last 64, which the
	// caller guarantees, and shift the bitmaps right by the lanes before pos so that bit
	// 0 is pos again. The zeros shifted in are inert. After this block pos+64 is past the
	// end, so the next trip lands in exhausted.
	ADD  $64, R1, R7
	CMP  R7, R2
	BGE  exhausted
	ADD  R0, R1, R7
	VLD1 (R7), [V6.B16, V7.B16, V8.B16, V9.B16]
	CLASS2(V0.B16, V1.B16, R10, R11)  // quote, bslash
	CLASS2(V2.B16, V3.B16, R12, R13)  // open, close
	SUB  R1, R2, R7                   // the lanes already walked: 1..63
	LSR  R7, R10, R10
	LSR  R7, R11, R11
	LSR  R7, R12, R12
	LSR  R7, R13, R13
	JMP  blockBody

foundEnd:
	ADD  R2, R9, R7            // end = pos + j + 1
	ADD  $1, R7
	MOVD R7, end+48(FP)        // the carried state is dead once end >= 0
	RET

exhausted:
	MOVD $-1, R7
	MOVD R7, end+48(FP)
	MOVD R3, ndepth+56(FP)
	MOVD R4, prevEscaped+64(FP)
	MOVD R5, prevInString+72(FP)
	RET

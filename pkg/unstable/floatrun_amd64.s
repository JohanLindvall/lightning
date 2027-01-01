#include "textflag.h"

// Constants for parseFloatRunAVX2 (see floatrun_amd64.go).
DATA frZero<>+0(SB)/8, $0x3030303030303030 // '0'
DATA frZero<>+8(SB)/8, $0x3030303030303030
DATA frZero<>+16(SB)/8, $0x3030303030303030
DATA frZero<>+24(SB)/8, $0x3030303030303030
GLOBL frZero<>(SB), RODATA|NOPTR, $32

DATA frNine<>+0(SB)/8, $0x0909090909090909 // 9: (c-'0') <= 9 via VPMINUB
DATA frNine<>+8(SB)/8, $0x0909090909090909
DATA frNine<>+16(SB)/8, $0x0909090909090909
DATA frNine<>+24(SB)/8, $0x0909090909090909
GLOBL frNine<>(SB), RODATA|NOPTR, $32

DATA frComma<>+0(SB)/8, $0x2c2c2c2c2c2c2c2c // ','
DATA frComma<>+8(SB)/8, $0x2c2c2c2c2c2c2c2c
DATA frComma<>+16(SB)/8, $0x2c2c2c2c2c2c2c2c
DATA frComma<>+24(SB)/8, $0x2c2c2c2c2c2c2c2c
GLOBL frComma<>(SB), RODATA|NOPTR, $32

DATA frClose<>+0(SB)/8, $0x5d5d5d5d5d5d5d5d // ']'
DATA frClose<>+8(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA frClose<>+16(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA frClose<>+24(SB)/8, $0x5d5d5d5d5d5d5d5d
GLOBL frClose<>(SB), RODATA|NOPTR, $32

DATA frSpace<>+0(SB)/8, $0x2020202020202020 // 0x20: c <= 0x20 via VPMINUB (SkipWS's rule)
DATA frSpace<>+8(SB)/8, $0x2020202020202020
DATA frSpace<>+16(SB)/8, $0x2020202020202020
DATA frSpace<>+24(SB)/8, $0x2020202020202020
GLOBL frSpace<>(SB), RODATA|NOPTR, $32

// The digit folds, as in intrun_amd64.s, and the weights [1e8, 1] that join the two
// eight-digit halves in double precision.
DATA frW10<>+0(SB)/8, $0x010a010a010a010a
DATA frW10<>+8(SB)/8, $0x010a010a010a010a
GLOBL frW10<>(SB), RODATA|NOPTR, $16

DATA frW100<>+0(SB)/8, $0x0001006400010064
DATA frW100<>+8(SB)/8, $0x0001006400010064
GLOBL frW100<>(SB), RODATA|NOPTR, $16

DATA frW1e4<>+0(SB)/8, $0x0001271000012710
DATA frW1e4<>+8(SB)/8, $0x0001271000012710
GLOBL frW1e4<>(SB), RODATA|NOPTR, $16

DATA frJoin<>+0(SB)/8, $0x4197d78400000000 // 1e8
DATA frJoin<>+8(SB)/8, $0x3ff0000000000000 // 1.0
GLOBL frJoin<>(SB), RODATA|NOPTR, $16

// CLASSIFY builds the window's three 64-bit lane masks from Y0 (bytes 0-31) and Y1
// (32-63): R11 = not a digit, R12 = a comma, R13 = not whitespace (<= 0x20).
#define CLASSIFY \
	VPSUBB    Y4, Y0, Y2   \
	VPMINUB   Y5, Y2, Y3   \
	VPCMPEQB  Y2, Y3, Y3   \
	VPMOVMSKB Y3, R11      \
	VPCMPEQB  Y6, Y0, Y3   \
	VPMOVMSKB Y3, R12      \
	VPMINUB   Y7, Y0, Y3   \
	VPCMPEQB  Y0, Y3, Y3   \
	VPMOVMSKB Y3, R13      \
	VPSUBB    Y4, Y1, Y2   \
	VPMINUB   Y5, Y2, Y3   \
	VPCMPEQB  Y2, Y3, Y3   \
	VPMOVMSKB Y3, AX       \
	SHLQ      $32, AX      \
	ORQ       AX, R11      \
	VPCMPEQB  Y6, Y1, Y3   \
	VPMOVMSKB Y3, AX       \
	SHLQ      $32, AX      \
	ORQ       AX, R12      \
	VPMINUB   Y7, Y1, Y3   \
	VPCMPEQB  Y1, Y3, Y3   \
	VPMOVMSKB Y3, AX       \
	SHLQ      $32, AX      \
	ORQ       AX, R13      \
	NOTQ      R11          \
	NOTQ      R13

// CLOSES builds the window's ']' lane mask in BX. The walks use it only when no comma is
// left after the cursor.
#define CLOSES \
	VPCMPEQB  frClose<>(SB), Y0, Y2 \
	VPMOVMSKB Y2, BX       \
	VPCMPEQB  frClose<>(SB), Y1, Y2 \
	VPMOVMSKB Y2, AX       \
	SHLQ      $32, AX      \
	ORQ       AX, BX

// LPARSE measures the number whose region starts at window lane CX and ends at a
// delimiter lane (a comma or the ']', in BX). Out: CX = s, its first digit, past any
// whitespace and '-' (DI = 1 for the '-'); AX = L1 integer digits; R14 = L2 fraction
// digits (0 without a '.'); DX = e, the lane after the number. The delimiter is neither
// whitespace nor a digit, so every lane measured is at or below it, which keeps the shift
// counts below 64 and the byte loads in the window.
//
// It jumps to bad on no integer digit or a '.' with no digit after it. The caller tests
// the digit count. TZCNT sets ZF from its result.
#define LPARSE(bad, nofrac, parsed) \
	SHRXQ   CX, R13, AX           \
	TZCNTQ  AX, AX                \
	ADDQ    AX, CX                \
	XORL    DI, DI                \
	CMPB    (SI)(CX*1), $0x2d     \
	SETEQ   DI                    \
	ADDQ    DI, CX                \
	SHRXQ   CX, R11, AX           \
	TZCNTQ  AX, AX                \
	JZ      bad                   \
	LEAQ    (CX)(AX*1), DX        \
	XORL    R14, R14              \
	CMPB    (SI)(DX*1), $0x2e     \
	JNE     nofrac                \
	LEAQ    1(DX), R14            \
	SHRXQ   R14, R11, R14         \
	TZCNTQ  R14, R14              \
	JZ      bad                   \
	LEAQ    1(DX)(R14*1), DX      \
nofrac:                           \
parsed:

// CONVERT stores ±mantissa / 10^L2 at out[R10] for a number LPARSE measured at 15 digits
// or fewer. The (L1, L2) control right-aligns the digits of the sixteen bytes at s and
// drops the '.'; the folds give the top and bottom eight digits as two dwords. The top
// half is below 1e7, so hi*1e8 + lo is exact, and dividing it by the exact 10^L2 is
// correctly rounded (Clinger). The divisor carries the sign, so -0 stays -0. Clobbers AX,
// DI, R14, X2, X3.
#define CONVERT \
	VMOVDQU    (SI)(CX*1), X2       \
	VPSUBB     X4, X2, X2           \
	SHLQ       $5, DI               \
	ADDQ       R14, DI              \
	SHLQ       $8, AX               \
	SHLQ       $4, R14              \
	ADDQ       R14, AX              \
	VPSHUFB    (R15)(AX*1), X2, X2  \
	VPMADDUBSW X8, X2, X2           \
	VPMADDWD   X9, X2, X2           \
	VPACKUSDW  X2, X2, X2           \
	VPMADDWD   X10, X2, X2          \
	VCVTDQ2PD  X2, X2               \
	VMULPD     X11, X2, X2          \
	VPERMILPD  $1, X2, X3           \
	VADDSD     X3, X2, X2           \
	VDIVSD     4096(R15)(DI*8), X2, X2 \
	VMOVSD     X2, (R8)(R10*8)      \
	INCQ       R10

// LONGFOLD folds a long number's digits, right-aligned in lanes 0-23 of Y12 (lanes 24-31
// zero), into its mantissa in CX: below 10^19, so it fits 64 bits. Clobbers AX, DX, X13.
#define LONGFOLD \
	VPMADDUBSW Y8, Y12, Y12 \
	VPMADDWD Y9, Y12, Y12 \
	VPACKUSDW Y12, Y12, Y12 \
	VPMADDWD Y10, Y12, Y12 \ // dwords: hi8, mid8 | lo8
	VMOVQ   X12, AX \
	VEXTRACTI128 $1, Y12, X13 \
	VMOVD   X13, DX \ // lo8
	MOVL    AX, CX \ // hi8
	SHRQ    $32, AX \ // mid8
	IMUL3Q  $100000000, CX, CX \
	ADDQ    AX, CX \
	IMUL3Q  $100000000, CX, CX \
	ADDQ    DX, CX // the mantissa, below 10^19

// LONGGATHER2 gathers the digits of a 16- to 19-digit number (AX = L1, R9 = L1+L2, CX =
// s, DX = e) into lanes 0-23 of Y12, the layout LONGFOLD takes. VPSHUFB cannot cross ymm
// lanes, and need not: output lanes 0-15 lie in the sixteen bytes at the first digit and
// lanes 16-23 in the sixteen ending at the number's end. Both loads stay inside the
// window's 80 bytes.
#define LONGGATHER2 \
	LEAQ    (R9)(AX*4), AX \
	SHLQ    $5, AX \ // the control: 32 bytes at 24928+32*(4*L1+L1+L2)
	VMOVDQU (SI)(CX*1), X13 \ // the sixteen bytes at the first digit
	VINSERTI128 $1, -16(SI)(DX*1), Y13, Y13 \ // the sixteen ending at the number's end
	VPSUBB  Y4, Y13, Y13 \
	VPSHUFB 24928(R15)(AX*1), Y13, Y12

// LONGTAIL2 converts the mantissa in CX and stores it at out[R10], incrementing R10 and
// falling through to done: R14 = L2, DI = the sign, out[R10] in bounds. It is LONGCONV's
// conversion plus eiselLemire64's low-word refinement, so it declines only where
// eiselLemire64 does (still ambiguous after refining, or exactly halfway).
//
// The refinement is out of line so that the common path falls through, and keeps xLo and
// xHi in X14 and X15. R9 carries the exponent. Clobbers AX, CX, DX, DI, R14, X13-X15.
#define LONGTAIL2(el, norefine, round, refine, refine0, decline, done) \
	MOVQ    CX, AX \
	SHRQ    $53, AX \
	JNZ     el \
	VCVTSI2SDQ CX, X13, X13 \ // below 2^53: Clinger, as in LONGCONV
	SHLQ    $5, DI \
	ADDQ    R14, DI \
	VDIVSD  4096(R15)(DI*8), X13, X13 \
	VMOVSD  X13, (R8)(R10*8) \
	INCQ    R10 \
	JMP     done \
refine: \
	BTL     $8, DX \
	JCC     norefine \ // the low byte is all ones, bit 8 is not
	VMOVQ   AX, X14 \
	ADDQ    CX, AX \ // CF: xLo + man wraps
	JCC     refine0 \
	VMOVQ   DX, X15 \
	MOVQ    25408(R15)(R14*8), AX \ // the low word of 10^-L2
	MULQ    CX \ // DX:AX = yHi:yLo
	ADDQ    CX, AX \ // CF: yLo + man wraps
	SETCS   R14 \
	VMOVQ   X14, AX \
	ADDQ    DX, AX \ // mergedLo = xLo + yHi
	VMOVQ   X15, DX \
	ADCQ    $0, DX \ // mergedHi
	CMPB    DX, $0xFF \
	JNE     norefine \
	BTL     $8, DX \
	JCC     norefine \
	CMPQ    AX, $-1 \
	JNE     norefine \
	TESTB   R14, R14 \
	JNZ     decline \ // still ambiguous: eiselLemire64 declines too
	JMP     norefine \
refine0: \
	VMOVQ   X14, AX \
	JMP     norefine \
el: \
	BSRQ    CX, AX \
	XORQ    $63, AX \ // leading zeros
	SHLXQ   AX, CX, CX \ // normalized: the top bit set
	MOVQ    25248(R15)(R14*8), R9 \ // the biased binary exponent estimate, less 2
	SUBQ    AX, R9 \
	MOVQ    25088(R15)(R14*8), AX \ // the high word of 10^-L2
	MULQ    CX \ // DX:AX = xHi:xLo
	CMPB    DX, $0xFF \
	JEQ     refine \ // the low nine bits of xHi may all be ones: one product in 256
norefine: \
	MOVQ    DX, CX \
	SHRQ    $63, CX \ // msb
	ADDQ    CX, R9 \ // eiselLemire64's retExp2, after its -= 1^msb, less 1
	ADDQ    $9, CX \
	SHRXQ   CX, DX, CX \ // retMantissa = xHi >> (msb + 9): 54 bits
	TESTQ   AX, AX \
	JNZ     round \
	TESTL   $0x1FF, DX \
	JNZ     round \
	MOVL    CX, AX \
	ANDL    $3, AX \
	CMPL    AX, $1 \
	JEQ     decline \ // exactly halfway
round: \
	SHRQ    $1, CX \
	ADCQ    $0, CX \ // round to 53 bits
	SHLQ    $52, R9 \
	ADDQ    R9, CX \ // the mantissa's bit 52 (or a rounding carry) completes the exponent
	SHLQ    $63, DI \
	ORQ     DI, CX \
	MOVQ    CX, (R8)(R10*8) \
	INCQ    R10

// func parseFloatRunAVX2(data []byte, i int, out []float64) (n, p, closed int)
//
// Parses as many "ws* -? digits (. digits)? ws* ','" groups of at most 19 digits as it
// can from data[i:] into out, and the array's last element when a ']' ends it (closed =
// 1, p at the ']'). It stops when fewer than 80 bytes remain from the window (the
// conversions load 16 bytes at any of its 64 lanes), when out is full, at an element of
// any other shape, or at a long number Eisel-Lemire declines. p is then the start of the
// unconsumed element's region, possibly part-way into its whitespace, or just past the
// last consumed comma: always a state the scalar loop resumes from. Every value written
// is the one strconv returns.
//
// The window walk is parseIntRunAVX2's (intrun_amd64.s).
//
// Registers: SI the window, CX the cursor, R8 out, R10 values written, R11/R12/R13 the
// window masks, R15 floatRunTab, BX the delimiter, AX/DX/DI/R14 the element's measures,
// R9 L1+L2 and then the exponent. Y4-Y10 and X11 hold the constants.
// Y4-Y10 and X11 hold the constants.
TEXT ·parseFloatRunAVX2(SB), NOSPLIT, $0-80
	MOVBLZX ·useFloatRunVBMI(SB), AX
	TESTL   AX, AX
	JNZ     toVBMI
	MOVQ    data_base+0(FP), SI
	MOVQ    i+24(FP), CX
	MOVQ    out_base+32(FP), R8
	XORQ    R10, R10
	ADDQ    CX, SI
	XORL    CX, CX
	VMOVDQU frZero<>(SB), Y4
	VMOVDQU frNine<>(SB), Y5
	VMOVDQU frComma<>(SB), Y6
	VMOVDQU frSpace<>(SB), Y7
	VBROADCASTI128 frW10<>(SB), Y8
	VBROADCASTI128 frW100<>(SB), Y9
	VBROADCASTI128 frW1e4<>(SB), Y10
	VMOVDQU frJoin<>(SB), X11
	LEAQ    ·floatRunTab(SB), R15

window:
	MOVQ    data_base+0(FP), AX
	ADDQ    data_len+8(FP), AX
	SUBQ    $80, AX                 // the last window start with 80 bytes
	CMPQ    SI, AX
	JHI     stop
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	CLASSIFY
	MOVQ    $-1, AX
	SHLXQ   CX, AX, AX
	ANDQ    AX, R12                 // the commas at or after b
	JZ      noComma

elem:
	TZCNTQ  R12, BX                 // c: this element's comma
	LPARSE(stopElem, elemNoFrac, elemParsed)
	CMPQ    DX, BX
	JNE     wsBeforeComma
fold:
	// AX = L1, R14 = L2, CX = s, DX = e, DI = the sign, BX = the element's comma.
	CMPQ    R10, out_len+40(FP)
	JAE     stopElem                // out is full: leave this element to the caller
	LEAQ    (AX)(R14*1), R9         // L1 + L2
	CMPQ    R9, $15
	JA      long
	CONVERT
	LEAQ    1(BX), CX               // b: just past the comma
	BLSRQ   R12, R12                // the comma is consumed; ZF: none left
	JNZ     elem

noComma:
	// No comma left in the window: step by 48 when the cursor is in the last 16 bytes.
	// Otherwise a ']' after the cursor bounds the array's last element as a comma would,
	// and without one the region runs past the window, which restarts at it.
	CMPQ     CX, $48
	JAE      step
	CLOSES
	MOVQ     $-1, AX
	SHLXQ    CX, AX, AX
	ANDQ     AX, BX                 // the ']'s at or after b
	JZ       restart
	TZCNTQ   BX, BX                 // r: the ']'
	LPARSE(stopElem, lastNoFrac, lastParsed)
	CMPQ     DX, BX
	JEQ      lastFold
	SHRXQ    DX, R13, AX            // whitespace, then the ']'
	TZCNTQ   AX, AX
	ADDQ     DX, AX
	CMPQ     AX, BX
	JNE      stopElem
	SHRXQ    CX, R11, AX            // L1 again
	TZCNTQ   AX, AX

lastFold:
	// The array's last element: BX = its ']'.
	CMPQ    R10, out_len+40(FP)
	JAE     stopElem
	LEAQ    (AX)(R14*1), R9
	CMPQ    R9, $15
	JA      long
	CONVERT

closed:
	ADDQ    BX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, n+56(FP)
	MOVQ    SI, p+64(FP)
	MOVQ    $1, closed+72(FP)
	VZEROUPPER
	RET

wsBeforeComma:
	// e < c: the bytes between must be whitespace. If the first that is not is a ']', the
	// comma is the enclosing container's and this element is the last. L1 is measured
	// again because the test clobbers AX.
	SHRXQ   DX, R13, AX
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JNE     wsClose
	SHRXQ   CX, R11, AX
	TZCNTQ  AX, AX
	JMP     fold
wsClose:
	CMPB    (SI)(AX*1), $0x5d
	JNE     stopElem
	MOVQ    AX, BX                  // r: the ']'
	SHRXQ   CX, R11, AX
	TZCNTQ  AX, AX
	JMP     lastFold

long:
	// LONGFOLD clobbers the cursor, so the element's first digit is parked in its output
	// slot for decline.
	CMPQ    R9, $19
	JA      stopElem                // 20 digits or more: the scalar loop's
	MOVQ    CX, (R8)(R10*8)
	LONGGATHER2
	LONGFOLD
	LONGTAIL2(el, norefine, round, refine, refine0, decline, converted)

converted:
	// A ',' continues the walk; the ']' ends the array.
	CMPB    (SI)(BX*1), $0x2c
	JNE     closed
	LEAQ    1(BX), CX               // b: just past the comma
	BLSRQ   R12, R12                // the comma is consumed; ZF: none left
	JNZ     elem
	JMP     noComma

restart:
	// The region runs past the window: start the next window at its first byte that is
	// not whitespace, or past the window if there is none. Stop if that would not move.
	SHRXQ   CX, R13, AX
	TESTQ   AX, AX
	JZ      skipBlank
	TZCNTQ  AX, AX
	ADDQ    AX, CX
	TESTQ   CX, CX
	JZ      stop
	ADDQ    CX, SI
	XORL    CX, CX
	JMP     window

skipBlank:
	ADDQ    $64, SI
	XORL    CX, CX
	JMP     window

step:
	ADDQ    $48, SI
	SUBQ    $48, CX
	JMP     window

decline:
	// Hand the element back from its parked first digit, less the '-' (DI is still the
	// sign flag: only a converted number shifts it).
	MOVQ    (R8)(R10*8), CX

stopElem:
	// CX is past the element's '-', if any, and the scalar loop must see it.
	SUBQ    DI, CX

stop:
	VZEROUPPER
	ADDQ    CX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, n+56(FP)
	MOVQ    SI, p+64(FP)
	MOVQ    $0, closed+72(FP)
	RET

toVBMI:
	JMP     ·parseFloatRunVBMI(SB)


// ---- The same walk as a check, for SkipValueStrict ------------------------------

// CHECK is LPARSE for the validation walks, without L2. The digit count needs no limit: a
// number delimited inside a 64-byte window has fewer than 64 digits, so it cannot
// overflow a float64.
#define CHECK(bad, nofrac, checked) \
	SHRXQ   CX, R13, AX           \
	TZCNTQ  AX, AX                \
	ADDQ    AX, CX                \
	XORL    DI, DI                \
	CMPB    (SI)(CX*1), $0x2d     \
	SETEQ   DI                    \
	ADDQ    DI, CX                \
	SHRXQ   CX, R11, AX           \
	TZCNTQ  AX, AX                \
	TESTQ   AX, AX                \
	JZ      bad                   \
	LEAQ    (CX)(AX*1), DX        \
	CMPB    (SI)(DX*1), $0x2e     \
	JNE     nofrac                \
	LEAQ    1(DX), AX             \
	SHRXQ   AX, R11, AX           \
	TZCNTQ  AX, AX                \
	TESTQ   AX, AX                \
	JZ      bad                   \
	LEAQ    1(DX)(AX*1), DX       \
nofrac:                           \
checked:

// func validNumberRun(data []byte, i int) (p, closed int)
//
// parseFloatRunAVX2's window walk as a check, for SkipValueStrict: it passes over "ws* -?
// digits (. digits)? ws* ','" elements from data[i:], and the array's last element when a
// ']' ends it (closed = 1, p at the ']'). Otherwise p is where the scalar walk resumes:
// the start of the first element region it did not take (its '-' included), a place in
// that region's leading whitespace, or just past the last comma it passed. It stops when
// fewer than 64 bytes remain.
//
// Registers: SI the window, CX the cursor, R11/R12/R13 the window masks, BX the
// delimiter, AX/DX/DI temporaries; Y4-Y7 the constants.
TEXT ·validNumberRun(SB), NOSPLIT, $0-48
	MOVBLZX ·useValid512(SB), AX
	TESTL   AX, AX
	JNZ     to512
	MOVQ    data_base+0(FP), SI
	MOVQ    i+24(FP), CX
	ADDQ    CX, SI
	XORL    CX, CX
	VMOVDQU frZero<>(SB), Y4
	VMOVDQU frNine<>(SB), Y5
	VMOVDQU frComma<>(SB), Y6
	VMOVDQU frSpace<>(SB), Y7

cwindow:
	MOVQ    data_base+0(FP), AX
	ADDQ    data_len+8(FP), AX
	SUBQ    $64, AX                 // the last window start with 64 bytes
	CMPQ    SI, AX
	JHI     cstop
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	CLASSIFY
	MOVQ    $-1, AX
	SHLXQ   CX, AX, AX
	ANDQ    AX, R12                 // the commas at or after b
	JZ      cnoComma

celem:
	TZCNTQ  R12, BX                 // c: this element's comma
	CHECK(cstopElem, celemNoFrac, celemChecked)
	CMPQ    DX, BX
	JNE     cwsBeforeComma
cnext:
	LEAQ    1(BX), CX               // b: just past the comma
	BLSRQ   R12, R12                // the comma is consumed; ZF: none left
	JNZ     celem

cnoComma:
	// As in parseFloatRunAVX2.
	CMPQ     CX, $48
	JAE      cstep
	CLOSES
	MOVQ     $-1, AX
	SHLXQ    CX, AX, AX
	ANDQ     AX, BX                 // the ']'s at or after b
	JZ       crestart
	TZCNTQ   BX, BX                 // r: the ']'
	CHECK(cstopElem, clastNoFrac, clastChecked)
	CMPQ     DX, BX
	JEQ      cclosed
	SHRXQ    DX, R13, AX            // whitespace, then the ']'
	TZCNTQ   AX, AX
	ADDQ     DX, AX
	CMPQ     AX, BX
	JNE      cstopElem

cclosed:
	ADDQ    BX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $1, closed+40(FP)
	VZEROUPPER
	RET

cwsBeforeComma:
	// As in parseFloatRunAVX2.
	SHRXQ   DX, R13, AX
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JEQ     cnext
	CMPB    (SI)(AX*1), $0x5d
	JNE     cstopElem
	MOVQ    AX, BX                  // r: the ']'
	JMP     cclosed

crestart:
	SHRXQ   CX, R13, AX
	TESTQ   AX, AX
	JZ      cskipBlank
	TZCNTQ  AX, AX
	ADDQ    AX, CX
	TESTQ   CX, CX
	JZ      cstop
	ADDQ    CX, SI
	XORL    CX, CX
	JMP     cwindow

cskipBlank:
	ADDQ    $64, SI
	XORL    CX, CX
	JMP     cwindow

cstep:
	ADDQ    $48, SI
	SUBQ    $48, CX
	JMP     cwindow

cstopElem:
	// Back over the element's '-', so that the scalar walk reads it whole: "--5" must not
	// become "-5".
	SUBQ    DI, CX

cstop:
	VZEROUPPER
	ADDQ    CX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $0, closed+40(FP)
	RET

to512:
	JMP     ·validNumberRun512(SB)

// func validNumberRun512(data []byte, i int) (p, closed int)
//
// validNumberRun with the window classified by AVX-512 compares into mask registers.
// Reached only by validNumberRun's tail jump.
TEXT ·validNumberRun512(SB), NOSPLIT, $0-48
	MOVQ    data_base+0(FP), SI
	MOVQ    i+24(FP), CX
	ADDQ    CX, SI
	XORL    CX, CX
	VPBROADCASTB fvZero<>(SB), Z4
	VPBROADCASTB fvNine<>(SB), Z5
	VPBROADCASTB fvComma<>(SB), Z6
	VPBROADCASTB fvSpace<>(SB), Z7
	VPBROADCASTB fvClose<>(SB), Z3

dwindow:
	MOVQ    data_base+0(FP), AX
	ADDQ    data_len+8(FP), AX
	SUBQ    $64, AX                 // the last window start with 64 bytes
	CMPQ    SI, AX
	JHI     dstop
	VMOVDQU64 (SI), Z0
	VPSUBB    Z4, Z0, Z1
	VPCMPUB   $6, Z5, Z1, K1        // not a digit
	VPCMPEQB  Z6, Z0, K2            // a comma
	VPCMPUB   $6, Z7, Z0, K3        // not whitespace
	KMOVQ     K1, R11
	KMOVQ     K2, R12
	KMOVQ     K3, R13
	MOVQ    $-1, AX
	SHLXQ   CX, AX, AX
	ANDQ    AX, R12                 // the commas at or after b
	JZ      dnoComma

delem:
	TZCNTQ  R12, BX                 // c: this element's comma
	CHECK(dstopElem, delemNoFrac, delemChecked)
	CMPQ    DX, BX
	JNE     dwsBeforeComma
dnext:
	LEAQ    1(BX), CX               // b: just past the comma
	BLSRQ   R12, R12                // the comma is consumed; ZF: none left
	JNZ     delem

dnoComma:
	CMPQ     CX, $48
	JAE      dstep
	VPCMPEQB Z3, Z0, K4             // a ']'
	KMOVQ    K4, BX
	MOVQ     $-1, AX
	SHLXQ    CX, AX, AX
	ANDQ     AX, BX                 // the ']'s at or after b
	JZ       drestart
	TZCNTQ   BX, BX                 // r: the ']'
	CHECK(dstopElem, dlastNoFrac, dlastChecked)
	CMPQ     DX, BX
	JEQ      dclosed
	SHRXQ    DX, R13, AX            // whitespace, then the ']'
	TZCNTQ   AX, AX
	ADDQ     DX, AX
	CMPQ     AX, BX
	JNE      dstopElem

dclosed:
	ADDQ    BX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $1, closed+40(FP)
	VZEROUPPER
	RET

dwsBeforeComma:
	SHRXQ   DX, R13, AX
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JEQ     dnext
	CMPB    (SI)(AX*1), $0x5d
	JNE     dstopElem
	MOVQ    AX, BX                  // r: the ']'
	JMP     dclosed

drestart:
	SHRXQ   CX, R13, AX
	TESTQ   AX, AX
	JZ      dskipBlank
	TZCNTQ  AX, AX
	ADDQ    AX, CX
	TESTQ   CX, CX
	JZ      dstop
	ADDQ    CX, SI
	XORL    CX, CX
	JMP     dwindow

dskipBlank:
	ADDQ    $64, SI
	XORL    CX, CX
	JMP     dwindow

dstep:
	ADDQ    $48, SI
	SUBQ    $48, CX
	JMP     dwindow

dstopElem:
	SUBQ    DI, CX

dstop:
	VZEROUPPER
	ADDQ    CX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $0, closed+40(FP)
	RET

// func validPointsRun512(data []byte, i int) (p, closed int)
//
// The points walk (parseFloatPointsVBMI) as a check, for SkipValueStrict. i is at a
// point's '[' in a coordinate ring, and it passes over as many points as it can: "["
// number ("," number)* "]" with any whitespace, the numbers as CHECK takes them. closed =
// 1 with p at the ring's ']' when it reaches it; otherwise p is the start of the first
// point it did not take, which the scalar walk checks whole. A point may have any count
// of numbers that fits a window. It stops when fewer than 64 bytes remain. The caller
// runs it only below MaxDepth, the points being one level deeper than the ring.
//
// Registers as in validNumberRun512, plus R8 the point's ']'; the frame holds the point's
// start and the window limit.
TEXT ·validPointsRun512(SB), NOSPLIT, $16-48
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), AX
	LEAQ    -64(SI)(AX*1), AX
	MOVQ    AX, qlimit-16(SP)       // the last window start with 64 bytes
	ADDQ    i+24(FP), SI
	VPBROADCASTB fvZero<>(SB), Z4
	VPBROADCASTB fvNine<>(SB), Z5
	VPBROADCASTB fvComma<>(SB), Z6
	VPBROADCASTB fvSpace<>(SB), Z7
	VPBROADCASTB fvClose<>(SB), Z3

qpoint:
	MOVQ    SI, qstart-8(SP)        // where the point's region starts
	CMPQ    SI, qlimit-16(SP)
	JHI     qstop
	VMOVDQU64 (SI), Z0
	VPSUBB    Z4, Z0, Z1
	VPCMPUB   $6, Z5, Z1, K1        // not a digit
	VPCMPEQB  Z6, Z0, K2            // a comma
	VPCMPUB   $6, Z7, Z0, K3        // not whitespace
	VPCMPEQB  Z3, Z0, K4            // a ']'
	KMOVQ     K1, R11
	KMOVQ     K2, R12
	KMOVQ     K3, R13
	TZCNTQ    R13, CX               // the first byte that is not whitespace
	CMPQ      CX, $16
	JAE       qrewindow             // far into the window: start one at it
	CMPB      (SI)(CX*1), $0x5b
	JNE       qstop                 // not a point ('[')
	INCQ      CX                    // b: past the '['
	// Only whitespace and the '[' precede b, so the window's first ']' is the point's (or
	// a nested array's, which CHECK refuses) and its commas are the ones below that.
	KMOVQ     K4, R8
	TZCNTQ    R8, R8
	JCS       qlong                 // the point's ']' is past the window
	BZHIQ     R8, R12, R12

qelem:
	TZCNTQ  R12, BX                 // an inner number's delimiter: its comma
	JCC     qcheck
	MOVQ    R8, BX                  // the last number's: the point's ']'
qcheck:
	CHECK(qstop, qNoFrac, qChecked)
	CMPQ    DX, BX
	JEQ     qnext
	SHRXQ   DX, R13, AX             // whitespace to the delimiter
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JNE     qstop
qnext:
	LEAQ    1(BX), CX               // the comma is consumed; CF: none was left,
	BLSRQ   R12, R12                // so that was the point's ']'
	JCC     qelem                   // left, so that was the point's ']'

	// The next byte that is not whitespace must be the ',' before the next point or the
	// ring's ']'.
	CMPQ    CX, $64
	JEQ     qsep
	SHRXQ   CX, R13, AX
	TZCNTQ  AX, AX
	JCS     qsep                    // the separator is past the window
	ADDQ    CX, AX
qsepAt:
	CMPB    (SI)(AX*1), $0x2c
	JEQ     qcomma
	CMPB    (SI)(AX*1), $0x5d
	JNE     qstop
	ADDQ    AX, SI                  // the ring's ']': done, and closed
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $1, closed+40(FP)
	VZEROUPPER
	RET

qcomma:
	LEAQ    1(SI)(AX*1), SI         // the next point's region starts after the ','
	JMP     qpoint

qsep:
	// The rest of the window is whitespace: look for the separator in the windows after
	// it while they hold nothing else.
	ADDQ    $64, SI
	CMPQ    SI, qlimit-16(SP)
	JHI     qstop
	VMOVDQU64 (SI), Z0
	VPCMPUB   $6, Z7, Z0, K3        // not whitespace
	KMOVQ     K3, AX
	TZCNTQ    AX, AX
	JCS       qsep                  // all of it whitespace
	JMP       qsepAt

qlong:
	// The point did not fit. If whitespace preceded its '[', retry with a window at the
	// '['.
	CMPQ    CX, $1
	JEQ     qstop
	DECQ    CX

qrewindow:
	// Start the next window at the point's first byte that is not whitespace.
	ADDQ    CX, SI
	JMP     qpoint

qstop:
	// Hand the point back whole.
	VZEROUPPER
	MOVQ    qstart-8(SP), SI
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $0, closed+40(FP)
	RET

// func validPointsRunAVX2(data []byte, i int) (p, closed int)
//
// validPointsRun512 with the window classified by CLASSIFY and CLOSES. Registers as in
// validNumberRun, plus R8 the point's ']'; the frame holds the point's start and the
// window limit.
TEXT ·validPointsRunAVX2(SB), NOSPLIT, $16-48
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), AX
	LEAQ    -64(SI)(AX*1), AX
	MOVQ    AX, qlimit-16(SP)       // the last window start with 64 bytes
	ADDQ    i+24(FP), SI
	VMOVDQU frZero<>(SB), Y4
	VMOVDQU frNine<>(SB), Y5
	VMOVDQU frComma<>(SB), Y6
	VMOVDQU frSpace<>(SB), Y7

qpoint:
	MOVQ    SI, qstart-8(SP)        // where the point's region starts
	CMPQ    SI, qlimit-16(SP)
	JHI     qstop
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	CLASSIFY
	TZCNTQ    R13, CX               // the first byte that is not whitespace
	CMPQ      CX, $16
	JAE       qrewindow             // far into the window: start one at it
	CMPB      (SI)(CX*1), $0x5b
	JNE       qstop                 // not a point ('[')
	INCQ      CX                    // b: past the '['
	// As in validPointsRun512.
	CLOSES
	TZCNTQ    BX, R8
	JCS       qlong                 // the point's ']' is past the window
	BZHIQ     R8, R12, R12

qelem:
	TZCNTQ  R12, BX                 // an inner number's delimiter: its comma
	JCC     qcheck
	MOVQ    R8, BX                  // the last number's: the point's ']'
qcheck:
	CHECK(qstop, qNoFrac, qChecked)
	CMPQ    DX, BX
	JEQ     qnext
	SHRXQ   DX, R13, AX             // whitespace to the delimiter
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JNE     qstop
qnext:
	LEAQ    1(BX), CX               // past the delimiter
	BLSRQ   R12, R12                // the comma is consumed; CF: none was left,
	JCC     qelem                   // so that was the point's ']'

	// The next byte that is not whitespace must be the ',' before the next point or the
	// ring's ']'.
	CMPQ    CX, $64
	JEQ     qsep
	SHRXQ   CX, R13, AX
	TZCNTQ  AX, AX
	JCS     qsep                    // the separator is past the window
	ADDQ    CX, AX
qsepAt:
	CMPB    (SI)(AX*1), $0x2c
	JEQ     qcomma
	CMPB    (SI)(AX*1), $0x5d
	JNE     qstop
	ADDQ    AX, SI                  // the ring's ']': done, and closed
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $1, closed+40(FP)
	VZEROUPPER
	RET

qcomma:
	LEAQ    1(SI)(AX*1), SI         // the next point's region starts after the ','
	JMP     qpoint

qsep:
	// The rest of the window is whitespace: look for the separator in the windows after
	// it while they hold nothing else.
	ADDQ    $64, SI
	CMPQ    SI, qlimit-16(SP)
	JHI     qstop
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	VPMINUB   Y7, Y0, Y3            // not whitespace, as CLASSIFY's R13
	VPCMPEQB  Y0, Y3, Y3
	VPMOVMSKB Y3, AX
	VPMINUB   Y7, Y1, Y3
	VPCMPEQB  Y1, Y3, Y3
	VPMOVMSKB Y3, DX
	SHLQ      $32, DX
	ORQ       DX, AX
	NOTQ      AX
	TZCNTQ    AX, AX
	JCS       qsep                  // all of it whitespace
	JMP       qsepAt

qlong:
	// The point did not fit. If whitespace preceded its '[', retry with a window at the
	// '['.
	CMPQ    CX, $1
	JEQ     qstop
	DECQ    CX

qrewindow:
	// Start the next window at the point's first byte that is not whitespace.
	ADDQ    CX, SI
	JMP     qpoint

qstop:
	// Hand the point back whole.
	VZEROUPPER
	MOVQ    qstart-8(SP), SI
	SUBQ    data_base+0(FP), SI
	MOVQ    SI, p+32(FP)
	MOVQ    $0, closed+40(FP)
	RET

// ---- The AVX-512 VBMI body: up to 19 digits, and Eisel-Lemire ----------------

DATA fvZero<>+0(SB)/1, $0x30
GLOBL fvZero<>(SB), RODATA|NOPTR, $1
DATA fvNine<>+0(SB)/1, $0x09
GLOBL fvNine<>(SB), RODATA|NOPTR, $1
DATA fvComma<>+0(SB)/1, $0x2c
GLOBL fvComma<>(SB), RODATA|NOPTR, $1
DATA fvSpace<>+0(SB)/1, $0x20
GLOBL fvSpace<>(SB), RODATA|NOPTR, $1
DATA fvClose<>+0(SB)/1, $0x5d
GLOBL fvClose<>(SB), RODATA|NOPTR, $1
DATA fvMinus<>+0(SB)/1, $0x2d
GLOBL fvMinus<>(SB), RODATA|NOPTR, $1

// VPARSE is LPARSE with the sign read from the window's '-' mask in R9: every number
// waits on the cursor's chain, where a bit test is shorter than a byte load and compare.
#define VPARSE(bad, nofrac, parsed) \
	SHRXQ   CX, R13, AX           \
	TZCNTQ  AX, AX                \
	ADDQ    AX, CX                \
	XORL    DI, DI                \
	BTQ     CX, R9                \
	SETCS   DI                    \
	ADCQ    $0, CX                \
	SHRXQ   CX, R11, AX           \
	TZCNTQ  AX, AX                \
	TESTQ   AX, AX                \
	JZ      bad                   \
	LEAQ    (CX)(AX*1), DX        \
	XORL    R14, R14              \
	CMPB    (SI)(DX*1), $0x2e     \
	JNE     nofrac                \
	LEAQ    1(DX), R14            \
	SHRXQ   R14, R11, R14         \
	TZCNTQ  R14, R14              \
	TESTQ   R14, R14              \
	JZ      bad                   \
	LEAQ    1(DX)(R14*1), DX      \
nofrac:                           \
parsed:

// LONGCONV converts a number VPARSE measured at 16 to 19 digits and stores it at
// out[R10], incrementing R10 and falling through to done: AX = L1, R14 = L2, CX = s, DI =
// the sign, out[R10] in bounds. It clobbers CX and DI, so a caller that hands a declined
// element back parks its start first. Below 2^53 the conversion is Clinger's, above it
// eiselLemire64's, declining wherever that would refine with the low word or is exactly
// halfway.
//
// eiselLemire64's two range tests are left out: a mantissa of 2^53 or more over at most
// 10^18 is at least 2^-7 and below 2^64, far from subnormal and infinity. Rounding up to
// 2^53 needs no test either: the result is the mantissa plus (retExp2 - 1) << 52, so the
// carry lands in the exponent field and gives 2^52 at retExp2 + 1.
#define LONGCONV(el, norefine, round, decline, done) \
	SHLQ    $5, AX \
	ADDQ    R14, AX \
	SHLQ    $5, AX \ // the (L1, L2) template: 32 bytes at 4608+32*(32*L1+L2)
	VMOVDQU (SI)(CX*1), Y13 \ // the 32 bytes from the first digit
	VMOVDQU 4608(R15)(AX*1), Y12 \
	VPERMI2B Y4, Y13, Y12 \ // the digits, right-aligned, from those or '0'
	VPSUBB  Y4, Y12, Y12 \
	LONGFOLD \
	MOVQ    CX, AX \
	SHRQ    $53, AX \
	JNZ     el \
	VCVTSI2SDQ CX, X13, X13 \
	SHLQ    $5, DI \
	ADDQ    R14, DI \
	VDIVSD  4096(R15)(DI*8), X13, X13 \
	VMOVSD  X13, (R8)(R10*8) \
	INCQ    R10 \
	JMP     done \
el: \
	BSRQ    CX, AX \
	XORQ    $63, AX \ // leading zeros
	SHLXQ   AX, CX, CX \ // normalized: the top bit set
	MOVQ    25088+160(R15)(R14*8), DX \ // the biased binary exponent estimate, less 2
	SUBQ    AX, DX \
	MOVQ    25088(R15)(R14*8), AX \ // the high word of 10^-L2
	MOVQ    DX, R14 \
	MULQ    CX \ // DX:AX = xHi:xLo
	CMPB    DX, $0xFF \ // the low nine bits of xHi all ones? Rare, so tested first:
	JNE     norefine \ // whether xLo + man wraps is unpredictable
	BTL     $8, DX \
	JCC     norefine \
	ADDQ    AX, CX \ // CF: xLo + man wraps (man is not needed again)
	JCS     decline \ // eiselLemire64 would refine with the low word
norefine: \
	MOVQ    DX, CX \
	SHRQ    $63, CX \ // msb
	ADDQ    CX, R14 \ // estimate - lz - 2 + msb: eiselLemire64's retExp2, after its -= 1^msb, less 1
	ADDQ    $9, CX \
	SHRXQ   CX, DX, CX \ // retMantissa = xHi >> (msb + 9): 54 bits
	TESTQ   AX, AX \
	JNZ     round \
	TESTL   $0x1FF, DX \
	JNZ     round \
	MOVL    CX, AX \
	ANDL    $3, AX \
	CMPL    AX, $1 \
	JEQ     decline \ // exactly halfway
round: \
	SHRQ    $1, CX \
	ADCQ    $0, CX \ // round to 53 bits: (m >> 1) + (m & 1) is (m + (m & 1)) >> 1
	SHLQ    $52, R14 \
	ADDQ    R14, CX \ // the mantissa's bit 52 (or a rounding carry) completes the exponent
	SHLQ    $63, DI \
	ORQ     DI, CX \
	MOVQ    CX, (R8)(R10*8) \
	INCQ    R10

// func parseFloatRunVBMI(data []byte, i int, out []float64) (n, p, closed int)
//
// parseFloatRunAVX2's contract and window walk for CPUs with AVX-512 VBMI, except that it
// declines every long number that needs Eisel-Lemire's low-word refinement. Reached only
// by parseFloatRunAVX2's tail jump.
//
// The digits are gathered from the 32 bytes at the first digit rather than from the
// window register, which would put the element's lane on the chain. The window therefore
// needs 96 bytes.
//
// Registers as in the AVX2 body, except that R9 is the '-' mask; Z4-Z7 and Z15 hold the
// splats, Y8-Y10 the fold weights and X11 the join weights.
TEXT ·parseFloatRunVBMI(SB), NOSPLIT, $0-80
	MOVQ    data_base+0(FP), SI
	MOVQ    i+24(FP), CX
	MOVQ    out_base+32(FP), R8
	XORQ    R10, R10
	ADDQ    CX, SI
	XORL    CX, CX
	VPBROADCASTB fvZero<>(SB), Z4
	VPBROADCASTB fvNine<>(SB), Z5
	VPBROADCASTB fvComma<>(SB), Z6
	VPBROADCASTB fvSpace<>(SB), Z7
	VPBROADCASTB fvMinus<>(SB), Z15
	VBROADCASTI128 frW10<>(SB), Y8
	VBROADCASTI128 frW100<>(SB), Y9
	VBROADCASTI128 frW1e4<>(SB), Y10
	VMOVDQU frJoin<>(SB), X11
	LEAQ    ·floatRunTab(SB), R15

vwindow:
	MOVQ    data_base+0(FP), AX
	ADDQ    data_len+8(FP), AX
	SUBQ    $96, AX                 // the last window start with 96 bytes
	CMPQ    SI, AX
	JHI     vstop
	VMOVDQU64 (SI), Z0
	VPSUBB    Z4, Z0, Z1
	VPCMPUB   $6, Z5, Z1, K1        // (c-'0') > 9: not a digit
	VPCMPEQB  Z6, Z0, K2            // a comma
	VPCMPUB   $6, Z7, Z0, K3        // c > 0x20: not whitespace
	VPCMPEQB  Z15, Z0, K5           // a '-'
	KMOVQ     K1, R11
	KMOVQ     K2, R12
	KMOVQ     K3, R13
	KMOVQ     K5, R9
	MOVQ    $-1, AX
	SHLXQ   CX, AX, AX
	ANDQ    AX, R12                 // the commas at or after b
	JZ      vnoComma

velem:
	TZCNTQ  R12, BX                 // c: this element's comma
	VPARSE(vstopElem, velemNoFrac, velemParsed)
	CMPQ    DX, BX
	JNE     vwsBeforeComma

vfold:
	// AX = L1, R14 = L2, CX = s, DI = the sign, BX = the element's comma.
	CMPQ    R10, out_len+40(FP)
	JAE     vstopElem               // out is full: leave this element to the caller
	LEAQ    (AX)(R14*1), DX         // L1 + L2
	CMPQ    DX, $15
	JA      vlong
	// Cheaper than the long gather for these.
	CONVERT
	LEAQ    1(BX), CX
	BLSRQ   R12, R12
	JNZ     velem
	JMP     vnoComma

vlastFold:
	// The array's last element: BX = its ']'.
	CMPQ    R10, out_len+40(FP)
	JAE     vstopElem
	LEAQ    (AX)(R14*1), DX
	CMPQ    DX, $15
	JA      vlong
	CONVERT
	JMP     vclosed

vlong:
	CMPQ    DX, $19
	JA      vstopElem               // 20 digits or more: the scalar loop's
	MOVQ    CX, DX
	SUBQ    DI, DX
	MOVQ    DX, (R8)(R10*8)         // parked for vdecline: the element's first byte
	LONGCONV(vel, velNoRefine, velRound, vdecline, vconverted)

vconverted:
	// A ',' continues the walk; the ']' ends the array.
	CMPB    (SI)(BX*1), $0x2c
	JNE     vclosed
	LEAQ    1(BX), CX               // b: just past the comma
	BLSRQ   R12, R12                // the comma is consumed; ZF: none left
	JNZ     velem

vnoComma:
	CMPQ     CX, $48
	JAE      vstep
	VPBROADCASTB fvClose<>(SB), Z2
	VPCMPEQB Z2, Z0, K4
	KMOVQ    K4, BX
	MOVQ     $-1, AX
	SHLXQ    CX, AX, AX
	ANDQ     AX, BX                 // the ']'s at or after b
	JZ       vrestart
	TZCNTQ   BX, BX                 // r: the ']'
	VPARSE(vstopElem, vlastNoFrac, vlastParsed)
	CMPQ     DX, BX
	JEQ      vlastFold
	SHRXQ    DX, R13, AX            // whitespace, then the ']'
	TZCNTQ   AX, AX
	ADDQ     DX, AX
	CMPQ     AX, BX
	JNE      vstopElem
	SHRXQ    CX, R11, AX            // L1 again
	TZCNTQ   AX, AX
	JMP      vlastFold

vwsBeforeComma:
	// e < c: whitespace to the comma, or to the array's ']', the comma then being the
	// enclosing container's.
	SHRXQ   DX, R13, AX
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JNE     vwsClose
	SHRXQ   CX, R11, AX             // L1 again
	TZCNTQ  AX, AX
	JMP     vfold
vwsClose:
	CMPB    (SI)(AX*1), $0x5d
	JNE     vstopElem
	MOVQ    AX, BX                  // the ']' delimits this, the last element
	SHRXQ   CX, R11, AX             // L1 again
	TZCNTQ  AX, AX
	JMP     vlastFold

vclosed:
	ADDQ    BX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, n+56(FP)
	MOVQ    SI, p+64(FP)
	MOVQ    $1, closed+72(FP)
	VZEROUPPER
	RET

vrestart:
	SHRXQ   CX, R13, AX
	TESTQ   AX, AX
	JZ      vskipBlank
	TZCNTQ  AX, AX
	ADDQ    AX, CX
	TESTQ   CX, CX
	JZ      vstop
	ADDQ    CX, SI
	XORL    CX, CX
	JMP     vwindow

vskipBlank:
	ADDQ    $64, SI
	XORL    CX, CX
	JMP     vwindow

vstep:
	ADDQ    $48, SI
	SUBQ    $48, CX
	JMP     vwindow

vdecline:
	// Hand the element back from its first byte, parked in its output slot.
	MOVQ    (R8)(R10*8), CX
	JMP     vstop

vstopElem:
	// CX is past the element's '-', if any.
	SUBQ    DI, CX

vstop:
	VZEROUPPER
	ADDQ    CX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, n+56(FP)
	MOVQ    SI, p+64(FP)
	MOVQ    $0, closed+72(FP)
	RET

// func parseFloatPointsVBMI(data []byte, i int, out []float64, n int) (np, p, closed int)
//
// Converts a ring of coordinate points, "[[x,y],[x,y],…]", for DecodeFloat64Points. i is
// at a point's '[' or whitespace before it; out is the flat backing of the points' spare
// slots, n floats a point. It converts as many points of exactly n numbers as it can, the
// k-th into out[n*k:], and returns how many (np). closed = 1 with p at the ring's ']', or
// p is the start of the first point it did not take, which the reader decodes element by
// element.
//
// A point is counted only once the ',' after it or the ring's ']' has been seen, so p is
// always where the reader resumes by reading an element. The separator is looked for past
// the window only across whitespace.
//
// Each point gets one window, at the point; its numbers are delimited by their commas and
// the last by the point's ']'.
//
// Registers as in parseFloatRunVBMI. The frame holds the point's start and ']', the
// values written before it, the commas in a point, and the window and slot limits.
TEXT ·parseFloatPointsVBMI(SB), NOSPLIT, $48-88
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), AX
	LEAQ    -96(SI)(AX*1), AX       // the last window start with 96 bytes: LONGCONV
	MOVQ    AX, plimit-24(SP)       // reads 32 bytes at any lane
	ADDQ    i+24(FP), SI
	MOVQ    out_base+32(FP), R8
	MOVQ    out_len+40(FP), DX
	MOVQ    n+56(FP), AX
	SUBQ    AX, DX
	MOVQ    DX, proom-48(SP)        // the last slot a whole point can start at
	DECQ    AX
	MOVQ    AX, pcommas-40(SP)      // the commas inside a point
	XORQ    R10, R10
	VPBROADCASTB fvZero<>(SB), Z4
	VPBROADCASTB fvNine<>(SB), Z5
	VPBROADCASTB fvComma<>(SB), Z6
	VPBROADCASTB fvSpace<>(SB), Z7
	VPBROADCASTB fvClose<>(SB), Z14 // not Z3: CONVERT writes X3, which clears it
	VPBROADCASTB fvMinus<>(SB), Z15
	VBROADCASTI128 frW10<>(SB), Y8
	VBROADCASTI128 frW100<>(SB), Y9
	VBROADCASTI128 frW1e4<>(SB), Y10
	VMOVDQU frJoin<>(SB), X11
	LEAQ    ·floatRunTab(SB), R15

ppoint:
	MOVQ    SI, pstart-8(SP)        // where the point's region starts
	MOVQ    R10, pr10-32(SP)        // and what was written before it
	CMPQ    SI, plimit-24(SP)
	JHI     pstop
	CMPQ    R10, proom-48(SP)
	JGT     pstop                   // no room for a whole point
	VMOVDQU64 (SI), Z0
	VPSUBB    Z4, Z0, Z1
	VPCMPUB   $6, Z5, Z1, K1        // not a digit
	VPCMPEQB  Z6, Z0, K2            // a comma
	VPCMPUB   $6, Z7, Z0, K3        // not whitespace
	VPCMPEQB  Z14, Z0, K4           // a ']'
	VPCMPEQB  Z15, Z0, K5           // a '-'
	KMOVQ     K1, R11
	KMOVQ     K2, R12
	KMOVQ     K3, R13
	KMOVQ     K5, R9
	TZCNTQ    R13, CX               // the first byte that is not whitespace
	CMPQ      CX, $16
	JAE       prewindow             // far into the window: start one at it
	CMPB      (SI)(CX*1), $0x5b
	JNE       pstop                 // not a point ('[')
	INCQ      CX                    // b: past the '['
	// Only whitespace and the '[' precede b, so the window's first ']' is the point's and
	// its commas are the ones below that.
	KMOVQ     K4, BX
	TZCNTQ    BX, BX
	JCS       plong2                // the point's ']' is past the window
	MOVQ      BX, pclose-16(SP)
	BZHIQ     BX, R12, R12          // the point's commas
	POPCNTQ   R12, AX
	CMPQ      AX, pcommas-40(SP)
	JNE       pback                 // not n numbers (or not a flat point)

pelem:
	TZCNTQ  R12, BX                 // an inner number's delimiter: its comma
	JCC     pparse
	MOVQ    pclose-16(SP), BX       // the last number's: the point's ']'
pparse:
	VPARSE(pback, pNoFrac, pParsed)
	CMPQ    DX, BX
	JEQ     pfold
	SHRXQ   DX, R13, AX             // whitespace to the delimiter
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JNE     pback
	SHRXQ   CX, R11, AX             // L1 again
	TZCNTQ  AX, AX
pfold:
	LEAQ    (AX)(R14*1), DX
	CMPQ    DX, $15
	JA      plong
	CONVERT
	JMP     pconverted
plong:
	CMPQ    DX, $19
	JA      pback                   // 20 digits or more: the reader's
	LONGCONV(pel, pNoRefine, pRound, pback, pconverted)

pconverted:
	LEAQ    1(BX), CX               // past the delimiter
	BLSRQ   R12, R12                // the comma is consumed; CF: none was left,
	JCC     pelem                   // so that was the point's ']'

pdone:
	// The next byte after the point's ']' that is not whitespace must be the ',' before
	// the next point or the ring's ']'.
	CMPQ    CX, $64
	JEQ     psep
	SHRXQ   CX, R13, AX
	TZCNTQ  AX, AX
	JCS     psep                    // the separator is past the window
	ADDQ    CX, AX
psepAt:
	CMPB    (SI)(AX*1), $0x2c
	JEQ     pnext
	CMPB    (SI)(AX*1), $0x5d
	JNE     pback
	ADDQ    AX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, AX
	XORQ    DX, DX
	DIVQ    n+56(FP)
	MOVQ    AX, np+64(FP)
	MOVQ    SI, p+72(FP)
	MOVQ    $1, closed+80(FP)
	VZEROUPPER
	RET

pnext:
	LEAQ    1(SI)(AX*1), SI         // the next point's region starts after the ','
	JMP     ppoint

psep:
	// The rest of the window is whitespace: look for the separator in the windows after
	// it while they hold nothing else. The point stays uncounted until it is found.
	ADDQ    $64, SI
	MOVQ    plimit-24(SP), AX
	ADDQ    $32, AX                 // a window read whole: 64 bytes, not 96
	CMPQ    SI, AX
	JHI     pback
	VMOVDQU64 (SI), Z0
	VPCMPUB   $6, Z7, Z0, K3        // not whitespace
	KMOVQ     K3, AX
	TZCNTQ    AX, AX
	JCS       psep                  // all of it whitespace
	JMP       psepAt

plong2:
	// The point did not fit. If whitespace preceded its '[', retry with a window at the
	// '['.
	CMPQ    CX, $1
	JEQ     pback
	DECQ    CX

prewindow:
	// Start the next window at the point's first byte that is not whitespace.
	ADDQ    CX, SI
	JMP     ppoint

pback:
	// Forget the point's numbers already written and hand it back from its start.
	MOVQ    pr10-32(SP), R10

pstop:
	VZEROUPPER
	MOVQ    pstart-8(SP), SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, AX
	XORQ    DX, DX
	DIVQ    n+56(FP)
	MOVQ    AX, np+64(FP)
	MOVQ    SI, p+72(FP)
	MOVQ    $0, closed+80(FP)
	RET

// func parseFloatPointsAVX2(data []byte, i int, out []float64, n int) (np, p, closed int)
//
// parseFloatPointsVBMI for CPUs without AVX-512 VBMI, label for label. What differs is
// the classification (CLASSIFY and CLOSES), the sign (a byte compare) and the long
// conversion (LONGGATHER2, LONGFOLD and LONGTAIL2). The conversions read 16 bytes at any
// lane, so a window needs 80 bytes.
//
// Registers as in parseFloatRunAVX2. The frame holds the point's start, the values
// written before it, and the window and slot limits.
TEXT ·parseFloatPointsAVX2(SB), NOSPLIT, $32-88
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), AX
	LEAQ    -80(SI)(AX*1), AX       // the last window start with 80 bytes
	MOVQ    AX, plimit-24(SP)
	ADDQ    i+24(FP), SI
	MOVQ    out_base+32(FP), R8
	MOVQ    out_len+40(FP), DX
	SUBQ    n+56(FP), DX
	MOVQ    DX, proom-16(SP)        // the last slot a whole point can start at
	XORQ    R10, R10
	VMOVDQU frZero<>(SB), Y4
	VMOVDQU frNine<>(SB), Y5
	VMOVDQU frComma<>(SB), Y6
	VMOVDQU frSpace<>(SB), Y7
	VBROADCASTI128 frW10<>(SB), Y8
	VBROADCASTI128 frW100<>(SB), Y9
	VBROADCASTI128 frW1e4<>(SB), Y10
	VMOVDQU frJoin<>(SB), X11
	LEAQ    ·floatRunTab(SB), R15

ppoint:
	MOVQ    SI, pstart-8(SP)        // where the point's region starts
	MOVQ    R10, pr10-32(SP)        // and what was written before it
	CMPQ    SI, plimit-24(SP)
	JHI     pstop
	CMPQ    R10, proom-16(SP)
	JGT     pstop                   // no room for a whole point
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	CLASSIFY
	TZCNTQ    R13, CX               // the first byte that is not whitespace
	CMPQ      CX, $16
	JAE       prewindow             // far into the window: start one at it
	CMPB      (SI)(CX*1), $0x5b
	JNE       pstop                 // not a point ('[')
	INCQ      CX                    // b: past the '['
	// As in parseFloatPointsVBMI, except that the ']' joins the commas in R12, so that
	// every number's delimiter is its lowest bit. Reloading the ']' from the frame would
	// put a store-forward on the chain from point to point.
	CLOSES
	TZCNTQ    BX, BX
	JCS       plong2                // the point's ']' is past the window
	BZHIQ     BX, R12, R12          // the point's commas
	BTSQ      BX, R12               // and its ']'
	POPCNTQ   R12, AX
	CMPQ      AX, n+56(FP)
	JNE       pback                 // not n numbers (or not a flat point)

pelem:
	TZCNTQ  R12, BX                 // the number's delimiter: a comma, or the point's ']'
	LPARSE(pback, pNoFrac, pParsed)
	CMPQ    DX, BX
	JEQ     pfold
	SHRXQ   DX, R13, AX             // whitespace to the delimiter
	TZCNTQ  AX, AX
	ADDQ    DX, AX
	CMPQ    AX, BX
	JNE     pback
	SHRXQ   CX, R11, AX             // L1 again
	TZCNTQ  AX, AX
pfold:
	LEAQ    (AX)(R14*1), R9
	CMPQ    R9, $15
	JA      plong
	CONVERT
	JMP     pconverted
plong:
	CMPQ    R9, $19
	JA      pback                   // 20 digits or more: the reader's
	LONGGATHER2
	LONGFOLD
	LONGTAIL2(pel, pNoRefine, pRound, pRefine, pRefine0, pback, pconverted)

pconverted:
	LEAQ    1(BX), CX               // past the delimiter
	BLSRQ   R12, R12                // the delimiter is consumed; ZF: that was
	JNZ     pelem                   // the point's ']'

	// The next byte after the point's ']' that is not whitespace must be the ',' before
	// the next point or the ring's ']'.
	CMPQ    CX, $64
	JEQ     psep
	SHRXQ   CX, R13, AX
	TZCNTQ  AX, AX
	JCS     psep                    // the separator is past the window
	ADDQ    CX, AX
psepAt:
	CMPB    (SI)(AX*1), $0x2c
	JEQ     pnext
	CMPB    (SI)(AX*1), $0x5d
	JNE     pback
	ADDQ    AX, SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, AX
	XORQ    DX, DX
	DIVQ    n+56(FP)
	MOVQ    AX, np+64(FP)
	MOVQ    SI, p+72(FP)
	MOVQ    $1, closed+80(FP)
	VZEROUPPER
	RET

pnext:
	LEAQ    1(SI)(AX*1), SI         // the next point's region starts after the ','
	JMP     ppoint

psep:
	// The rest of the window is whitespace: look for the separator in the windows after
	// it while they hold nothing else. The point stays uncounted until it is found.
	ADDQ    $64, SI
	MOVQ    plimit-24(SP), AX
	ADDQ    $16, AX                 // a window read whole: 64 bytes, not 80
	CMPQ    SI, AX
	JHI     pback
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), Y1
	VPMINUB   Y7, Y0, Y3            // not whitespace, as CLASSIFY's R13
	VPCMPEQB  Y0, Y3, Y3
	VPMOVMSKB Y3, AX
	VPMINUB   Y7, Y1, Y3
	VPCMPEQB  Y1, Y3, Y3
	VPMOVMSKB Y3, DX
	SHLQ      $32, DX
	ORQ       DX, AX
	NOTQ      AX
	TZCNTQ    AX, AX
	JCS       psep                  // all of it whitespace
	JMP       psepAt

plong2:
	// The point did not fit. If whitespace preceded its '[', retry with a window at the
	// '['.
	CMPQ    CX, $1
	JEQ     pback
	DECQ    CX

prewindow:
	// Start the next window at the point's first byte that is not whitespace.
	ADDQ    CX, SI
	JMP     ppoint

pback:
	// Forget the point's numbers already written and hand it back from its start.
	MOVQ    pr10-32(SP), R10

pstop:
	VZEROUPPER
	MOVQ    pstart-8(SP), SI
	SUBQ    data_base+0(FP), SI
	MOVQ    R10, AX
	XORQ    DX, DX
	DIVQ    n+56(FP)
	MOVQ    AX, np+64(FP)
	MOVQ    SI, p+72(FP)
	MOVQ    $0, closed+80(FP)
	RET

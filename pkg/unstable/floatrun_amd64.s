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

// LONGGATHER gathers the digits of a 16- to 19-digit number (AX = L1, R9 = L1+L2, CX =
// s, DX = e) into lanes 0-23 of Y12, the layout LONGFOLD takes. VPSHUFB cannot cross ymm
// lanes, and need not: output lanes 0-15 lie in the sixteen bytes at the first digit and
// lanes 16-23 in the sixteen ending at the number's end. Both loads stay inside the
// window's 80 bytes.
#define LONGGATHER \
	LEAQ    (R9)(AX*4), AX \
	SHLQ    $5, AX \ // the control: 32 bytes at 24928+32*(4*L1+L1+L2)
	VMOVDQU (SI)(CX*1), X13 \ // the sixteen bytes at the first digit
	VINSERTI128 $1, -16(SI)(DX*1), Y13, Y13 \ // the sixteen ending at the number's end
	VPSUBB  Y4, Y13, Y13 \
	VPSHUFB 24928(R15)(AX*1), Y13, Y12

// LONGTAIL converts the mantissa in CX and stores it at out[R10], incrementing R10 and
// falling through to done: R14 = L2, DI = the sign, out[R10] in bounds. Below 2^53 the
// conversion is Clinger's. Above it is eiselLemire64's with its low-word refinement, and
// declines only where that does (still ambiguous after refining, or exactly halfway).
//
// eiselLemire64's two range tests are left out: a mantissa of 2^53 or more over at most
// 10^18 is at least 2^-7 and below 2^64, far from subnormal and infinity. Rounding up to
// 2^53 needs no test either: the result is the mantissa plus (retExp2 - 1) << 52, so the
// carry lands in the exponent field and gives 2^52 at retExp2 + 1.
//
// The refinement is out of line so that the common path falls through, and keeps xLo and
// xHi in X2 and X3. R9 carries the exponent. Clobbers AX, CX, DX, DI, R14, X2, X3, X13.
#define LONGTAIL(el, norefine, round, refine, refine0, decline, done) \
	MOVQ    CX, AX \
	SHRQ    $53, AX \
	JNZ     el \
	VCVTSI2SDQ CX, X13, X13 \ // below 2^53
	SHLQ    $5, DI \
	ADDQ    R14, DI \
	VDIVSD  4096(R15)(DI*8), X13, X13 \
	VMOVSD  X13, (R8)(R10*8) \
	INCQ    R10 \
	JMP     done \
refine: \
	BTL     $8, DX \
	JCC     norefine \ // the low byte is all ones, bit 8 is not
	VMOVQ   AX, X2 \
	ADDQ    CX, AX \ // CF: xLo + man wraps
	JCC     refine0 \
	VMOVQ   DX, X3 \
	MOVQ    25408(R15)(R14*8), AX \ // the low word of 10^-L2
	MULQ    CX \ // DX:AX = yHi:yLo
	ADDQ    CX, AX \ // CF: yLo + man wraps
	SETCS   R14 \
	VMOVQ   X2, AX \
	ADDQ    DX, AX \ // mergedLo = xLo + yHi
	VMOVQ   X3, DX \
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
	VMOVQ   X2, AX \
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
	TESTQ   R12, R12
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
	// No comma left in the window: past lane 48, start the next one at the cursor.
	// Otherwise a ']' after the cursor bounds the array's last element as a comma would,
	// and without one the region runs past the window, which restarts at it.
	CMPQ     CX, $48
	JAE      advance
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
	LONGGATHER
	LONGFOLD
	LONGTAIL(el, norefine, round, refine, refine0, decline, converted)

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
advance:
	ADDQ    CX, SI
	XORL    CX, CX
	JMP     window

skipBlank:
	ADDQ    $64, SI
	XORL    CX, CX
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


// ---- The number-array check, for SkipValueStrict --------------------------------

DATA vrDigit<>+0(SB)/8, $0xb0b0b0b0b0b0b0b0
DATA vrDigit<>+8(SB)/8, $0xb0b0b0b0b0b0b0b0
DATA vrDigit<>+16(SB)/8, $0xb0b0b0b0b0b0b0b0
DATA vrDigit<>+24(SB)/8, $0xb0b0b0b0b0b0b0b0
GLOBL vrDigit<>(SB), RODATA|NOPTR, $32

DATA vrDigitMax<>+0(SB)/8, $0x8a8a8a8a8a8a8a8a
DATA vrDigitMax<>+8(SB)/8, $0x8a8a8a8a8a8a8a8a
DATA vrDigitMax<>+16(SB)/8, $0x8a8a8a8a8a8a8a8a
DATA vrDigitMax<>+24(SB)/8, $0x8a8a8a8a8a8a8a8a
GLOBL vrDigitMax<>(SB), RODATA|NOPTR, $32

DATA vrMinus<>+0(SB)/8, $0x2d2d2d2d2d2d2d2d
DATA vrMinus<>+8(SB)/8, $0x2d2d2d2d2d2d2d2d
DATA vrMinus<>+16(SB)/8, $0x2d2d2d2d2d2d2d2d
DATA vrMinus<>+24(SB)/8, $0x2d2d2d2d2d2d2d2d
GLOBL vrMinus<>(SB), RODATA|NOPTR, $32

DATA vrDot<>+0(SB)/8, $0x2e2e2e2e2e2e2e2e
DATA vrDot<>+8(SB)/8, $0x2e2e2e2e2e2e2e2e
DATA vrDot<>+16(SB)/8, $0x2e2e2e2e2e2e2e2e
DATA vrDot<>+24(SB)/8, $0x2e2e2e2e2e2e2e2e
GLOBL vrDot<>(SB), RODATA|NOPTR, $32

DATA vrOpen<>+0(SB)/8, $0x5b5b5b5b5b5b5b5b
DATA vrOpen<>+8(SB)/8, $0x5b5b5b5b5b5b5b5b
DATA vrOpen<>+16(SB)/8, $0x5b5b5b5b5b5b5b5b
DATA vrOpen<>+24(SB)/8, $0x5b5b5b5b5b5b5b5b
GLOBL vrOpen<>(SB), RODATA|NOPTR, $32

// func validRunAVX2(data []byte, i int) (p, closed int)
//
// Passes over an array of plain decimals, -?digits(.digits)?, and of points, flat arrays of
// them, from the element at data[i:]. closed = 1 with p at the array's ']'. Otherwise p is
// where the scalar walk resumes, i or just past one of the array's own commas: at the first
// element of any other shape, or when fewer than 64 bytes are left. Points nest one level
// below the array, so the caller runs it only below MaxDepth.
//
// The grammar is checked on whole 64-byte blocks of class masks, without a loop over the
// numbers. Where it asks for the first byte past whitespace, adding the whitespace mask
// carries a bit over the run it starts.
//
// Registers: SI the block, DI where to resume, and the block's masks: R8 digits, R9
// whitespace (<= 0x20), R10 ',', R11 '[', R12 ']', R13 '-', R14 '.'. DX collects the bad
// bytes; every byte below its lowest bit is good. R15 and the frame hold what each
// block carries into the next, a bit each.
#define VRENTRY                         \
	MOVQ    data_base+0(FP), SI     \
	ADDQ    i+24(FP), SI            \
	MOVQ    SI, DI

#define VRCARRIES                       \
	XORL    R15, R15                \
	MOVL    $0, cSep-4(SP)          \
	MOVB    $1, cValue-5(SP)        \
	MOVB    $0, cIn-6(SP)

#define VRLIMIT                         \
	MOVQ    data_base+0(FP), AX     \
	ADDQ    data_len+8(FP), AX      \
	SUBQ    $64, AX                 \
	CMPQ    SI, AX                  \
	JHI     stop

#define VREQ(c, out)                    \
	VPCMPEQB  c<>(SB), Y0, Y1       \
	VPMOVMSKB Y1, out

#define VRHIGH(out)                     \
	SHLQ      $32, AX               \
	ORQ       AX, out

#define VRDIGIT(out)                    \
	VPSUBB    vrDigit<>(SB), Y0, Y1 \
	VPCMPGTB  Y1, Y4, Y1            \
	VPMOVMSKB Y1, out

#define VRSPACE(out)                    \
	VPMINUB   Y5, Y0, Y1            \
	VPCMPEQB  Y0, Y1, Y1            \
	VPMOVMSKB Y1, out

#define VRLOW                           \
	VMOVDQU   (SI), Y0              \
	VRDIGIT(R8)                     \
	VRSPACE(R9)                     \
	VREQ(frComma, R10)              \
	VREQ(vrOpen, R11)               \
	VREQ(frClose, R12)              \
	VREQ(vrMinus, R13)              \
	VREQ(vrDot, R14)

// VRSHORT is VRGRAMMAR for a first block that holds the ']' of an array of numbers alone:
// nothing is carried in, and nothing past the ']' matters. It goes to found, or for any other
// block falls through with the masks intact.
#define VRSHORT(other)                  \
	TESTQ   R12, R12                \
	JZ      other                   \
	MOVQ    R13, AX                 \
	ORQ     R14, AX                 \ // '-' | '.'
	LEAQ    (AX)(AX*1), BX          \
	ANDNQ   BX, R8, DX              \ // bad: no digit after a '-' or '.'
	LEAQ    (R8)(R14*2), BX         \
	ANDQ    R14, BX                 \ // bad: a second '.'
	ORQ     BX, DX                  \
	MOVQ    AX, BX                  \
	ORQ     R8, BX                  \ // N, the bytes of numbers
	LEAQ    (BX)(BX*1), CX          \ // the bytes after N
	ANDQ    CX, AX                  \ // bad: a '-' inside a number, or a '.' starting one
	XORQ    R14, AX                 \
	ORQ     AX, DX                  \
	ANDNQ   CX, BX, AX              \ // bad: no ',' or ']' after a number, or one elsewhere
	ADDQ    R9, AX                  \
	ANDNQ   AX, R9, AX              \
	XORQ    R10, AX                 \
	XORQ    R12, AX                 \
	ORQ     AX, DX                  \
	ANDNQ   BX, CX, CX              \ // bad: no number first or after a ',', or one elsewhere
	LEAQ    1(R9)(R10*2), AX        \
	ANDNQ   AX, R9, AX              \
	XORQ    CX, AX                  \
	ORQ     AX, DX                  \
	BLSMSKQ R12, AX                 \
	ANDQ    DX, AX                  \
	JZ      found                   \
other:

#define VRGRAMMAR                       \
	MOVQ    R13, BX                 \
	ORQ     R14, BX                 \ // '-' | '.'
	MOVQ    BX, AX                  \
	ORQ     R8, AX                  \ // N, the bytes of numbers
	CMPQ    AX, $-1                 \
	JEQ     stop                    \ // a number of 64 bytes or more, which might overflow
	MOVBLZX cSign-1(SP), CX         \ // bad: no digit after a '-' or '.'
	LEAQ    (CX)(BX*2), CX          \
	MOVQ    BX, R13                 \
	SHRQ    $63, BX                 \
	MOVB    BX, cSign-1(SP)         \
	ANDNQ   CX, R8, DX              \
	MOVBLZX cFrac-2(SP), CX         \ // bad: a second '.'
	LEAQ    (CX)(R14*2), CX         \
	MOVQ    R14, BX                 \
	SHRQ    $63, BX                 \
	ADDQ    R8, CX                  \
	ADCQ    $0, BX                  \
	MOVB    BX, cFrac-2(SP)         \
	ANDQ    R14, CX                 \
	ORQ     CX, DX                  \
	LEAQ    (R15)(AX*2), CX         \ // the bytes after N
	MOVQ    AX, R15                 \
	SHRQ    $63, R15                \
	ANDQ    CX, R13                 \ // bad: a '-' inside a number, or a '.' starting one
	XORQ    R14, R13                \
	ORQ     R13, DX                 \
	ANDNQ   AX, CX, BX              \ // the numbers' first bytes
	ANDNQ   CX, AX, CX              \ // the bytes after their last
	MOVBLZX cSep-4(SP), AX          \ // bad: a ',' or ']' is not exactly where one is due,
	LEAQ    (AX)(R12*2), AX         \ // at the first byte past whitespace after a number or ']'
	ORQ     AX, CX                  \
	MOVQ    R12, AX                 \
	SHRQ    $63, AX                 \
	ADDQ    R9, CX                  \
	ADCQ    $0, AX                  \
	MOVB    AX, cSep-4(SP)          \
	ANDNQ   CX, R9, R14             \
	MOVQ    R10, AX                 \
	ORQ     R12, AX                 \
	XORQ    AX, R14                 \
	MOVQ    R10, CX                 \ // bad: a number or '[' is not exactly where one is due,
	ORQ     R11, CX                 \ // at the first byte past whitespace after a ',' or '['
	MOVBLZX cValue-5(SP), AX        \
	LEAQ    (AX)(CX*2), AX          \
	SHRQ    $63, CX                 \
	ADDQ    R9, AX                  \
	ADCQ    $0, CX                  \
	MOVB    CX, cValue-5(SP)        \
	ANDNQ   AX, R9, AX              \
	MOVQ    BX, CX                  \
	ORQ     R11, CX                 \
	XORQ    CX, AX                  \
	ORQ     AX, R14                 \
	MOVBLZX cIn-6(SP), R9           \ // the bytes inside points, from '[' up to ']': the
	BTL     $0, R9                  \ // difference of the two masks, borrowing across blocks
	MOVQ    R12, CX                 \
	SBBQ    R11, CX                 \
	SETCS   cIn-6(SP)               \
	LEAQ    (R9)(CX*2), R9          \ // the bytes after those
	ANDQ    R9, R11                 \ // bad: a '[' inside a point
	ORQ     R11, DX                 \
	ORQ     R14, DX                 \
	NOTQ    R9                      \
	ANDQ    R9, R12                 \ // the array's own ']'
	NOTQ    CX                      \
	ANDQ    CX, R10                 \ // the array's own commas
	MOVQ    DX, AX                  \
	ORQ     R12, AX                 \
	JNZ     event                   \
	BSRQ    R10, AX                 \
	LEAQ    1(SI)(AX*1), AX         \
	CMOVQNE AX, DI                  \
	ADDQ    $64, SI                 \
	JMP     block                   \
event:                                  \
	BLSMSKQ R12, CX                 \ // the bytes up to the array's ']', or all without one
	ANDQ    DX, CX                  \
	JNZ     bad                     \
found:                                  \
	TZCNTQ  R12, AX                 \ // not from DX, whose chain is long
	ADDQ    AX, SI                  \
	SUBQ    data_base+0(FP), SI     \
	MOVQ    SI, p+32(FP)            \
	MOVQ    $1, closed+40(FP)       \
	VZEROUPPER                      \
	RET                             \
bad:                                    \
	TZCNTQ  DX, AX                  \
	BZHIQ   AX, R10, R10            \
	BSRQ    R10, AX                 \
	LEAQ    1(SI)(AX*1), AX         \
	CMOVQNE AX, DI                  \
stop:                                   \
	SUBQ    data_base+0(FP), DI     \
	MOVQ    DI, p+32(FP)            \
	MOVQ    $0, closed+40(FP)       \
	VZEROUPPER                      \
	RET

TEXT ·validRunAVX2(SB), NOSPLIT, $8-48
	VRENTRY
	VMOVDQU vrDigitMax<>(SB), Y4    // biased so that one signed compare finds digits
	VMOVDQU frSpace<>(SB), Y5
	VRLIMIT
	VRLOW                           // a short array ends in the first 32 bytes
	VRSHORT(other)
	VRCARRIES
	JMP     second
block:
	VRLIMIT
	VRLOW
second:
	VMOVDQU 32(SI), Y0
	VRDIGIT(AX)
	VRHIGH(R8)
	VRSPACE(AX)
	VRHIGH(R9)
	VREQ(frComma, AX)
	VRHIGH(R10)
	VREQ(vrOpen, AX)
	VRHIGH(R11)
	VREQ(frClose, AX)
	VRHIGH(R12)
	VREQ(vrMinus, AX)
	VRHIGH(R13)
	VREQ(vrDot, AX)
	VRHIGH(R14)
	VRGRAMMAR

#define VRCLASS512                      \
	VMOVDQU64 (SI), Z0              \
	VPSUBB    Z4, Z0, Z1            \
	VPCMPUB   $2, Z5, Z1, K1        \
	VPCMPUB   $2, Z6, Z0, K2        \
	VPCMPEQB  Z7, Z0, K3            \
	VPCMPEQB  Z8, Z0, K4            \
	VPCMPEQB  Z9, Z0, K5            \
	VPCMPEQB  Z10, Z0, K6           \
	VPCMPEQB  Z11, Z0, K7           \
	KMOVQ     K1, R8                \
	KMOVQ     K2, R9                \
	KMOVQ     K3, R10               \
	KMOVQ     K4, R11               \
	KMOVQ     K5, R12               \
	KMOVQ     K6, R13               \
	KMOVQ     K7, R14

// func validRun512(data []byte, i int) (p, closed int)
//
// validRunAVX2 with the blocks classified into mask registers.
TEXT ·validRun512(SB), NOSPLIT, $8-48
	VPBROADCASTB fvZero<>(SB), Z4
	VPBROADCASTB fvNine<>(SB), Z5
	VPBROADCASTB fvSpace<>(SB), Z6
	VPBROADCASTB fvComma<>(SB), Z7
	VPBROADCASTB fvOpen<>(SB), Z8
	VPBROADCASTB fvClose<>(SB), Z9
	VPBROADCASTB fvMinus<>(SB), Z10
	VPBROADCASTB fvDot<>(SB), Z11
	VRENTRY
	VRLIMIT
	VRCLASS512
	VRSHORT(other)
	VRCARRIES
	JMP     classified
block:
	VRLIMIT
	VRCLASS512
classified:
	VRGRAMMAR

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
DATA fvOpen<>+0(SB)/1, $0x5b
GLOBL fvOpen<>(SB), RODATA|NOPTR, $1
DATA fvDot<>+0(SB)/1, $0x2e
GLOBL fvDot<>(SB), RODATA|NOPTR, $1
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

// LONGGATHER512 is LONGGATHER from the 32 bytes at the first digit, which VPERMI2B permutes
// whole: R14 = L2.
#define LONGGATHER512 \
	SHLQ    $5, AX \
	ADDQ    R14, AX \
	SHLQ    $5, AX \ // the (L1, L2) template: 32 bytes at 4608+32*(32*L1+L2)
	VMOVDQU (SI)(CX*1), Y13 \
	VMOVDQU 4608(R15)(AX*1), Y12 \
	VPERMI2B Y4, Y13, Y12 \ // the digits, right-aligned, from those or '0'
	VPSUBB  Y4, Y12, Y12

// func parseFloatRunVBMI(data []byte, i int, out []float64) (n, p, closed int)
//
// parseFloatRunAVX2's contract and window walk for CPUs with AVX-512 VBMI. Reached only by
// parseFloatRunAVX2's tail jump.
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
	TESTQ   R12, R12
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
	LONGGATHER512
	LONGFOLD
	LONGTAIL(vel, vNoRefine, vRound, vRefine, vRefine0, vdecline, vconverted)

vconverted:
	KMOVQ   K5, R9                  // LONGTAIL clobbers it
	// A ',' continues the walk; the ']' ends the array.
	CMPB    (SI)(BX*1), $0x2c
	JNE     vclosed
	LEAQ    1(BX), CX               // b: just past the comma
	BLSRQ   R12, R12                // the comma is consumed; ZF: none left
	JNZ     velem

vnoComma:
	CMPQ     CX, $48
	JAE      vadvance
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
vadvance:
	ADDQ    CX, SI
	XORL    CX, CX
	JMP     vwindow

vskipBlank:
	ADDQ    $64, SI
	XORL    CX, CX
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
// Registers as in parseFloatRunVBMI. The frame holds the point's start, the
// values written before it, and the window and slot limits.
TEXT ·parseFloatPointsVBMI(SB), NOSPLIT, $32-88
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), AX
	LEAQ    -96(SI)(AX*1), AX       // the last window start with 96 bytes: LONGGATHER512
	MOVQ    AX, plimit-24(SP)       // reads 32 bytes at any lane
	ADDQ    i+24(FP), SI
	MOVQ    out_base+32(FP), R8
	MOVQ    out_len+40(FP), DX
	SUBQ    n+56(FP), DX
	MOVQ    DX, proom-16(SP)        // the last slot a whole point can start at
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
	CMPQ    R10, proom-16(SP)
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
	// its commas are the ones below that. The ']' joins them in R12, so that every number's
	// delimiter is its lowest bit.
	KMOVQ     K4, BX
	TZCNTQ    BX, BX
	JCS       plong2                // the point's ']' is past the window
	BZHIQ     BX, R12, R12          // the point's commas
	BTSQ      BX, R12               // and its ']'
	POPCNTQ   R12, AX
	CMPQ      AX, n+56(FP)
	JNE       pback                 // not n numbers (or not a flat point)

pelem:
	TZCNTQ  R12, BX                 // the number's delimiter: a comma, or the point's ']'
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
	LONGGATHER512
	LONGFOLD
	LONGTAIL(pel, pNoRefine, pRound, pRefine, pRefine0, pback, plongConverted)

plongConverted:
	KMOVQ   K5, R9                  // LONGTAIL clobbers it

pconverted:
	LEAQ    1(BX), CX               // past the delimiter
	BLSRQ   R12, R12                // the delimiter is consumed; ZF: that was
	JNZ     pelem                   // the point's ']'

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
// the classification (CLASSIFY and CLOSES), the sign (a byte compare) and the gather of a
// long number's digits (LONGGATHER). The conversions read 16 bytes at any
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
	// As in parseFloatPointsVBMI.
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
	LONGGATHER
	LONGFOLD
	LONGTAIL(pel, pNoRefine, pRound, pRefine, pRefine0, pback, pconverted)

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

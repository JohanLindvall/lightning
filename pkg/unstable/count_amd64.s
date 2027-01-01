#include "textflag.h"

DATA cbcClose<>+0(SB)/8, $0x5d5d5d5d5d5d5d5d // ']' splat
DATA cbcClose<>+8(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA cbcClose<>+16(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA cbcClose<>+24(SB)/8, $0x5d5d5d5d5d5d5d5d
GLOBL cbcClose<>(SB), RODATA|NOPTR, $32

// func countKernel(data []byte, i int, c byte, hint bool) (rb, n int)
//
// Returns the offset from i of the first ']' in data[i:] and the number of c bytes before
// it; rb is -1 and n is 0 when there is no ']'. With hint, n is instead the element count
// CountArrayScalars wants: the commas plus one, clamped to (rb+1)/2, or for a span with
// no comma 1 if it holds a byte above 0x20 (SkipWS's whitespace rule) and 0 if it is
// blank.
//
// AVX2 takes 32 bytes a step, and 64 after the first 128. The last < 32 bytes are the buffer's last 32, the lanes
// before the cursor shifted out of both masks. A buffer under 32 bytes, or a host without
// AVX2, takes 16-byte SSE2 blocks and then bytes.
//
// Registers: DX start pointer, R8 cursor, R9 end, R10 count, R11 c, R12 hint,
// BX the last start of a block, SI of a block before the pairs.
TEXT ·countKernel(SB), NOSPLIT, $0-56
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), CX
	MOVQ    i+24(FP), DI
	MOVBLZX c+32(FP), R11
	MOVBLZX hint+33(FP), R12
	XORQ    R10, R10
	CMPQ    DI, CX
	JGE     cbc_notfound
	LEAQ    (SI)(CX*1), R9
	LEAQ    (SI)(DI*1), R8
	MOVQ    R8, DX
	MOVBLZX ·useCountAVX2(SB), AX
	TESTL   AX, AX
	JZ      cbc_sse
	CMPQ    CX, $32
	JLT     cbc_sse
	VMOVDQU cbcClose<>(SB), Y0
	// Broadcast from the frame: a GP-to-X MOVQ is legacy SSE, which Intel penalises while
	// the upper vector halves are dirty.
	VPBROADCASTB c+32(FP), Y1
	LEAQ    -32(R9), BX             // the last start of a full block
	CMPQ    R8, BX
	JHI     cbc_tail
	LEAQ    96(DX), SI              // short arrays do not repay the pairs' setup
	CMPQ    SI, BX
	CMOVQHI BX, SI
cbc_loop:
	VMOVDQU  (R8), Y2
	VPCMPEQB Y0, Y2, Y3
	VPCMPEQB Y1, Y2, Y4
	VPMOVMSKB Y3, AX
	VPMOVMSKB Y4, CX
	TESTL    AX, AX
	JNZ      cbc_found
	POPCNTL  CX, CX
	ADDQ     CX, R10
	ADDQ     $32, R8
	CMPQ     R8, SI
	JLS      cbc_loop
	MOVQ     BX, SI
	LEAQ     -32(BX), AX            // the last start of two blocks
	CMPQ     R8, AX
	JHI      cbc_single
	// Two blocks a step until one holds the ']', the count summed in Y6.
	VPXOR    Y6, Y6, Y6
	VPXOR    Y7, Y7, Y7
cbc_loop64:
	VMOVDQU  (R8), Y2
	VMOVDQU  32(R8), Y3
	VPCMPEQB Y0, Y2, Y4
	VPCMPEQB Y0, Y3, Y5
	VPOR     Y4, Y5, Y5
	VPMOVMSKB Y5, CX
	TESTL    CX, CX
	JNZ      cbc_sum
	VPCMPEQB Y1, Y2, Y2
	VPCMPEQB Y1, Y3, Y3
	VPADDB   Y2, Y3, Y3             // -1 per c
	VPSUBB   Y3, Y7, Y3
	VPSADBW  Y7, Y3, Y3
	VPADDQ   Y3, Y6, Y6
	ADDQ     $64, R8
	CMPQ     R8, AX
	JLS      cbc_loop64
cbc_sum:
	VEXTRACTI128 $1, Y6, X2
	VPADDQ   X2, X6, X2
	VPSRLDQ  $8, X2, X3
	VPADDQ   X3, X2, X2
	VMOVQ    X2, AX
	ADDQ     AX, R10
cbc_single:
	CMPQ     R8, BX
	JLS      cbc_loop
cbc_tail:
	CMPQ     R8, R9
	JEQ      cbc_vznotfound
	VMOVDQU  -32(R9), Y2
	VPCMPEQB Y0, Y2, Y3
	VPCMPEQB Y1, Y2, Y4
	VPMOVMSKB Y3, AX
	VPMOVMSKB Y4, CX
	MOVQ     R8, DI
	SUBQ     BX, DI                 // lanes already counted: R8 - (end-32)
	SHRXL    DI, AX, AX
	SHRXL    DI, CX, CX
	TESTL    AX, AX
	JZ       cbc_vznotfound
cbc_found:
	VZEROUPPER
	TZCNTL   AX, AX                 // the ']' lane
	BZHIL    AX, CX, CX             // the c lanes below it
	POPCNTL  CX, CX
	ADDQ     CX, R10
	SUBQ     DX, R8
	ADDQ     R8, AX
cbc_result:
	// AX = rb, R10 = count.
	TESTL    R12, R12
	JNZ      cbc_hint
	MOVQ     AX, rb+40(FP)
	MOVQ     R10, n+48(FP)
	RET
cbc_hint:
	MOVQ     AX, rb+40(FP)
	TESTQ    R10, R10
	JZ       cbc_blank
	INCQ     R10                    // elements = commas + 1
	// n elements need n-1 commas and a byte each, so n <= (rb+1)/2. The result sizes an
	// allocation; see CountArrayScalars.
	LEAQ     1(AX), BX
	SHRQ     $1, BX
	CMPQ     R10, BX
	CMOVQHI  BX, R10
	MOVQ     R10, n+48(FP)
	RET
cbc_blank:
	// No comma before the ']' at DX+AX: one element unless every byte is whitespace.
	LEAQ     (DX)(AX*1), BX
cbc_blankloop:
	CMPQ     DX, BX
	JEQ      cbc_empty
	MOVBLZX  (DX), CX
	INCQ     DX
	CMPL     CX, $0x20
	JLS      cbc_blankloop
	MOVQ     $1, n+48(FP)
	RET
cbc_empty:
	MOVQ     $0, n+48(FP)
	RET

cbc_sse:
	// Whole 16-byte blocks without a ']'; the byte loop finishes the one that holds it. The
	// count is summed in X5 because SSE2 has no POPCNT.
	LEAQ    -16(R9), BX
	CMPQ    R8, BX
	JHI     cbc_bytes
	MOVQ    R11, X1
	PUNPCKLBW X1, X1
	PSHUFLW $0, X1, X1
	PUNPCKLQDQ X1, X1
	PXOR    X0, X0
	PXOR    X5, X5
cbc_sse_loop:
	MOVOU   (R8), X2
	MOVOU   X2, X3
	PCMPEQB cbcClose<>(SB), X3
	PMOVMSKB X3, AX
	TESTL   AX, AX
	JNZ     cbc_sse_done
	PCMPEQB X1, X2                  // -1 per c
	PXOR    X4, X4
	PSUBB   X2, X4
	PSADBW  X0, X4
	PADDQ   X4, X5
	ADDQ    $16, R8
	CMPQ    R8, BX
	JLS     cbc_sse_loop
cbc_sse_done:
	PSHUFD  $0xee, X5, X4
	PADDQ   X4, X5
	MOVQ    X5, R10
	CMPQ    R8, R9
	JEQ     cbc_notfound
cbc_bytes:
	MOVBLZX (R8), AX
	CMPL    AX, $0x5d
	JEQ     cbc_bytefound
	CMPL    AX, R11
	JNE     cbc_bytenext
	INCQ    R10
cbc_bytenext:
	INCQ    R8
	CMPQ    R8, R9
	JNE     cbc_bytes
	JMP     cbc_notfound
cbc_bytefound:
	SUBQ    DX, R8
	MOVQ    R8, AX
	JMP     cbc_result

cbc_vznotfound:
	VZEROUPPER
cbc_notfound:
	MOVQ    $-1, rb+40(FP)
	MOVQ    $0, n+48(FP)
	RET

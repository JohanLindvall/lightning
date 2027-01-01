#include "textflag.h"

// 32-byte splats of '"' and '\\'. They and ctrlMask are 32 bytes, so the linker aligns
// them for use as legacy SSE memory operands.
DATA quoteMask<>+0(SB)/8, $0x2222222222222222
DATA quoteMask<>+8(SB)/8, $0x2222222222222222
DATA quoteMask<>+16(SB)/8, $0x2222222222222222
DATA quoteMask<>+24(SB)/8, $0x2222222222222222
GLOBL quoteMask<>(SB), RODATA|NOPTR, $32

DATA bslashMask<>+0(SB)/8, $0x5c5c5c5c5c5c5c5c
DATA bslashMask<>+8(SB)/8, $0x5c5c5c5c5c5c5c5c
DATA bslashMask<>+16(SB)/8, $0x5c5c5c5c5c5c5c5c
DATA bslashMask<>+24(SB)/8, $0x5c5c5c5c5c5c5c5c
GLOBL bslashMask<>(SB), RODATA|NOPTR, $32

// Splat of 0x1f, the largest control byte: min(c, 0x1f) == c exactly when c <= 0x1f.
DATA ctrlMask<>+0(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA ctrlMask<>+8(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA ctrlMask<>+16(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA ctrlMask<>+24(SB)/8, $0x1f1f1f1f1f1f1f1f
GLOBL ctrlMask<>(SB), RODATA|NOPTR, $32

// Splats for the AVX2 body of indexStructuralAVX2. A byte is structural iff (c|0x20) ==
// '{' ('{' or '['), (c|0x20) == '}' ('}' or ']'), or c == '"'. The quote is compared
// unfolded because 0x02|0x20 is also 0x22.
DATA stBit5<>+0(SB)/8, $0x2020202020202020
DATA stBit5<>+8(SB)/8, $0x2020202020202020
DATA stBit5<>+16(SB)/8, $0x2020202020202020
DATA stBit5<>+24(SB)/8, $0x2020202020202020
GLOBL stBit5<>(SB), RODATA|NOPTR, $32

DATA stOpen<>+0(SB)/8, $0x7b7b7b7b7b7b7b7b
DATA stOpen<>+8(SB)/8, $0x7b7b7b7b7b7b7b7b
DATA stOpen<>+16(SB)/8, $0x7b7b7b7b7b7b7b7b
DATA stOpen<>+24(SB)/8, $0x7b7b7b7b7b7b7b7b
GLOBL stOpen<>(SB), RODATA|NOPTR, $32

DATA stClose<>+0(SB)/8, $0x7d7d7d7d7d7d7d7d
DATA stClose<>+8(SB)/8, $0x7d7d7d7d7d7d7d7d
DATA stClose<>+16(SB)/8, $0x7d7d7d7d7d7d7d7d
DATA stClose<>+24(SB)/8, $0x7d7d7d7d7d7d7d7d
GLOBL stClose<>(SB), RODATA|NOPTR, $32

// The VBMI body's classification table. VPERMB indexes it with the low six bits of each
// input byte, which are distinct for the five structural bytes. Entry k holds the
// structural byte with those low bits, and every other entry holds k^1, which no byte
// with low bits k equals. So table[c&63] == c holds for exactly the structural bytes.
// Entry 0 is 1, so a lane zeroed by a masked load never matches.
DATA structPerm<>+0(SB)/8, $0x0607040502030001
DATA structPerm<>+8(SB)/8, $0x0e0f0c0d0a0b0809
DATA structPerm<>+16(SB)/8, $0x1617141512131011
DATA structPerm<>+24(SB)/8, $0x1e1f5d1d5b1b1819
DATA structPerm<>+32(SB)/8, $0x2627242522222021
DATA structPerm<>+40(SB)/8, $0x2e2f2c2d2a2b2829
DATA structPerm<>+48(SB)/8, $0x3637343532333031
DATA structPerm<>+56(SB)/8, $0x3e3f7d3d7b3b3839
GLOBL structPerm<>(SB), RODATA|NOPTR, $64

// func indexQuoteOrBackslashSSE2(b []byte, i int) int
//
// Returns the index in b of the first '"' or '\\' byte at or after i, or len(b).
//
// The first 32 bytes are SSE2 so that short strings, which dominate, never touch AVX2
// state or pay VZEROUPPER. The splats are memory operands there, which shortens that
// path.
TEXT ·indexQuoteOrBackslashSSE2(SB), NOSPLIT, $0-40
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	MOVQ i+24(FP), DI            // scan offset; DI stays the absolute index
	SUBQ DI, CX                  // CX = bytes left from i
	JS   sse_notfound            // i past the end: no bytes, answer len(b)

sse_loop32:
	CMPQ CX, $32
	JL   sse_loop16
	MOVOU (SI)(DI*1), X2         // first 16 bytes
	MOVOU X2, X3
	PCMPEQB quoteMask<>(SB), X2
	PCMPEQB bslashMask<>(SB), X3
	POR     X3, X2
	PMOVMSKB X2, AX
	TESTL    AX, AX
	JNZ      sse_found
	MOVOU 16(SI)(DI*1), X4       // second 16 bytes (only if first had no match)
	MOVOU X4, X5
	PCMPEQB quoteMask<>(SB), X4
	PCMPEQB bslashMask<>(SB), X5
	POR     X5, X4
	PMOVMSKB X4, AX
	TESTL    AX, AX
	JNZ      sse_found16
	ADDQ     $32, DI
	SUBQ     $32, CX
	// 32 clean bytes: a long string, which amortizes AVX2's VZEROUPPER.
	MOVBLZX ·useAVX2(SB), AX
	TESTL   AX, AX
	JNZ     qb_avx_setup
	JMP     sse_loop32

qb_avx_setup:
	VMOVDQU quoteMask<>(SB), Y0
	VMOVDQU bslashMask<>(SB), Y1

qb_avx_loop:
	CMPQ CX, $32
	JL   qb_avx_done
	VMOVDQU (SI)(DI*1), Y2
	VPCMPEQB Y0, Y2, Y3
	VPCMPEQB Y1, Y2, Y4
	VPOR      Y4, Y3, Y3
	VPMOVMSKB Y3, AX
	TESTL     AX, AX
	JNZ       qb_avx_found
	ADDQ      $32, DI
	SUBQ      $32, CX
	JMP       qb_avx_loop

qb_avx_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+32(FP)
	VZEROUPPER
	RET

qb_avx_done:
	VZEROUPPER
	// < 32 bytes remain.

sse_loop16:
	CMPQ CX, $16
	JL   sse_tail
	MOVOU (SI)(DI*1), X2
	MOVOU X2, X3
	PCMPEQB quoteMask<>(SB), X2
	PCMPEQB bslashMask<>(SB), X3
	POR     X3, X2
	PMOVMSKB X2, AX
	TESTL    AX, AX
	JNZ      sse_found
	ADDQ     $16, DI
	SUBQ     $16, CX
	JMP      sse_loop16

sse_found16:
	ADDQ $16, DI                 // match was in the second 16-byte half

sse_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+32(FP)
	RET

sse_tail:
	TESTQ CX, CX
	JZ    sse_notfound

sse_tailloop:
	MOVBLZX (SI)(DI*1), AX
	CMPL    AX, $0x22
	JE      sse_tfound
	CMPL    AX, $0x5c
	JE      sse_tfound
	INCQ    DI
	DECQ    CX
	JNZ     sse_tailloop

sse_notfound:
	MOVQ b_len+8(FP), AX
	MOVQ AX, ret+32(FP)
	RET

sse_tfound:
	MOVQ DI, ret+32(FP)
	RET

// func indexStructuralAVX2(b []byte, i int) int
//
// Returns the index of the first '{', '}', '[', ']' or '"' byte in b at or after i, or
// len(b).
//
// The body is selected here so that the Go side is one call. VBMI (·useStructural512)
// takes 64 bytes per VPERMB and compare and ends in a masked load; it uses only Z16-Z31,
// which need no VZEROUPPER. AVX2 takes 64 bytes a step and ends on the buffer's last 32
// bytes, the lanes before the cursor shifted out.
//
// Loads have base-only addresses because an indexed VEX operand splits into two uops on
// Intel.
TEXT ·indexStructuralAVX2(SB), NOSPLIT, $0-40
	MOVQ b_base+0(FP), DX           // DX = base
	MOVQ b_len+8(FP), CX
	MOVQ i+24(FP), SI
	LEAQ (DX)(CX*1), R9             // R9 = end
	CMPQ SI, CX
	JGE  st_notfound
	LEAQ (DX)(SI*1), SI             // SI = p
	MOVBLZX ·useStructural512(SB), AX
	TESTL   AX, AX
	JNZ     st_vbmi

	// AVX2. A buffer under 32 bytes holds no block, so it is walked before any vector
	// state is touched.
	CMPQ CX, $32
	JLT  st_bytes
	VMOVDQU stBit5<>(SB), Y10
	VMOVDQU stOpen<>(SB), Y11
	VMOVDQU stClose<>(SB), Y12
	VMOVDQU quoteMask<>(SB), Y13
	LEAQ -64(R9), R8                // last start of a full 64-byte step
	CMPQ SI, R8
	JHI  st_avx_32
st_avx_loop:
	VMOVDQU  (SI), Y0
	VMOVDQU  32(SI), Y3
	VPOR     Y10, Y0, Y1            // t = c | 0x20
	VPCMPEQB Y13, Y0, Y0            // c == '"'
	VPCMPEQB Y11, Y1, Y2            // t == '{'  ('{' or '[')
	VPCMPEQB Y12, Y1, Y1            // t == '}'  ('}' or ']')
	VPOR     Y2, Y0, Y0
	VPOR     Y1, Y0, Y0
	VPOR     Y10, Y3, Y4
	VPCMPEQB Y13, Y3, Y3
	VPCMPEQB Y11, Y4, Y5
	VPCMPEQB Y12, Y4, Y4
	VPOR     Y5, Y3, Y3
	VPOR     Y4, Y3, Y3
	VPOR     Y3, Y0, Y5
	VPMOVMSKB Y5, AX
	TESTL    AX, AX
	JNZ      st_avx_found64
	ADDQ     $64, SI
	CMPQ     SI, R8
	JLS      st_avx_loop

st_avx_32:
	// < 64 bytes left: one 32-byte block if it fits, then the overlapping tail.
	LEAQ -32(R9), R8                // last start of a full 32-byte block
	CMPQ SI, R8
	JHI  st_avx_tail
	VMOVDQU  (SI), Y0
	VPOR     Y10, Y0, Y1
	VPCMPEQB Y13, Y0, Y0
	VPCMPEQB Y11, Y1, Y2
	VPCMPEQB Y12, Y1, Y1
	VPOR     Y2, Y0, Y0
	VPOR     Y1, Y0, Y0
	VPMOVMSKB Y0, AX
	TESTL    AX, AX
	JNZ      st_avx_found
	ADDQ     $32, SI

st_avx_tail:
	// < 32 bytes left from SI. Classify the buffer's last 32, which the entry check
	// guarantees, and shift the lanes before SI out of the mask.
	CMPQ SI, R9
	JEQ  st_avx_notfound
	VMOVDQU  -32(R9), Y0
	VPOR     Y10, Y0, Y1
	VPCMPEQB Y13, Y0, Y0
	VPCMPEQB Y11, Y1, Y2
	VPCMPEQB Y12, Y1, Y1
	VPOR     Y2, Y0, Y0
	VPOR     Y1, Y0, Y0
	VPMOVMSKB Y0, AX
	VZEROUPPER
	MOVQ     SI, BX
	SUBQ     R8, BX                 // lanes already covered: SI - (end-32)
	SHRXQ    BX, AX, AX
	TESTL    AX, AX
	JZ       st_notfound
	TZCNTL   AX, AX
	SUBQ     DX, SI
	ADDQ     SI, AX
	MOVQ     AX, ret+32(FP)
	RET

st_avx_found64:
	VPMOVMSKB Y0, BX                // the first half's lanes
	TESTL    BX, BX
	JNZ      st_avx_found64lo
	ADDQ     $32, SI                // the match is in the second half
	JMP      st_avx_found
st_avx_found64lo:
	MOVL     BX, AX
st_avx_found:
	VZEROUPPER
	TZCNTL   AX, AX
	SUBQ     DX, SI
	ADDQ     SI, AX
	MOVQ     AX, ret+32(FP)
	RET

st_bytes:
	MOVBLZX (SI), AX
	CMPL    AX, $0x7b
	JE      st_bytefound
	CMPL    AX, $0x7d
	JE      st_bytefound
	CMPL    AX, $0x5b
	JE      st_bytefound
	CMPL    AX, $0x5d
	JE      st_bytefound
	CMPL    AX, $0x22
	JE      st_bytefound
	INCQ    SI
	CMPQ    SI, R9
	JNE     st_bytes
	JMP     st_notfound
st_bytefound:
	SUBQ    DX, SI
	MOVQ    SI, ret+32(FP)
	RET

st_avx_notfound:
	VZEROUPPER
st_notfound:
	MOVQ CX, ret+32(FP)
	RET

st_vbmi:
	// A lane matches when VPERMB returns its byte unchanged; see structPerm. An unaligned
	// zmm load always spans two cache lines, so the first block is read where the scan
	// starts and the rest from the next 64-byte boundary on.
	VMOVDQU64 structPerm<>(SB), Z16
	LEAQ -64(R9), R8
	CMPQ SI, R8
	JHI  st_vbmi_tail
	VMOVDQU64 (SI), Z17
	VPERMB    Z16, Z17, Z18
	VPCMPEQB  Z17, Z18, K1
	KORTESTQ  K1, K1
	JNZ       st_vbmi_found
	ADDQ      $64, SI
	ANDQ      $-64, SI              // may re-scan up to 63 clean bytes
	LEAQ      -128(R9), R8
	CMPQ      SI, R8
	JHI       st_vbmi_one
st_vbmi_loop:
	VMOVDQU64 (SI), Z17
	VMOVDQU64 64(SI), Z19
	VPERMB    Z16, Z17, Z18
	VPERMB    Z16, Z19, Z20
	VPCMPEQB  Z17, Z18, K1
	VPCMPEQB  Z19, Z20, K2
	KORTESTQ  K1, K2
	JNZ       st_vbmi_found2
	SUBQ      $-128, SI
	CMPQ      SI, R8
	JLS       st_vbmi_loop
st_vbmi_one:
	// < 128 bytes left: one more full block if it fits.
	LEAQ      -64(R9), R8
	CMPQ      SI, R8
	JHI       st_vbmi_tail
	VMOVDQU64 (SI), Z17
	VPERMB    Z16, Z17, Z18
	VPCMPEQB  Z17, Z18, K1
	KORTESTQ  K1, K1
	JNZ       st_vbmi_found
	ADDQ      $64, SI
st_vbmi_tail:
	// < 64 bytes left: a masked load reads exactly them. Masked-off lanes are zeroed and
	// cannot fault.
	MOVQ      R9, BX
	SUBQ      SI, BX                // n = end - p, 0..63
	JZ        st_notfound
	MOVQ      $-1, AX
	BZHIQ     BX, AX, AX
	KMOVQ     AX, K2
	VMOVDQU8.Z (SI), K2, Z17
	VPERMB    Z16, Z17, Z18
	VPCMPEQB  Z17, Z18, K1
	KORTESTQ  K1, K1
	JZ        st_notfound
st_vbmi_found:
	KMOVQ     K1, AX
st_vbmi_foundAX:
	TZCNTQ    AX, AX
	SUBQ      DX, SI
	ADDQ      SI, AX
	MOVQ      AX, ret+32(FP)
	RET
st_vbmi_found2:
	KMOVQ     K1, AX
	TESTQ     AX, AX
	JNZ       st_vbmi_foundAX
	KMOVQ     K2, AX
	ADDQ      $64, SI
	JMP       st_vbmi_foundAX

// func indexEscapeSSE2(b []byte) int
//
// Returns the index of the first byte JSON string encoding must escape ('"', '\\' or a
// control byte < 0x20), or len(b) if none. The structure is indexQuoteOrBackslashSSE2's.
// The AVX2 loop holds the splats in Y0 ('"'), Y1 ('\\') and Y6 (0x1f); X7/Y4 are
// per-block scratch.
TEXT ·indexEscapeSSE2(SB), NOSPLIT, $0-32
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	XORQ DI, DI
	CMPQ CX, $16
	JL   esc_tail

esc_loop32:
	CMPQ CX, $32
	JL   esc_loop16
	MOVOU (SI)(DI*1), X2         // first 16 bytes
	MOVOU X2, X3
	PCMPEQB quoteMask<>(SB), X3              // == '"'
	MOVOU X2, X7
	PCMPEQB bslashMask<>(SB), X7             // == '\\'
	POR     X7, X3
	MOVOU X2, X7
	PMINUB ctrlMask<>(SB), X7              // min(v, 0x1f)
	PCMPEQB X2, X7            // == v  -> control byte
	POR     X7, X3
	PMOVMSKB X3, AX
	TESTL    AX, AX
	JNZ      esc_found
	MOVOU 16(SI)(DI*1), X4      // second 16 bytes
	MOVOU X4, X5
	PCMPEQB quoteMask<>(SB), X5
	MOVOU X4, X7
	PCMPEQB bslashMask<>(SB), X7
	POR     X7, X5
	MOVOU X4, X7
	PMINUB ctrlMask<>(SB), X7
	PCMPEQB X4, X7
	POR     X7, X5
	PMOVMSKB X5, AX
	TESTL    AX, AX
	JNZ      esc_found16
	ADDQ     $32, DI
	SUBQ     $32, CX
	MOVBLZX ·useAVX2(SB), AX
	TESTL   AX, AX
	JNZ     esc_avx_setup
	JMP     esc_loop32

esc_avx_setup:
	VMOVDQU quoteMask<>(SB), Y0
	VMOVDQU bslashMask<>(SB), Y1
	VMOVDQU ctrlMask<>(SB), Y6

esc_avx_loop:
	CMPQ CX, $32
	JL   esc_avx_done
	VMOVDQU (SI)(DI*1), Y2
	VPCMPEQB Y0, Y2, Y3
	VPCMPEQB Y1, Y2, Y4
	VPOR      Y4, Y3, Y3
	VPMINUB   Y6, Y2, Y4        // min(v, 0x1f)
	VPCMPEQB  Y2, Y4, Y4        // == v  -> control byte
	VPOR      Y4, Y3, Y3
	VPMOVMSKB Y3, AX
	TESTL     AX, AX
	JNZ       esc_avx_found
	ADDQ      $32, DI
	SUBQ      $32, CX
	JMP       esc_avx_loop

esc_avx_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+24(FP)
	VZEROUPPER
	RET

esc_avx_done:
	VZEROUPPER

esc_loop16:
	CMPQ CX, $16
	JL   esc_tail
	MOVOU (SI)(DI*1), X2
	MOVOU X2, X3
	PCMPEQB quoteMask<>(SB), X3
	MOVOU X2, X7
	PCMPEQB bslashMask<>(SB), X7
	POR     X7, X3
	MOVOU X2, X7
	PMINUB ctrlMask<>(SB), X7
	PCMPEQB X2, X7
	POR     X7, X3
	PMOVMSKB X3, AX
	TESTL    AX, AX
	JNZ      esc_found
	ADDQ     $16, DI
	SUBQ     $16, CX
	JMP      esc_loop16

esc_found16:
	ADDQ $16, DI                 // match was in the second 16-byte half

esc_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+24(FP)
	RET

esc_tail:
	TESTQ CX, CX
	JZ    esc_notfound

esc_tailloop:
	MOVBLZX (SI)(DI*1), AX
	CMPL    AX, $0x20
	JL      esc_tfound                 // control byte < 0x20
	CMPL    AX, $0x22
	JE      esc_tfound
	CMPL    AX, $0x5c
	JE      esc_tfound
	INCQ    DI
	DECQ    CX
	JNZ     esc_tailloop

esc_notfound:
	MOVQ b_len+8(FP), AX
	MOVQ AX, ret+24(FP)
	RET

esc_tfound:
	MOVQ DI, ret+24(FP)
	RET

// func indexEscapeNonASCIISSE2(b []byte) int
//
// indexEscapeSSE2 that also stops at bytes >= 0x80. PMOVMSKB reads only each lane's sign
// bit, so ORing the raw chunk into the match vector adds exactly the non-ASCII lanes.
TEXT ·indexEscapeNonASCIISSE2(SB), NOSPLIT, $0-32
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	XORQ DI, DI
	CMPQ CX, $16
	JL   escu_tail

escu_loop32:
	CMPQ CX, $32
	JL   escu_loop16
	MOVOU (SI)(DI*1), X2         // first 16 bytes
	MOVOU X2, X3
	PCMPEQB quoteMask<>(SB), X3              // == '"'
	MOVOU X2, X7
	PCMPEQB bslashMask<>(SB), X7             // == '\\'
	POR     X7, X3
	MOVOU X2, X7
	PMINUB ctrlMask<>(SB), X7              // min(v, 0x1f)
	PCMPEQB X2, X7            // == v  -> control byte
	POR     X7, X3
	POR     X2, X3             // raw sign bits -> non-ASCII lanes
	PMOVMSKB X3, AX
	TESTL    AX, AX
	JNZ      escu_found
	MOVOU 16(SI)(DI*1), X4      // second 16 bytes
	MOVOU X4, X5
	PCMPEQB quoteMask<>(SB), X5
	MOVOU X4, X7
	PCMPEQB bslashMask<>(SB), X7
	POR     X7, X5
	MOVOU X4, X7
	PMINUB ctrlMask<>(SB), X7
	PCMPEQB X4, X7
	POR     X7, X5
	POR     X4, X5             // raw sign bits -> non-ASCII lanes
	PMOVMSKB X5, AX
	TESTL    AX, AX
	JNZ      escu_found16
	ADDQ     $32, DI
	SUBQ     $32, CX
	MOVBLZX ·useAVX2(SB), AX
	TESTL   AX, AX
	JNZ     escu_avx_setup
	JMP     escu_loop32

escu_avx_setup:
	VMOVDQU quoteMask<>(SB), Y0
	VMOVDQU bslashMask<>(SB), Y1
	VMOVDQU ctrlMask<>(SB), Y6

escu_avx_loop:
	CMPQ CX, $32
	JL   escu_avx_done
	VMOVDQU (SI)(DI*1), Y2
	VPCMPEQB Y0, Y2, Y3
	VPCMPEQB Y1, Y2, Y4
	VPOR      Y4, Y3, Y3
	VPMINUB   Y6, Y2, Y4        // min(v, 0x1f)
	VPCMPEQB  Y2, Y4, Y4        // == v  -> control byte
	VPOR      Y4, Y3, Y3
	VPOR      Y2, Y3, Y3        // raw sign bits -> non-ASCII lanes
	VPMOVMSKB Y3, AX
	TESTL     AX, AX
	JNZ       escu_avx_found
	ADDQ      $32, DI
	SUBQ      $32, CX
	JMP       escu_avx_loop

escu_avx_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+24(FP)
	VZEROUPPER
	RET

escu_avx_done:
	VZEROUPPER

escu_loop16:
	CMPQ CX, $16
	JL   escu_tail
	MOVOU (SI)(DI*1), X2
	MOVOU X2, X3
	PCMPEQB quoteMask<>(SB), X3
	MOVOU X2, X7
	PCMPEQB bslashMask<>(SB), X7
	POR     X7, X3
	MOVOU X2, X7
	PMINUB ctrlMask<>(SB), X7
	PCMPEQB X2, X7
	POR     X7, X3
	POR     X2, X3             // raw sign bits -> non-ASCII lanes
	PMOVMSKB X3, AX
	TESTL    AX, AX
	JNZ      escu_found
	ADDQ     $16, DI
	SUBQ     $16, CX
	JMP      escu_loop16

escu_found16:
	ADDQ $16, DI                 // match was in the second 16-byte half

escu_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+24(FP)
	RET

escu_tail:
	TESTQ CX, CX
	JZ    escu_notfound

escu_tailloop:
	// Sign-extended, 0x80..0xFF are negative, so one signed compare against 0x20 covers
	// control and non-ASCII bytes.
	MOVBLSX (SI)(DI*1), AX
	CMPL    AX, $0x20
	JL      escu_tfound                // control byte or non-ASCII byte
	CMPL    AX, $0x22
	JE      escu_tfound
	CMPL    AX, $0x5c
	JE      escu_tfound
	INCQ    DI
	DECQ    CX
	JNZ     escu_tailloop

escu_notfound:
	MOVQ b_len+8(FP), AX
	MOVQ AX, ret+24(FP)
	RET

escu_tfound:
	MOVQ DI, ret+24(FP)
	RET

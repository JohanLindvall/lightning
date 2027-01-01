#include "textflag.h"

// 32-byte splats of '"' and '\\'. They are 32 bytes, so the linker aligns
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

// Splat of 0x1f: min(c, 0x1f) == c holds for exactly the control bytes.
DATA ctrlMask<>+0(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA ctrlMask<>+8(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA ctrlMask<>+16(SB)/8, $0x1f1f1f1f1f1f1f1f
DATA ctrlMask<>+24(SB)/8, $0x1f1f1f1f1f1f1f1f
GLOBL ctrlMask<>(SB), RODATA|NOPTR, $32

// c^2 <= 0x20 holds for exactly the control bytes and '"', as 2 swaps '"' with ' '.
DATA escFlip<>+0(SB)/8, $0x0202020202020202
DATA escFlip<>+8(SB)/8, $0x0202020202020202
DATA escFlip<>+16(SB)/8, $0x0202020202020202
DATA escFlip<>+24(SB)/8, $0x0202020202020202
GLOBL escFlip<>(SB), RODATA|NOPTR, $32

DATA escBound<>+0(SB)/8, $0x2121212121212121
DATA escBound<>+8(SB)/8, $0x2121212121212121
DATA escBound<>+16(SB)/8, $0x2121212121212121
DATA escBound<>+24(SB)/8, $0x2121212121212121
GLOBL escBound<>(SB), RODATA|NOPTR, $32

// table[c&15] == c holds for exactly '"' and '\\'. PSHUFB reads a c >= 0x80 as 0, and
// entry 0 is nonzero so that a NUL does not match.
DATA quoteTable<>+0(SB)/8, $0x0000000000220001
DATA quoteTable<>+8(SB)/8, $0x0000005c00000000
DATA quoteTable<>+16(SB)/8, $0x0000000000220001
DATA quoteTable<>+24(SB)/8, $0x0000005c00000000
GLOBL quoteTable<>(SB), RODATA|NOPTR, $32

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

// The string scanners share one body, SCANNER, and differ in the classifiers they pass it.
// CLASS16(addr) and CLASS32(addr) set AX to the bitmap of the matching lanes at addr, and
// ZF when there are none. The 16-byte forms take their splats from memory, which keeps the
// path of a short string short; the 32-byte forms take quoteTable from Y0.

#define QUOTE16(addr) \
	MOVOU    addr, X2               \
	MOVOU    X2, X3                 \
	PCMPEQB  quoteMask<>(SB), X2    \
	PCMPEQB  bslashMask<>(SB), X3   \
	POR      X3, X2                 \
	PMOVMSKB X2, AX                 \
	TESTL    AX, AX

#define QUOTE32(addr)                   \
	VMOVDQU   addr, Y2              \
	VPSHUFB   Y2, Y0, Y3            \
	VPCMPEQB  Y2, Y3, Y3            \
	VPMOVMSKB Y3, AX                \
	TESTL     AX, AX

// See escFlip.
#define ESCAPE16(addr)                  \
	MOVOU    addr, X2               \
	MOVOU    X2, X3                 \
	PCMPEQB  bslashMask<>(SB), X3   \
	PXOR     escFlip<>(SB), X2      \
	MOVOU    X2, X4                 \
	PMINUB   stBit5<>(SB), X4       \
	PCMPEQB  X2, X4                 \
	POR      X4, X3                 \
	PMOVMSKB X3, AX                 \
	TESTL    AX, AX

#define ESCAPE32(addr)                  \
	VMOVDQU   addr, Y2              \
	VPSHUFB   Y2, Y0, Y3            \
	VPCMPEQB  Y2, Y3, Y3            \
	VPMINUB   ctrlMask<>(SB), Y2, Y4 \
	VPCMPEQB  Y2, Y4, Y4            \
	VPOR      Y4, Y3, Y3            \
	VPMOVMSKB Y3, AX                \
	TESTL     AX, AX

// As ESCAPE16 with a signed compare, which also takes the bytes >= 0x80.
#define ESCAPENA16(addr)                \
	MOVOU    addr, X2               \
	MOVOU    X2, X3                 \
	PCMPEQB  bslashMask<>(SB), X3   \
	PXOR     escFlip<>(SB), X2      \
	MOVOU    escBound<>(SB), X4     \
	PCMPGTB  X2, X4                 \
	POR      X4, X3                 \
	PMOVMSKB X3, AX                 \
	TESTL    AX, AX

#define ESCAPENA32(addr)                \
	VMOVDQU   addr, Y2              \
	VPSHUFB   Y2, Y0, Y3            \
	VPCMPEQB  Y2, Y3, Y3            \
	VMOVDQU   stBit5<>(SB), Y4      \
	VPCMPGTB  Y2, Y4, Y4            \
	VPOR      Y4, Y3, Y3            \
	VPMOVMSKB Y3, AX                \
	TESTL     AX, AX

// SCANNER returns in ret the index of the first match in b[DI:], or len(b). On entry SI is
// b's base and CX = len(b)-DI.
//
// The first 32 bytes are SSE2 so that short strings, which dominate, never touch AVX2
// state or pay VZEROUPPER. A scan of at least a block ends on the buffer's last block,
// which overlaps only bytes already found clean. A shorter one loads a whole block anyway,
// placed so that it stays within the page, and discards the lanes outside b.
#define SCANNER(CLASS16, CLASS32, ret)  \
	SUBQ    $16, CX                 \ // CX = bytes left - 16 from here on
	JLT     short                   \
sse_head:                               \
	CLASS16((SI)(DI*1))             \
	JNZ     found                   \
	CMPQ    CX, $16                 \
	JLT     sse_last                \
	CLASS16(16(SI)(DI*1))           \
	JNZ     found16                 \
	ADDQ    $32, DI                 \
	CMPB    ·useAVX2(SB), $0        \
	JNE     avx                     \
	SUBQ    $48, CX                 \
	JLT     sse_rest                \
	PCALIGN $32                     \
sse_loop:                               \
	CLASS16((SI)(DI*1))             \
	JNZ     found                   \
	CLASS16(16(SI)(DI*1))           \
	JNZ     found16                 \
	ADDQ    $32, DI                 \
	SUBQ    $32, CX                 \
	JGE     sse_loop                \
sse_rest:                               \
	ADDQ    $16, CX                 \
	JGE     sse_head                \
sse_last:                               \
	ADDQ    CX, DI                  \
	CLASS16((SI)(DI*1))             \
	BTSL    $16, AX                 \ // without a match, len(b)
found:                                  \
	BSFL    AX, AX                  \
	ADDQ    DI, AX                  \
	MOVQ    AX, ret                 \
	RET                             \
found16:                                \
	BSFL    AX, AX                  \
	LEAQ    16(DI)(AX*1), AX        \
	MOVQ    AX, ret                 \
	RET                             \
short:                                  \
	ADDQ    $16, CX                 \
	JLE     none                    \
	ADDQ    DI, SI                  \
	LEAQ    16(SI), AX              \
	TESTW   $0xff0, AX              \
	JEQ     page_end                \
	CLASS16((SI))                   \
	BTSL    CX, AX                  \ // without a match, len(b)
	JMP     found                   \
page_end:                               \
	CLASS16(-16(SI)(CX*1))          \ // b's bytes are the top CX lanes
	SHLL    CX, AX                  \
	SHRL    $16, AX                 \
	BTSL    CX, AX                  \
	JMP     found                   \
none:                                   \
	MOVQ    b_len+8(FP), AX         \
	MOVQ    AX, ret                 \
	RET                             \
avx:                                    \
	VMOVDQU quoteTable<>(SB), Y0    \
	SUBQ    $48, CX                 \ // bytes left - 32
	JLT     avx_last                \
	PCALIGN $32                     \
avx_loop:                               \
	CLASS32((SI)(DI*1))             \
	JNZ     avx_found               \
	ADDQ    $32, DI                 \
	SUBQ    $32, CX                 \
	JGE     avx_loop                \
avx_last:                               \
	ADDQ    CX, DI                  \
	CLASS32((SI)(DI*1))             \
avx_found:                              \
	TZCNTL  AX, AX                  \ // 32 without a match, which makes len(b)
	ADDQ    DI, AX                  \
	MOVQ    AX, ret                 \
	VZEROUPPER                      \
	RET

// func indexQuoteOrBackslashSSE2(b []byte, i int) int
//
// Returns the index in b of the first '"' or '\\' byte at or after i, or len(b).
TEXT ·indexQuoteOrBackslashSSE2(SB), NOSPLIT, $0-40
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	MOVQ i+24(FP), DI
	SUBQ DI, CX
	SCANNER(QUOTE16, QUOTE32, ret+32(FP))

// func indexEscapeSSE2(b []byte) int
//
// Returns the index of the first byte JSON string encoding must escape ('"', '\\' or a
// control byte < 0x20), or len(b) if none.
TEXT ·indexEscapeSSE2(SB), NOSPLIT, $0-32
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	XORQ DI, DI
	SCANNER(ESCAPE16, ESCAPE32, ret+24(FP))

// func indexEscapeNonASCIISSE2(b []byte) int
//
// indexEscapeSSE2 that also stops at bytes >= 0x80.
TEXT ·indexEscapeNonASCIISSE2(SB), NOSPLIT, $0-32
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	XORQ DI, DI
	SCANNER(ESCAPENA16, ESCAPENA32, ret+24(FP))

#define STRUCT16(addr)          \
	MOVOU    addr, X2       \
	MOVOU    X2, X3         \
	PCMPEQB  quoteMask<>(SB), X3 \
	POR      stBit5<>(SB), X2 \
	MOVOU    X2, X4         \
	PCMPEQB  stOpen<>(SB), X2 \
	PCMPEQB  stClose<>(SB), X4 \
	POR      X4, X2         \
	POR      X3, X2         \
	PMOVMSKB X2, AX         \
	TESTL    AX, AX

// func indexStructuralSSE2(b []byte, i int) int
//
// indexStructuralAVX2 for hosts without AVX2. The 16 bytes before i must hold no match,
// since the last block may overlap them.
TEXT ·indexStructuralSSE2(SB), NOSPLIT, $0-40
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	MOVQ i+24(FP), DI
	SUBQ $16, CX                 // the last block's index
	CMPQ DI, CX
	JGT  st_sse_last
st_sse_loop:
	STRUCT16((SI)(DI*1))
	JNZ  st_sse_found
	ADDQ $16, DI
	CMPQ DI, CX
	JLE  st_sse_loop
st_sse_last:
	MOVQ CX, DI
	STRUCT16((SI)(DI*1))
	BTSL $16, AX                 // without a match, len(b)
st_sse_found:
	BSFL AX, AX
	ADDQ DI, AX
	MOVQ AX, ret+32(FP)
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

#include "textflag.h"

// 32-byte splats of the six bytes maskBlock classifies.
DATA mbQuote<>+0(SB)/8, $0x2222222222222222
DATA mbQuote<>+8(SB)/8, $0x2222222222222222
DATA mbQuote<>+16(SB)/8, $0x2222222222222222
DATA mbQuote<>+24(SB)/8, $0x2222222222222222
GLOBL mbQuote<>(SB), RODATA|NOPTR, $32

DATA mbBslash<>+0(SB)/8, $0x5c5c5c5c5c5c5c5c
DATA mbBslash<>+8(SB)/8, $0x5c5c5c5c5c5c5c5c
DATA mbBslash<>+16(SB)/8, $0x5c5c5c5c5c5c5c5c
DATA mbBslash<>+24(SB)/8, $0x5c5c5c5c5c5c5c5c
GLOBL mbBslash<>(SB), RODATA|NOPTR, $32

DATA mbLbrace<>+0(SB)/8, $0x7b7b7b7b7b7b7b7b
DATA mbLbrace<>+8(SB)/8, $0x7b7b7b7b7b7b7b7b
DATA mbLbrace<>+16(SB)/8, $0x7b7b7b7b7b7b7b7b
DATA mbLbrace<>+24(SB)/8, $0x7b7b7b7b7b7b7b7b
GLOBL mbLbrace<>(SB), RODATA|NOPTR, $32

DATA mbRbrace<>+0(SB)/8, $0x7d7d7d7d7d7d7d7d
DATA mbRbrace<>+8(SB)/8, $0x7d7d7d7d7d7d7d7d
DATA mbRbrace<>+16(SB)/8, $0x7d7d7d7d7d7d7d7d
DATA mbRbrace<>+24(SB)/8, $0x7d7d7d7d7d7d7d7d
GLOBL mbRbrace<>(SB), RODATA|NOPTR, $32

DATA mbLbrack<>+0(SB)/8, $0x5b5b5b5b5b5b5b5b
DATA mbLbrack<>+8(SB)/8, $0x5b5b5b5b5b5b5b5b
DATA mbLbrack<>+16(SB)/8, $0x5b5b5b5b5b5b5b5b
DATA mbLbrack<>+24(SB)/8, $0x5b5b5b5b5b5b5b5b
GLOBL mbLbrack<>(SB), RODATA|NOPTR, $32

DATA mbRbrack<>+0(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA mbRbrack<>+8(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA mbRbrack<>+16(SB)/8, $0x5d5d5d5d5d5d5d5d
DATA mbRbrack<>+24(SB)/8, $0x5d5d5d5d5d5d5d5d
GLOBL mbRbrack<>(SB), RODATA|NOPTR, $32

// One-byte forms of the same bytes, which the whole-loop scans broadcast. mbBrackets is
// indexed by isArray, the closes two bytes after the opens.
DATA mbBrackets<>+0(SB)/1, $0x7b // '{'
DATA mbBrackets<>+1(SB)/1, $0x5b // '['
DATA mbBrackets<>+2(SB)/1, $0x7d // '}'
DATA mbBrackets<>+3(SB)/1, $0x5d // ']'
GLOBL mbBrackets<>(SB), RODATA|NOPTR, $4

DATA mbQuoteB<>+0(SB)/1, $0x22  // '"'
GLOBL mbQuoteB<>(SB), RODATA|NOPTR, $1

DATA mbBslashB<>+0(SB)/1, $0x5c // '\\'
GLOBL mbBslashB<>(SB), RODATA|NOPTR, $1

// skipBlocks and skipBlocksAVX512 run skipContainerFast's 64-byte block loop.
//
// Register map (both): SI=data base, DX=pos, CX=len-64 (last valid block start),
// R8=depth, R9=prevEscaped (0/1), R10=prevInString (0/all-ones), DI=evenBits 0x5555...,
// X7=all-ones CLMUL operand; R11-R14 hold the block's quote/bslash/open/close bitmaps,
// AX/BX scratch.
//
// BLOCKTAIL is the shared per-block bit math: escaped -> inStr -> bracket balance. It
// skips the escape chain with no backslash pending and the prefix XOR with no unescaped
// quote. It updates depth by popcount when the block cannot reach depth 0 and otherwise
// visits its closes. It continues at blockLoop or exits at foundEnd. blockMath is
// its entry for the tail block, which builds its bitmaps differently.
#define BLOCKTAIL \
blockMath:                              \
	ORQ   R9, R12                   \ // escaped: skip the add-carry chain when no backslash in
	JEQ   haveQuotes                \ // the block and none pending
	ANDNQ R12, R9, R12              \ // backslash &^= prevEscaped
	LEAQ  (R9)(R12*2), BX           \ // followsEscape = backslash<<1 | prevEscaped
	ANDNQ R12, DI, AX               \ // backslash &^ evenBits
	ANDNQ AX, BX, AX                \ //   ... &^ followsEscape = oddSequenceStarts
	ADDQ  R12, AX                   \ // seq = odd + backslash, CF = carry out
	MOVQ  $0, R9                    \ // (MOV keeps flags)
	ADCQ  $0, R9                    \ // prevEscaped = carry
	SHLQ  $1, AX                    \ // invertMask = seq << 1
	XORQ  DI, AX                    \
	ANDQ  BX, AX                    \ // escaped = (evenBits ^ invertMask) & follows
	ANDNQ R11, AX, R11              \ // quote &^= escaped
haveQuotes:                             \
	MOVQ  R10, BX                   \ // no unescaped quote: in-string mask carries
	TESTQ R11, R11                  \
	JEQ   haveInStr                 \
	VMOVQ R11, X4                   \
	VPCLMULQDQ $0x00, X7, X4, X4    \ // prefix XOR: clmul by all-ones, low 64
	VMOVQ X4, AX                    \
	XORQ  AX, BX                    \ // inStr = prefixXor(quote) ^ prevInString
	MOVQ  BX, R10                   \
	SARQ  $63, R10                  \ // carry: inside-string at byte 63
haveInStr:                              \
	ANDNQ R13, BX, R13              \ // op &^= inStr
	ANDNQ R14, BX, R14              \ // cl &^= inStr
	JNE   hasClose                  \
	POPCNTQ R13, AX                 \ // no close: depth += popcount(op), no crossing
	ADDQ  AX, R8                    \
	JMP   nextBlock                 \
hasClose:                               \
	POPCNTQ R13, R12                \
	POPCNTQ R14, AX                 \
	CMPQ  R8, AX                    \
	JLE   closeLoop                 \ // depth <= closes: a crossing is possible
	ADDQ  R12, R8                   \ // depth > closes: bulk update, min depth >= 1
	SUBQ  AX, R8                    \
	JMP   nextBlock                 \
closeLoop:                              \
	DECQ  R8                        \ // depth, less the closes so far and without the opens
	BLSMSKQ R14, BX                 \
	ANDQ  R13, BX                   \ // the opens before this close
	POPCNTQ BX, BX                  \
	ADDQ  R8, BX                    \
	JE    foundEnd                  \
	BLSRQ R14, R14                  \
	JNE   closeLoop                 \
	ADDQ  R12, R8                   \
nextBlock:                              \
	ADDQ  $64, DX                   \
	JMP   blockLoop                 \
foundEnd:                               \
	TZCNTQ R14, BX                  \
	LEAQ  1(DX)(BX*1), AX           \ // end = pos + j + 1
	MOVQ  AX, end+48(FP)            \ // the carried state is dead once end >= 0
	VZEROUPPER                      \
	RET

// func maskBlock(b []byte, isArray bool) (quote, bslash, open, close uint64)
//
// Returns the bitmaps of '"', '\\' and the container's open and close brackets ('[' and
// ']' when isArray, else '{' and '}') in b[:64]; bit j is b[j]. The caller guarantees 64
// readable bytes. It is SSE2, as only hosts that cannot run skipBlocks call it.
//
// CLASS compares the block in X0-X3 against splat s and stores the 64-bit mask at frame
// offset off. asmdecl does not check FP references hidden in a macro.
#define CLASS(s, off)           \
	MOVOU    s, X4          \
	MOVOU    s, X5          \
	MOVOU    s, X6          \
	MOVOU    s, X7          \
	PCMPEQB  X0, X4         \
	PCMPEQB  X1, X5         \
	PCMPEQB  X2, X6         \
	PCMPEQB  X3, X7         \
	PMOVMSKB X4, AX         \
	PMOVMSKB X5, BX         \
	PMOVMSKB X6, CX         \
	PMOVMSKB X7, DX         \
	SHLQ     $16, BX        \
	SHLQ     $32, CX        \
	SHLQ     $48, DX        \
	ORQ      BX, AX         \
	ORQ      DX, CX         \
	ORQ      CX, AX         \
	MOVQ     AX, off(FP)

TEXT ·maskBlock(SB), NOSPLIT, $0-64
	MOVQ    b_base+0(FP), SI
	MOVOU   (SI), X0
	MOVOU   16(SI), X1
	MOVOU   32(SI), X2
	MOVOU   48(SI), X3
	CLASS(mbQuote<>(SB), quote+32)
	CLASS(mbBslash<>(SB), bslash+40)
	MOVBLZX isArray+24(FP), AX
	TESTL   AX, AX
	JNZ     arrayBrackets
	CLASS(mbLbrace<>(SB), open+48)
	CLASS(mbRbrace<>(SB), close+56)
	RET
arrayBrackets:
	CLASS(mbLbrack<>(SB), open+48)
	CLASS(mbRbrack<>(SB), close+56)
	RET

// BLOCKMASKS classifies the 64 bytes at BX into R11-R14. A mask move is the scarce
// instruction, so the quotes, opens and closes travel as two bit planes, open|close and
// quote|close, and the backslash masks are moved only when the block holds one.
#define BLOCKMASKS(masked)              \
	VMOVDQU   (BX), Y0              \
	VMOVDQU   32(BX), Y1            \
	VPCMPEQB  Y13, Y0, Y2           \
	VPCMPEQB  Y13, Y1, Y3           \
	VPCMPEQB  Y12, Y0, Y4           \
	VPCMPEQB  Y12, Y1, Y5           \
	VPOR      Y2, Y4, Y4            \
	VPOR      Y3, Y5, Y5            \
	VPCMPEQB  Y10, Y0, Y6           \
	VPCMPEQB  Y10, Y1, Y8           \
	VPOR      Y2, Y6, Y6            \
	VPOR      Y3, Y8, Y8            \
	VPCMPEQB  Y11, Y0, Y0           \
	VPCMPEQB  Y11, Y1, Y1           \
	VPMOVMSKB Y4, R14               \
	VPMOVMSKB Y5, AX                \
	SHLQ      $32, AX               \
	ORQ       AX, R14               \ // open|close
	VPMOVMSKB Y6, R12               \
	VPMOVMSKB Y8, AX                \
	SHLQ      $32, AX               \
	ORQ       AX, R12               \ // quote|close
	ANDNQ     R12, R14, R11         \
	ANDNQ     R14, R12, R13         \
	ANDQ      R12, R14              \
	VPOR      Y0, Y1, Y2            \
	VPMOVMSKB Y2, R12               \
	TESTL     R12, R12              \
	JZ        masked                \
	VPMOVMSKB Y0, R12               \
	VPMOVMSKB Y1, AX                \
	SHLQ      $32, AX               \
	ORQ       AX, R12               \
masked:

// func skipBlocks(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64)
//
// The AVX-512 body is selected here because a Go wrapper with two calls would not inline.
// Its frame is identical, so the tail jump is legal.
TEXT ·skipBlocks(SB), NOSPLIT, $0-80
	MOVBLZX ·useSkipBlocks512(SB), AX
	TESTL   AX, AX
	JNZ     to512
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), CX
	SUBQ    $64, CX
	MOVQ    pos+24(FP), DX
	MOVQ    depth+32(FP), R8
	XORQ    R9, R9
	XORQ    R10, R10
	MOVQ    $0x5555555555555555, DI
	VPCMPEQB X7, X7, X7         // all-ones CLMUL operand
	VMOVDQU mbQuote<>(SB), Y10
	VMOVDQU mbBslash<>(SB), Y11
	MOVBLZX isArray+40(FP), AX
	LEAQ    mbBrackets<>(SB), BX
	VPBROADCASTB (BX)(AX*1), Y12
	VPBROADCASTB 2(BX)(AX*1), Y13
blockLoop:
	CMPQ    DX, CX
	JGT     tailBlock
	LEAQ    (SI)(DX*1), BX
	BLOCKMASKS(loopMasked)
	BLOCKTAIL
tailBlock:
	// Fewer than 64 bytes are left from DX. Classify the buffer's last 64, which the
	// caller guarantees, and shift the bitmaps right by the lanes before DX so that bit 0
	// is DX again. The zeros shifted in are inert. After this block DX+64 is past the
	// end, so the next trip lands in exhausted.
	LEAQ    64(CX), AX
	CMPQ    DX, AX
	JGE     exhausted
	LEAQ    (SI)(CX*1), BX
	BLOCKMASKS(tailMasked)
	MOVQ    DX, AX
	SUBQ    CX, AX              // lanes already accounted for: DX - (len-64)
	SHRXQ   AX, R11, R11
	SHRXQ   AX, R12, R12
	SHRXQ   AX, R13, R13
	SHRXQ   AX, R14, R14
	JMP     blockMath
exhausted:
	MOVQ    $-1, end+48(FP)
	MOVQ    R8, ndepth+56(FP)
	MOVQ    R9, prevEscaped+64(FP)
	MOVQ    R10, prevInString+72(FP)
	VZEROUPPER
	RET

to512:
	JMP     ·skipBlocksAVX512(SB)

// func skipBlocksAVX512(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64)
//
// skipBlocks with each class compared straight into a mask register. Only Z0-Z15 are
// used, so VZEROUPPER covers all the dirtied upper state.
TEXT ·skipBlocksAVX512(SB), NOSPLIT, $0-80
	MOVQ    data_base+0(FP), SI
	MOVQ    data_len+8(FP), CX
	SUBQ    $64, CX
	MOVQ    pos+24(FP), DX
	MOVQ    depth+32(FP), R8
	XORQ    R9, R9
	XORQ    R10, R10
	MOVQ    $0x5555555555555555, DI
	VPCMPEQB X7, X7, X7         // all-ones CLMUL operand
	VPBROADCASTB mbQuoteB<>(SB), Z10
	VPBROADCASTB mbBslashB<>(SB), Z11
	MOVBLZX isArray+40(FP), AX
	LEAQ    mbBrackets<>(SB), BX
	VPBROADCASTB (BX)(AX*1), Z12
	VPBROADCASTB 2(BX)(AX*1), Z13
blockLoop:
	CMPQ    DX, CX
	JGT     tailBlock
	VMOVDQU64 (SI)(DX*1), Z0
classify:
	VPCMPEQB Z10, Z0, K1
	KMOVQ   K1, R11
	VPCMPEQB Z11, Z0, K2
	KMOVQ   K2, R12
	VPCMPEQB Z12, Z0, K3
	KMOVQ   K3, R13
	VPCMPEQB Z13, Z0, K4
	KMOVQ   K4, R14
	BLOCKTAIL
tailBlock:
	// Fewer than 64 bytes are left from DX: a masked load reads exactly them. Masked-off
	// lanes cannot fault and are zeroed, which is inert. After this block DX+64 is past
	// the end, so the next trip lands in exhausted.
	LEAQ    64(CX), BX
	SUBQ    DX, BX              // n = len - DX
	JLE     exhausted
	MOVQ    $-1, AX
	BZHIQ   BX, AX, AX
	KMOVQ   AX, K5
	VMOVDQU8.Z (SI)(DX*1), K5, Z0
	JMP     classify
exhausted:
	MOVQ    $-1, end+48(FP)
	MOVQ    R8, ndepth+56(FP)
	MOVQ    R9, prevEscaped+64(FP)
	MOVQ    R10, prevInString+72(FP)
	VZEROUPPER
	RET

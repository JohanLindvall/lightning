#include "textflag.h"

// NEON scanners. Each peels its first 16-byte block out of the loop, because most strings
// end there. Splats are built with VMOVI, which needs neither a load nor a general
// register.
//
// indexStructuralNEON classifies with simdjson's shuffle trick: a byte is structural iff
// structLo[lowNibble] & structHi[highNibble] != 0. Two bits encode the groups, '"' (lo
// 0x2 / hi 0x2) and the brackets (lo 0xB|0xD / hi 0x5|0x7), so that cross combinations
// stay non-structural.
DATA structTablesArm<>+0(SB)/8, $0x0000000000010000  // structLo nibbles 0–7
DATA structTablesArm<>+8(SB)/8, $0x0000020002000000  // structLo nibbles 8–15
DATA structTablesArm<>+16(SB)/8, $0x0200020000010000 // structHi nibbles 0–7
DATA structTablesArm<>+24(SB)/8, $0x0000000000000000 // structHi nibbles 8–15
DATA structTablesArm<>+32(SB)/8, $0x0f0f0f0f0f0f0f0f // low-nibble mask
DATA structTablesArm<>+40(SB)/8, $0x0f0f0f0f0f0f0f0f
GLOBL structTablesArm<>(SB), RODATA|NOPTR, $48

// func indexQuoteOrBackslashNEON(b []byte, i int) int
//
// Returns the index in b of the first '"' or '\\' byte at or after i, or len(b).
TEXT ·indexQuoteOrBackslashNEON(SB), NOSPLIT, $0-40
	MOVD  b_base+0(FP), R0
	MOVD  b_len+8(FP), R1
	MOVD  i+24(FP), R2
	VMOVI $0x22, V0.B16          // V0 = '"' x16
	VMOVI $0x5c, V1.B16          // V1 = '\\' x16
	SUB   $16, R1, R12           // R12 = last offset holding a full block
	CMP   R12, R2
	BGT   tail                   // fewer than 16 bytes left from i

	ADD   R0, R2, R8
	VLD1  (R8), [V2.B16]
	VCMEQ V0.B16, V2.B16, V3.B16 // V3 = (chunk == '"')
	VCMEQ V1.B16, V2.B16, V4.B16 // V4 = (chunk == '\\')
	VORR  V3.B16, V4.B16, V3.B16 // V3 = either match (0xFF per lane)
	VMOV  V3.D[0], R9            // low 8 lanes
	VMOV  V3.D[1], R10           // high 8 lanes
	CBNZ  R9, low8
	CBNZ  R10, high8

	ADD   $16, R2

loop16:
	CMP  R12, R2
	BGT  tail                    // fewer than 16 bytes left
	ADD  R0, R2, R8              // R8 = &b[offset]
	VLD1 (R8), [V2.B16]
	VCMEQ V0.B16, V2.B16, V3.B16
	VCMEQ V1.B16, V2.B16, V4.B16
	VORR V3.B16, V4.B16, V3.B16
	VMOV V3.D[0], R9
	VMOV V3.D[1], R10
	CBNZ R9, low8
	CBNZ R10, high8
	ADD  $16, R2
	B    loop16

low8:
	RBIT R9, R11
	CLZ  R11, R11                // trailing zeros of R9 = first set bit
	LSR  $3, R11, R11            // /8 -> first matching byte (lane 0..7)
	ADD  R2, R11, R11
	MOVD R11, ret+32(FP)
	RET

high8:
	RBIT R10, R11
	CLZ  R11, R11
	LSR  $3, R11, R11            // lane within high half (0..7)
	ADD  $8, R11, R11            // lanes 8..15
	ADD  R2, R11, R11
	MOVD R11, ret+32(FP)
	RET

tail:
	CMP  R1, R2
	BGE  notfound

tailloop:
	ADD   R0, R2, R8
	MOVBU (R8), R9
	CMP   $0x22, R9
	BEQ   tfound
	CMP   $0x5c, R9
	BEQ   tfound
	ADD   $1, R2
	CMP   R1, R2
	BLT   tailloop

notfound:
	MOVD R1, ret+32(FP)
	RET

tfound:
	MOVD R2, ret+32(FP)
	RET

// func indexEscapeNEON(b []byte) int
//
// Returns the index of the first byte JSON string encoding must escape ('"', '\\' or a
// control byte < 0x20), or len(b) if none. The structure is indexQuoteOrBackslashNEON's,
// plus a test for control bytes.
TEXT ·indexEscapeNEON(SB), NOSPLIT, $0-32
	MOVD  b_base+0(FP), R0
	MOVD  b_len+8(FP), R1
	VMOVI $0x22, V0.B16          // V0 = '"' x16
	VMOVI $0x5c, V1.B16          // V1 = '\\' x16
	VMOVI $0x1f, V5.B16          // V5 = 0x1f x16 (largest control byte)
	CMP   $16, R1
	BLT   eshortInput

	VLD1  (R0), [V2.B16]
	VCMEQ V0.B16, V2.B16, V3.B16 // V3 = (chunk == '"')
	VCMEQ V1.B16, V2.B16, V4.B16 // V4 = (chunk == '\\')
	VORR  V4.B16, V3.B16, V3.B16
	VUMIN V5.B16, V2.B16, V4.B16 // V4 = min(chunk, 0x1f)
	VCMEQ V4.B16, V2.B16, V4.B16 // V4 = (chunk == min) -> control byte (<= 0x1f)
	VORR  V4.B16, V3.B16, V3.B16 // V3 = any of the three (0xFF per matching lane)
	VMOV  V3.D[0], R9            // low 8 lanes
	VMOV  V3.D[1], R10           // high 8 lanes
	CBNZ  R9, efirstLow8
	CBNZ  R10, efirstHigh8

	MOVD  $16, R2                // R2 = current offset
	SUB   $16, R1, R12           // R12 = last offset holding a full block

eloop16:
	CMP  R12, R2
	BGT  etail                   // fewer than 16 bytes left
	ADD  R0, R2, R8             // R8 = &b[offset]
	VLD1 (R8), [V2.B16]
	VCMEQ V0.B16, V2.B16, V3.B16
	VCMEQ V1.B16, V2.B16, V4.B16
	VORR  V4.B16, V3.B16, V3.B16
	VUMIN V5.B16, V2.B16, V4.B16
	VCMEQ V4.B16, V2.B16, V4.B16
	VORR  V4.B16, V3.B16, V3.B16
	VMOV V3.D[0], R9
	VMOV V3.D[1], R10
	CBNZ R9, elow8
	CBNZ R10, ehigh8
	ADD  $16, R2
	B    eloop16

efirstLow8:
	RBIT R9, R11
	CLZ  R11, R11               // trailing zeros of R9 = first set bit
	LSR  $3, R11, R11           // /8 -> first matching byte (lane 0..7)
	MOVD R11, ret+24(FP)
	RET

efirstHigh8:
	RBIT R10, R11
	CLZ  R11, R11
	LSR  $3, R11, R11           // lane within high half (0..7)
	ADD  $8, R11, R11           // lanes 8..15
	MOVD R11, ret+24(FP)
	RET

elow8:
	RBIT R9, R11
	CLZ  R11, R11               // trailing zeros of R9 = first set bit
	LSR  $3, R11, R11           // /8 -> first matching byte (lane 0..7)
	ADD  R2, R11, R11
	MOVD R11, ret+24(FP)
	RET

ehigh8:
	RBIT R10, R11
	CLZ  R11, R11
	LSR  $3, R11, R11           // lane within high half (0..7)
	ADD  $8, R11, R11           // lanes 8..15
	ADD  R2, R11, R11
	MOVD R11, ret+24(FP)
	RET

eshortInput:
	MOVD ZR, R2                 // buffer shorter than one block: scan from 0

etail:
	CMP  R1, R2
	BGE  enotfound

etailloop:
	ADD   R0, R2, R8
	MOVBU (R8), R9
	CMP   $0x20, R9
	BLO   etfound              // control byte < 0x20 (unsigned)
	CMP   $0x22, R9
	BEQ   etfound
	CMP   $0x5c, R9
	BEQ   etfound
	ADD   $1, R2
	CMP   R1, R2
	BLT   etailloop

enotfound:
	MOVD R1, ret+24(FP)
	RET

etfound:
	MOVD R2, ret+24(FP)
	RET

// func indexStructuralNEON(b []byte, i int) int
//
// Returns the index of the first '{', '}', '[', ']' or '"' byte at or after i, or len(b).
TEXT ·indexStructuralNEON(SB), NOSPLIT, $0-40
	MOVD b_base+0(FP), R0
	MOVD b_len+8(FP), R1
	MOVD i+24(FP), R2
	MOVD $structTablesArm<>(SB), R3
	VLD1 (R3), [V0.B16, V1.B16, V2.B16] // structLo, structHi, 0x0f mask
	SUB  $16, R1, R12                    // the last offset holding a full block
	CMP  R12, R2
	BGT  stail

	ADD   R0, R2, R8
	VLD1  (R8), [V5.B16]              // the first block, peeled
	VAND  V2.B16, V5.B16, V6.B16     // low nibbles
	VTBL  V6.B16, [V0.B16], V6.B16   // structLo[lowNibble]
	VUSHR $4, V5.B16, V7.B16         // high nibbles (per-byte shift)
	VTBL  V7.B16, [V1.B16], V7.B16   // structHi[highNibble]
	VAND  V7.B16, V6.B16, V6.B16     // nonzero byte where structural
	VMOV  V6.D[0], R9
	VMOV  V6.D[1], R10
	CBNZ  R9, slow8
	CBNZ  R10, shigh8
	ADD   $16, R2

sloop:
	CMP  R12, R2
	BGT  stail
	ADD  R0, R2, R8
	VLD1  (R8), [V5.B16]
	VAND  V2.B16, V5.B16, V6.B16
	VTBL  V6.B16, [V0.B16], V6.B16
	VUSHR $4, V5.B16, V7.B16
	VTBL  V7.B16, [V1.B16], V7.B16
	VAND  V7.B16, V6.B16, V6.B16
	VMOV V6.D[0], R9
	VMOV V6.D[1], R10
	CBNZ R9, slow8
	CBNZ R10, shigh8
	ADD  $16, R2
	B    sloop

slow8:
	RBIT R9, R11
	CLZ  R11, R11
	LSR  $3, R11, R11
	ADD  R2, R11, R11
	MOVD R11, ret+32(FP)
	RET

shigh8:
	RBIT R10, R11
	CLZ  R11, R11
	LSR  $3, R11, R11
	ADD  $8, R11, R11
	ADD  R2, R11, R11
	MOVD R11, ret+32(FP)
	RET

stail:
	CMP  R1, R2
	BGE  snone
stloop:
	ADD   R0, R2, R8
	MOVBU (R8), R9
	CMP   $0x7b, R9
	BEQ   stf
	CMP   $0x7d, R9
	BEQ   stf
	CMP   $0x5b, R9
	BEQ   stf
	CMP   $0x5d, R9
	BEQ   stf
	CMP   $0x22, R9
	BEQ   stf
	ADD  $1, R2
	CMP  R1, R2
	BLT  stloop
snone:
	MOVD R1, ret+32(FP)
	RET
stf:
	MOVD R2, ret+32(FP)
	RET

// func indexEscapeNonASCIINEON(b []byte) int
//
// indexEscapeNEON that also stops at bytes >= 0x80. Their VUSHR $7 marker is 0x01 rather
// than 0xFF, which recovers the same index: RBIT/CLZ find the first nonzero lane.
TEXT ·indexEscapeNonASCIINEON(SB), NOSPLIT, $0-32
	MOVD  b_base+0(FP), R0
	MOVD  b_len+8(FP), R1
	VMOVI $0x22, V0.B16          // V0 = '"' x16
	VMOVI $0x5c, V1.B16          // V1 = '\\' x16
	VMOVI $0x1f, V5.B16          // V5 = 0x1f x16 (largest control byte)
	CMP   $16, R1
	BLT   eushortInput

	VLD1  (R0), [V2.B16]
	VCMEQ V0.B16, V2.B16, V3.B16 // V3 = (chunk == '"')
	VCMEQ V1.B16, V2.B16, V4.B16 // V4 = (chunk == '\\')
	VORR  V4.B16, V3.B16, V3.B16
	VUMIN V5.B16, V2.B16, V4.B16 // V4 = min(chunk, 0x1f)
	VCMEQ V4.B16, V2.B16, V4.B16 // V4 = (chunk == min) -> control byte (<= 0x1f)
	VORR  V4.B16, V3.B16, V3.B16
	VUSHR $7, V2.B16, V4.B16     // V4 = 0x01 per non-ASCII lane (high bit set)
	VORR  V4.B16, V3.B16, V3.B16 // V3 = any of the four (nonzero per matching lane)
	VMOV  V3.D[0], R9            // low 8 lanes
	VMOV  V3.D[1], R10           // high 8 lanes
	CBNZ  R9, eufirstLow8
	CBNZ  R10, eufirstHigh8

	MOVD  $16, R2                // R2 = current offset
	SUB   $16, R1, R12           // R12 = last offset holding a full block

euloop16:
	CMP  R12, R2
	BGT  eutail                  // fewer than 16 bytes left
	ADD  R0, R2, R8             // R8 = &b[offset]
	VLD1 (R8), [V2.B16]
	VCMEQ V0.B16, V2.B16, V3.B16
	VCMEQ V1.B16, V2.B16, V4.B16
	VORR  V4.B16, V3.B16, V3.B16
	VUMIN V5.B16, V2.B16, V4.B16
	VCMEQ V4.B16, V2.B16, V4.B16
	VORR  V4.B16, V3.B16, V3.B16
	VUSHR $7, V2.B16, V4.B16
	VORR  V4.B16, V3.B16, V3.B16
	VMOV V3.D[0], R9
	VMOV V3.D[1], R10
	CBNZ R9, eulow8
	CBNZ R10, euhigh8
	ADD  $16, R2
	B    euloop16

eufirstLow8:
	RBIT R9, R11
	CLZ  R11, R11               // trailing zeros of R9 = first set bit
	LSR  $3, R11, R11           // /8 -> first matching byte (lane 0..7)
	MOVD R11, ret+24(FP)
	RET

eufirstHigh8:
	RBIT R10, R11
	CLZ  R11, R11
	LSR  $3, R11, R11           // lane within high half (0..7)
	ADD  $8, R11, R11           // lanes 8..15
	MOVD R11, ret+24(FP)
	RET

eulow8:
	RBIT R9, R11
	CLZ  R11, R11               // trailing zeros of R9 = first set bit
	LSR  $3, R11, R11           // /8 -> first matching byte (lane 0..7)
	ADD  R2, R11, R11
	MOVD R11, ret+24(FP)
	RET

euhigh8:
	RBIT R10, R11
	CLZ  R11, R11
	LSR  $3, R11, R11           // lane within high half (0..7)
	ADD  $8, R11, R11           // lanes 8..15
	ADD  R2, R11, R11
	MOVD R11, ret+24(FP)
	RET

eushortInput:
	MOVD ZR, R2                 // buffer shorter than one block: scan from 0

eutail:
	CMP  R1, R2
	BGE  eunotfound

eutailloop:
	// Sign-extended, 0x80..0xFF are negative, so one signed compare against 0x20 covers
	// control and non-ASCII bytes.
	ADD   R0, R2, R8
	MOVB  (R8), R9
	CMP   $0x20, R9
	BLT   eutfound             // control byte or non-ASCII byte (signed)
	CMP   $0x22, R9
	BEQ   eutfound
	CMP   $0x5c, R9
	BEQ   eutfound
	ADD   $1, R2
	CMP   R1, R2
	BLT   eutailloop

eunotfound:
	MOVD R1, ret+24(FP)
	RET

eutfound:
	MOVD R2, ret+24(FP)
	RET

// ---------------------------------------------------------------------------
//
// SVE2 scanners.
//
// WHILELO predicates cover only the bytes left, and an inactive lane never touches
// memory, so there is no scalar tail. MATCH compares each byte against all 16 bytes of
// the same 128-bit segment of its second operand and sets NZCV. BRKB and INCP turn the
// match into an index.
//
// The code is vector-length agnostic, so each match set must fill every 128-bit segment;
// TRN1 of two DUPs and LD1RQB both do.
//
// WHILELO and MATCH share one predicate pipe on Neoverse N2, so bodies with one predicate
// op per block (quote, structural) are staged: two single blocks under PTRUE, a
// two-vector step, a four-vector loop, and WHILELO only for the last < VL bytes. The
// escape bodies have three per block whatever surrounds them, so they take a plain PTRUE
// loop.
//
// useSVE2 is read here because an if in the Go wrapper would stop it inlining.
//
// The Go assembler has no SVE mnemonics, so those are WORDs. SVE's conditions are plain
// NZCV: ANY is NE and NONE is EQ.
//
// runtime.asyncPreempt does not save P0-P15. Predicates are safe here only because async
// preemption never stops inside assembly.

// The structural match set: '{', '}', '[', ']', and '"' in the remaining lanes.
DATA sveStructSet<>+0(SB)/8, $0x222222225d5b7d7b
DATA sveStructSet<>+8(SB)/8, $0x2222222222222222
GLOBL sveStructSet<>(SB), RODATA|NOPTR, $16

// func indexQuoteOrBackslashArm64(b []byte, i int) int
//
// Returns the index in b of the first '"' or '\\' byte at or after i, or len(b). The NEON
// routine shares this frame layout, which makes the tail branch to it legal.
TEXT ·indexQuoteOrBackslashArm64(SB), NOSPLIT, $0-40
	MOVBU ·useSVE2(SB), R9
	CBZ   R9, qbNEON
	MOVD  b_base+0(FP), R0
	MOVD  b_len+8(FP), R1
	MOVD  i+24(FP), R2
	WORD $0x2538c441 // mov z1.b, #34 // '"'
	WORD $0x2538cb82 // mov z2.b, #92 // '\\'
	WORD $0x05227021 // trn1 z1.b, z1.b, z2.b // -> 22 5c 22 5c ... per segment
	WORD $0x2518e3e1 // ptrue p1.b
	WORD $0x0420e3e3 // cntb x3 // x3 = VL, the bytes one vector holds
	SUB   R3, R1, R4 // x4 = len-VL, the last offset a full vector may load from
	CMP   R4, R2
	BGT   qbTail // fewer than a vector of bytes left from i

	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE   qbFound
	WORD $0x0430e3e2 // incb x2
	CMP   R4, R2
	BGT   qbTail

	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE   qbFound
	WORD $0x0430e3e2 // incb x2
	LSL   $1, R3, R5 // x5 = 2*VL
	ADD   R0, R2, R6 // x6 = the running pointer
	ADD   R0, R1, R8
	SUB   R5, R8, R8 // x8 = the last pointer a two-vector step may load from

	CMP   R8, R6
	BGT   qbSingle
	WORD $0x858040c0 // ldr z0, [x6]
	WORD $0x858044c4 // ldr z4, [x6, #1, mul vl]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE   qbHit0
	WORD $0x45218482 // match p2.b, p1/z, z4.b, z1.b
	BNE   qbHit1
	ADD   R5, R6, R6
	LSL   $1, R5, R9 // x9 = 4*VL
	SUB   R5, R8, R10 // x10 = the last pointer a four-vector step may load from
	CMP   R10, R6
	BGT   qbSinglePtr

qbLoop4:
	WORD $0x858040c0 // ldr z0, [x6]
	WORD $0x858044c4 // ldr z4, [x6, #1, mul vl]
	WORD $0x858048c5 // ldr z5, [x6, #2, mul vl]
	WORD $0x85804cc6 // ldr z6, [x6, #3, mul vl]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE   qbHit0
	WORD $0x45218482 // match p2.b, p1/z, z4.b, z1.b
	BNE   qbHit1
	WORD $0x452184a2 // match p2.b, p1/z, z5.b, z1.b
	BNE   qbHit2
	WORD $0x452184c2 // match p2.b, p1/z, z6.b, z1.b
	BNE   qbHit3
	ADD   R9, R6, R6
	CMP   R10, R6
	BLE   qbLoop4

qbSinglePtr:
	SUB   R0, R6, R2

qbSingle:
	CMP   R4, R2
	BGT   qbTail
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE   qbFound
	WORD $0x0430e3e2 // incb x2
	B     qbSingle

qbTail:
	WORD $0x25211c41 // whilelo p1.b, x2, x1 // active lanes = min(VL, len-x2)
	BEQ   qbNone // b.none: the offset reached the end
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE   qbFound

qbNone:
	MOVD R1, ret+32(FP)
	RET

qbHit3:
	ADD  R3, R6, R6

qbHit2:
	ADD  R3, R6, R6

qbHit1:
	ADD  R3, R6, R6

qbHit0:
	SUB  R0, R6, R2

qbFound:
	WORD $0x25904443 // brkb p3.b, p1/z, p2.b // lanes before the first match
	WORD $0x252c8862 // incp x2, p3.b // x2 += how many there were
	MOVD R2, ret+32(FP)
	RET

qbNEON:
	B ·indexQuoteOrBackslashNEON(SB) // args are already in place at FP

// func indexEscapeArm64(b []byte) int
//
// Returns the index of the first '"', '\\' or control byte < 0x20, or len(b).
TEXT ·indexEscapeArm64(SB), NOSPLIT, $0-32
	MOVBU ·useSVE2(SB), R9
	CBZ   R9, esNEON
	MOVD  b_base+0(FP), R0
	MOVD  b_len+8(FP), R1
	WORD $0x2538c441 // mov z1.b, #34
	WORD $0x2538cb82 // mov z2.b, #92
	WORD $0x05227021 // trn1 z1.b, z1.b, z2.b
	WORD $0x2518e3e1 // ptrue p1.b
	MOVD  ZR, R2
	WORD $0x0420e3e3 // cntb x3
	SUBS  R3, R1, R4
	BLO   esTail

esLoop:
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	WORD $0x24282403 // cmplo p3.b, p1/z, z0.b, #32 // unsigned <, i.e. <= 0x1f
	WORD $0x25c34442 // orrs p2.b, p1/z, p2.b, p3.b
	BNE   esFound
	WORD $0x0430e3e2 // incb x2
	CMP   R4, R2
	BLE   esLoop

esTail:
	WORD $0x25211c41 // whilelo p1.b, x2, x1
	BEQ   esNone
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	WORD $0x24282403 // cmplo p3.b, p1/z, z0.b, #32
	WORD $0x25c34442 // orrs p2.b, p1/z, p2.b, p3.b
	BNE   esFound

esNone:
	MOVD R1, ret+24(FP)
	RET

esFound:
	WORD $0x25904443 // brkb p3.b, p1/z, p2.b
	WORD $0x252c8862 // incp x2, p3.b
	MOVD R2, ret+24(FP)
	RET

esNEON:
	B ·indexEscapeNEON(SB)

// func indexEscapeNonASCIIArm64(b []byte) int
//
// indexEscapeArm64 that also stops at bytes >= 0x80. Both ranges fold into one unsigned
// test, (c - 0x20) >= 0x60, which holds for 0x00-0x1f and 0x80-0xff; separate compares
// would add predicate ops. SUB is unpredicated, but CMPHS masks the inactive lanes.
TEXT ·indexEscapeNonASCIIArm64(SB), NOSPLIT, $0-32
	MOVBU ·useSVE2(SB), R9
	CBZ   R9, euNEON
	MOVD  b_base+0(FP), R0
	MOVD  b_len+8(FP), R1
	WORD $0x2538c441 // mov z1.b, #34
	WORD $0x2538cb82 // mov z2.b, #92
	WORD $0x05227021 // trn1 z1.b, z1.b, z2.b
	WORD $0x2538c403 // mov z3.b, #32 // the interval's low end
	WORD $0x2518e3e1 // ptrue p1.b
	MOVD  ZR, R2
	WORD $0x0420e3e3 // cntb x3
	SUBS  R3, R1, R4
	BLO   euTail

euLoop:
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	WORD $0x04230404 // sub z4.b, z0.b, z3.b
	WORD $0x24380483 // cmphs p3.b, p1/z, z4.b, #96 // outside [0x20, 0x7f]
	WORD $0x25c34442 // orrs p2.b, p1/z, p2.b, p3.b
	BNE   euFound
	WORD $0x0430e3e2 // incb x2
	CMP   R4, R2
	BLE   euLoop

euTail:
	WORD $0x25211c41 // whilelo p1.b, x2, x1
	BEQ   euNone
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	WORD $0x04230404 // sub z4.b, z0.b, z3.b
	WORD $0x24380483 // cmphs p3.b, p1/z, z4.b, #96
	WORD $0x25c34442 // orrs p2.b, p1/z, p2.b, p3.b
	BNE   euFound

euNone:
	MOVD R1, ret+24(FP)
	RET

euFound:
	WORD $0x25904443 // brkb p3.b, p1/z, p2.b
	WORD $0x252c8862 // incp x2, p3.b
	MOVD R2, ret+24(FP)
	RET

euNEON:
	B ·indexEscapeNonASCIINEON(SB)

// func indexStructuralSVE2(b []byte, i int) int
//
// Returns the index of the first '{', '}', '[', ']' or '"' byte at or after i, or len(b).
// Its Go caller is past the inline budget anyway, so the gate is there.
TEXT ·indexStructuralSVE2(SB), NOSPLIT, $0-40
	MOVD b_base+0(FP), R0
	MOVD b_len+8(FP), R1
	MOVD i+24(FP), R2
	MOVD $sveStructSet<>(SB), R7
	WORD $0x2518e3e1 // ptrue p1.b
	WORD $0xa40024e1 // ld1rqb {z1.b}, p1/z, [x7] // 16 bytes -> every segment
	WORD $0x0420e3e3 // cntb x3
	SUB  R3, R1, R4   // x4 = len-VL, the last offset a full vector may load from
	CMP  R4, R2
	BGT  stTail

	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE  stFound
	WORD $0x0430e3e2 // incb x2
	CMP  R4, R2
	BGT  stTail

	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE  stFound
	WORD $0x0430e3e2 // incb x2
	LSL  $1, R3, R5   // x5 = 2*VL
	ADD  R0, R2, R6   // x6 = the running pointer
	ADD  R0, R1, R8
	SUB  R5, R8, R8   // x8 = the last pointer a two-vector step may load from

	CMP  R8, R6
	BGT  stSingle
	WORD $0x858040c0 // ldr z0, [x6]
	WORD $0x858044c4 // ldr z4, [x6, #1, mul vl]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE  stHit0
	WORD $0x45218482 // match p2.b, p1/z, z4.b, z1.b
	BNE  stHit1
	ADD  R5, R6, R6
	LSL  $1, R5, R9   // x9 = 4*VL
	SUB  R5, R8, R10  // x10 = the last pointer a four-vector step may load from
	CMP  R10, R6
	BGT  stSinglePtr

stLoop4:
	WORD $0x858040c0 // ldr z0, [x6]
	WORD $0x858044c4 // ldr z4, [x6, #1, mul vl]
	WORD $0x858048c5 // ldr z5, [x6, #2, mul vl]
	WORD $0x85804cc6 // ldr z6, [x6, #3, mul vl]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE  stHit0
	WORD $0x45218482 // match p2.b, p1/z, z4.b, z1.b
	BNE  stHit1
	WORD $0x452184a2 // match p2.b, p1/z, z5.b, z1.b
	BNE  stHit2
	WORD $0x452184c2 // match p2.b, p1/z, z6.b, z1.b
	BNE  stHit3
	ADD  R9, R6, R6
	CMP  R10, R6
	BLE  stLoop4

stSinglePtr:
	SUB  R0, R6, R2

stSingle:
	CMP  R4, R2
	BGT  stTail
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE  stFound
	WORD $0x0430e3e2 // incb x2
	B    stSingle

stTail:
	WORD $0x25211c41 // whilelo p1.b, x2, x1 // active lanes = min(VL, len-x2)
	BEQ  stNone // b.none: the offset reached the end
	WORD $0xa4024400 // ld1b {z0.b}, p1/z, [x0, x2]
	WORD $0x45218402 // match p2.b, p1/z, z0.b, z1.b
	BNE  stFound

stNone:
	MOVD R1, ret+32(FP)
	RET

stHit3:
	ADD  R3, R6, R6

stHit2:
	ADD  R3, R6, R6

stHit1:
	ADD  R3, R6, R6

stHit0:
	SUB  R0, R6, R2

stFound:
	WORD $0x25904443 // brkb p3.b, p1/z, p2.b // lanes before the first match
	WORD $0x252c8862 // incp x2, p3.b // x2 += how many there were
	MOVD R2, ret+32(FP)
	RET

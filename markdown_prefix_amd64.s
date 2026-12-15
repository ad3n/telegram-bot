//go:build amd64 && !purego

#include "textflag.h"

// Each bit identifies a high nibble for an escaped ASCII byte. Bit 0 is set
// for every low nibble and selected only for bytes at or above 0x80.
DATA lowNibbleClasses<>+0(SB)/8, $0x0101010105010541
DATA lowNibbleClasses<>+8(SB)/8, $0x218dada1a5050505
GLOBL lowNibbleClasses<>(SB), RODATA|NOPTR, $16

DATA highNibbleClass<>+0(SB)/8, $0x8040201008040000
DATA highNibbleClass<>+8(SB)/8, $0x0101010101010101
GLOBL highNibbleClass<>(SB), RODATA|NOPTR, $16

DATA nibbleMask<>+0(SB)/8, $0x0f0f0f0f0f0f0f0f
DATA nibbleMask<>+8(SB)/8, $0x0f0f0f0f0f0f0f0f
GLOBL nibbleMask<>(SB), RODATA|NOPTR, $16

TEXT ·supportsSSSE3(SB), NOSPLIT, $0-1
	MOVL $1, AX
	CPUID
	TESTL $0x200, CX
	SETNE ret+0(FP)
	RET

TEXT ·scanMarkdownPlainPrefix(SB), NOSPLIT, $0-24
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), CX
	XORQ DX, DX
	MOVOU lowNibbleClasses<>(SB), X3
	MOVOU highNibbleClass<>(SB), X4
	MOVOU nibbleMask<>(SB), X5
	PXOR X6, X6

loop:
	CMPQ CX, $16
	JB done
	MOVOU (SI)(DX*1), X0
	MOVO X0, X1
	PAND X5, X0
	PSRLW $4, X1
	PAND X5, X1
	MOVO X3, X2
	PSHUFB X0, X2
	MOVO X4, X0
	PSHUFB X1, X0
	PAND X2, X0
	PCMPEQB X6, X0
	PMOVMSKB X0, AX
	XORL $0xffff, AX
	JNE hit
	ADDQ $16, DX
	SUBQ $16, CX
	JMP loop

hit:
	BSFL AX, AX
	ADDQ AX, DX
done:
	MOVQ DX, ret+16(FP)
	RET

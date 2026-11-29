//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package isa implements the RISC-V Instruction Set Architecture
// (ISA).
package isa

//lint:file-ignore ST1003 to match instruction naming convention.

import (
	"fmt"
)

// Group defines instruction groups.
type Group uint8

// RV32/64G instruction groups.
const (
	GroupLOAD    Group = 0x03
	GroupLOADFP  Group = 0x07
	GroupCustom0 Group = 0x0b
	GroupMISCMEM Group = 0x0f
	GroupOPIMM   Group = 0x13
	GroupAUIPC   Group = 0x17
	GroupOPIMM32 Group = 0x1b
	GroupSTORE   Group = 0x23
	GroupSTOREFP Group = 0x27
	GroupCustom1 Group = 0x2b
	GroupAMO     Group = 0x2f
	GroupOP      Group = 0x33
	GroupLUI     Group = 0x37
	GroupOP32    Group = 0x3b
	GroupMADD    Group = 0x43
	GroupMSUB    Group = 0x47
	GroupNMSUB   Group = 0x4b
	GroupNMADD   Group = 0x4f
	GroupOPFP    Group = 0x53
	GroupOPV     Group = 0x57
	GroupCustom2 Group = 0x5b
	GroupBRANCH  Group = 0x63
	GroupJALR    Group = 0x67
	GroupJAL     Group = 0x6f
	GroupSYSTEM  Group = 0x73
	GroupOPVE    Group = 0x77
	GroupCustom3 Group = 0x7b
)

var groups = map[Group]string{
	GroupLOAD:    "LOAD",
	GroupLOADFP:  "LOAD-FP",
	GroupCustom0: "custom-0",
	GroupMISCMEM: "MISC-MEM",
	GroupOPIMM:   "OP-IMM",
	GroupAUIPC:   "AUIPC",
	GroupOPIMM32: "OP-IMM-32",
	GroupSTORE:   "STORE",
	GroupSTOREFP: "STORE-FP",
	GroupCustom1: "custom-1",
	GroupAMO:     "AMO",
	GroupOP:      "OP",
	GroupLUI:     "LUI",
	GroupOP32:    "OP-32",
	GroupMADD:    "MADD",
	GroupMSUB:    "MSUB",
	GroupNMSUB:   "NMSUB",
	GroupNMADD:   "NMADD",
	GroupOPFP:    "OP-FP",
	GroupOPV:     "OP-V",
	GroupCustom2: "custom-2",
	GroupBRANCH:  "BRANCH",
	GroupJALR:    "JALR",
	GroupJAL:     "JAL",
	GroupSYSTEM:  "SYSTEM",
	GroupOPVE:    "OP-VE",
	GroupCustom3: "custom-3",
}

func (g Group) String() string {
	name, ok := groups[g]
	if ok {
		return name
	}
	return fmt.Sprintf("{Group %x}", int(g))
}

// Op defines instruction opcodes. The standard RISC-V Base Integer
// ISA (RV32I/RV64I) has about 40–50 instructions. The M (Multiply), A
// (Atomic), F/D (Floating Point), and C (Compressed) extensions,
// bring us around 120–150 unique opcodes. The current maximum value
// of the Vpu pseudo-instruction is 203 so we have 52 opcodes left.
type Op uint8

// Known RISC-V opcodes.
const (
	// Invalid / unknown.
	Invalid Op = iota

	// Integer arithmetic (RV64I).

	// Register-register.
	Add
	Sub
	Sll
	Slt
	Sltu
	Xor
	Srl
	Sra
	Or
	And

	// Immediate.
	Addi
	Slti
	Sltiu
	Xori
	Ori
	Andi
	Slli
	Srli
	OrcB
	Srai

	// 32-bit (RV64).
	Addw
	Subw
	Sllw
	Srlw
	Sraw

	Addiw
	Slliw
	SlliUW
	Srliw
	Sraiw

	// Multiplication / Division (M extension).
	Mul
	Mulh
	Mulhsu
	Mulhu
	Div
	Divu
	Rem
	Remu

	// 32-bit variants.
	Mulw
	Divw
	Divuw
	Remw
	Remuw

	// Memory operations.

	// Loads.
	Lb
	Lh
	Lw
	Ld
	Lbu
	Lhu
	Lwu

	// Stores.
	Sb
	Sh
	Sw
	Sd

	// Control flow.
	Beq
	Bne
	Blt
	Bge
	Bltu
	Bgeu

	Jal
	Jalr

	// Upper immediates.

	Lui
	Auipc

	// System / CSR.

	Ecall
	Ebreak

	Csrrw
	Csrrs
	Csrrc
	Csrrwi
	Csrrsi
	Csrrci

	Mret
	Sret
	Wfi

	// Memory ordering.

	Fence
	FenceI
	SfenceVMA
	CboInval
	CboClean
	CboFlush
	CboZero
	PrefetchI
	PrefetchR
	PrefetchW

	// Atomic (A extension).

	LrW
	ScW
	AmoaddW
	AmoswapW
	AmoxorW
	AmoandW
	AmoorW
	AmominW
	AmomaxW
	AmominuW
	AmomaxuW

	LrD
	ScD
	AmoaddD
	AmoswapD
	AmoxorD
	AmoandD
	AmoorD
	AmominD
	AmomaxD
	AmominuD
	AmomaxuD

	// Floating point extension.

	// Floating point loads/stores.
	Flw
	Fld
	Fsw
	Fsd

	// Floating point arithmetic (F/D).
	FaddS
	FaddD
	FsubS
	FsubD
	FmulS
	FmulD
	FdivS
	FdivD

	FmsubD
	FmsubS
	FnmsubD
	FnmsubS

	FnmaddD

	FsqrtS
	FsqrtD

	// Sign injection.
	FsgnjS
	FsgnjnS
	FsgnjxS
	FsgnjD
	FsgnjnD
	FsgnjxD

	// Min/max.
	FminS
	FmaxS
	FminD
	FmaxD

	// Comparisons.
	FeqS
	FltS
	FleS
	FeqD
	FltD
	FleD

	// Conversions.

	FcvtWS
	FcvtWuS
	FcvtLS
	FcvtLUS

	FcvtWD
	FcvtWuD
	FcvtLD
	FcvtLuD

	FcvtSW
	FcvtSWu
	FcvtSL
	FcvtSLu
	FcvtSD
	FcvtDS

	FcvtDW
	FcvtDWu
	FcvtDL
	FcvtDLu

	// Move / classify.

	FmvXW
	FmvXD
	FmvWX
	FmvDX

	FclassS
	FclassD

	// Zfa Extension for Additional Floating-Point Instructions
	FliS
	FliD
	FleqS
	FleqD
	FltqD

	// Floating-point Fused Multiply-Add
	FmaddS
	FmaddD

	// Zicond Extension (Conditional Integer Operations).
	CzeroEqz
	CzeroNez

	// Zbs Extension for Single-bit instructions.
	Bclr
	Bclri
	Bext
	Bexti
	Binv
	Binvi
	Bset
	Bseti

	// Zba & Zbb Bit-Manipulation Extensions and Zcb extensions.
	AddUw
	Orn
	Andn
	Clz
	Clzw
	Ctzw
	Cpopw
	Ctz
	Cpop
	Min
	Minu
	Max
	Maxu
	Rol
	Ror
	Rori
	Roriw
	Rev8
	SextB
	SextH
	Sh1add
	Sh2add
	Sh3add
	Sh1addUw
	Sh2addUw
	Sh3addUw
	Rolw
	Rorw
	Xnor

	// Pseudo instruction for the vector extension.
	Vpu

	// Debug pseudo instruction.
	Debug
)

// VpuOp defines vector instruction opcodes.
type VpuOp uint8

// Vector extension opcodes.
const (
	Vsetvli VpuOp = iota
	Vsetivli
	Vsetvl
	VandVx
	VorVx
	VrgatherVx
	VsllVx
	VmulVx
	VmaddVx
	VmaccVx
	VwmuluVx
	VwmaccuVx
	VaddVx
	VsubVx
	VrsubVx
	VaddVv
	VsubVv
	VmulVv
	VmulhVv
	VandnVv // Zvbb
	VminVv
	VmaxuVv
	VmaxVv
	VandVv
	VxorVv
	VorVv
	VrgatherVv
	Vrgatherei16Vv
	VmseqVv
	VmsneVv
	VmsltuVv
	VmsltVv
	VmsleuVv
	VssubuVv
	VsllVv
	VsrlVv
	VredsumVs
	VredandVs
	VredorVs
	VredxorVs
	VredmaxuVs
	VredmaxVs
	VmvXS
	VcpopM
	VfirstM
	VslideupVi
	VslidedownVi
	VmsbfM
	VmsifM
	ViotaM
	VidV
	VzextVf8
	VsextVf8
	VzextVf4
	VsextVf4
	VzextVf2
	VsextVf2
	VcpopV
	VcompressVm
	VmandnMm
	VmandMm
	VmorMm
	VmxorMm
	VmnandMm
	VmaddVv
	VmaccVv
	VwadduVv
	VwsubuVv
	VwadduWv
	VwaddWv
	VwsubuWv
	VwsubWv
	VwmulVv
	VmvVX
	VmseqVx
	VmsltuVx
	VsrlVx
	VsraVx
	VnsrlWx
	VfaddVv
	VfmvFS
	VfcvtFXuV
	VfcvtFXV
	VfwcvtFXV
	VfncvtFFW
	VfdivVv
	VfmulVv
	VfmaddVv
	VfnmsubVv
	VfmaccVv
	VfmvSF
	VfmergeVfm
	VfmvVF
	VmvSX
	VslidedownVx
	Vslide1downVx
	VmvVV
	VmergeVvm
	VmergeVim
	VmvVI
	Vle8V
	Vle16V
	Vle32V
	Vle64V
	Vlse8V
	Vlse16V
	Vlse32V
	Vlse64V
	Vl1re8V
	Vl1re16V
	Vl1re32V
	VlmV
	Vluxei32V
	Vluxei64V
	Vlnfre64V
	Vse8V
	Vse16V
	Vse32V
	Vse64V
	Vs1rV
	VsmV
	Vsuxei64V
	Vsse8V
	Vsse16V
	Vsse32V
	Vsse64V
	Vsoxei32V
	VrsubVi
	VandVi
	VorVi
	VxorVi
	VrgatherVi
	VaddVi
	VmseqVi
	VmsneVi
	VmsleuVi
	VmsleVi
	VmsgtuVi
	VmsgtVi
	VsllVi
	VmvnfrV
	VsrlVi
	VsraVi
	VnsrlWi
	VnsraWi
	VwsllVi // Zvbb
)

// OpInfo defines opcode information.
type OpInfo struct {
	Name  string
	Usage string
	Desc  string
}

// Operands provides information about RISC-V instructions.
var Operands = map[Op]OpInfo{
	Invalid: OpInfo{
		Name: "invalid",
	},
	Add: OpInfo{
		Name: "add",
		Desc: "Add",
	},
	Sub: OpInfo{
		Name: "sub",
	},
	Sll: OpInfo{
		Name: "sll",
	},
	Slt: OpInfo{
		Name: "slt",
	},
	Sltu: OpInfo{
		Name: "sltu",
	},
	Xor: OpInfo{
		Name: "xor",
	},
	Srl: OpInfo{
		Name: "srl",
	},
	Sra: OpInfo{
		Name: "sra",
	},
	Or: OpInfo{
		Name: "or",
		Desc: "OR",
	},
	And: OpInfo{
		Name: "and",
	},
	Addi: OpInfo{
		Name: "addi",
		Desc: "Add Immediate",
	},
	Slti: OpInfo{
		Name: "slti",
	},
	Sltiu: OpInfo{
		Name: "sltiu",
	},
	Xori: OpInfo{
		Name: "xori",
	},
	Ori: OpInfo{
		Name: "ori",
	},
	Andi: OpInfo{
		Name: "andi",
		Desc: "AND Immediate",
	},
	Slli: OpInfo{
		Name: "slli",
		Desc: "Shift Left Logical Immediate",
	},
	Srli: OpInfo{
		Name: "srli",
	},
	OrcB: OpInfo{
		Name: "orc.b",
	},
	Srai: OpInfo{
		Name: "srai",
	},
	Addw: OpInfo{
		Name: "addw",
	},
	Subw: OpInfo{
		Name: "subw",
	},
	Sllw: OpInfo{
		Name: "sllw",
	},
	Srlw: OpInfo{
		Name: "srlw",
	},
	Sraw: OpInfo{
		Name: "sraw",
	},
	Addiw: OpInfo{
		Name: "addiw",
		Desc: "Add Word Immediate",
	},
	Slliw: OpInfo{
		Name: "slliw",
	},
	SlliUW: OpInfo{
		Name: "slli.uw",
	},
	Srliw: OpInfo{
		Name: "srliw",
	},
	Sraiw: OpInfo{
		Name: "sraiw",
	},
	Mul: OpInfo{
		Name: "mul",
	},
	Mulh: OpInfo{
		Name: "mulh",
	},
	Mulhsu: OpInfo{
		Name: "mulhsu",
	},
	Mulhu: OpInfo{
		Name: "mulhu",
	},
	Div: OpInfo{
		Name: "div",
	},
	Divu: OpInfo{
		Name: "divu",
	},
	Rem: OpInfo{
		Name: "rem",
	},
	Remu: OpInfo{
		Name: "remu",
	},
	Mulw: OpInfo{
		Name: "mulw",
	},
	Divw: OpInfo{
		Name: "divw",
	},
	Divuw: OpInfo{
		Name: "divuw",
	},
	Remw: OpInfo{
		Name: "remw",
	},
	Remuw: OpInfo{
		Name: "remuw",
	},
	Lb: OpInfo{
		Name: "lb",
	},
	Lh: OpInfo{
		Name: "lh",
	},
	Lw: OpInfo{
		Name: "lw",
		Desc: "Load Word",
	},
	Ld: OpInfo{
		Name: "ld",
		Desc: "Load Doubleword",
	},
	Lbu: OpInfo{
		Name: "lbu",
		Desc: "Load Byte, Unsigned",
	},
	Lhu: OpInfo{
		Name: "lhu",
	},
	Lwu: OpInfo{
		Name: "lwu",
	},
	Sb: OpInfo{
		Name: "sb",
	},
	Sh: OpInfo{
		Name: "sh",
	},
	Sw: OpInfo{
		Name: "sw",
	},
	Sd: OpInfo{
		Name: "sd",
		Desc: "Store Doubleword",
	},
	Beq: OpInfo{
		Name: "beq",
		Desc: "Branch if Equal",
	},
	Bne: OpInfo{
		Name: "bne",
		Desc: "Branch if Not Equal",
	},
	Blt: OpInfo{
		Name: "blt",
		Desc: "Branch if Less Than",
	},
	Bge: OpInfo{
		Name: "bge",
	},
	Bltu: OpInfo{
		Name: "bltu",
	},
	Bgeu: OpInfo{
		Name: "bgeu",
		Desc: "Branch if Greater Than or Equal",
	},
	Jal: OpInfo{
		Name: "jal",
		Desc: "Jump and Link",
	},
	Jalr: OpInfo{
		Name: "jalr",
		Desc: "Jump and Link Register",
	},
	Lui: OpInfo{
		Name: "lui",
	},
	Auipc: OpInfo{
		Name: "auipc",
		Desc: "Add Upper Immediate to PC",
	},
	Ecall: OpInfo{
		Name: "ecall",
	},
	Ebreak: OpInfo{
		Name: "ebreak",
	},
	Csrrw: OpInfo{
		Name: "csrrw",
		Desc: "CSR Read and Write",
	},
	Csrrs: OpInfo{
		Name: "csrrs",
		Desc: "CSR Read and Set",
	},
	Csrrc: OpInfo{
		Name: "csrrc",
	},
	Csrrwi: OpInfo{
		Name: "csrrwi",
		Desc: "CSR Read and Write Immediate",
	},
	Csrrsi: OpInfo{
		Name: "csrrsi",
		Desc: "CSR Read and Set Immediate",
	},
	Csrrci: OpInfo{
		Name: "csrrci",
	},
	Mret: OpInfo{
		Name: "mret",
	},
	Sret: OpInfo{
		Name: "sret",
	},
	Wfi: OpInfo{
		Name: "wfi",
	},
	Fence: OpInfo{
		Name: "fence",
	},
	FenceI: OpInfo{
		Name: "fence.i",
	},
	SfenceVMA: OpInfo{
		Name: "sfence.vma",
	},
	CboInval: OpInfo{
		Name: "cbo.inval",
	},
	CboClean: OpInfo{
		Name: "cbo.clean",
	},
	CboFlush: OpInfo{
		Name: "cbo.flush",
	},
	CboZero: OpInfo{
		Name: "cbo.zero",
	},
	PrefetchI: OpInfo{
		Name: "prefetch.i",
	},
	PrefetchR: OpInfo{
		Name: "prefetch.r",
	},
	PrefetchW: OpInfo{
		Name: "prefetch.w",
	},
	LrW: OpInfo{
		Name: "lr.w",
	},
	ScW: OpInfo{
		Name: "sc.w",
	},
	AmoaddW: OpInfo{
		Name: "amoadd.w",
	},
	AmoswapW: OpInfo{
		Name: "amoswap.w",
	},
	AmoxorW: OpInfo{
		Name: "amoxor.w",
	},
	AmoandW: OpInfo{
		Name: "amoand.w",
	},
	AmoorW: OpInfo{
		Name: "amoor.w",
	},
	AmominW: OpInfo{
		Name: "amomin.w",
	},
	AmomaxW: OpInfo{
		Name: "amomax.w",
	},
	AmominuW: OpInfo{
		Name: "amominu.w",
	},
	AmomaxuW: OpInfo{
		Name: "amomaxu.w",
	},
	LrD: OpInfo{
		Name: "lr.d",
	},
	ScD: OpInfo{
		Name: "sc.d",
	},
	AmoaddD: OpInfo{
		Name: "amoadd.d",
	},
	AmoswapD: OpInfo{
		Name: "amoswap.d",
	},
	AmoxorD: OpInfo{
		Name: "amoxor.d",
	},
	AmoandD: OpInfo{
		Name: "amoand.d",
	},
	AmoorD: OpInfo{
		Name: "amoor.d",
	},
	AmominD: OpInfo{
		Name: "amomin.d",
	},
	AmomaxD: OpInfo{
		Name: "amomax.d",
	},
	AmominuD: OpInfo{
		Name: "amominu.d",
	},
	AmomaxuD: OpInfo{
		Name: "amomaxu.d",
	},
	Flw: OpInfo{
		Name: "flw",
	},
	Fld: OpInfo{
		Name: "fld",
	},
	Fsw: OpInfo{
		Name: "fsw",
	},
	Fsd: OpInfo{
		Name: "fsd",
	},
	FaddS: OpInfo{
		Name: "fadd.s",
	},
	FaddD: OpInfo{
		Name: "fadd.d",
	},
	FsubS: OpInfo{
		Name: "fsub.s",
	},
	FsubD: OpInfo{
		Name: "fsub.d",
	},
	FmulS: OpInfo{
		Name: "fmul.s",
	},
	FmulD: OpInfo{
		Name: "fmul.d",
	},
	FdivS: OpInfo{
		Name: "fdiv.s",
	},
	FdivD: OpInfo{
		Name: "fdiv.d",
	},
	FmsubD: OpInfo{
		Name: "fmsub.d",
	},
	FmsubS: OpInfo{
		Name: "fmsub.s",
	},
	FnmsubD: OpInfo{
		Name: "fnmsub.d",
	},
	FnmsubS: OpInfo{
		Name: "fnmsub.s",
	},
	FnmaddD: OpInfo{
		Name: "fnmadd.d",
	},
	FsqrtS: OpInfo{
		Name: "fsqrt.s",
	},
	FsqrtD: OpInfo{
		Name: "fsqrt.d",
	},
	FsgnjS: OpInfo{
		Name: "fsgnj.s",
	},
	FsgnjnS: OpInfo{
		Name: "fsgnjn.s",
	},
	FsgnjxS: OpInfo{
		Name: "fsgnjx.s",
	},
	FsgnjD: OpInfo{
		Name: "fsgnj.d",
	},
	FsgnjnD: OpInfo{
		Name: "fsgnjn.d",
	},
	FsgnjxD: OpInfo{
		Name: "fsgnjx.d",
	},
	FminS: OpInfo{
		Name: "fmin.s",
	},
	FmaxS: OpInfo{
		Name: "fmax.s",
	},
	FminD: OpInfo{
		Name: "fmin.d",
	},
	FmaxD: OpInfo{
		Name: "fmax.d",
	},
	FeqS: OpInfo{
		Name: "feq.s",
	},
	FltS: OpInfo{
		Name: "flt.s",
	},
	FleS: OpInfo{
		Name: "fle.s",
	},
	FeqD: OpInfo{
		Name: "feq.d",
	},
	FltD: OpInfo{
		Name: "flt.d",
	},
	FleD: OpInfo{
		Name: "fle.d",
	},
	FcvtWS: OpInfo{
		Name: "fcvt.w.s",
	},
	FcvtWuS: OpInfo{
		Name: "fcvt.wu.s",
	},
	FcvtLS: OpInfo{
		Name: "fcvt.l.s",
	},
	FcvtLUS: OpInfo{
		Name: "fcvt.lu.s",
	},
	FcvtWD: OpInfo{
		Name: "fcvt.w.d",
	},
	FcvtWuD: OpInfo{
		Name: "fcvt.wu.d",
	},
	FcvtLD: OpInfo{
		Name: "fcvt.l.d",
	},
	FcvtLuD: OpInfo{
		Name: "fcvt.lu.d",
	},
	FcvtSW: OpInfo{
		Name: "fcvt.s.w",
	},
	FcvtSWu: OpInfo{
		Name: "fcvt.s.wu",
	},
	FcvtSL: OpInfo{
		Name: "fcvt.s.l",
	},
	FcvtSLu: OpInfo{
		Name: "fcvt.s.lu",
	},
	FcvtSD: OpInfo{
		Name: "fcvt.s.d",
	},
	FcvtDS: OpInfo{
		Name: "fcvt.d.s",
	},
	FcvtDW: OpInfo{
		Name: "fcvt.d.w",
	},
	FcvtDWu: OpInfo{
		Name: "fcvt.d.wu",
	},
	FcvtDL: OpInfo{
		Name: "fcvt.d.l",
	},
	FcvtDLu: OpInfo{
		Name: "fcvt.d.lu",
	},
	FmvXW: OpInfo{
		Name: "fmv.x.w",
	},
	FmvXD: OpInfo{
		Name: "fmv.x.d",
	},
	FmvWX: OpInfo{
		Name: "fmv.w.x",
	},
	FmvDX: OpInfo{
		Name: "fmv.d.x",
	},
	FclassS: OpInfo{
		Name: "fclass.s",
	},
	FclassD: OpInfo{
		Name: "fclass.d",
	},
	FliS: OpInfo{
		Name: "fli.s",
	},
	FliD: OpInfo{
		Name: "fli.d",
	},
	FleqS: OpInfo{
		Name: "fleq.s",
	},
	FleqD: OpInfo{
		Name: "fleq.d",
	},
	FltqD: OpInfo{
		Name: "fltq.d",
	},
	FmaddS: OpInfo{
		Name: "fmadd.s",
	},
	FmaddD: OpInfo{
		Name: "fmadd.d",
	},

	CzeroEqz: OpInfo{
		Name: "czero.eqz",
	},
	CzeroNez: OpInfo{
		Name: "czero.nez",
	},

	Bclr: OpInfo{
		Name: "bclr",
	},
	Bclri: OpInfo{
		Name: "bclri",
	},
	Bext: OpInfo{
		Name: "bext",
	},
	Bexti: OpInfo{
		Name: "bexti",
	},
	Binv: OpInfo{
		Name: "binv",
	},
	Binvi: OpInfo{
		Name: "binvi",
	},
	Bset: OpInfo{
		Name: "bset",
	},
	Bseti: OpInfo{
		Name: "bseti",
	},

	AddUw: OpInfo{
		Name: "add.uw",
	},
	Orn: OpInfo{
		Name: "orn",
	},
	Andn: OpInfo{
		Name: "andn",
	},
	Clz: OpInfo{
		Name: "clz",
	},
	Clzw: OpInfo{
		Name: "clzw",
	},
	Ctzw: OpInfo{
		Name: "ctzw",
	},
	Cpopw: OpInfo{
		Name: "cpopw",
	},
	Ctz: OpInfo{
		Name: "ctz",
	},
	Cpop: OpInfo{
		Name: "cpop",
	},
	Min: OpInfo{
		Name: "min",
	},
	Minu: OpInfo{
		Name: "minu",
	},
	Max: OpInfo{
		Name: "max",
	},
	Maxu: OpInfo{
		Name: "maxu",
	},
	Rol: OpInfo{
		Name: "rol",
	},
	Ror: OpInfo{
		Name: "ror",
	},
	Rori: OpInfo{
		Name: "rori",
	},
	Roriw: OpInfo{
		Name: "roriw",
	},
	Rev8: OpInfo{
		Name: "rev8",
	},
	SextB: OpInfo{
		Name: "sext.b",
	},
	SextH: OpInfo{
		Name: "sext.h",
	},
	Sh1add: OpInfo{
		Name: "sh1add",
	},
	Sh2add: OpInfo{
		Name: "sh2add",
	},
	Sh3add: OpInfo{
		Name: "sh3add",
	},
	Sh1addUw: OpInfo{
		Name: "sh1add.uw",
	},
	Sh2addUw: OpInfo{
		Name: "sh2add.uw",
	},
	Sh3addUw: OpInfo{
		Name: "sh3add.uw",
	},
	Rolw: OpInfo{
		Name: "rolw",
	},
	Rorw: OpInfo{
		Name: "rorw",
	},
	Xnor: OpInfo{
		Name: "xnor",
	},
	Vpu: OpInfo{
		Name: "vpu",
		Desc: `Pseudo instruction encoding "V" vector extension instructions`,
	},
	Debug: OpInfo{
		Name: "debug",
		Desc: "Debug pseudo instruction",
	},
}

// VpuOperands provide information about vector instructions.
var VpuOperands = map[VpuOp]OpInfo{
	Vsetvli: OpInfo{
		Name: "vsetvli",
	},
	Vsetivli: OpInfo{
		Name: "vsetivli",
	},
	Vsetvl: OpInfo{
		Name: "vsetvl",
	},
	VandVx: OpInfo{
		Name: "vand.vx",
	},
	VorVx: OpInfo{
		Name: "vor.vx",
	},
	VrgatherVx: OpInfo{
		Name: "vrgather.vx",
	},
	VsllVx: OpInfo{
		Name: "vsll.vx",
	},
	VmulVx: OpInfo{
		Name: "vmul.vx",
	},
	VmaddVx: OpInfo{
		Name: "vmadd.vx",
	},
	VmaccVx: OpInfo{
		Name: "vmacc.vx",
	},
	VwmuluVx: OpInfo{
		Name: "vwmulu.vx",
	},
	VwmaccuVx: OpInfo{
		Name: "vwmaccu.vx",
	},
	VaddVx: OpInfo{
		Name: "vadd.vx",
	},
	VsubVx: OpInfo{
		Name: "vsub.vx",
	},
	VrsubVx: OpInfo{
		Name: "vrsub.vx",
	},
	VaddVv: OpInfo{
		Name: "vadd.vv",
	},
	VsubVv: OpInfo{
		Name: "vsub.vv",
	},
	VmulVv: OpInfo{
		Name: "vmul.vv",
	},
	VmulhVv: OpInfo{
		Name: "vmulh.vv",
	},
	VandnVv: OpInfo{
		Name: "vandn.vv",
	},
	VminVv: OpInfo{
		Name: "vmin.vv",
	},
	VmaxuVv: OpInfo{
		Name: "vmaxu.vv",
	},
	VmaxVv: OpInfo{
		Name: "vmax.vv",
	},
	VandVv: OpInfo{
		Name: "vand.vv",
	},
	VxorVv: OpInfo{
		Name: "vxor.vv",
	},
	VorVv: OpInfo{
		Name: "vor.vv",
	},
	VrgatherVv: OpInfo{
		Name: "vrgather.vv",
	},
	Vrgatherei16Vv: OpInfo{
		Name: "vrgatherei16.vv",
	},
	VmseqVv: OpInfo{
		Name: "vmseq.vv",
	},
	VmsneVv: OpInfo{
		Name: "vmsne.vv",
	},
	VmsltuVv: OpInfo{
		Name: "vmsltu.vv",
	},
	VmsltVv: OpInfo{
		Name: "vmslt.vv",
	},
	VmsleuVv: OpInfo{
		Name: "vmsleu.vv",
	},
	VssubuVv: OpInfo{
		Name: "vssubu.vv",
	},
	VsllVv: OpInfo{
		Name: "vsll.vv",
	},
	VsrlVv: OpInfo{
		Name: "vsrl.vv",
	},
	VredsumVs: OpInfo{
		Name: "vredsum.vs",
	},
	VredandVs: OpInfo{
		Name: "vredand.vs",
	},
	VredorVs: OpInfo{
		Name: "vredor.vs",
	},
	VredxorVs: OpInfo{
		Name: "vredxor.vs",
	},
	VredmaxuVs: OpInfo{
		Name: "vredmaxu.vs",
	},
	VredmaxVs: OpInfo{
		Name: "vredmax.vs",
	},
	VmvXS: OpInfo{
		Name: "vmv.x.s",
	},
	VcpopM: OpInfo{
		Name: "vcpop.m",
	},
	VfirstM: OpInfo{
		Name: "vfirst.m",
	},
	VslideupVi: OpInfo{
		Name: "vslideup.vi",
	},
	VslidedownVi: OpInfo{
		Name: "vslidedown.vi",
	},
	VmsbfM: OpInfo{
		Name: "vmsbf.m",
	},
	VmsifM: OpInfo{
		Name: "vmsif.m",
	},
	ViotaM: OpInfo{
		Name: "viota.m",
	},
	VidV: OpInfo{
		Name: "vid.v",
	},
	VzextVf8: OpInfo{
		Name: "vzext.vf8",
	},
	VsextVf8: OpInfo{
		Name: "vsext.vf8",
	},
	VzextVf4: OpInfo{
		Name: "vzext.vf4",
	},
	VsextVf4: OpInfo{
		Name: "vsext.vf4",
	},
	VzextVf2: OpInfo{
		Name: "vzext.vf2",
	},
	VsextVf2: OpInfo{
		Name: "vsext.vf2",
	},
	VcpopV: OpInfo{
		Name: "vcpop.v",
	},
	VcompressVm: OpInfo{
		Name: "vcompress.vm",
	},
	VmandnMm: OpInfo{
		Name: "vmandn.mm",
	},
	VmandMm: OpInfo{
		Name: "vmand.mm",
	},
	VmorMm: OpInfo{
		Name: "vmor.mm",
	},
	VmxorMm: OpInfo{
		Name: "vmxor.mm",
	},
	VmnandMm: OpInfo{
		Name: "vmnand.mm",
	},
	VmaddVv: OpInfo{
		Name: "vmadd.vv",
	},
	VmaccVv: OpInfo{
		Name: "vmacc.vv",
	},
	VwadduVv: OpInfo{
		Name: "vwaddu.vv",
	},
	VwsubuVv: OpInfo{
		Name: "vwsubu.vv",
	},
	VwadduWv: OpInfo{
		Name: "vwaddu.wv",
	},
	VwaddWv: OpInfo{
		Name: "vwadd.wv",
	},
	VwsubuWv: OpInfo{
		Name: "vwsubu.wv",
	},
	VwsubWv: OpInfo{
		Name: "vwsub.wv",
	},
	VwmulVv: OpInfo{
		Name: "vwmul.vv",
	},
	VmvVX: OpInfo{
		Name: "vmv.v.x",
	},
	VmseqVx: OpInfo{
		Name: "vmseq.vx",
	},
	VmsltuVx: OpInfo{
		Name: "vmsltu.vx",
	},
	VsrlVx: OpInfo{
		Name: "vsrl.vx",
	},
	VsraVx: OpInfo{
		Name: "vsra.vx",
	},
	VnsrlWx: OpInfo{
		Name: "vnsrl.wx",
	},
	VfaddVv: OpInfo{
		Name: "vfadd.vv",
	},
	VfmvFS: OpInfo{
		Name: "vfmv.f.s",
	},
	VfcvtFXuV: OpInfo{
		Name: "vfcvt.f.xu.v",
	},
	VfcvtFXV: OpInfo{
		Name: "vfcvt.f.x.v",
	},
	VfwcvtFXV: OpInfo{
		Name: "vfwcvt.f.x.v",
	},
	VfncvtFFW: OpInfo{
		Name: "vfncvt.f.f.w",
	},
	VfdivVv: OpInfo{
		Name: "vfmul.vv",
	},
	VfmulVv: OpInfo{
		Name: "vfmul.vv",
	},
	VfmaddVv: OpInfo{
		Name: "vfmadd.vv",
	},
	VfnmsubVv: OpInfo{
		Name: "vfnmsub.vv",
	},
	VfmaccVv: OpInfo{
		Name: "vfmacc.vv",
	},
	VfmvSF: OpInfo{
		Name: "vfmv.s.f",
	},
	VfmergeVfm: OpInfo{
		Name: "vfmerge.vfm",
	},
	VfmvVF: OpInfo{
		Name: "vfmv.v.f",
	},
	VmvSX: OpInfo{
		Name: "vmv.s.x",
	},
	VslidedownVx: OpInfo{
		Name: "vslidedown.vx",
	},
	Vslide1downVx: OpInfo{
		Name: "vslide1down.vx",
	},
	VmvVV: OpInfo{
		Name: "vmv.v.v",
	},
	VmergeVvm: OpInfo{
		Name: "vmerge.vvm",
	},
	VmergeVim: OpInfo{
		Name: "vmerge.vim",
	},
	VmvVI: OpInfo{
		Name: "vmv.v.i",
	},
	Vle8V: OpInfo{
		Name: "vle8.v",
	},
	Vle16V: OpInfo{
		Name: "vle16.v",
	},
	Vle32V: OpInfo{
		Name: "vle32.v",
	},
	Vle64V: OpInfo{
		Name: "vle64.v",
	},
	Vlse8V: OpInfo{
		Name: "vlse8.v",
	},
	Vlse16V: OpInfo{
		Name: "vlse16.v",
	},
	Vlse32V: OpInfo{
		Name: "vlse32.v",
	},
	Vlse64V: OpInfo{
		Name: "vlse64.v",
	},
	Vl1re8V: OpInfo{
		Name: "vl1re8.v",
	},
	Vl1re16V: OpInfo{
		Name: "vl1re16.v",
	},
	Vl1re32V: OpInfo{
		Name: "vl1re32.v",
	},
	VlmV: OpInfo{
		Name: "vlm.v",
	},
	Vluxei32V: OpInfo{
		Name: "vluxei32.v",
	},
	Vluxei64V: OpInfo{
		Name: "vluxei64.v",
	},
	Vlnfre64V: OpInfo{
		Name: "vlnfre64.v",
	},
	Vse8V: OpInfo{
		Name: "vse8.v",
	},
	Vse16V: OpInfo{
		Name: "vse16.v",
	},
	Vse32V: OpInfo{
		Name: "vse32.v",
	},
	Vse64V: OpInfo{
		Name: "vse64.v",
	},
	Vs1rV: OpInfo{
		Name: "vs1r.v",
	},
	VsmV: OpInfo{
		Name: "vsm.v",
	},
	Vsuxei64V: OpInfo{
		Name: "vsuxei64.v",
	},
	Vsse8V: OpInfo{
		Name: "vsse8.v",
	},
	Vsse16V: OpInfo{
		Name: "vsse16.v",
	},
	Vsse32V: OpInfo{
		Name: "vsse32.v",
	},
	Vsse64V: OpInfo{
		Name: "vsse64.v",
	},
	Vsoxei32V: OpInfo{
		Name: "vsoxei32.v",
	},
	VrsubVi: OpInfo{
		Name: "vrsub.vi",
	},
	VandVi: OpInfo{
		Name: "vand.vi",
	},
	VorVi: OpInfo{
		Name: "vor.vi",
	},
	VxorVi: OpInfo{
		Name: "vxor.vi",
	},
	VrgatherVi: OpInfo{
		Name: "vrgather.vi",
	},
	VaddVi: OpInfo{
		Name: "vadd.vi",
	},
	VmseqVi: OpInfo{
		Name: "vmseq.vi",
	},
	VmsneVi: OpInfo{
		Name: "vmsne.vi",
	},
	VmsleuVi: OpInfo{
		Name: "vmsleu.vi",
	},
	VmsleVi: OpInfo{
		Name: "vmsle.vi",
	},
	VmsgtuVi: OpInfo{
		Name: "vmsgtu.vi",
	},
	VmsgtVi: OpInfo{
		Name: "vmsgt.vi",
	},
	VsllVi: OpInfo{
		Name: "vsll.vi",
	},
	VmvnfrV: OpInfo{
		Name: "vmvnfr.v",
	},
	VsrlVi: OpInfo{
		Name: "vsrl.vi",
	},
	VsraVi: OpInfo{
		Name: "vsra.vi",
	},
	VnsrlWi: OpInfo{
		Name: "vnsrl.wi",
	},
	VnsraWi: OpInfo{
		Name: "vnsra.wi",
	},
	VwsllVi: OpInfo{
		Name: "vwsll.vi",
	},
}

const (
	maxOpNameLen = 15
)

func (op Op) String() string {
	info, ok := Operands[op]
	if ok {
		return info.Name
	}
	return fmt.Sprintf("{Op %d}", op)
}

func (op VpuOp) String() string {
	info, ok := VpuOperands[op]
	if ok {
		return info.Name
	}
	return fmt.Sprintf("{VpuOp %d}", op)
}

// Register defines RISC-V registers.
type Register uint8

// RISC-V registers.
const (
	Zero Register = iota
	Ra
	Sp
	Gp
	Tp
	T0
	T1
	T2
	S0
	S1
	A0
	A1
	A2
	A3
	A4
	A5
	A6
	A7
	S2
	S3
	S4
	S5
	S6
	S7
	S8
	S9
	S10
	S11
	T3
	T4
	T5
	T6
)

var registers = [32]string{
	"zero", // x0
	"ra",   // x1
	"sp",   // x2
	"gp",   // x3
	"tp",   // x4
	"t0",   // x5
	"t1",   // x6
	"t2",   // x7
	"s0",   // x8
	"s1",   // x9
	"a0",   // x10
	"a1",   // x11
	"a2",   // x12
	"a3",   // x13
	"a4",   // x14
	"a5",   // x15
	"a6",   // x16
	"a7",   // x17
	"s2",   // x18
	"s3",   // x19
	"s4",   // x20
	"s5",   // x21
	"s6",   // x22
	"s7",   // x23
	"s8",   // x24
	"s9",   // x25
	"s10",  // x26
	"s11",  // x27
	"t3",   // x28
	"t4",   // x29
	"t5",   // x30
	"t6",   // x31
}

func (r Register) String() string {
	if int(r) < len(registers) {
		return registers[r]
	}
	return fmt.Sprintf("x%d", r)
}

// Instr defines RISC-V instructions.
type Instr struct {
	Op  Op
	Rd  Register
	Rs1 Register
	Rs2 Register
	Imm int32
}

// VPU decodes the V extension instruction, flags, and imm from the
// instruction. The function panics if instr.Op is not Vpu.
func (instr Instr) VPU() (VpuOp, uint32, int32) {
	if instr.Op != Vpu {
		panic("not a vpu pseudo-instruction")
	}
	return VpuOp(instr.Imm & 0xff), uint32(instr.Imm >> 8 & 0b1111),
		instr.Imm >> 12
}

// SetVPU encodes the V extension instruction op and flags into the
// instruction. The instr.Imm must have been set before this call.
func (instr *Instr) SetVPU(op VpuOp, flags uint32) {
	instr.Imm <<= 12
	instr.Imm |= int32(flags) << 8
	instr.Imm |= int32(op)
	instr.Op = Vpu
}

func pad(op fmt.Stringer) string {
	name := op.String()
	for len(name)%8 != 0 {
		name += " "
	}
	return name
}

func (instr Instr) String() string {
	if instr.Op != Invalid {
		switch instr.Op {
		case Add, And, Div, Divu, Divw, Mul, Mulhu, Mulw, Or, Rem, Remw,
			Slt, Sll, Sllw, Sltu, Srl, Sub, Subw, Xor, AddUw, Maxu,
			CzeroEqz, CzeroNez:
			// GroupOP, GroupOP32
			return fmt.Sprintf("%v %v,%v,%v",
				pad(instr.Op), instr.Rd, instr.Rs1, instr.Rs2)

		case Addi, Addiw, Addw, Andi, Slli, Slliw, Slti, Sltiu, Srai, Sraiw,
			Srli, Srliw, Ori, Xori:
			// GroupOPIMM, GroupOPIMM32
			return fmt.Sprintf("%v %v,%v,%d",
				pad(instr.Op), instr.Rd, instr.Rs1, instr.Imm)

		case Auipc: // GroupAUIPC
			return fmt.Sprintf("%v %v,0x%x",
				pad(instr.Op), instr.Rd, uint32(instr.Imm)>>12)

		case Beq, Bge, Bgeu, Blt, Bltu, Bne: // GroupBRANCH
			return fmt.Sprintf("%v %v,%v,%d",
				pad(instr.Op), instr.Rs1, instr.Rs2, instr.Imm)

			// GroupSYSTEM
		case Ebreak, Ecall, Sret, Mret, Wfi:
			return pad(instr.Op)
		case SfenceVMA:
			return fmt.Sprintf("%v %v,%v", pad(instr.Op), instr.Rs1, instr.Rs2)

		case Jal: // GroupJAL
			return fmt.Sprintf("%v %d", pad(instr.Op), instr.Imm)

		case Jalr: // GroupJALR
			return fmt.Sprintf("%v %v,%d(%v)",
				pad(instr.Op), instr.Rd, instr.Imm, instr.Rs1)

		case Lb, Lbu, Ld, Lhu, Lw, Lwu: // GroupLOAD
			return fmt.Sprintf("%v %v,%d(%v)",
				pad(instr.Op), instr.Rd, instr.Imm, instr.Rs1)

		case Fld, Flw:
			return fmt.Sprintf("%v f%v,%d(%v)",
				pad(instr.Op), int(instr.Rd), instr.Imm, instr.Rs1)

		case Fsw:
			return fmt.Sprintf("%v f%v,%d(%v)",
				pad(instr.Op), int(instr.Rs2), instr.Imm, instr.Rs1)

		case FcvtDS:
			return fmt.Sprintf("%v f%v,f%v",
				pad(instr.Op), int(instr.Rd), int(instr.Rs1))

		case FmvXD:
			return fmt.Sprintf("%v %v,f%v",
				pad(instr.Op), instr.Rd, int(instr.Rs1))

		case Lui: // GroupLUI
			return fmt.Sprintf("%v %v,0x%x",
				pad(instr.Op), instr.Rd, uint32(instr.Imm)>>12)

		case Sb, Sd, Sh, Sw: // GroupSTORE
			return fmt.Sprintf("%v %v,%d(%v)",
				pad(instr.Op), instr.Rs2, instr.Imm, instr.Rs1)

			// GroupAMO
		case LrD, LrW:
			return fmt.Sprintf("%v %v(%v)",
				pad(instr.Op), instr.Rd, instr.Rs1)
		case AmoaddD, AmoaddW, AmoandD, AmoandW, AmoorD, AmoorW,
			AmoswapD, AmoswapW, ScD, ScW:
			return fmt.Sprintf("%v %v,%v(%v)",
				pad(instr.Op), instr.Rd, instr.Rs2, instr.Rs1)

			// GroupMISCMEM
		case Fence:
			return pad(instr.Op)

			// CSR mappings.
		case Csrrs, Csrrc, Csrrw:
			return fmt.Sprintf("%v %v,%v,%v",
				pad(instr.Op), instr.Rd, CSR(instr.Imm), instr.Rs1)
		case Csrrwi, Csrrsi, Csrrci:
			return fmt.Sprintf("%v %v,%b,%d",
				pad(instr.Op), instr.Rd, CSR(instr.Imm), uint32(instr.Rs1))

		case Vpu:
			return instr.StringVPU()

		case Debug:
			return fmt.Sprintf("%v %v,%v,%v,%v",
				pad(instr.Op), int(instr.Rd), int(instr.Rs1), int(instr.Rs2),
				instr.Imm)
		}
	}

	return instr.Op.String()
}

func (instr Instr) StringVPU() string {
	op, flags, imm := instr.VPU()

	nf := uint64(flags>>1&0b111) + 1

	switch op {
	// GroupOPV
	case Vsetvli:
		return fmt.Sprintf("%v %v,%v,%v",
			pad(op), instr.Rd, instr.Rs1, VType(imm))
	case Vsetivli:
		return fmt.Sprintf("%v %v,%v,%v",
			pad(op), instr.Rd, uint32(instr.Rs1), VType(imm))
	case Vsetvl:
		return fmt.Sprintf("%v %v,%v,%v",
			pad(op), instr.Rd, instr.Rs1, VType(instr.Rs2))

	case VmvVX:
		result := fmt.Sprintf("%v v%v,%v", pad(op), int(instr.Rd), instr.Rs1)
		if imm == 0 {
			result += fmt.Sprintf(",v%d.t", int(instr.Rs2))
		}
		return result

	case VmvVV:
		return fmt.Sprintf("%v v%v,%v", pad(op), int(instr.Rd), int(instr.Rs1))

	case VmvVI:
		return fmt.Sprintf("%v v%v,%v", pad(op), int(instr.Rd), imm)

	case VmvnfrV:
		return fmt.Sprintf("vmv%vr.v v%v,v%v",
			nf, int(instr.Rd), int(instr.Rs2))

	case Vlnfre64V:
		return fmt.Sprintf("vl%vre64.v v%v,(%v)",
			nf, int(instr.Rd), instr.Rs1)

	case VzextVf4, VsllVi:
		return fmt.Sprintf("%v v%d,v%d", pad(op), instr.Rd, instr.Rs2)

		// Vector loads and stores.
	case Vle8V, Vle16V, Vle32V, Vle64V, Vse8V, Vse16V, Vse32V, Vse64V,
		Vlse8V, Vlse16V, Vlse32V, Vlse64V:
		return instr.vsString(op, nf, imm)
	}

	return op.String()
}

func (instr Instr) vsString(instrOp VpuOp, nf uint64, imm int32) string {
	var size, op, ff string

	if imm == 0b10000 {
		ff = "ff"
	}

	switch instrOp {
	case Vle8V:
		size = "8"
		op = "l"
	case Vle16V:
		size = "16"
		op = "l"
	case Vle32V:
		size = "32"
		op = "l"
	case Vle64V:
		size = "64"
		op = "l"
	case Vse8V:
		size = "8"
		op = "s"
	case Vse16V:
		size = "16"
		op = "s"
	case Vse32V:
		size = "32"
		op = "s"
	case Vse64V:
		size = "64"
		op = "s"
	case Vlse8V:
		size = "8"
		op = "ls"
	case Vlse16V:
		size = "16"
		op = "ls"
	case Vlse32V:
		size = "32"
		op = "ls"
	case Vlse64V:
		size = "64"
		op = "ls"
	default:
		panic(instr)
	}

	var seg string
	if nf > 1 {
		seg = fmt.Sprintf("seg%v", nf)
	}

	var idx string
	var idxReg string
	mop := instr.Imm >> 1
	switch mop {
	case 0b011:
		idx = "ux"
		size = "i" + size
		idxReg = fmt.Sprintf(",%v", instr.Rs2)
	case 0b111:
		idx = "ox"
		size = "i" + size
		idxReg = fmt.Sprintf(",%v", instr.Rs2)
	}

	opname := fmt.Sprintf("v%v%v%ve%v%v.v", op, idx, seg, size, ff)
	for len(opname) < maxOpNameLen {
		opname += " "
	}

	return fmt.Sprintf("%v v%v,(%v)%v",
		opname, int(instr.Rd), instr.Rs1, idxReg)
}

func (instr *Instr) typeI(raw uint32) {
	instr.Imm = int32(raw) >> 20
}

func (instr *Instr) typeS(raw uint32) {
	sraw := int32(raw)

	instr.Imm = (sraw>>20)&^0b11111 | ((sraw >> 7) & 0b11111)
}

func (instr *Instr) typeB(raw uint32) {
	sraw := int32(raw)

	if false {
		fmt.Printf("raw   : %b\n", sraw)
		fmt.Printf(" 12   : %13b\n", (sraw>>19)&^0b01111_11111111)
		fmt.Printf(" 11   : %13b\n", (sraw&0b00000_10000000)<<4)
		fmt.Printf(" 10:5 : %13b\n", (sraw>>20)&0b00111_11100000)
		fmt.Printf(" 4:1  : %13b\n", (sraw>>7)&0b00000_00011110)
	}

	instr.Imm = (sraw>>19)&^0b01111_11111111 |
		(sraw&0b00000_10000000)<<4 |
		(sraw>>20)&0b00111_11100000 |
		(sraw>>7)&0b00000_00011110
}

func (instr *Instr) typeU(raw uint32) {
	instr.Imm = int32(raw &^ 0b1111_11111111)
}

func (instr *Instr) typeJ(raw uint32) {
	sraw := int32(raw)

	if false {
		fmt.Printf("raw   : %b\n", sraw)
		fmt.Printf(" 20   : %21b\n", (sraw>>11)&^0b1111_11111111_11111111)
		fmt.Printf(" 19:12: %21b\n", (sraw & 0b1111_11110000_00000000))
		fmt.Printf(" 11   : %21b\n", (sraw>>9)&0b1000_00000000)
		fmt.Printf(" 10:1 : %21b\n", (sraw>>20)&0b111_11111110)
	}

	instr.Imm = (sraw>>11)&^0b1111_11111111_11111111 |
		(sraw & 0b1111_11110000_00000000) |
		(sraw>>9)&0b1000_00000000 |
		(sraw>>20)&0b111_11111110
}

func (instr *Instr) op() string {
	return instr.Op.String()
}

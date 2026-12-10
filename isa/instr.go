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
	FnmaddS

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
	VmulhuVv
	VmulVv
	VmulhVv
	VandnVv // Zvbb
	VminuVv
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
	VmsleVv
	VssubuVv
	VsllVv
	VsrlVv
	VredsumVs
	VredandVs
	VredorVs
	VredxorVs
	VredminVs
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
	VnmsubVv
	VmaccVv
	VwadduVv
	VwsubuVv
	VwsubVv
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
	VfsubVv
	VfsgnjnVv
	VfmvFS
	VfcvtFXuV
	VfcvtFXV
	VfwcvtFXV
	VfncvtFFW
	VfncvtRtzXFW
	VfdivVv
	VfmulVv
	VfmaddVv
	VfnmsubVv
	VfmaccVv
	VfmvSF
	VfmergeVfm
	VfmvVF
	VmfneVf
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
	Vluxei8V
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

// Opcodes define the base instruction mnemonics.
var Opcodes = map[Op]string{
	Invalid:   "invalid",
	Add:       "add",
	Sub:       "sub",
	Sll:       "sll",
	Slt:       "slt",
	Sltu:      "sltu",
	Xor:       "xor",
	Srl:       "srl",
	Sra:       "sra",
	Or:        "or",
	And:       "and",
	Addi:      "addi",
	Slti:      "slti",
	Sltiu:     "sltiu",
	Xori:      "xori",
	Ori:       "ori",
	Andi:      "andi",
	Slli:      "slli",
	Srli:      "srli",
	OrcB:      "orc.b",
	Srai:      "srai",
	Addw:      "addw",
	Subw:      "subw",
	Sllw:      "sllw",
	Srlw:      "srlw",
	Sraw:      "sraw",
	Addiw:     "addiw",
	Slliw:     "slliw",
	SlliUW:    "slli.uw",
	Srliw:     "srliw",
	Sraiw:     "sraiw",
	Mul:       "mul",
	Mulh:      "mulh",
	Mulhsu:    "mulhsu",
	Mulhu:     "mulhu",
	Div:       "div",
	Divu:      "divu",
	Rem:       "rem",
	Remu:      "remu",
	Mulw:      "mulw",
	Divw:      "divw",
	Divuw:     "divuw",
	Remw:      "remw",
	Remuw:     "remuw",
	Lb:        "lb",
	Lh:        "lh",
	Lw:        "lw",
	Ld:        "ld",
	Lbu:       "lbu",
	Lhu:       "lhu",
	Lwu:       "lwu",
	Sb:        "sb",
	Sh:        "sh",
	Sw:        "sw",
	Sd:        "sd",
	Beq:       "beq",
	Bne:       "bne",
	Blt:       "blt",
	Bge:       "bge",
	Bltu:      "bltu",
	Bgeu:      "bgeu",
	Jal:       "jal",
	Jalr:      "jalr",
	Lui:       "lui",
	Auipc:     "auipc",
	Ecall:     "ecall",
	Ebreak:    "ebreak",
	Csrrw:     "csrrw",
	Csrrs:     "csrrs",
	Csrrc:     "csrrc",
	Csrrwi:    "csrrwi",
	Csrrsi:    "csrrsi",
	Csrrci:    "csrrci",
	Mret:      "mret",
	Sret:      "sret",
	Wfi:       "wfi",
	Fence:     "fence",
	FenceI:    "fence.i",
	SfenceVMA: "sfence.vma",
	CboInval:  "cbo.inval",
	CboClean:  "cbo.clean",
	CboFlush:  "cbo.flush",
	CboZero:   "cbo.zero",
	PrefetchI: "prefetch.i",
	PrefetchR: "prefetch.r",
	PrefetchW: "prefetch.w",
	LrW:       "lr.w",
	ScW:       "sc.w",
	AmoaddW:   "amoadd.w",
	AmoswapW:  "amoswap.w",
	AmoxorW:   "amoxor.w",
	AmoandW:   "amoand.w",
	AmoorW:    "amoor.w",
	AmominW:   "amomin.w",
	AmomaxW:   "amomax.w",
	AmominuW:  "amominu.w",
	AmomaxuW:  "amomaxu.w",
	LrD:       "lr.d",
	ScD:       "sc.d",
	AmoaddD:   "amoadd.d",
	AmoswapD:  "amoswap.d",
	AmoxorD:   "amoxor.d",
	AmoandD:   "amoand.d",
	AmoorD:    "amoor.d",
	AmominD:   "amomin.d",
	AmomaxD:   "amomax.d",
	AmominuD:  "amominu.d",
	AmomaxuD:  "amomaxu.d",
	Flw:       "flw",
	Fld:       "fld",
	Fsw:       "fsw",
	Fsd:       "fsd",
	FaddS:     "fadd.s",
	FaddD:     "fadd.d",
	FsubS:     "fsub.s",
	FsubD:     "fsub.d",
	FmulS:     "fmul.s",
	FmulD:     "fmul.d",
	FdivS:     "fdiv.s",
	FdivD:     "fdiv.d",
	FmsubD:    "fmsub.d",
	FmsubS:    "fmsub.s",
	FnmsubD:   "fnmsub.d",
	FnmsubS:   "fnmsub.s",
	FnmaddD:   "fnmadd.d",
	FnmaddS:   "fnmadd.s",
	FsqrtS:    "fsqrt.s",
	FsqrtD:    "fsqrt.d",
	FsgnjS:    "fsgnj.s",
	FsgnjnS:   "fsgnjn.s",
	FsgnjxS:   "fsgnjx.s",
	FsgnjD:    "fsgnj.d",
	FsgnjnD:   "fsgnjn.d",
	FsgnjxD:   "fsgnjx.d",
	FminS:     "fmin.s",
	FmaxS:     "fmax.s",
	FminD:     "fmin.d",
	FmaxD:     "fmax.d",
	FeqS:      "feq.s",
	FltS:      "flt.s",
	FleS:      "fle.s",
	FeqD:      "feq.d",
	FltD:      "flt.d",
	FleD:      "fle.d",
	FcvtWS:    "fcvt.w.s",
	FcvtWuS:   "fcvt.wu.s",
	FcvtLS:    "fcvt.l.s",
	FcvtLUS:   "fcvt.lu.s",
	FcvtWD:    "fcvt.w.d",
	FcvtWuD:   "fcvt.wu.d",
	FcvtLD:    "fcvt.l.d",
	FcvtLuD:   "fcvt.lu.d",
	FcvtSW:    "fcvt.s.w",
	FcvtSWu:   "fcvt.s.wu",
	FcvtSL:    "fcvt.s.l",
	FcvtSLu:   "fcvt.s.lu",
	FcvtSD:    "fcvt.s.d",
	FcvtDS:    "fcvt.d.s",
	FcvtDW:    "fcvt.d.w",
	FcvtDWu:   "fcvt.d.wu",
	FcvtDL:    "fcvt.d.l",
	FcvtDLu:   "fcvt.d.lu",
	FmvXW:     "fmv.x.w",
	FmvXD:     "fmv.x.d",
	FmvWX:     "fmv.w.x",
	FmvDX:     "fmv.d.x",
	FclassS:   "fclass.s",
	FclassD:   "fclass.d",
	FliS:      "fli.s",
	FliD:      "fli.d",
	FleqS:     "fleq.s",
	FleqD:     "fleq.d",
	FltqD:     "fltq.d",
	FmaddS:    "fmadd.s",
	FmaddD:    "fmadd.d",
	CzeroEqz:  "czero.eqz",
	CzeroNez:  "czero.nez",
	Bclr:      "bclr",
	Bclri:     "bclri",
	Bext:      "bext",
	Bexti:     "bexti",
	Binv:      "binv",
	Binvi:     "binvi",
	Bset:      "bset",
	Bseti:     "bseti",
	AddUw:     "add.uw",
	Orn:       "orn",
	Andn:      "andn",
	Clz:       "clz",
	Clzw:      "clzw",
	Ctzw:      "ctzw",
	Cpopw:     "cpopw",
	Ctz:       "ctz",
	Cpop:      "cpop",
	Min:       "min",
	Minu:      "minu",
	Max:       "max",
	Maxu:      "maxu",
	Rol:       "rol",
	Ror:       "ror",
	Rori:      "rori",
	Roriw:     "roriw",
	Rev8:      "rev8",
	SextB:     "sext.b",
	SextH:     "sext.h",
	Sh1add:    "sh1add",
	Sh2add:    "sh2add",
	Sh3add:    "sh3add",
	Sh1addUw:  "sh1add.uw",
	Sh2addUw:  "sh2add.uw",
	Sh3addUw:  "sh3add.uw",
	Rolw:      "rolw",
	Rorw:      "rorw",
	Xnor:      "xnor",
	Vpu:       "vpu",
	Debug:     "debug",
}

// OpcodeDescs describe base instructions.
var OpcodeDescs = map[Op]string{
	Add:    "Add",
	Or:     "OR",
	Addi:   "Add Immediate",
	Andi:   "AND Immediate",
	Slli:   "Shift Left Logical Immediate",
	Addiw:  "Add Word Immediate",
	Lw:     "Load Word",
	Ld:     "Load Doubleword",
	Lbu:    "Load Byte, Unsigned",
	Sd:     "Store Doubleword",
	Beq:    "Branch if Equal",
	Bne:    "Branch if Not Equal",
	Blt:    "Branch if Less Than",
	Bgeu:   "Branch if Greater Than or Equal",
	Jal:    "Jump and Link",
	Jalr:   "Jump and Link Register",
	Auipc:  "Add Upper Immediate to PC",
	Csrrw:  "CSR Read and Write",
	Csrrs:  "CSR Read and Set",
	Csrrwi: "CSR Read and Write Immediate",
	Csrrsi: "CSR Read and Set Immediate",
	Vpu:    `Pseudo instruction encoding "V" vector extension instructions`,
	Debug:  "Debug pseudo instruction",
}

// VpuOpcodes define the vector instruction mnemonics.
var VpuOpcodes = map[VpuOp]string{
	Vsetvli:        "vsetvli",
	Vsetivli:       "vsetivli",
	Vsetvl:         "vsetvl",
	VandVx:         "vand.vx",
	VorVx:          "vor.vx",
	VrgatherVx:     "vrgather.vx",
	VsllVx:         "vsll.vx",
	VmulVx:         "vmul.vx",
	VmaddVx:        "vmadd.vx",
	VmaccVx:        "vmacc.vx",
	VwmuluVx:       "vwmulu.vx",
	VwmaccuVx:      "vwmaccu.vx",
	VaddVx:         "vadd.vx",
	VsubVx:         "vsub.vx",
	VrsubVx:        "vrsub.vx",
	VaddVv:         "vadd.vv",
	VsubVv:         "vsub.vv",
	VmulhuVv:       "vmulhu.vv",
	VmulVv:         "vmul.vv",
	VmulhVv:        "vmulh.vv",
	VandnVv:        "vandn.vv",
	VminuVv:        "vminu.vv",
	VminVv:         "vmin.vv",
	VmaxuVv:        "vmaxu.vv",
	VmaxVv:         "vmax.vv",
	VandVv:         "vand.vv",
	VxorVv:         "vxor.vv",
	VorVv:          "vor.vv",
	VrgatherVv:     "vrgather.vv",
	Vrgatherei16Vv: "vrgatherei16.vv",
	VmseqVv:        "vmseq.vv",
	VmsneVv:        "vmsne.vv",
	VmsltuVv:       "vmsltu.vv",
	VmsltVv:        "vmslt.vv",
	VmsleuVv:       "vmsleu.vv",
	VmsleVv:        "vmsle.vv",
	VssubuVv:       "vssubu.vv",
	VsllVv:         "vsll.vv",
	VsrlVv:         "vsrl.vv",
	VredsumVs:      "vredsum.vs",
	VredandVs:      "vredand.vs",
	VredorVs:       "vredor.vs",
	VredxorVs:      "vredxor.vs",
	VredminVs:      "vredmin.vs",
	VredmaxuVs:     "vredmaxu.vs",
	VredmaxVs:      "vredmax.vs",
	VmvXS:          "vmv.x.s",
	VcpopM:         "vcpop.m",
	VfirstM:        "vfirst.m",
	VslideupVi:     "vslideup.vi",
	VslidedownVi:   "vslidedown.vi",
	VmsbfM:         "vmsbf.m",
	VmsifM:         "vmsif.m",
	ViotaM:         "viota.m",
	VidV:           "vid.v",
	VzextVf8:       "vzext.vf8",
	VsextVf8:       "vsext.vf8",
	VzextVf4:       "vzext.vf4",
	VsextVf4:       "vsext.vf4",
	VzextVf2:       "vzext.vf2",
	VsextVf2:       "vsext.vf2",
	VcpopV:         "vcpop.v",
	VcompressVm:    "vcompress.vm",
	VmandnMm:       "vmandn.mm",
	VmandMm:        "vmand.mm",
	VmorMm:         "vmor.mm",
	VmxorMm:        "vmxor.mm",
	VmnandMm:       "vmnand.mm",
	VmaddVv:        "vmadd.vv",
	VnmsubVv:       "vnmsub.vv",
	VmaccVv:        "vmacc.vv",
	VwadduVv:       "vwaddu.vv",
	VwsubuVv:       "vwsubu.vv",
	VwsubVv:        "vwsub.vv",
	VwadduWv:       "vwaddu.wv",
	VwaddWv:        "vwadd.wv",
	VwsubuWv:       "vwsubu.wv",
	VwsubWv:        "vwsub.wv",
	VwmulVv:        "vwmul.vv",
	VmvVX:          "vmv.v.x",
	VmseqVx:        "vmseq.vx",
	VmsltuVx:       "vmsltu.vx",
	VsrlVx:         "vsrl.vx",
	VsraVx:         "vsra.vx",
	VnsrlWx:        "vnsrl.wx",
	VfaddVv:        "vfadd.vv",
	VfsubVv:        "vfsub.vv",
	VfsgnjnVv:      "vfsgnjn.vv",
	VfmvFS:         "vfmv.f.s",
	VfcvtFXuV:      "vfcvt.f.xu.v",
	VfcvtFXV:       "vfcvt.f.x.v",
	VfwcvtFXV:      "vfwcvt.f.x.v",
	VfncvtFFW:      "vfncvt.f.f.w",
	VfncvtRtzXFW:   "vfncvt.rtz.x.f.w",
	VfdivVv:        "vfmul.vv",
	VfmulVv:        "vfmul.vv",
	VfmaddVv:       "vfmadd.vv",
	VfnmsubVv:      "vfnmsub.vv",
	VfmaccVv:       "vfmacc.vv",
	VfmvSF:         "vfmv.s.f",
	VfmergeVfm:     "vfmerge.vfm",
	VfmvVF:         "vfmv.v.f",
	VmfneVf:        "vmfne.vf",
	VmvSX:          "vmv.s.x",
	VslidedownVx:   "vslidedown.vx",
	Vslide1downVx:  "vslide1down.vx",
	VmvVV:          "vmv.v.v",
	VmergeVvm:      "vmerge.vvm",
	VmergeVim:      "vmerge.vim",
	VmvVI:          "vmv.v.i",
	Vle8V:          "vle8.v",
	Vle16V:         "vle16.v",
	Vle32V:         "vle32.v",
	Vle64V:         "vle64.v",
	Vlse8V:         "vlse8.v",
	Vlse16V:        "vlse16.v",
	Vlse32V:        "vlse32.v",
	Vlse64V:        "vlse64.v",
	Vl1re8V:        "vl1re8.v",
	Vl1re16V:       "vl1re16.v",
	Vl1re32V:       "vl1re32.v",
	VlmV:           "vlm.v",
	Vluxei8V:       "vluxei8.v",
	Vluxei32V:      "vluxei32.v",
	Vluxei64V:      "vluxei64.v",
	Vlnfre64V:      "vlnfre64.v",
	Vse8V:          "vse8.v",
	Vse16V:         "vse16.v",
	Vse32V:         "vse32.v",
	Vse64V:         "vse64.v",
	Vs1rV:          "vs1r.v",
	VsmV:           "vsm.v",
	Vsuxei64V:      "vsuxei64.v",
	Vsse8V:         "vsse8.v",
	Vsse16V:        "vsse16.v",
	Vsse32V:        "vsse32.v",
	Vsse64V:        "vsse64.v",
	Vsoxei32V:      "vsoxei32.v",
	VrsubVi:        "vrsub.vi",
	VandVi:         "vand.vi",
	VorVi:          "vor.vi",
	VxorVi:         "vxor.vi",
	VrgatherVi:     "vrgather.vi",
	VaddVi:         "vadd.vi",
	VmseqVi:        "vmseq.vi",
	VmsneVi:        "vmsne.vi",
	VmsleuVi:       "vmsleu.vi",
	VmsleVi:        "vmsle.vi",
	VmsgtuVi:       "vmsgtu.vi",
	VmsgtVi:        "vmsgt.vi",
	VsllVi:         "vsll.vi",
	VmvnfrV:        "vmvnfr.v",
	VsrlVi:         "vsrl.vi",
	VsraVi:         "vsra.vi",
	VnsrlWi:        "vnsrl.wi",
	VnsraWi:        "vnsra.wi",
	VwsllVi:        "vwsll.vi",
}

const (
	maxOpNameLen = 16
)

func (op Op) String() string {
	name, ok := Opcodes[op]
	if ok {
		return name
	}
	return fmt.Sprintf("{Op %d}", op)
}

func (op VpuOp) String() string {
	name, ok := VpuOpcodes[op]
	if ok {
		return name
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

// StringVPU returns a string representation of the VPU instruction
// instr.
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

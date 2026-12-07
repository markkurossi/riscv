//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package isa implements the RISC-V Instruction Set Architecture
// (ISA).
package isa

//lint:file-ignore ST1003 to match CSR naming convention.

import (
	"fmt"
	"strings"
)

// Processor extension flags.
const (
	MisaA uint64 = 1 << iota // Atomic extension
	MisaB                    // B extension
	MisaC                    // Compressed extension
	MisaD                    // Double-precision floating-point extension
	MisaE                    // RV32E/64E base ISA
	MisaF                    // Single-precision floating-point extension
	MisaG                    // Reserved
	MisaH                    // Hypervisor extension
	MisaI                    // RV32I/64I base ISA
	MisaJ                    // Reserved
	MisaK                    // Reserved
	MisaL                    // Reserved
	MisaM                    // Integer Multiply/Divide extension
	MisaN                    // Reserved for User-Level Interrupts extension
	MisaO                    // Reserved
	MisaP                    // Tentatively reserved for Packed-SIMD extension
	MisaQ                    // Quad-precision floating-point extension
	MisaR                    // Reserved
	MisaS                    // Supervisor mode implemented
	MisaT                    // Reserved
	MisaU                    // User mode implemented
	MisaV                    // Vector extension
	MisaW                    // Reserved
	MisaX                    // Non-standard extensions present
	MisaY                    // Reserved
	MisaZ                    // Reserved

	MisaMXL uint64 = 2 << 62
)

// PrivilegeMode defines the CPU privilege modes.
type PrivilegeMode uint8

// Privilege modes.
const (
	ModeU PrivilegeMode = iota
	ModeS
	ModeH
	ModeM
)

var modes = map[PrivilegeMode]string{
	ModeU: "U",
	ModeS: "S",
	ModeH: "H",
	ModeM: "M",
}

func (m PrivilegeMode) String() string {
	name, ok := modes[m]
	if ok {
		return name
	}
	return fmt.Sprintf("{PrivilegeMode %d}", int(m))
}

// Mstatus implements the machine status register.
type Mstatus uint64

// WPRI = Reserved Writes Preserve, Reads Ignore
const (
	MsWPRI_0     = 0
	MsSIE        = 1
	MsWPRI_2     = 2
	MsMIE        = 3
	MsWPRI_4     = 4
	MsSPIE       = 5
	MsUBE        = 6
	MsMPIE       = 7
	MsSPP        = 8
	MsVS         = 9
	MsMPP        = 11
	MsFS         = 13
	MsXS         = 15
	MsMPRV       = 17
	MsSUM        = 18
	MsMXR        = 19
	MsTVM        = 20
	MsTW         = 21
	MsTSR        = 22
	MsSPELP      = 23
	MsSDT        = 24
	MsWPRI_25_31 = 25
	MsUXL        = 32
	MsSXL        = 34
	MsSBE        = 36
	MsMBE        = 37
	MsGVA        = 38
	MsMPV        = 39
	MsWPRI_40    = 40
	MsMPELP      = 41
	MsMDT        = 42
	MsWPRI_43_62 = 43
	MsSD         = 63
)

const (
	// SstatusMask defines the Sstatus bits that are stored in the
	// Mstatus.
	SstatusMask = Mstatus(0) |
		Mstatus(1)<<MsSIE |
		Mstatus(1)<<MsSPIE |
		Mstatus(1)<<MsUBE |
		Mstatus(1)<<MsSPP |
		Mstatus(3)<<MsVS |
		Mstatus(3)<<MsFS |
		Mstatus(3)<<MsXS |
		Mstatus(1)<<MsSUM |
		Mstatus(1)<<MsMXR |
		Mstatus(1)<<MsSPELP |
		Mstatus(1)<<MsSDT |
		Mstatus(3)<<MsUXL |
		Mstatus(1)<<MsSD

	// MConstMask defines the constant values in the Mstatus CSR.
	MConstMask = Mstatus(0) |
		Mstatus(3)<<MsUXL
)

// SIE returns the global supervisor interrupt enable flag.
func (m Mstatus) SIE() bool {
	return m&(1<<MsSIE) != 0
}

// SetSIE sets the global supervisor interrupt enable flag.
func (m *Mstatus) SetSIE(v bool) {
	if v {
		*m |= 1 << MsSIE
	} else {
		*m &^= 1 << MsSIE
	}
}

// MIE returns the global machine interrupt enable flag.
func (m Mstatus) MIE() bool {
	return m&(1<<MsMIE) != 0
}

// SetMIE sets the global machine interrupt enable flag.
func (m *Mstatus) SetMIE(v bool) {
	if v {
		*m |= 1 << MsMIE
	} else {
		*m &^= 1 << MsMIE
	}
}

// SPIE returns the saved global supervisor interrupt enable flag.
func (m Mstatus) SPIE() bool {
	return m&(1<<MsSPIE) != 0
}

// SetSPIE sets the saved global supervisor interrupt enable flag.
func (m *Mstatus) SetSPIE(v bool) {
	if v {
		*m |= 1 << MsSPIE
	} else {
		*m &^= 1 << MsSPIE
	}
}

// MPIE returns the saved global machine interrupt enable flag.
func (m Mstatus) MPIE() bool {
	return m&(1<<MsMPIE) != 0
}

// SetMPIE sets the saved global machine interrupt enable flag.
func (m *Mstatus) SetMPIE(v bool) {
	if v {
		*m |= 1 << MsMPIE
	} else {
		*m &^= 1 << MsMPIE
	}
}

// SPP returns the saved supervisor privilege mode.
func (m Mstatus) SPP() PrivilegeMode {
	return PrivilegeMode(m >> MsSPP & 0b1)
}

// SetSPP sets the saved supervisor privilege mode.
func (m *Mstatus) SetSPP(mode PrivilegeMode) {
	if mode > ModeS {
		panic("SetSPP: invalid mode")
	}
	*m &^= 1 << MsSPP
	*m |= Mstatus(mode&0b1) << MsSPP
}

// TSR returns the TSR (Trap Supervisor Return) flag.
func (m Mstatus) TSR() bool {
	return m&(1<<MsTSR) != 0
}

// RegStatus defines the register status. This is used floating point
// and vector extensions.
type RegStatus uint8

// Register statuses.
const (
	RegOff = iota
	RegInitial
	RegClean
	RegDirty
)

var regStatuses = map[RegStatus]string{
	RegOff:     "off",
	RegInitial: "initial",
	RegClean:   "clean",
	RegDirty:   "dirty",
}

func (s RegStatus) String() string {
	name, ok := regStatuses[s]
	if ok {
		return name
	}
	return fmt.Sprintf("{RegStatus %d}", s)
}

// VS returns the vector extension state.
func (m Mstatus) VS() RegStatus {
	return RegStatus(m >> MsVS & 0b11)
}

// SetVS sets the vector extension state.
func (m *Mstatus) SetVS(s RegStatus) {
	*m &^= 0b11 << MsVS
	*m |= Mstatus(s&0b11) << MsVS
}

// MPP returns the saved machine privilege mode.
func (m Mstatus) MPP() PrivilegeMode {
	return PrivilegeMode(m >> MsMPP & 0b11)
}

// SetMPP sets the saved machine privilege mode.
func (m *Mstatus) SetMPP(mode PrivilegeMode) {
	*m &^= 0b11 << MsMPP
	*m |= Mstatus(mode&0b11) << MsMPP
}

// FS returns the floating point extension state.
func (m Mstatus) FS() RegStatus {
	return RegStatus(m >> MsFS & 0b11)
}

// SetFS sets the floating point extension state.
func (m *Mstatus) SetFS(s RegStatus) {
	*m &^= 0b11 << MsFS
	*m |= Mstatus(s&0b11) << MsFS
}

// MPRV returns the Modify PRiVilege flag.
func (m Mstatus) MPRV() bool {
	return m&(1<<MsMPRV) != 0
}

// SUM returns the permit Supervisor User Memory access flag.
func (m Mstatus) SUM() bool {
	return m&(1<<MsSUM) != 0
}

// SetSUM sets the permit Supervisor User Memory access flag.
func (m *Mstatus) SetSUM(v bool) {
	if v {
		*m |= 1 << MsSUM
	} else {
		*m &^= 1 << MsSUM
	}
}

// MXR returns the Make eXecutable Readable flag.
func (m Mstatus) MXR() bool {
	return m&(1<<MsMXR) != 0
}

// SetMXR sets the Make eXecutable Readable flag.
func (m *Mstatus) SetMXR(v bool) {
	if v {
		*m |= 1 << MsMXR
	} else {
		*m &^= 1 << MsMXR
	}
}

// TVM returns the Trap Virtual Memory flag.
func (m Mstatus) TVM() bool {
	return m&(1<<MsTVM) != 0
}

// SetTVM sets the Trap Virtual Memory flag.
func (m *Mstatus) SetTVM(v bool) {
	if v {
		*m |= 1 << MsTVM
	} else {
		*m &^= 1 << MsTVM
	}
}

// SD returns the combined dirty status flag.
func (m Mstatus) SD() bool {
	return m&(1<<MsSD) != 0
}

// SetSD sets the combined dirty status flag.
func (m *Mstatus) SetSD(v bool) {
	if v {
		*m |= 1 << MsSD
	} else {
		*m &^= 1 << MsSD
	}
}

func (m Mstatus) String() string {
	var parts = []string{
		fmt.Sprintf("SD=%v", m.SD()),
		fmt.Sprintf("MDT=%b", (m>>MsMDT)&0b1),
		fmt.Sprintf("MPELP=%b", (m>>MsMPELP)&0b1),
		fmt.Sprintf("MPV=%b", (m>>MsMPV)&0b1),
		fmt.Sprintf("GVA=%b", (m>>MsGVA)&0b1),
		fmt.Sprintf("MBE=%b", (m>>MsMBE)&0b1),
		fmt.Sprintf("SBE=%b", (m>>MsSBE)&0b1),
		fmt.Sprintf("SXL=%02b", (m>>MsSXL)&0b11),
		fmt.Sprintf("UXL=%02b", (m>>MsUXL)&0b11),
		fmt.Sprintf("SDT=%b", (m>>MsSDT)&0b1),
		fmt.Sprintf("SPELP=%b", (m>>MsSPELP)&0b1),
		fmt.Sprintf("TSR=%v", m.TSR()),
		fmt.Sprintf("TW=%b", (m>>MsTW)&0b1),
		fmt.Sprintf("TVM=%v", m.TVM()),
		fmt.Sprintf("MXR=%v", m.MXR()),
		fmt.Sprintf("SUM=%v", m.SUM()),
		fmt.Sprintf("MPRV=%b", (m>>MsMPRV)&0b1),
		fmt.Sprintf("XS=%02b", (m>>MsXS)&0b11),
		fmt.Sprintf("FS=%v", m.FS()),
		fmt.Sprintf("MPP=%v", m.MPP()),
		fmt.Sprintf("VS=%v", m.VS()),
		fmt.Sprintf("SPP=%v", m.SPP()),
		fmt.Sprintf("MPIE=%v", m.MPIE()),
		fmt.Sprintf("UBE=%b", (m>>MsUBE)&0b1),
		fmt.Sprintf("SPIE=%v", m.SPIE()),
		fmt.Sprintf("MIE=%v", m.MIE()),
		fmt.Sprintf("SIE=%v", m.SIE()),
	}

	return strings.Join(parts, ",")
}

var mstatusFields = []struct {
	name string
	bit  int
	size int
	t    byte
}{
	{"WPRI_0", MsWPRI_0, 1, 'b'},
	{"SIE", MsSIE, 1, 'b'},
	{"WPRI_2", MsWPRI_2, 1, 'b'},
	{"MIE", MsMIE, 1, 'b'},
	{"WPRI_4", MsWPRI_4, 1, 'b'},
	{"SPIE", MsSPIE, 1, 'b'},
	{"UBE", MsUBE, 1, 'b'},
	{"MPIE", MsMPIE, 1, 'b'},
	{"SPP", MsSPP, 1, 'b'},
	{"VS", MsVS, 2, 'r'},
	{"MPP", MsMPP, 2, 'b'},
	{"FS", MsFS, 2, 'b'},
	{"XS", MsXS, 2, 'b'},
	{"MPRV", MsMPRV, 1, 'b'},
	{"SUM", MsSUM, 1, 'b'},
	{"MXR", MsMXR, 1, 'b'},
	{"TVM", MsTVM, 1, 'b'},
	{"TW", MsTW, 1, 'b'},
	{"TSR", MsTSR, 1, 'b'},
	{"SPELP", MsSPELP, 1, 'b'},
	{"SDT", MsSDT, 1, 'b'},
	{"WPRI_25_31", MsWPRI_25_31, 7, 'b'},
	{"UXL", MsUXL, 2, 'b'},
	{"SXL", MsSXL, 2, 'b'},
	{"SBE", MsSBE, 1, 'b'},
	{"MBE", MsMBE, 1, 'b'},
	{"GVA", MsGVA, 1, 'b'},
	{"MPV", MsMPV, 1, 'b'},
	{"WPRI_40", MsWPRI_40, 1, 'b'},
	{"MPELP", MsMPELP, 1, 'b'},
	{"MDT", MsMDT, 1, 'b'},
	{"WPRI_43_62", MsWPRI_43_62, 20, 'b'},
	{"SD", MsSD, 1, 'b'},
}

// MaskedString prints the mstatus fields which have been changed
// according to mask. If the mstatus is changed from old to new,
// MaskedString(old^new) prints the values of those changed fields.
func (m Mstatus) MaskedString(mask uint64) string {
	var parts []string

	for _, s := range mstatusFields {
		var ones uint64 = 0xffffffffffffffff

		ones >>= (64 - s.size)
		ones <<= s.bit

		v := (mask & ones) >> s.bit

		if v == 0 {
			continue
		}

		var vs string
		switch s.t {
		case 'b':
			vs = fmt.Sprintf("%x", v)

		case 'r':
			vs = RegStatus(v).String()

		default:
			panic(fmt.Sprintf("unknown type %v", s.t))
		}
		parts = append([]string{fmt.Sprintf("%s=%s", s.name, vs)}, parts...)
	}

	return strings.Join(parts, ",")
}

// VType implements the vector type register.
type VType uint64

// VLMUL returns the group multiplier (LMUL).
func (vt VType) VLMUL() float32 {
	switch vt & 0b111 {
	case 0b000:
		return 1.0
	case 0b001:
		return 2.0
	case 0b010:
		return 4.0
	case 0b011:
		return 8.0
	case 0b111:
		return 0.5
	case 0b110:
		return 0.25
	case 0b101:
		return 0.125
	default:
		return 1.0
	}
}

// SEW defines the VPU's Selected Element Width (SEW).
type SEW uint8

// SEW values.
const (
	E8 SEW = 8 << iota
	E16
	E32
	E64
)

func (sew SEW) String() string {
	return fmt.Sprintf("e%d", sew)
}

// Len returns the SEW lenth in bytes.
func (sew SEW) Len() uint64 {
	return uint64(sew) / 8
}

// VSEW returns the selected element width (SEW).
func (vt VType) VSEW() SEW {
	return SEW(8 << ((vt >> 3) & 0b111))
}

// VTA returns the vector tail agnostic (VTA) flag.
func (vt VType) VTA() bool {
	return vt&(1<<6) != 0
}

// VMA returns the vector mask agnostic (VMA) flag.
func (vt VType) VMA() bool {
	return vt&(1<<7) != 0
}

// AltFmt returns the alternate format (altfmt) flag.
func (vt VType) AltFmt() bool {
	return vt&(1<<8) != 0
}

func (vt VType) String() string {
	result := vt.VSEW().String()

	var lmul string
	switch vt & 0b111 {
	case 0b000:
		lmul = "m1"
	case 0b001:
		lmul = "m2"
	case 0b010:
		lmul = "m4"
	case 0b011:
		lmul = "m8"
	case 0b111:
		lmul = "mf2"
	case 0b110:
		lmul = "mf4"
	case 0b101:
		lmul = "mf8"
	default:
		lmul = "reserved"
	}
	result += "," + lmul

	if vt&(1<<6) != 0 {
		result += ",ta"
	}
	if vt&(1<<7) != 0 {
		result += ",ma"
	}

	return result
}

// CSR defines the Control and Status Register.
type CSR int

func (csr CSR) String() string {
	return csrName(int(csr))
}

// ReadWrite returns the CSR read/write status.
func (csr CSR) ReadWrite() bool {
	return csr>>10&0b11 != 0b11
}

// ReadOnly returns the CSR read-only status.
func (csr CSR) ReadOnly() bool {
	return csr>>10&0b11 == 0b11
}

// Privilege returns the CSR's privilege mode.
func (csr CSR) Privilege() PrivilegeMode {
	return PrivilegeMode(csr >> 8 & 0b11)
}

// Known CSRs.
const (
	CsrFflags        = 0x001
	CsrFrm           = 0x002
	CsrFcsr          = 0x003
	CsrVstart        = 0x008
	CsrVxsat         = 0x009
	CsrVxrm          = 0x00a
	CsrVcsr          = 0x00f
	CsrSeed          = 0x015
	CsrSstatus       = 0x100
	CsrSie           = 0x104
	CsrStvec         = 0x105
	CsrScounteren    = 0x106
	CsrSscratch      = 0x140
	CsrSepc          = 0x141
	CsrScause        = 0x142
	CsrStval         = 0x143
	CsrSip           = 0x144
	CsrStimecmp      = 0x14d // RISC-V Sstc (Supervisor Time Compare) extension
	CsrSatp          = 0x180
	CsrMstatus       = 0x300
	CsrMisa          = 0x301
	CsrMedeleg       = 0x302
	CsrMideleg       = 0x303
	CsrMie           = 0x304
	CsrMtvec         = 0x305
	CsrMcounteren    = 0x306
	CsrMenvcfg       = 0x30a
	CsrMstateen0     = 0x30c
	CsrMcountinhibit = 0x320
	CsrMhpmevent3    = 0x321
	CsrMscratch      = 0x340
	CsrMepc          = 0x341
	CsrMcause        = 0x342
	CsrMtval         = 0x343
	CsrMip           = 0x344
	CsrMpmpcfg0      = 0x3a0
	CsrMpmpcfg2      = 0x3b0
	CsrMpmpaddr8     = 0x3b1
	CsrTselect       = 0x7a0
	CsrTdata1        = 0x7a1
	CsrTinfo         = 0x7a4
	CsrCycle         = 0xc00
	CsrTime          = 0xc01
	CsrInstret       = 0xc02
	CsrVl            = 0xc20
	CsrVtype         = 0xc21
	CsrVlenb         = 0xc22
	CsrSenvcfg       = 0xda0
	CsrMvendorid     = 0xf11
	CsrMarchid       = 0xf12
	CsrMimpid        = 0xf13
	CsrMhartid       = 0xf14
	CsrScountinhibit = 0xfb0

	CsrGoemuDebug      = 0x800
	CsrGoemuTime       = 0x801
	CsrGoemuCPUProfile = 0x802
	CsrGoemuInstrInfo  = 0x803
)

var csrs = map[int]string{
	// Unprivileged CSR addresses.

	// Unprivileged Floating-Point CSRs.
	0x001: "fflags", // Floating-Point Accrued Exceptions.
	0x002: "frm",    // Floating-Point Dynamic Rounding Mode.
	0x003: "fcsr",   // Floating-Point Control and Status Register.

	// Unprivileged Vector CSRs.
	0x008: "vstart", // Vector start position.
	0x009: "vxsat",  // Fixed-point accrued saturation flag.
	0x00a: "vxrm",   // Fixed-point rounding mode.
	0x00f: "vcsr",   // Vector control and status register.
	0xc20: "vl",     // Vector length.
	0xc21: "vtype",  // Vector data type register.
	0xc22: "vlenb",  // Vector register length in bytes.

	// Unprivileged Zicfiss extension CSR.
	0x011: "ssp", // Shadow Stack Pointer.

	// Unprivileged Entropy Source Extension CSR.
	0x015: "seed", // Seed for cryptographic random bit generators.

	// Unprivileged Zcmt Extension CSR.
	0x017: "jvt", // Table jump base vector and control register.

	// Unprivileged Counter/Timers.
	0xC00: "cycle",       // Cycle counter for RDCYCLE instruction.
	0xC01: "time",        // Timer for RDTIME instruction.
	0xC02: "instret",     // Instructions-retired counter for RDINSTRET instr.
	0xC03: "hpmcounter3", // Performance-monitoring counters.
	0xC04: "hpmcounter4",
	0xC05: "hpmcounter5",
	0xC06: "hpmcounter6",
	0xC07: "hpmcounter7",
	0xC08: "hpmcounter8",
	0xC09: "hpmcounter9",
	0xC0a: "hpmcounter10",
	0xC0b: "hpmcounter11",
	0xC0c: "hpmcounter12",
	0xC0d: "hpmcounter13",
	0xC0e: "hpmcounter14",
	0xC0f: "hpmcounter15",
	0xC10: "hpmcounter16",
	0xC11: "hpmcounter17",
	0xC12: "hpmcounter18",
	0xC13: "hpmcounter19",
	0xC14: "hpmcounter20",
	0xC15: "hpmcounter21",
	0xC16: "hpmcounter22",
	0xC17: "hpmcounter23",
	0xC18: "hpmcounter24",
	0xC19: "hpmcounter25",
	0xC1a: "hpmcounter26",
	0xC1b: "hpmcounter27",
	0xC1c: "hpmcounter28",
	0xC1d: "hpmcounter29",
	0xC1e: "hpmcounter30",
	0xC1f: "hpmcounter31",

	// Supervisor-level CSR addresses.

	// Supervisor Trap Setup.
	0x100: "sstatus",    // Supervisor status register.
	0x104: "sie",        // Supervisor interrupt-enable register.
	0x105: "stvec",      // Supervisor trap handler base address.
	0x106: "scounteren", // Supervisor counter enable.

	// Supervisor Configuration.
	0x10a: "senvcfg", // Supervisor environment configuration register.

	// Supervisor Counter Setup.
	0x120: "scountinhibit", // Supervisor counter-inhibit register.

	// Supervisor Trap Handling.
	0x140: "sscratch",  // Supervisor scratch register.
	0x141: "sepc",      // Supervisor exception program counter.
	0x142: "scause",    // Supervisor trap cause.
	0x143: "stval",     // Supervisor trap value.
	0x144: "sip",       // Supervisor interrupt pending.
	0xda0: "scountovf", // Supervisor count overflow.

	// Supervisor Indirect.
	0x150: "siselect", // Supervisor indirect register select.
	0x151: "sireg",    // Supervisor indirect register alias.
	0x152: "sireg2",   // Supervisor indirect register alias 2.
	0x153: "sireg3",   // Supervisor indirect register alias 3.
	0x155: "sireg4",   // Supervisor indirect register alias 4.
	0x156: "sireg5",   // Supervisor indirect register alias 5.
	0x157: "sireg6",   // Supervisor indirect register alias 6.

	// Supervisor Protection and Translation.
	0x180: "satp", // Supervisor address translation and protection.

	// Supervisor Timer Compare.
	0x14d: "stimecmp", // Supervisor timer compare.

	// Debug/Trace Registers.
	0x5a8: "scontext", // Supervisor-mode context register.

	// Supervisor Resource Management Configuration.
	0x181: "srmcfg", // Supervisor Resource Management Configuration.

	// Supervisor State Enable Registers.
	0x10c: "sstateen0", // Supervisor State Enable 0 Register.
	0x10d: "sstateen1", // Supervisor State Enable 1 Register.
	0x10e: "sstateen2", // Supervisor State Enable 2 Register.
	0x10f: "sstateen3", // Supervisor State Enable 3 Register.

	// Supervisor Control Transfer Records (SCTR) Configuration.
	0x14e: "sctrctl",    // SCTR Control Register.
	0x14f: "sctrstatus", // SCTR Status Register.
	0x15f: "sctrdepth",  // SCTR Depth Register.

	// Hypervisor and VS CSR addresses.

	// Hypervisor Trap Setup.
	0x600: "hstatus",    // Hypervisor status register.
	0x602: "hedeleg",    // Hypervisor exception delegation register.
	0x603: "hideleg",    // Hypervisor interrupt delegation register.
	0x604: "hie",        // Hypervisor interrupt-enable register.
	0x606: "hcounteren", // Hypervisor counter enable.
	0x607: "hgeie",      // Hypervisor guest external interrupt-enable register.

	// Hypervisor Trap Handling.
	0x643: "htval",  // Hypervisor trap value.
	0x644: "hip",    // Hypervisor interrupt pending.
	0x645: "hvip",   // Hypervisor virtual interrupt pending.
	0x64a: "htinst", // Hypervisor trap instruction (transformed).
	0xe12: "hgeip",  // Hypervisor guest external interrupt pending.

	// Hypervisor Configuration.
	0x60a: "henvcfg", // Hypervisor environment configuration register.

	// Hypervisor Protection and Translation.
	0x680: "hgatp", // Hypervisor guest address translation and protection.

	// Debug/Trace Registers.
	0x6a8: "hcontext", // Hypervisor-mode context register.

	// Hypervisor Counter/Timer Virtualization Registers.
	0x605: "htimedelta", // Delta for VS/VU-mode timer.

	// Hypervisor State Enable Registers.
	0x60c: "hstateen0", // Hypervisor State Enable 0 Register.
	0x60d: "hstateen1", // Hypervisor State Enable 1 Register.
	0x60e: "hstateen2", // Hypervisor State Enable 2 Register.
	0x60f: "hstateen3", // Hypervisor State Enable 3 Register.

	// Virtual Supervisor Registers.
	0x200: "vsstatus",  // Virtual supervisor status register.
	0x204: "vsie",      // Virtual supervisor interrupt-enable register.
	0x205: "vstvec",    // Virtual supervisor trap handler base address.
	0x240: "vsscratch", // Virtual supervisor scratch register.
	0x241: "vsepc",     // Virtual supervisor exception program counter.
	0x242: "vscause",   // Virtual supervisor trap cause.
	0x243: "vstval",    // Virtual supervisor trap value.
	0x244: "vsip",      // Virtual supervisor interrupt pending.
	0x280: "vsatp",     // Virtual supervisor address translation and protection

	// Virtual Supervisor Indirect.
	0x250: "vsiselect", // Virtual supervisor indirect register select.
	0x251: "vsireg",    // Virtual supervisor indirect register alias.
	0x252: "vsireg2",   // Virtual supervisor indirect register alias 2.
	0x253: "vsireg3",   // Virtual supervisor indirect register alias 3.
	0x255: "vsireg4",   // Virtual supervisor indirect register alias 4.
	0x256: "vsireg5",   // Virtual supervisor indirect register alias 5.
	0x257: "vsireg6",   // Virtual supervisor indirect register alias 6.

	// Virtual Supervisor Timer Compare.
	0x24d: "vstimecmp", // Virtual supervisor timer compare.

	// Virtual Supervisor Control Transfer Records (VSCTR) Configuration.
	0x24e: "vsctrctl", // VSCTR Control Register.

	// Machine-level CSR addresses.

	// Machine Information Registers.
	0xf11: "mvendorid",  // Vendor ID.
	0xf12: "marchid",    // Architecture ID.
	0xf13: "mimpid",     // Implementation ID.
	0xf14: "mhartid",    // Hardware thread ID.
	0xf15: "mconfigptr", // Pointer to configuration data structure.

	// Machine Trap Setup.
	0x300: "mstatus",    // Machine status register.
	0x301: "misa",       // ISA and extensions.
	0x302: "medeleg",    // Machine exception delegation register.
	0x303: "mideleg",    // Machine interrupt delegation register.
	0x304: "mie",        // Machine interrupt-enable register.
	0x305: "mtvec",      // Machine trap-handler base address.
	0x306: "mcounteren", // Machine counter enable.

	// Machine Trap Handling.
	0x340: "mscratch", // Machine scratch register.
	0x341: "mepc",     // Machine exception program counter.
	0x342: "mcause",   // Machine trap cause.
	0x343: "mtval",    // Machine trap value.
	0x344: "mip",      // Machine interrupt pending.
	0x34a: "mtinst",   // Machine trap instruction (transformed).
	0x34b: "mtval2",   // Machine second trap value.

	// Machine Indirect.
	0x350: "miselect", // Machine indirect register select.
	0x351: "mireg",    // Machine indirect register alias.
	0x352: "mireg2",   // Machine indirect register alias 2.
	0x353: "mireg3",   // Machine indirect register alias 3.
	0x355: "mireg4",   // Machine indirect register alias 4.
	0x356: "mireg5",   // Machine indirect register alias 5.
	0x357: "mireg6",   // Machine indirect register alias 6.

	// Machine Configuration.
	0x30a: "menvcfg", // Machine environment configuration register.
	0x747: "mseccfg", // Machine security configuration register.

	// Machine Memory Protection.
	0x3a0: "pmpcfg0", // Physical memory protection configuration.
	0x3a2: "pmpcfg2",
	0x3a4: "pmpcfg4",
	0x3a6: "pmpcfg6",
	0x3a8: "pmpcfg8",
	0x3aa: "pmpcfg10",
	0x3ac: "pmpcfg12",
	0x3ae: "pmpcfg14",
	0x3b0: "pmpaddr0", // Physical memory protection address register.
	0x3b1: "pmpaddr1",
	0x3b2: "pmpaddr2",
	0x3b3: "pmpaddr3",
	0x3b4: "pmpaddr4",
	0x3b5: "pmpaddr5",
	0x3b6: "pmpaddr6",
	0x3b7: "pmpaddr7",
	0x3b8: "pmpaddr8",
	0x3b9: "pmpaddr9",
	0x3ba: "pmpaddr10",
	0x3bb: "pmpaddr11",
	0x3bc: "pmpaddr12",
	0x3bd: "pmpaddr13",
	0x3be: "pmpaddr14",
	0x3bf: "pmpaddr15",
	0x3c0: "pmpaddr16",
	0x3c1: "pmpaddr17",
	0x3c2: "pmpaddr18",
	0x3c3: "pmpaddr19",
	0x3c4: "pmpaddr20",
	0x3c5: "pmpaddr21",
	0x3c6: "pmpaddr22",
	0x3c7: "pmpaddr23",
	0x3c8: "pmpaddr24",
	0x3c9: "pmpaddr25",
	0x3ca: "pmpaddr26",
	0x3cb: "pmpaddr27",
	0x3cc: "pmpaddr28",
	0x3cd: "pmpaddr29",
	0x3ce: "pmpaddr30",
	0x3cf: "pmpaddr31",
	0x3d0: "pmpaddr32",
	0x3d1: "pmpaddr33",
	0x3d2: "pmpaddr34",
	0x3d3: "pmpaddr35",
	0x3d4: "pmpaddr36",
	0x3d5: "pmpaddr37",
	0x3d6: "pmpaddr38",
	0x3d7: "pmpaddr39",
	0x3d8: "pmpaddr40",
	0x3d9: "pmpaddr41",
	0x3da: "pmpaddr42",
	0x3db: "pmpaddr43",
	0x3dc: "pmpaddr44",
	0x3dd: "pmpaddr45",
	0x3de: "pmpaddr46",
	0x3df: "pmpaddr47",
	0x3e0: "pmpaddr48",
	0x3e1: "pmpaddr49",
	0x3e2: "pmpaddr50",
	0x3e3: "pmpaddr51",
	0x3e4: "pmpaddr52",
	0x3e5: "pmpaddr53",
	0x3e6: "pmpaddr54",
	0x3e7: "pmpaddr55",
	0x3e8: "pmpaddr56",
	0x3e9: "pmpaddr57",
	0x3ea: "pmpaddr58",
	0x3eb: "pmpaddr59",
	0x3ec: "pmpaddr60",
	0x3ed: "pmpaddr61",
	0x3ee: "pmpaddr62",
	0x3ef: "pmpaddr63",

	// Machine State Enable Registers.
	0x30c: "mstateen0",
	0x30d: "mstateen1",
	0x30e: "mstateen2",
	0x30f: "mstateen3",

	// Machine Non-Maskable Interrupt Handling.
	0x740: "mnscratch", // Resumable NMI scratch register.
	0x741: "mnepc",     // Resumable NMI program counter.
	0x742: "mncause",   // Resumable NMI cause.
	0x744: "mnstatus",  // Resumable NMI status.

	// Machine Counter/Timers.
	0xb00: "mcycle",       // Machine cycle counter.
	0xb02: "minstret",     // Machine instructions-retired counter.
	0xb03: "mhpmcounter3", // Machine performance-monitoring counter.
	0xb04: "mhpmcounter4",
	0xb05: "mhpmcounter5",
	0xb06: "mhpmcounter6",
	0xb07: "mhpmcounter7",
	0xb08: "mhpmcounter8",
	0xb09: "mhpmcounter9",
	0xb0a: "mhpmcounter10",
	0xb0b: "mhpmcounter11",
	0xb0c: "mhpmcounter12",
	0xb0d: "mhpmcounter13",
	0xb0e: "mhpmcounter14",
	0xb0f: "mhpmcounter15",
	0xb10: "mhpmcounter16",
	0xb11: "mhpmcounter17",
	0xb12: "mhpmcounter18",
	0xb13: "mhpmcounter19",
	0xb14: "mhpmcounter20",
	0xb15: "mhpmcounter21",
	0xb16: "mhpmcounter22",
	0xb17: "mhpmcounter23",
	0xb18: "mhpmcounter24",
	0xb19: "mhpmcounter25",
	0xb1a: "mhpmcounter26",
	0xb1b: "mhpmcounter27",
	0xb1c: "mhpmcounter28",
	0xb1d: "mhpmcounter29",
	0xb1e: "mhpmcounter30",
	0xb1f: "mhpmcounter31",

	// Machine Counter Setup.
	0x320: "mcountinhibit", // Machine counter-inhibit register.
	0x321: "mcyclecfg",     // Machine cycle counter configuration register.
	0x322: "minstretcfg",   // Machine instret counter configuration register.
	0x323: "mhpmevent3",    // Machine performance-monitoring event selector.
	0x324: "mhpmevent4",
	0x325: "mhpmevent5",
	0x326: "mhpmevent6",
	0x327: "mhpmevent7",
	0x328: "mhpmevent8",
	0x329: "mhpmevent9",
	0x32a: "mhpmevent10",
	0x32b: "mhpmevent11",
	0x32c: "mhpmevent12",
	0x32d: "mhpmevent13",
	0x32e: "mhpmevent14",
	0x32f: "mhpmevent15",
	0x330: "mhpmevent16",
	0x331: "mhpmevent17",
	0x332: "mhpmevent18",
	0x333: "mhpmevent19",
	0x334: "mhpmevent20",
	0x335: "mhpmevent21",
	0x336: "mhpmevent22",
	0x337: "mhpmevent23",
	0x338: "mhpmevent24",
	0x339: "mhpmevent25",
	0x33a: "mhpmevent26",
	0x33b: "mhpmevent27",
	0x33c: "mhpmevent28",
	0x33d: "mhpmevent29",
	0x33e: "mhpmevent30",
	0x33f: "mhpmevent31",

	// Machine Control Transfer Records Configuration.
	0x34e: "mctrctl", // Machine Control Transfer Records Control Register.

	// Debug/Trace Registers (shared with Debug Mode).
	0x7a0: "tselect",  // Debug/Trace trigger register select.
	0x7a1: "tdata1",   // First Debug/Trace trigger data register.
	0x7a2: "tdata2",   // Second Debug/Trace trigger data register.
	0x7a3: "tdata3",   // Third Debug/Trace trigger data register.
	0x7a8: "mcontext", // Machine-mode context register.

	// Debug Mode Registers.
	0x7b0: "dcsr",      // Debug control and status register.
	0x7b1: "dpc",       // Debug program counter.
	0x7b2: "dscratch0", // Debug scratch register 0.
	0x7b3: "dscratch1", // Debug scratch register 1.
}

func csrName(csr int) string {
	name, ok := csrs[csr]
	if ok {
		return name
	}
	return fmt.Sprintf("%03x", csr)
}

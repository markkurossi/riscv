//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package cpu implements the virtual RISC-V CPU.
package cpu

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"math"
	"math/bits"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/markkurossi/riscv/isa"
	"github.com/markkurossi/riscv/memory"
	"github.com/markkurossi/riscv/mmu"
)

var (
	_ isa.Hart = &CPU{}

	intNums = []uint64{11, 9, 7, 5, 3, 1}
	intBits = []uint64{1 << 11, 1 << 9, 1 << 7, 1 << 5, 1 << 3, 1 << 1}
)

const (
	cpuDebug     = false
	cpuColor     = false
	debugLossage = false
)

// DebugInstrInfo defines the information that is printed with the
// debug instruction trace.
type DebugInstrInfo uint64

// DebugInstrInfo values.
const (
	InstrInfoNone DebugInstrInfo = iota
	InstrInfoRegs
	InstrInfoDesc
	InstrInfoVPU
)

// TrapHandler implements a userspace emulator trap handler.
type TrapHandler func(cpu *CPU, trap *isa.Trap) (bool, error)

// GDB defines a remote debugging interface.  Maybe: Interrupt,
// Breakpoint, SingleStep, GuestException, Diagnostics.
type GDB interface {
	Start()
	Breakpoint()
}

type lossage struct {
	pc    uint64
	instr isa.Instr
}

// CPU implements RISC-V hart.
type CPU struct {
	Trace bool

	X [32]uint64
	F [32]float64

	mode     isa.PrivilegeMode
	shutdown bool

	csr     [4096]atomic.Uint64
	mstatus isa.Mstatus

	PC uint64

	vpu *VPU

	// A (Atomic) Extension - reserved memory access.
	Reservation      uint64
	ReservationValid bool

	decodeCache [4096]struct {
		Raw   uint32
		Instr isa.Instr
	}

	Time    uint64
	Instret uint64

	m          sync.Mutex
	c          *sync.Cond
	wfiTimeout bool

	StartTime time.Time
	Runtime   time.Duration

	MMU         *mmu.MMU
	codePagenum uint64
	codePage    []byte

	GDB         GDB
	TrapHandler TrapHandler
	Symtab      Symtab

	CSR802Filename string
	csr802File     *os.File
	csr802Refcount int

	lastDescOp      isa.Op
	DebugInstrTrace bool
	DebugTrapTrace  bool
	DebugLossage    bool
	LastSymbol      *SymEntry

	regTrace *regTrace

	lossage    []lossage
	lossageIdx int
}

// New creates a new CPU using the memory mem.
func New(mem *memory.Memory) *CPU {
	cpu := &CPU{
		mstatus: isa.Mstatus(uint64(2) << isa.MsUXL),
		MMU: &mmu.MMU{
			Mem: mem,
		},
	}
	cpu.vpu = NewVPU(cpu)
	cpu.c = sync.NewCond(&cpu.m)
	cpu.MMU.Hart = cpu

	if debugLossage {
		cpu.lossage = make([]lossage, 512)
	}

	return cpu
}

// Now returns the monotonically increasing CPU time.
func (cpu *CPU) Now() uint64 {
	return cpu.Time
}

func (cpu *CPU) syncTime() uint64 {
	// The CPU.Time is a monotonically increasing counter that is
	// incremented on every instructions, and with the time interrupt
	// delay in the wfi instruction. To change the clock to follow
	// real wall clock time, change the time to use the time since the
	// CPU start:
	//
	//	cpu.Time = uint64(time.Since(cpu.StartTime).Nanoseconds()) / 10
	return cpu.Time
}

// Mode returns the CPU privilege mode.
func (cpu *CPU) Mode() isa.PrivilegeMode {
	return cpu.mode
}

// SetMode sets the CPU privilege mode.
func (cpu *CPU) SetMode(mode isa.PrivilegeMode) {
	cpu.mode = mode
}

// Run runs the CPU.
func (cpu *CPU) Run() error {
	cpu.StartTime = time.Now()

	for !cpu.shutdown {
		err := cpu.loop()
		if err != nil {
			cpu.codePagenum = memory.InvalidPagenum
			if trap, ok := errors.AsType[*isa.Trap](err); ok {
				err = cpu.HandleTrap(trap.PC, trap.Cause, trap.Tval)
				if err != nil {
					return err
				}

				if false {
					switch trap.Cause {
					case isa.CauseEcallU, isa.CauseEcallS,
						isa.CauseEcallVS, isa.CauseEcallM:

					default:
						log.Printf("CPU: trap %v\n", trap)
						if trap.Err != nil {
							log.Printf("  caused by %v\n", trap.Err)
						}
						cpu.Dump(trap.PC)
						cpu.disassembleKernel(trap.PC)
					}
				}
			} else {
				return fmt.Errorf("CPU: panic: %w", err)
			}
		}
	}
	cpu.Runtime = time.Since(cpu.StartTime)

	// Halt all memory-mapped devices.
	if cpu.MMU.MMIO != nil {
		return cpu.MMU.MMIO.Halt()
	}
	return nil
}

// Shutdown implements isa.Hart.Shutdown.
func (cpu *CPU) Shutdown() {
	cpu.shutdown = true
}

// SetTrace implements isa.Hart.SetTrace.
func (cpu *CPU) SetTrace(on bool) {
	cpu.DebugInstrTrace = on
}

func (cpu *CPU) loop() error {
	if cpu.PC%2 == 1 {
		return cpu.Trap(isa.CauseInstAddrMisaligned, cpu.PC, nil)
	}

dispatch:
	for {
		var instr isa.Instr
		var err error
		var size int

		// Ensure monotonic clock, this is slower than real clock so
		// we won't jump forward.
		cpu.Time++

		// Ensure zero=zero.
		cpu.X[isa.Zero] = 0

		// Check interrupts every 64 ticks.
		if cpu.Time&0x3f == 0 {
			// Sync time to wall clock.
			now := cpu.syncTime()
			stimecmp := cpu.csr[isa.CsrStimecmp].Load()

			// Check timer interrupts.
			if now >= stimecmp {
				cpu.csr[isa.CsrMip].Or(isa.IntSTIP)
			}

			mip := cpu.csr[isa.CsrMip].Load()
			mie := cpu.csr[isa.CsrMie].Load()
			pending := mip & mie

			if pending != 0 {
				mideleg := cpu.csr[isa.CsrMideleg].Load()
				currentMode := cpu.Mode()
				mie := cpu.mstatus.MIE()
				sie := cpu.mstatus.SIE()

				// Check each pending interrupt, highest priority first
				for idx, bitMask := range intBits {
					if pending&bitMask == 0 {
						continue
					}

					if mideleg&bitMask == 0 {
						// Handle in M-mode Enabled if explicitly in a
						// lower mode, OR if in M-mode with MIE active.
						if currentMode < isa.ModeM ||
							(currentMode == isa.ModeM && mie) {
							cpu.Interrupt(isa.ModeM, intNums[idx])
							continue dispatch
						}
					} else {
						// Delegated to S-mode Enabled if explicitly
						// in User mode, OR if in S-mode with SIE
						// active.
						if currentMode < isa.ModeS ||
							(currentMode == isa.ModeS && sie) {
							cpu.Interrupt(isa.ModeS, intNums[idx])
							continue dispatch
						}
					}
				}
			}
			if cpu.shutdown {
				// Jump to trampoline to terminate the CPU loop.
				return nil
			}
		}

		if memory.Page(cpu.PC) != cpu.codePagenum {
			paddr, err := cpu.MMU.Map(cpu.PC, mmu.AccessExec)
			if err != nil {
				return err
			}
			cpu.codePage, err = cpu.MMU.Mem.Page(memory.Page(paddr))
			if err != nil {
				return cpu.Trap(isa.CauseInstAccessFault, paddr, err)
			}
			cpu.codePagenum = memory.Page(cpu.PC)
		}
		ofs := memory.PageOffset(cpu.PC)
		raw := uint32(memory.Uint16(cpu.codePage, uint64(ofs)))

		if raw&0b11 == 0b11 {
			// 32-bit instruction.
			if cpu.PC>>12 == (cpu.PC+2)>>12 {
				// Same page.
				raw |= uint32(memory.Uint16(cpu.codePage, uint64(ofs+2))) << 16
			} else {
				// 32-bit instruction crosses page boundary.
				paddr, err := cpu.MMU.Map(cpu.PC+2, mmu.AccessExec)
				if err != nil {
					return err
				}
				nextPage, err := cpu.MMU.Mem.Page(memory.Page(paddr))
				if err != nil {
					return cpu.Trap(isa.CauseInstAccessFault, paddr, err)
				}
				nextOfs := memory.PageOffset(paddr)
				raw |= uint32(nextPage[nextOfs+0]) << 16
				raw |= uint32(nextPage[nextOfs+1]) << 24
			}
			size = 4

			idx := (cpu.PC >> 2) & 0xfff
			if cpu.decodeCache[idx].Raw == raw {
				instr = cpu.decodeCache[idx].Instr
			} else {
				instr, err = isa.Decode(raw)
				if err != nil {
					cpu.tracef(raw, instr, "decode failed: %v", err)
					return cpu.Trap(isa.CauseIllegalInstr, uint64(raw), err)
				}
				cpu.decodeCache[idx].Raw = raw
				cpu.decodeCache[idx].Instr = instr
			}
		} else {
			size = 2
			instr = isa.DecodeCFast(uint16(raw))
		}
		if debugLossage && cpu.DebugLossage {
			cpu.addLossage(cpu.PC, instr)
		}

		cpu.Instret++

		if cpuDebug && cpu.DebugInstrTrace {
			if cpu.Symtab != nil {
				mapped, entry := cpu.kernelMap(cpu.PC)
				if entry != nil && entry != cpu.LastSymbol {
					if cpu.DebugInstrTrace {
						log.Printf("%v  <%s+0x%x>:\r\n",
							fmtAddr(cpu.PC), entry.Name, mapped-entry.Start)
					}
					cpu.LastSymbol = entry
				}
			}
			if cpuDebug || cpu.DebugInstrTrace {
				if false {
					cpu.traceRegs()
				}
				cpu.trace(raw, instr, "")
			}
		}

		switch instr.Op {
		case isa.Invalid:
			err = fmt.Errorf("invalid %v[0x%x]", instr, raw)
			if raw != 0 {
				cpu.tracef(raw, instr, "non-zero %x decoded as %v", raw, instr)
				return err
			}
			return cpu.Trap(isa.CauseIllegalInstr, uint64(raw), err)

		case isa.Add:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] + cpu.X[instr.Rs2]

		case isa.Addw:
			cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) +
				int32(cpu.X[instr.Rs2])))

		case isa.Addi:
			cpu.X[instr.Rd] = uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))

		case isa.Addiw:
			cpu.X[instr.Rd] = uint64(int64(int32(int64(cpu.X[instr.Rs1]) +
				int64(instr.Imm))))

		case isa.And:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] & cpu.X[instr.Rs2]

		case isa.Andi:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] & uint64(instr.Imm)

		case isa.Auipc:
			cpu.X[instr.Rd] = uint64(int64(cpu.PC) + int64(instr.Imm))

		case isa.Beq:
			if cpu.X[instr.Rs1] == cpu.X[instr.Rs2] {
				cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
				continue
			}

		case isa.Bge:
			if int64(cpu.X[instr.Rs1]) >= int64(cpu.X[instr.Rs2]) {
				cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
				continue
			}

		case isa.Bgeu:
			if cpu.X[instr.Rs1] >= cpu.X[instr.Rs2] {
				cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
				continue
			}

		case isa.Blt:
			if int64(cpu.X[instr.Rs1]) < int64(cpu.X[instr.Rs2]) {
				cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
				continue
			}

		case isa.Bltu:
			if cpu.X[instr.Rs1] < cpu.X[instr.Rs2] {
				cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
				continue
			}

		case isa.Bne:
			if cpu.X[instr.Rs1] != cpu.X[instr.Rs2] {
				cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
				continue
			}

		case isa.Div:
			if cpu.X[instr.Rs2] == 0 {
				// Division by zero → result = -1
				cpu.X[instr.Rd] = ^uint64(0)
			} else {
				cpu.X[instr.Rd] = uint64(int64(cpu.X[instr.Rs1]) /
					int64(cpu.X[instr.Rs2]))
			}

		case isa.Divu:
			if cpu.X[instr.Rs2] == 0 {
				// Division by zero → result = -1
				cpu.X[instr.Rd] = ^uint64(0)
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1] / cpu.X[instr.Rs2]
			}

		case isa.Divuw:
			if cpu.X[instr.Rs2] == 0 {
				// Division by zero → result = -1
				cpu.X[instr.Rd] = ^uint64(0)
			} else {
				cpu.X[instr.Rd] = uint64(int64(int32(uint32(cpu.X[instr.Rs1]) /
					uint32(cpu.X[instr.Rs2]))))
			}

		case isa.Divw:
			if cpu.X[instr.Rs2] == 0 {
				// Division by zero → result = -1
				cpu.X[instr.Rd] = ^uint64(0)
			} else {
				cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) /
					int32(cpu.X[instr.Rs2])))
			}

		case isa.Ebreak:
			if cpu.Trace {
				cpu.traceFunc(cpu.PC)
				cpu.tracef(raw, instr, "")
			}
			if cpu.GDB != nil {
				cpu.GDB.Breakpoint()
			}
			return cpu.Trap(isa.CauseBreakpoint, 0, nil)

		case isa.Sret:
			if cpu.mstatus.TSR() {
				return cpu.Trap(isa.CauseIllegalInstr, uint64(raw), nil)
			}
			if cpu.Trace {
				cpu.traceFunc(cpu.PC)
				cpu.tracef(raw, instr, "mode=%v => %v, sepc=%x",
					cpu.Mode(), cpu.mstatus.SPP(), cpu.csr[isa.CsrSepc].Load())
			}
			cpu.mstatus.SetSIE(cpu.mstatus.SPIE())
			cpu.mstatus.SetSPIE(true)
			cpu.SetMode(cpu.mstatus.SPP())
			cpu.mstatus.SetSPP(isa.ModeU)
			cpu.PC = cpu.csr[isa.CsrSepc].Load()
			cpu.ReservationValid = false
			continue

		case isa.Mret:
			if cpu.Trace {
				cpu.traceFunc(cpu.PC)
				cpu.tracef(raw, instr, "mode=%v => %v, mepc=%x",
					cpu.Mode(), cpu.mstatus.MPP(), cpu.csr[isa.CsrMepc].Load())
			}
			cpu.mstatus.SetMIE(cpu.mstatus.MPIE())
			cpu.mstatus.SetMPIE(true)
			cpu.SetMode(cpu.mstatus.MPP())
			cpu.mstatus.SetMPP(isa.ModeU)
			cpu.PC = cpu.csr[isa.CsrMepc].Load()
			cpu.ReservationValid = false
			continue

		case isa.Ecall:
			var cause uint64
			switch cpu.Mode() {
			case isa.ModeU:
				cause = isa.CauseEcallU
			case isa.ModeS:
				cause = isa.CauseEcallS
			case isa.ModeM:
				cause = isa.CauseEcallM
			default:
				return cpu.Trap(isa.CauseIllegalInstr, uint64(raw),
					fmt.Errorf("ecall in %v-mode", cpu.Mode()))
			}
			if cpu.Trace {
				cpu.traceFunc(cpu.PC)
				cpu.tracef(raw, instr,
					"a7=%x, a6=%x, a0=%x, a1=%x",
					cpu.X[isa.A7], cpu.X[isa.A6],
					cpu.X[isa.A0], cpu.X[isa.A1])
			}

			err = cpu.HandleTrap(cpu.PC, cause, 0)
			if err != nil {
				return err
			}
			continue

		case isa.Wfi:
			// Calculate delay to the next stimecmp interrupt.

			stimecmp := cpu.csr[isa.CsrStimecmp].Load()
			now := cpu.syncTime()

			if stimecmp == 0xffffffffffffffff || now >= stimecmp {
				break
			}
			cpu.m.Lock()
			cpu.wfiTimeout = false
			cpu.m.Unlock()

			delay := stimecmp - now
			delayns := time.Duration(delay) * 10
			go func() {
				time.Sleep(delayns)
				cpu.m.Lock()
				cpu.wfiTimeout = true
				cpu.c.Broadcast()
				cpu.m.Unlock()
			}()

			// Wait for interrupt.
			cpu.m.Lock()
			for cpu.csr[isa.CsrMip].Load()&cpu.csr[isa.CsrMie].Load() == 0 &&
				!cpu.wfiTimeout {
				cpu.c.Wait()
			}
			if cpu.wfiTimeout {
				cpu.Time += delay
			}
			cpu.m.Unlock()

			// Check timer interrupts.
			if cpu.syncTime() >= cpu.csr[isa.CsrStimecmp].Load() {
				cpu.csr[isa.CsrMip].Or(isa.IntSTIP)
			}

		case isa.Fence:

		case isa.FenceI:
			cpu.codePagenum = memory.InvalidPagenum
			for i := range cpu.decodeCache {
				cpu.decodeCache[i].Raw = 0
			}

		case isa.CboInval, isa.CboClean, isa.CboFlush:
			// nop

		case isa.CboZero:
			vaddr := cpu.X[instr.Rs1]
			paddr, err := cpu.MMU.Map(vaddr, mmu.AccessWrite)
			if err != nil {
				return cpu.Trap(isa.CauseStorePageFault, vaddr, err)
			}
			page, err := cpu.MMU.Mem.Page(memory.Page(paddr))
			if err != nil {
				return cpu.Trap(isa.CauseStoreAccessFault, vaddr, err)
			}
			if false {
				clear(page[:64])
			}

		case isa.PrefetchI, isa.PrefetchR, isa.PrefetchW:
			// nop

		case isa.SfenceVMA:
			if cpu.mstatus.TVM() {
				return cpu.Trap(isa.CauseIllegalInstr, uint64(raw), nil)
			}
			cpu.MMU.FlushTLB()
			cpu.codePagenum = memory.InvalidPagenum
			cpu.ReservationValid = false

		case isa.Jal:
			cpu.X[instr.Rd] = cpu.PC + uint64(size)
			cpu.PC = uint64(int64(cpu.PC) + int64(instr.Imm))
			continue

		case isa.Jalr:
			t := cpu.PC + uint64(size)
			cpu.PC = uint64(int64(cpu.X[instr.Rs1])+int64(instr.Imm)) &^ 1
			cpu.X[instr.Rd] = t
			continue

		case isa.Lbu:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			v, err := cpu.MMU.Load8(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(v)

		case isa.Lb:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			v, err := cpu.MMU.Load8(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int8(v)))

		case isa.Ld:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))

			// Direct TLB check.
			vpn := addr >> 12
			tlb := &cpu.MMU.TLB[vpn&0xfff]

			if cpu.mode <= isa.ModeS && tlb.VPN == vpn &&
				tlb.Flags.Readable() && memory.Avail(addr, 8) {
				// Fast path: TLB hit.
				paddr := tlb.Page | (addr & uint64(tlb.OffsetMask))
				cpu.X[instr.Rd] = memory.Uint64(cpu.MMU.Mem.RAM,
					cpu.MMU.Mem.Offset(paddr))
			} else {
				// Slow path fallback.
				v, err := cpu.MMU.Load64(addr)
				if err != nil {
					return err
				}
				cpu.X[instr.Rd] = v
			}

		case isa.Lh:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			v, err := cpu.MMU.Load16(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int16(v)))

		case isa.Lhu:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			v, err := cpu.MMU.Load16(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(v)

		case isa.Lui:
			cpu.X[instr.Rd] = uint64(instr.Imm)

		case isa.Lw:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.Lwu:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(v)

		case isa.Mul:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] * cpu.X[instr.Rs2]

		case isa.Mulh:
			// XXX check this or use big.Int
			a := int64(cpu.X[instr.Rs1])
			b := int64(cpu.X[instr.Rs2])
			h, _ := bits.Mul64(uint64(a), uint64(b))
			hi := int64(h)

			// Correct the sign.
			if a < 0 {
				hi -= b
			}
			if b < 0 {
				hi -= a
			}
			cpu.X[instr.Rd] = uint64(hi)

		case isa.Mulhsu:
			rs1Val := cpu.X[instr.Rs1] // Treated as SIGNED
			rs2Val := cpu.X[instr.Rs2] // Treated as UNSIGNED

			// Perform standard unsigned 64x64 -> 128 multiplication.
			hi, _ := bits.Mul64(rs1Val, rs2Val)

			// If rs1 is negative when viewed as a signed 64-bit int,
			// apply the 2's complement high-word compensation.
			if int64(rs1Val) < 0 {
				hi -= rs2Val
			}

			cpu.X[instr.Rd] = hi

		case isa.Mulhu:
			hi, _ := bits.Mul64(cpu.X[instr.Rs1], cpu.X[instr.Rs2])
			cpu.X[instr.Rd] = hi

		case isa.Mulw:
			cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1] *
				cpu.X[instr.Rs2])))

		case isa.Or:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] | cpu.X[instr.Rs2]

		case isa.Ori:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] | uint64(int64(instr.Imm))

		case isa.Rem:
			if cpu.X[instr.Rs2] == 0 {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			} else {
				cpu.X[instr.Rd] = uint64(int64(cpu.X[instr.Rs1]) %
					int64(cpu.X[instr.Rs2]))
			}

		case isa.Remu:
			if cpu.X[instr.Rs2] == 0 {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1] % cpu.X[instr.Rs2]
			}

		case isa.Remuw:
			if cpu.X[instr.Rs2] == 0 {
				cpu.X[instr.Rd] = uint64(int64(int32(uint32(cpu.X[instr.Rs1]))))
			} else {
				cpu.X[instr.Rd] = uint64(int64(int32(uint32(cpu.X[instr.Rs1]) %
					uint32(cpu.X[instr.Rs2]))))
			}

		case isa.Remw:
			if cpu.X[instr.Rs2] == 0 {
				cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1])))
			} else {
				cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) %
					int32(cpu.X[instr.Rs2])))
			}

		case isa.Sb:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			err = cpu.MMU.Store8(addr, uint8(cpu.X[instr.Rs2]))
			if err != nil {
				return err
			}
			cpu.ReservationValid = false

		case isa.Sd:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))

			// Direct TLB check.
			vpn := addr >> 12
			tlb := &cpu.MMU.TLB[vpn&0xfff]

			if cpu.mode <= isa.ModeS && tlb.VPN == vpn &&
				tlb.Flags.Writable() && tlb.Flags.Dirty() &&
				memory.Avail(addr, 8) {
				// Fast path: TLB hit.
				paddr := tlb.Page | (addr & uint64(tlb.OffsetMask))
				memory.PutUint64(cpu.MMU.Mem.RAM, cpu.MMU.Mem.Offset(paddr),
					cpu.X[instr.Rs2])
			} else {
				// Slow path fallback.
				if err := cpu.MMU.Store64(addr, cpu.X[instr.Rs2]); err != nil {
					return err
				}
			}
			cpu.ReservationValid = false

		case isa.Sh:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			err = cpu.MMU.Store16(addr, uint16(cpu.X[instr.Rs2]))
			if err != nil {
				return err
			}
			cpu.ReservationValid = false

		case isa.Sw:
			addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
			err = cpu.MMU.Store32(addr, uint32(cpu.X[instr.Rs2]))
			if err != nil {
				return err
			}
			cpu.ReservationValid = false

		case isa.Sll:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] << (cpu.X[instr.Rs2] & 0b111111)

		case isa.Sllw:
			cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) <<
				(cpu.X[instr.Rs2] & 0b11111)))

		case isa.Slli:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] << instr.Imm

		case isa.Slliw:
			cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) <<
				instr.Imm))

		case isa.SlliUW:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] & 0xffffffff <<
				(instr.Imm & 0x3f)

		case isa.Slt:
			if int64(cpu.X[instr.Rs1]) < int64(cpu.X[instr.Rs2]) {
				cpu.X[instr.Rd] = 1
			} else {
				cpu.X[instr.Rd] = 0
			}

		case isa.Slti:
			if int64(cpu.X[instr.Rs1]) < int64(instr.Imm) {
				cpu.X[instr.Rd] = 1
			} else {
				cpu.X[instr.Rd] = 0
			}

		case isa.Sltiu:
			if cpu.X[instr.Rs1] < uint64(instr.Imm) {
				cpu.X[instr.Rd] = 1
			} else {
				cpu.X[instr.Rd] = 0
			}

		case isa.Sltu:
			if cpu.X[instr.Rs1] < cpu.X[instr.Rs2] {
				cpu.X[instr.Rd] = 1
			} else {
				cpu.X[instr.Rd] = 0
			}

		case isa.Sra:
			cpu.X[instr.Rd] = uint64(int64(cpu.X[instr.Rs1]) >>
				(cpu.X[instr.Rs2] & 0x3f))

		case isa.Srai:
			cpu.X[instr.Rd] = uint64(int64(cpu.X[instr.Rs1]) >> instr.Imm)

		case isa.Sraiw:
			cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) >>
				instr.Imm))

		case isa.Sraw:
			cpu.X[instr.Rd] = uint64(int64(int32(cpu.X[instr.Rs1]) >>
				(cpu.X[instr.Rs2] & 0b11111)))

		case isa.Srl:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] >> (cpu.X[instr.Rs2] & 0b111111)

		case isa.Srlw:
			cpu.X[instr.Rd] = uint64(int64(int32(uint32(cpu.X[instr.Rs1]) >>
				(cpu.X[instr.Rs2] & 0b11111))))

		case isa.Srli:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] >> instr.Imm

		case isa.Srliw:
			cpu.X[instr.Rd] = uint64(int64(int32(uint32(cpu.X[instr.Rs1]) >>
				instr.Imm)))

		case isa.Sub:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] - cpu.X[instr.Rs2]

		case isa.Subw:
			cpu.X[instr.Rd] = uint64(int64(int32(uint32(cpu.X[instr.Rs1] -
				cpu.X[instr.Rs2]))))

		case isa.Xor:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] ^ cpu.X[instr.Rs2]

		case isa.Xori:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] ^ uint64(int64(instr.Imm))

			// Control and Status Registers (CSRs).

		case isa.Csrrc:
			csr := isa.CSR(instr.Imm)
			t, err := cpu.CSR(csr, raw, instr)
			if err != nil {
				return err
			}
			if instr.Rs1 != isa.Zero {
				err = cpu.SetCSR(csr, t & ^cpu.X[instr.Rs1], raw, instr)
				if err != nil {
					return err
				}
			}
			cpu.X[instr.Rd] = t

		case isa.Csrrci:
			csr := isa.CSR(instr.Imm)
			t, err := cpu.CSR(csr, raw, instr)
			if err != nil {
				return err
			}
			// If zimm is zero, csrrsi is read-only.
			if instr.Rs1 != isa.Zero {
				err = cpu.SetCSR(csr, t & ^uint64(instr.Rs1), raw, instr)
				if err != nil {
					return err
				}
			}
			cpu.X[instr.Rd] = t

		case isa.Csrrs:
			csr := isa.CSR(instr.Imm)
			t, err := cpu.CSR(csr, raw, instr)
			if err != nil {
				return err
			}
			if instr.Rs1 != isa.Zero {
				err = cpu.SetCSR(csr, t|cpu.X[instr.Rs1], raw, instr)
				if err != nil {
					return err
				}
			}
			cpu.X[instr.Rd] = t

		case isa.Csrrsi:
			csr := isa.CSR(instr.Imm)
			t, err := cpu.CSR(csr, raw, instr)
			if err != nil {
				return err
			}
			// If zimm is zero, csrrsi is read-only.
			if instr.Rs1 != 0 {
				err = cpu.SetCSR(csr, t|uint64(instr.Rs1), raw, instr)
				if err != nil {
					return err
				}
			}
			cpu.X[instr.Rd] = t

		case isa.Csrrw:
			csr := isa.CSR(instr.Imm)
			oldCSR, err := cpu.CSR(csr, raw, instr)
			if err != nil {
				return err
			}
			valToSet := cpu.X[instr.Rs1]

			err = cpu.SetCSR(csr, valToSet, raw, instr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = oldCSR

		case isa.Csrrwi:
			csr := isa.CSR(instr.Imm)
			oldCSR, err := cpu.CSR(csr, raw, instr)
			if err != nil {
				return err
			}
			err = cpu.SetCSR(csr, uint64(instr.Rs1), raw, instr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = oldCSR

			// Atomic (A extension).

		case isa.AmoswapD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			err = cpu.MMU.Store64(addr, cpu.X[instr.Rs2])
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmoswapW:
			addr := cpu.X[instr.Rs1]

			if addr%4 != 0 {
				return cpu.Trap(isa.CauseStoreAddrMisaligned, addr, nil)
			}

			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			err = cpu.MMU.Store32(addr, uint32(cpu.X[instr.Rs2]))
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmoaddD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := v + uint64(cpu.X[instr.Rs2])
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmoaddW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(int32(v) + int32(cpu.X[instr.Rs2]))
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmoandD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := v & cpu.X[instr.Rs2]
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmoandW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(int32(v) & int32(cpu.X[instr.Rs2]))
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmoorD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := v | cpu.X[instr.Rs2]
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmoorW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(int32(v) | int32(cpu.X[instr.Rs2]))
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmoxorD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := v ^ cpu.X[instr.Rs2]
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmoxorW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(int32(v) ^ int32(cpu.X[instr.Rs2]))
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmomaxD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := cpu.X[instr.Rs2]
			if int64(v) > int64(t) {
				t = v
			}
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmomaxW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(cpu.X[instr.Rs2])
			if int32(v) > int32(t) {
				t = uint32(v)
			}
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmomaxuD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := cpu.X[instr.Rs2]
			if v > t {
				t = v
			}
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmomaxuW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(cpu.X[instr.Rs2])
			if v > t {
				t = v
			}
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmominD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := cpu.X[instr.Rs2]
			if int64(v) < int64(t) {
				t = v
			}
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmominW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(cpu.X[instr.Rs2])
			if int32(v) < int32(t) {
				t = uint32(v)
			}
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.AmominuD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			t := cpu.X[instr.Rs2]
			if v < t {
				t = v
			}
			err = cpu.MMU.Store64(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

		case isa.AmominuW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			t := uint32(cpu.X[instr.Rs2])
			if uint32(v) < t {
				t = uint32(v)
			}
			err = cpu.MMU.Store32(addr, t)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.LrW:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load32(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

			// Register the reservation.
			cpu.Reservation = addr
			cpu.ReservationValid = true

		case isa.LrD:
			addr := cpu.X[instr.Rs1]
			v, err := cpu.MMU.Load64(addr)
			if err != nil {
				return err
			}
			cpu.X[instr.Rd] = v

			// Register the reservation
			cpu.Reservation = addr
			cpu.ReservationValid = true

		case isa.ScW:
			addr := cpu.X[instr.Rs1]

			// SC succeeds only if the reservation matches.
			if cpu.ReservationValid && cpu.Reservation == addr {
				err := cpu.MMU.Store32(addr, uint32(cpu.X[instr.Rs2]))
				if err != nil {
					cpu.ReservationValid = false
					return err
				}
				cpu.X[instr.Rd] = 0 // 0 = Success
			} else {
				cpu.X[instr.Rd] = 1 // 1 = Failure
			}
			cpu.ReservationValid = false

		case isa.ScD:
			addr := cpu.X[instr.Rs1]

			if cpu.ReservationValid && cpu.Reservation == addr {
				err := cpu.MMU.Store64(addr, cpu.X[instr.Rs2])
				if err != nil {
					cpu.ReservationValid = false
					return err
				}
				cpu.X[instr.Rd] = 0
			} else {
				cpu.X[instr.Rd] = 1
			}
			cpu.ReservationValid = false

			// Extension 'B' Bit Manipulation.

		case isa.Min:
			if int64(cpu.X[instr.Rs1]) < int64(cpu.X[instr.Rs2]) {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs2]
			}

		case isa.Minu:
			if cpu.X[instr.Rs1] < cpu.X[instr.Rs2] {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs2]
			}

		case isa.Max:
			if int64(cpu.X[instr.Rs1]) > int64(cpu.X[instr.Rs2]) {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs2]
			}

		case isa.Maxu:
			if cpu.X[instr.Rs1] > cpu.X[instr.Rs2] {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs2]
			}

		case isa.Rori:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1]>>instr.Imm |
				cpu.X[instr.Rs1]<<(64-instr.Imm)

		case isa.Roriw:
			v := uint32(cpu.X[instr.Rs1])
			v = v>>instr.Imm | v<<(32-instr.Imm)
			cpu.X[instr.Rd] = uint64(int64(int32(v)))

		case isa.Rev8:
			input := cpu.X[instr.Rs1]
			var output uint64

			for i := 0; i < 8; i++ {
				b := input & 0xff
				input >>= 8

				output <<= 8
				output |= b
			}
			cpu.X[instr.Rd] = output

		case isa.SextB:
			cpu.X[instr.Rd] = uint64(int64(int8(cpu.X[instr.Rs1])))

		case isa.SextH:
			cpu.X[instr.Rd] = uint64(int64(int16(cpu.X[instr.Rs1])))

		case isa.Xnor:
			cpu.X[instr.Rd] = ^(cpu.X[instr.Rs1] ^ cpu.X[instr.Rs2])

			// Zicond Extension (Conditional Integer Operations).

		case isa.CzeroEqz:
			if cpu.X[instr.Rs2] == 0 {
				cpu.X[instr.Rd] = 0
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			}

		case isa.CzeroNez:
			if cpu.X[instr.Rs2] != 0 {
				cpu.X[instr.Rd] = 0
			} else {
				cpu.X[instr.Rd] = cpu.X[instr.Rs1]
			}

			// Zbs Extension for Single-bit instructions.

		case isa.Bclr:
			index := cpu.X[instr.Rs2] & 63
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] &^ (uint64(1) << index)

		case isa.Bclri:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] &^ (uint64(1) << instr.Imm)

		case isa.Bext:
			shmat := cpu.X[instr.Rs2] & 0b111111
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] >> shmat & 1

		case isa.Bexti:
			shmat := uint32(instr.Imm)
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] >> shmat & 1

		case isa.Rol:
			shmat := cpu.X[instr.Rs2] & 63
			cpu.X[instr.Rd] = cpu.X[instr.Rs1]<<shmat |
				cpu.X[instr.Rs1]>>(64-shmat)

		case isa.Ror:
			shmat := cpu.X[instr.Rs2] & 63
			cpu.X[instr.Rd] = cpu.X[instr.Rs1]>>shmat |
				cpu.X[instr.Rs1]<<(64-shmat)

		case isa.Binv:
			index := cpu.X[instr.Rs2] & 63
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] ^ uint64(1)<<index

		case isa.Binvi:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] ^ uint64(1)<<instr.Imm

		case isa.Bset:
			shift := cpu.X[instr.Rs2] & 63
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] | uint64(1)<<shift

		case isa.Bseti:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] | uint64(1)<<instr.Imm

			// Zba (Address Generation Instructions) extension.

		case isa.AddUw:
			cpu.X[instr.Rd] = uint64(uint32(cpu.X[instr.Rs1])) +
				cpu.X[instr.Rs2]

		case isa.Andn:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] & ^cpu.X[instr.Rs2]

		case isa.Orn:
			cpu.X[instr.Rd] = cpu.X[instr.Rs1] | ^cpu.X[instr.Rs2]

		case isa.Clz:
			v := cpu.X[instr.Rs1]
			var i uint64
			for i = 0; i < 64; i++ {
				if v&(1<<(63-i)) != 0 {
					break
				}
			}
			cpu.X[instr.Rd] = i

		case isa.Clzw:
			v := cpu.X[instr.Rs1]
			var i uint64
			for i = 0; i < 32; i++ {
				if v&(1<<(31-i)) != 0 {
					break
				}
			}
			cpu.X[instr.Rd] = i

		case isa.Ctzw:
			v := cpu.X[instr.Rs1]
			var i uint64
			for i = 0; i < 32; i++ {
				if v&(1<<i) != 0 {
					break
				}
			}
			cpu.X[instr.Rd] = i

		case isa.Cpopw:
			v := cpu.X[instr.Rs1]
			var count uint64
			for i := 0; i < 32; i++ {
				if v&(1<<i) != 0 {
					count++
				}
			}
			cpu.X[instr.Rd] = count

		case isa.Ctz:
			v := cpu.X[instr.Rs1]
			var i uint64
			for i = 0; i < 64; i++ {
				if v&(1<<i) != 0 {
					break
				}
			}
			cpu.X[instr.Rd] = i

		case isa.Cpop:
			v := cpu.X[instr.Rs1]
			var count uint64
			for i := 0; i < 64; i++ {
				if v&(1<<i) != 0 {
					count++
				}
			}
			cpu.X[instr.Rd] = count

		case isa.Sh1add:
			cpu.X[instr.Rd] = cpu.X[instr.Rs2] + (cpu.X[instr.Rs1] << 1)

		case isa.Sh2add:
			cpu.X[instr.Rd] = cpu.X[instr.Rs2] + (cpu.X[instr.Rs1] << 2)

		case isa.Sh3add:
			cpu.X[instr.Rd] = cpu.X[instr.Rs2] + (cpu.X[instr.Rs1] << 3)

		case isa.Sh1addUw:
			cpu.X[instr.Rd] = cpu.X[instr.Rs2] +
				(uint64(uint32(cpu.X[instr.Rs1])) << 1)

		case isa.Sh2addUw:
			cpu.X[instr.Rd] = cpu.X[instr.Rs2] +
				(uint64(uint32(cpu.X[instr.Rs1])) << 2)

		case isa.Sh3addUw:
			cpu.X[instr.Rd] = cpu.X[instr.Rs2] +
				(uint64(uint32(cpu.X[instr.Rs1])) << 3)

			// Zbb (Basic bit-manipulation) extension.
		case isa.OrcB:
			var result uint64
			for i := 0; i < 8; i++ {
				var v uint64
				if cpu.X[instr.Rs1]>>(i*8)&0xff != 0 {
					v = 0xff
				}
				result |= v << (i * 8)
			}
			cpu.X[instr.Rd] = result

		case isa.Vpu:
			err := cpu.vpu.execute(instr, raw)
			if err != nil {
				return err
			}

		default:
			if isa.Flw <= instr.Op && instr.Op <= isa.FmaddD {
				// Floating point extension.
				err := cpu.floatingPointExtension(instr, raw)
				if err != nil {
					return err
				}
			} else {
				cpu.tracef(raw, instr, "not implemented")
				cpu.Dump(cpu.PC)
				return cpu.Trap(isa.CauseIllegalInstr, uint64(raw),
					fmt.Errorf("instruction %v[0x%x] not implemented yet",
						instr, raw))
			}
		}
		cpu.PC += uint64(size)
	}
}

func (cpu *CPU) floatingPointExtension(instr isa.Instr, raw uint32) error {
	if cpu.mstatus.FS() == isa.RegOff {
		return cpu.Trap(isa.CauseIllegalInstr, uint64(raw), nil)
	}

	// Dirty as a default: #dirty = 38, #clean=15.
	dirty := true

	switch instr.Op {
	case isa.Flw: // F: dirty
		addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
		v32, err := cpu.MMU.Load32(addr)
		if err != nil {
			return err
		}
		f32 := math.Float32frombits(v32)
		cpu.F[instr.Rd] = float64(f32)

	case isa.Fld: // F: dirty
		addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
		v, err := cpu.MMU.Load64(addr)
		if err != nil {
			return err
		}
		cpu.F[instr.Rd] = math.Float64frombits(v)

	case isa.Fsw: // F: clean
		addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
		v := math.Float32bits(float32(cpu.F[instr.Rs2]))
		if err := cpu.MMU.Store32(addr, uint32(v)); err != nil {
			return err
		}
		cpu.ReservationValid = false
		dirty = false

	case isa.Fsd: // F: clean
		addr := uint64(int64(cpu.X[instr.Rs1]) + int64(instr.Imm))
		v := math.Float64bits(cpu.F[instr.Rs2])
		if err := cpu.MMU.Store64(addr, v); err != nil {
			return err
		}
		cpu.ReservationValid = false
		dirty = false

	case isa.FleS: // F: clean
		if float32(cpu.F[instr.Rs1]) <= float32(cpu.F[instr.Rs2]) {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FltS: // F: clean
		if float32(cpu.F[instr.Rs1]) < float32(cpu.F[instr.Rs2]) {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FeqS: // F: clean
		if float32(cpu.F[instr.Rs1]) == float32(cpu.F[instr.Rs2]) {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FaddD: // F: dirty
		cpu.F[instr.Rd] = cpu.F[instr.Rs1] + cpu.F[instr.Rs2]

	case isa.FaddS: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1]) +
			float32(cpu.F[instr.Rs2]))

	case isa.FsubD: // F: dirty
		cpu.F[instr.Rd] = cpu.F[instr.Rs1] - cpu.F[instr.Rs2]

	case isa.FsubS: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1]) -
			float32(cpu.F[instr.Rs2]))

	case isa.FmulD: // F: dirty
		cpu.F[instr.Rd] = cpu.F[instr.Rs1] * cpu.F[instr.Rs2]

	case isa.FmulS: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1]) *
			float32(cpu.F[instr.Rs2]))

	case isa.FdivD: // F: dirty
		cpu.F[instr.Rd] = cpu.F[instr.Rs1] / cpu.F[instr.Rs2]

	case isa.FdivS: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1]) /
			float32(cpu.F[instr.Rs2]))

	case isa.FmsubD: // F: dirty
		cpu.F[instr.Rd] = cpu.F[instr.Rs1]*cpu.F[instr.Rs2] -
			cpu.F[instr.Imm]

	case isa.FmsubS: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1]*cpu.F[instr.Rs2]) -
			float32(cpu.F[instr.Imm]))

	case isa.FnmsubD: // F: dirty
		cpu.F[instr.Rd] = -(cpu.F[instr.Rs1] * cpu.F[instr.Rs2]) +
			cpu.F[instr.Imm]

	case isa.FnmsubS: // F: dirty
		cpu.F[instr.Rd] = float64(-(float32(cpu.F[instr.Rs1]) *
			float32(cpu.F[instr.Rs2])) +
			float32(cpu.F[instr.Imm]))

	case isa.FnmaddD: // F: dirty
		cpu.F[instr.Rd] = -(cpu.F[instr.Rs1] * cpu.F[instr.Rs2]) -
			cpu.F[instr.Imm]

	case isa.FnmaddS: // F: dirty
		cpu.F[instr.Rd] =
			float64(-float32(cpu.F[instr.Rs1]*cpu.F[instr.Rs2]) -
				float32(cpu.F[instr.Imm]))

	case isa.FsqrtS: // F: dirty
		cpu.F[instr.Rd] = float64(float32(math.Sqrt(cpu.F[instr.Rs1])))

	case isa.FsqrtD: // F: dirty
		cpu.F[instr.Rd] = math.Sqrt(cpu.F[instr.Rs1])

	case isa.FleD: // F: clean
		if cpu.F[instr.Rs1] <= cpu.F[instr.Rs2] {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FltD: // F: clean
		if cpu.F[instr.Rs1] < cpu.F[instr.Rs2] {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FeqD: // F: clean
		if cpu.F[instr.Rs1] == cpu.F[instr.Rs2] {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FmvDX: // F: dirty
		cpu.F[instr.Rd] = math.Float64frombits(cpu.X[instr.Rs1])

	case isa.FmvWX: // F: dirty
		v := uint32(cpu.X[instr.Rs1])
		cpu.F[instr.Rd] = float64(math.Float32frombits(v))

	case isa.FmvXD: // F: clean
		cpu.X[instr.Rd] = math.Float64bits(cpu.F[instr.Rs1])
		dirty = false

	case isa.FmvXW: // F: clean
		cpu.X[instr.Rd] = uint64(int64(int32(
			math.Float32bits(float32(cpu.F[instr.Rs1])))))
		dirty = false

	case isa.FclassD: // F: clean
		cpu.X[instr.Rd] = fclassD(cpu.F[instr.Rs1])
		dirty = false

	case isa.FclassS: // F: clean
		cpu.X[instr.Rd] = uint64(fclassS(float32(cpu.F[instr.Rs1])))
		dirty = false

	case isa.FliS, isa.FliD: // F: dirty

		// FliS uses uint32 table but
		// since we convert it to float64, we share the bit-bit table
		// for both instructions.
		cpu.F[instr.Rd] = math.Float64frombits(flid[instr.Rs1])

	case isa.FleqS: // F: clean
		if float32(cpu.F[instr.Rs1]) <= float32(cpu.F[instr.Rs2]) {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FleqD: // F: clean
		if cpu.F[instr.Rs1] <= cpu.F[instr.Rs2] {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FltqD: // F: clean
		if cpu.F[instr.Rs1] < cpu.F[instr.Rs2] {
			cpu.X[instr.Rd] = 1
		} else {
			cpu.X[instr.Rd] = 0
		}
		dirty = false

	case isa.FmaddS: // F: dirty
		// Imm is Rs3
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1])*
			float32(cpu.F[instr.Rs2]) + float32(cpu.F[instr.Imm]))

	case isa.FmaddD: // F: dirty
		// Imm is Rs3
		cpu.F[instr.Rd] = cpu.F[instr.Rs1]*cpu.F[instr.Rs2] +
			cpu.F[instr.Imm]

	case isa.FcvtDL: // F: dirty
		// XXX The rounding mode (RM) is specified in the fcsr
		// (Floating-point Control and Status Register)
		cpu.F[instr.Rd] = float64(int64(cpu.X[instr.Rs1]))

	case isa.FcvtDLu: // F: dirty
		// XXX The rounding mode (RM) is specified in the fcsr
		// (Floating-point Control and Status Register)
		cpu.F[instr.Rd] = float64(cpu.X[instr.Rs1])

	case isa.FcvtDWu: // F: dirty
		cpu.F[instr.Rd] = float64(uint32(cpu.X[instr.Rs1]))

	case isa.FcvtLD: // F: clean
		// XXX If the value is out of range, fcsr.fflags.NV is set
		// to 1
		f := cpu.F[instr.Rs1]
		var v uint64
		if math.IsNaN(f) {
			// RISC-V default NaN value for signed 64-bit
			v = 0x7fffffffffffffff
		} else if f >= math.MaxInt64 {
			// Handles +Inf and positive overflow.
			v = 0x7fffffffffffffff
		} else if f < math.MinInt64 {
			// Handles -Inf and negative overflow.
			v = 0x8000000000000000
		} else {
			v = uint64(int64(f))
		}
		cpu.X[instr.Rd] = v
		dirty = false

	case isa.FcvtLuD: // F: clean
		// XXX If the value is out of range, fcsr.fflags.NV is set
		// to 1
		f := cpu.F[instr.Rs1]
		var v uint64
		if math.IsNaN(f) {
			// RISC-V default NaN value for signed 64-bit
			v = 0xffffffffffffffff
		} else if f >= math.MaxUint64 {
			// Handles +Inf and positive overflow.
			v = 0xffffffffffffffff
		} else if f < 0.0 {
			// Handles -Inf and negative overflow.
			v = 0
		} else {
			v = uint64(f)
		}
		cpu.X[instr.Rd] = v
		dirty = false

	case isa.FcvtWD: // F: clean
		cpu.X[instr.Rd] = uint64(int64(int32(cpu.F[instr.Rs1])))
		dirty = false

	case isa.FcvtWuD: // F: clean
		cpu.X[instr.Rd] = uint64(uint32(cpu.F[instr.Rs1]))
		dirty = false

	case isa.FcvtWS: // F: clean
		cpu.X[instr.Rd] = uint64(int64(int32(cpu.F[instr.Rs1])))
		dirty = false

	case isa.FcvtWuS: // F: clean
		cpu.X[instr.Rd] = uint64(uint32(cpu.F[instr.Rs1]))
		dirty = false

	case isa.FcvtLS: // F: clean
		cpu.X[instr.Rd] = uint64(int64(cpu.F[instr.Rs1]))
		dirty = false

	case isa.FcvtLUS: // F: clean
		cpu.X[instr.Rd] = uint64(cpu.F[instr.Rs1])
		dirty = false

	case isa.FcvtSD: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.F[instr.Rs1]))

	case isa.FcvtSW: // F: dirty
		cpu.F[instr.Rd] = float64(float32(int32(cpu.X[instr.Rs1])))

	case isa.FcvtSWu: // F: dirty
		cpu.F[instr.Rd] = float64(float32(uint32(cpu.X[instr.Rs1])))

	case isa.FcvtSL: // F: dirty
		cpu.F[instr.Rd] = float64(float32(int64(cpu.X[instr.Rs1])))

	case isa.FcvtSLu: // F: dirty
		cpu.F[instr.Rd] = float64(float32(cpu.X[instr.Rs1]))

	case isa.FcvtDS: // F: dirty
		cpu.F[instr.Rd] = cpu.F[instr.Rs1]

	case isa.FcvtDW: // F: dirty
		cpu.F[instr.Rd] = float64(int32(cpu.X[instr.Rs1]))

	case isa.FsgnjD: // F: dirty
		v := math.Float64bits(cpu.F[instr.Rs1])
		b := math.Float64bits(cpu.F[instr.Rs2])

		v &^= 1 << 63
		v |= b & (1 << 63)

		cpu.F[instr.Rd] = math.Float64frombits(v)

	case isa.FsgnjnD: // F: dirty
		v := math.Float64bits(cpu.F[instr.Rs1])
		b := math.Float64bits(cpu.F[instr.Rs2])

		v &^= 1 << 63
		v |= (^b) & (1 << 63) // Inject the inverted sign bit

		cpu.F[instr.Rd] = math.Float64frombits(v)

	case isa.FsgnjxD: // F: dirty
		v := math.Float64bits(cpu.F[instr.Rs1])
		b := math.Float64bits(cpu.F[instr.Rs2])

		vs := v & (1 << 63)
		bs := b & (1 << 63)

		v &^= 1 << 63
		v |= vs ^ bs // XOR the sign bits

		cpu.F[instr.Rd] = math.Float64frombits(v)

	case isa.FsgnjS: // F: dirty
		v := math.Float32bits(float32(cpu.F[instr.Rs1]))
		b := math.Float32bits(float32(cpu.F[instr.Rs2]))

		v &^= 1 << 31
		v |= b & (1 << 31)

		cpu.F[instr.Rd] = float64(math.Float32frombits(v))

	case isa.FsgnjnS: // F: dirty
		v := math.Float32bits(float32(cpu.F[instr.Rs1]))
		b := math.Float32bits(float32(cpu.F[instr.Rs2]))

		v &^= 1 << 31
		v |= (^b) & (1 << 31) // Inject the inverted sign bit

		cpu.F[instr.Rd] = float64(math.Float32frombits(v))

	case isa.FsgnjxS: // F: dirty
		v := math.Float32bits(float32(cpu.F[instr.Rs1]))
		b := math.Float32bits(float32(cpu.F[instr.Rs2]))

		vs := v & (1 << 31)
		bs := b & (1 << 31)

		v &^= 1 << 31
		v |= vs ^ bs

		cpu.F[instr.Rd] = float64(math.Float32frombits(v))

	case isa.FminD: // F: dirty
		if cpu.F[instr.Rs1] < cpu.F[instr.Rs2] {
			cpu.F[instr.Rd] = cpu.F[instr.Rs1]
		} else {
			cpu.F[instr.Rd] = cpu.F[instr.Rs2]
		}

	case isa.FminS: // F: dirty
		if float32(cpu.F[instr.Rs1]) < float32(cpu.F[instr.Rs2]) {
			cpu.F[instr.Rd] = cpu.F[instr.Rs1]
		} else {
			cpu.F[instr.Rd] = cpu.F[instr.Rs2]
		}

	case isa.FmaxD: // F: dirty
		if cpu.F[instr.Rs1] > cpu.F[instr.Rs2] {
			cpu.F[instr.Rd] = cpu.F[instr.Rs1]
		} else {
			cpu.F[instr.Rd] = cpu.F[instr.Rs2]
		}

	case isa.FmaxS: // F: dirty
		if float32(cpu.F[instr.Rs1]) > float32(cpu.F[instr.Rs2]) {
			cpu.F[instr.Rd] = cpu.F[instr.Rs1]
		} else {
			cpu.F[instr.Rd] = cpu.F[instr.Rs2]
		}

	default:
		return cpu.Trap(isa.CauseIllegalInstr, uint64(raw),
			fmt.Errorf("unknown floating point instruction 0x%x", raw))
	}

	if dirty {
		cpu.mstatus.SetFS(isa.RegDirty)
		cpu.mstatus.SetSD(true)
	}

	return nil
}

var flid = [32]uint64{
	0xbff0000000000000, // 0b00000: -1.0
	0x0010000000000000, // 0b00001: minimum positive normal
	0x3ef0000000000000, // 0b00010: 1.0 * 2^-16
	0x3f00000000000000, // 0b00011: 1.0 * 2^-15
	0x3f70000000000000, // 0b00100: 1.0 * 2^-8
	0x3f80000000000000, // 0b00101: 1.0 * 2^-7
	0x3fb0000000000000, // 0b00110: 1.0 * 2^-4
	0x3fc0000000000000, // 0b00111: 1.0 * 2^-3
	0x3fd0000000000000, // 0b01000: 0.25
	0x3fd4000000000000, // 0b01001: 0.3125
	0x3fd8000000000000, // 0b01010: 0.375
	0x3fdc000000000000, // 0b01011: 0.4375
	0x3fe0000000000000, // 0b01100: 0.5
	0x3fe4000000000000, // 0b01101: 0.625
	0x3fe8000000000000, // 0b01110: 0.75
	0x3fec000000000000, // 0b01111: 0.875
	0x3ff0000000000000, // 0b10000: 1.0
	0x3ff4000000000000, // 0b10001: 1.25
	0x3ff8000000000000, // 0b10010: 1.5
	0x3ffc000000000000, // 0b10011: 1.75
	0x4000000000000000, // 0b10100: 2.0
	0x4004000000000000, // 0b10101: 2.5
	0x4008000000000000, // 0b10110: 3
	0x4010000000000000, // 0b10111: 4
	0x4020000000000000, // 0b11000: 8
	0x4030000000000000, // 0b11001: 16
	0x4060000000000000, // 0b11010: 2^7
	0x4070000000000000, // 0b11011: 2^8
	0x40e0000000000000, // 0b11100: 2^15
	0x40f0000000000000, // 0b11101: 2^16
	0x7ff0000000000000, // 0b11110: +inf
	0x7FF8000000000000, // 0b11111: canonical NaN
}

func fclassD(fVal float64) uint64 {
	bits := math.Float64bits(fVal)

	sign := (bits >> 63) == 1
	exponent := (bits >> 52) & 0x7FF
	mantissa := bits & 0xFFFFFFFFFFFFF

	var mask uint64

	if exponent == 0x7FF {
		if mantissa == 0 {
			if sign {
				mask = 1 << 0 // -Infinity
			} else {
				mask = 1 << 7 // +Infinity
			}
		} else {
			// NaN check (Signal vs Quiet)
			// RISC-V typically uses the MSB of the mantissa to denote
			// Quiet NaN (1) vs Signaling NaN (0)
			isQuiet := (mantissa & (1 << 51)) != 0
			if !isQuiet {
				mask = 1 << 8 // Signaling NaN
			} else {
				mask = 1 << 9 // Quiet NaN
			}
		}
	} else if exponent == 0 {
		if mantissa == 0 {
			if sign {
				mask = 1 << 3 // -0
			} else {
				mask = 1 << 4 // +0
			}
		} else {
			if sign {
				mask = 1 << 2 // Negative subnormal
			} else {
				mask = 1 << 5 // Positive subnormal
			}
		}
	} else {
		if sign {
			mask = 1 << 1 // Negative normal
		} else {
			mask = 1 << 6 // Positive normal
		}
	}

	return mask
}

func fclassS(fVal float32) uint32 {
	bits := math.Float32bits(fVal)

	sign := (bits >> 31) == 1
	exponent := (bits >> 23) & 0xFF
	mantissa := bits & 0x7FFFFF

	var mask uint32

	if exponent == 0xFF {
		if mantissa == 0 {
			if sign {
				mask = 1 << 0 // -Infinity
			} else {
				mask = 1 << 7 // +Infinity
			}
		} else {
			// NaN check (Signal vs Quiet)
			// RISC-V uses the MSB of the mantissa (bit 22 for float32)
			isQuiet := (mantissa & (1 << 22)) != 0
			if !isQuiet {
				mask = 1 << 8 // Signaling NaN
			} else {
				mask = 1 << 9 // Quiet NaN
			}
		}
	} else if exponent == 0 {
		if mantissa == 0 {
			if sign {
				mask = 1 << 3 // -0
			} else {
				mask = 1 << 4 // +0
			}
		} else {
			if sign {
				mask = 1 << 2 // Negative subnormal
			} else {
				mask = 1 << 5 // Positive subnormal
			}
		}
	} else {
		if sign {
			mask = 1 << 1 // Negative normal
		} else {
			mask = 1 << 6 // Positive normal
		}
	}

	return mask
}

// ClearInterrupt implements isa.Hart.ClearInterrupt.
func (cpu *CPU) ClearInterrupt(mask uint64) {
	cpu.csr[isa.CsrMip].And(^mask)
}

// SetInterrupt implements isa.Hart.SetInterrupt.
func (cpu *CPU) SetInterrupt(mask uint64) {
	cpu.csr[isa.CsrMip].Or(mask)
	cpu.c.Broadcast()
}

// FuncName maps the pc to its symbol table entry and its virtual
// memory address.
func (cpu *CPU) FuncName(pc uint64) (*SymEntry, uint64) {
	if cpu.Symtab == nil {
		return nil, 0
	}
	// OpenSBI range: no kernel symbols here
	if pc >= 0x80000000 && pc < 0x80200000 {
		return nil, 0
	}
	mapped := pc
	if pc > 0x80200000 && pc < 0x100000000 {
		// Physical address during early boot (MMU off).
		// Kernel is loaded at 0x80200000 physical = 0xffffffff80000000 virtual.
		// delta = 0xffffffff80000000 - 0x80200000 = 0xffffffff7fe00000
		mapped = pc - 0x200000 + 0xffffffff00000000
		log.Printf(" - mapped=%x\n", mapped)
	}
	entry := cpu.Symtab.Resolve(mapped)
	if entry == nil {
		return nil, 0
	}
	return entry, mapped
}

func (cpu *CPU) traceFunc(pc uint64) *SymEntry {
	entry, mapped := cpu.FuncName(pc)
	if entry == nil {
		return nil
	}

	log.Printf("%s%8x  <%s+0x%x>:%s",
		cpu.ColorOn(),
		pc, entry.Name, mapped-entry.Start,
		cpu.ColorOff())

	return entry
}

func (cpu *CPU) tracef(raw uint32, instr isa.Instr,
	format string, args ...interface{}) {

	cpu.trace(raw, instr, fmt.Sprintf(format, args...))
}

func (cpu *CPU) pctracef(pc uint64, raw uint32, instr isa.Instr,
	format string, args ...interface{}) {

	cpu.pctrace(pc, raw, instr, fmt.Sprintf(format, args...))
}

// ColorOn selects the CPU output color based on CPU mode.
func (cpu *CPU) ColorOn() string {
	if !cpuColor {
		return ""
	}
	var color string
	if true {
		switch cpu.Mode() {
		case isa.ModeS:
			color = "30;106" // black/bright cyan
		case isa.ModeM:
			color = "30;103" // black/bright yellow
		default:
			color = "30" // black/white
		}
	} else {
		switch cpu.Mode() {
		case isa.ModeS:
			color = "1;32" // bright green
		case isa.ModeM:
			color = "1;35" // bright magenta
		default:
			color = "30" // black/white
		}
	}
	return fmt.Sprintf("\x1b[%sm", color)
}

// ColorOff clears the CPU output color.
func (cpu *CPU) ColorOff() string {
	if !cpuColor {
		return ""
	}
	return "\x1b[0m"
}

func (cpu *CPU) addLossage(pc uint64, instr isa.Instr) {
	cpu.lossage[cpu.lossageIdx].pc = pc
	cpu.lossage[cpu.lossageIdx].instr = instr
	cpu.lossageIdx = (cpu.lossageIdx + 1) % len(cpu.lossage)
}

// ViewLossage prints the instruction lossage.
func (cpu *CPU) ViewLossage() {
	if !debugLossage || !cpu.DebugLossage {
		return
	}
	i := (cpu.lossageIdx + 1) % len(cpu.lossage)
	for ; i != cpu.lossageIdx; i = (i + 1) % len(cpu.lossage) {
		log.Printf("%08x: %v\n", cpu.lossage[i].pc, cpu.lossage[i].instr)
	}
}

func fmtAddr(addr uint64) string {
	if addr < 0x100000000 {
		return fmt.Sprintf("  %08x", addr)
	} else if addr >= 0xffffffff00000000 {
		return fmt.Sprintf("%16x", addr)
	}
	return fmt.Sprintf("%10x", addr)
}

const (
	commentColumn = 48
	tracePrefix   = "                                                 # "
)

func (cpu *CPU) trace(raw uint32, instr isa.Instr, msg string) {
	cpu.pctrace(cpu.PC, raw, instr, msg)
}

func (cpu *CPU) pctrace(pc uint64, raw uint32, instr isa.Instr, msg string) {
	var line string

	addr := fmtAddr(pc)
	if raw&0b11 == 0b11 {
		line = fmt.Sprintf("%s:  %08x   %v", addr, raw, instr)
	} else {
		line = fmt.Sprintf("%s:  %04x       %v", addr, raw, instr)
	}
	if len(msg) == 0 {

		switch DebugInstrInfo(cpu.csr[isa.CsrGoemuInstrInfo].Load()) {
		case InstrInfoNone:

		case InstrInfoRegs:
			// Trace registers, this is somewhat incomplete.
			switch instr.Op {
			case isa.Auipc:
				msg = fmt.Sprintf("pc=%x, imm=%x", cpu.PC, instr.Imm)

			case isa.Addi:
				msg = fmt.Sprintf("%v=%x, imm=%x",
					instr.Rs1, cpu.X[instr.Rs1], instr.Imm)

			case isa.Jal:
				msg = fmt.Sprintf("imm=%x", instr.Imm)

			default:
				if instr.Rs1 != 0 {
					msg = fmt.Sprintf("%v=%x", instr.Rs1, cpu.X[instr.Rs1])
				}
				if instr.Rs2 != 0 {
					if len(msg) > 0 {
						msg += ","
					}
					msg += fmt.Sprintf("%v=%x", instr.Rs2, cpu.X[instr.Rs2])
				}
			}

		case InstrInfoDesc:
			// Print opcode description i.e. pretty-print.
			desc, ok := isa.OpcodeDescs[instr.Op]
			if ok && instr.Op != cpu.lastDescOp {
				cpu.lastDescOp = instr.Op
				msg = desc
			}

		case InstrInfoVPU:
			// Vector processing unit info.
			if instr.Op == isa.Vpu {
				msg = fmt.Sprintf("vtype=%v, vl=%v", cpu.vpu.VType, cpu.vpu.VL)
			}
		}
	}
	if len(msg) > 0 {
		for len(line)%8 != 0 {
			line += " "
		}
		line += fmt.Sprintf(" # %s", msg)
	}
	log.Printf("%s%s%s", cpu.ColorOn(), line, cpu.ColorOff())
}

func (cpu *CPU) traceRegs() {
	if cpu.regTrace == nil {
		cpu.regTrace = new(regTrace)
		copy(cpu.regTrace.x[:], cpu.X[:])
		copy(cpu.regTrace.f[:], cpu.F[:])

		cpu.regTrace.v = make([]byte, len(cpu.vpu.VRegs))
		copy(cpu.regTrace.v, cpu.vpu.VRegs)
		return
	}

	for i := 0; i < 32; i++ {
		if cpu.X[i] != cpu.regTrace.x[i] {
			log.Printf("%v%v=%016x\n", tracePrefix, isa.Register(i), cpu.X[i])
			cpu.regTrace.x[i] = cpu.X[i]
		}
	}
	for i := 0; i < 32; i++ {
		if cpu.F[i] != cpu.regTrace.f[i] {
			log.Printf("%vF%d=%016v\n", tracePrefix, i, cpu.F[i])
			cpu.regTrace.f[i] = cpu.F[i]
		}
	}
	for i := 0; i < 32; i++ {
		s := i * int(VLENB)
		e := (i + 1) * int(VLENB)
		if !bytes.Equal(cpu.vpu.VRegs[s:e], cpu.regTrace.v[s:e]) {
			log.Printf("%vv%d=%016x\n", tracePrefix, i, cpu.vpu.VRegs[s:e])
			copy(cpu.regTrace.v[s:e], cpu.vpu.VRegs[s:e])
		}
	}
}

type regTrace struct {
	x [32]uint64
	f [32]float64
	v []byte
}

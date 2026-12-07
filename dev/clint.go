//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package dev

import (
	"log"

	"github.com/markkurossi/riscv/isa"
)

// CLINT memory offsets.
const (
	CLINTOfsMsip     = 0x00000
	CLINTOfsMtimecmp = 0x04000
	CLINTOfsMtime    = 0x0bff8
	CLINTSize        = 0x10000

	clintDebug = false
)

// CLINT implements core-local interruptor.
type CLINT struct {
	Hart  isa.Hart
	Start uint64
	End   uint64

	Msip     uint64
	Mtimecmp uint64
	Mtime    uint64
}

// Halt implements MMU.Halt.
func (clint *CLINT) Halt() error {
	return nil
}

// Contains implements MMIO.Contains.
func (clint *CLINT) Contains(paddr, size uint64) bool {
	return paddr >= clint.Start && paddr+size <= clint.End
}

// Tick explicitly syncs the CLINT internal counter with the main engine clock
// and re-evaluates the Machine Timer Interrupt (MTIP) line status.
func (clint *CLINT) Tick(now uint64) {
	clint.Mtime = now

	// Check if the timer threshold has been reached or passed
	if clint.Mtime >= clint.Mtimecmp {
		// Assert Machine Timer Interrupt Pending (Bit 7 of mip)
		clint.Hart.SetInterrupt(isa.IntMTIP)
	} else {
		// Clear the line if the deadline was moved forward into the future
		clint.Hart.ClearInterrupt(isa.IntMTIP)
	}
}

func (clint *CLINT) load(paddr, size uint64) (uint64, error) {
	if !clint.Contains(paddr, size) {
		return 0, clint.Hart.Trap(isa.CauseLoadPageFault, paddr, nil)
	}

	ofs := paddr - clint.Start
	var v uint64

	switch ofs {
	case CLINTOfsMsip:
		v = clint.Msip

	case CLINTOfsMtimecmp:
		v = clint.Mtimecmp

	case CLINTOfsMtime:
		// Dynamic sync before read ensures OpenSBI gets the exact current time
		clint.Mtime = clint.Hart.Now()
		v = clint.Mtime

	default:
		// Support split 32-bit register window accesses commonly used
		// by kernels
		if ofs >= CLINTOfsMtimecmp && ofs < CLINTOfsMtimecmp+8 {
			v = clint.Mtimecmp
			if ofs&4 != 0 {
				v >>= 32
			}
		} else if ofs >= CLINTOfsMtime && ofs < CLINTOfsMtime+8 {
			clint.Mtime = clint.Hart.Now()
			v = clint.Mtime
			if ofs&4 != 0 {
				v >>= 32
			}
		} else {
			log.Printf("CLINT: load: unknown register %x", ofs)
		}
	}

	if clintDebug {
		log.Printf("CLINT.load(%x): %x", ofs, v)
	}

	return v, nil
}

func (clint *CLINT) store(paddr, size, v uint64) error {
	if !clint.Contains(paddr, size) {
		return clint.Hart.Trap(isa.CauseStorePageFault, paddr, nil)
	}
	ofs := paddr - clint.Start

	if clintDebug {
		log.Printf("CLINT.store(%x): %x", ofs, v)
	}

	switch ofs {
	case CLINTOfsMsip:
		clint.Msip = v
		if clint.Msip&1 != 0 {
			// Machine Software Interrupt (Bit 3)
			clint.Hart.SetInterrupt(isa.IntMSIP)
		} else {
			clint.Hart.ClearInterrupt(isa.IntMSIP)
		}

	case CLINTOfsMtimecmp:
		clint.Mtimecmp = v
		clint.Tick(clint.Hart.Now())

	case CLINTOfsMtime:
		clint.Mtime = v
		clint.Tick(clint.Mtime)

	default:
		// Handle partial 32-bit lower/upper sub-word register writes
		if ofs >= CLINTOfsMtimecmp && ofs < CLINTOfsMtimecmp+8 {
			clint.Mtimecmp = updateRegisterHalf(clint.Mtimecmp, ofs, v)
			clint.Tick(clint.Hart.Now())
		} else if ofs >= CLINTOfsMtime && ofs < CLINTOfsMtime+8 {
			clint.Mtime = updateRegisterHalf(clint.Mtime, ofs, v)
			clint.Tick(clint.Mtime)
		} else {
			log.Printf("CLINT: store: unknown register %x = %x", ofs, v)
		}
	}

	return nil
}

// Helper to merge 32-bit aligned MMIO writes into our 64-bit fields safely
func updateRegisterHalf(current uint64, offset uint64, val uint64) uint64 {
	if offset&4 != 0 {
		return (current & 0xffffffff) | (val << 32)
	}
	return (current & 0xffffffff00000000) | (val & 0xffffffff)
}

// Load8 implements MMIO.Load8.
func (clint *CLINT) Load8(paddr uint64) (uint8, error) {
	v, err := clint.load(paddr, 1)
	if err != nil {
		return 0, err
	}
	return uint8(v), nil
}

// Load16 implements MMIO.Load16.
func (clint *CLINT) Load16(paddr uint64) (uint16, error) {
	v, err := clint.load(paddr, 2)
	if err != nil {
		return 0, err
	}
	return uint16(v), nil
}

// Load32 implements MMIO.Load32.
func (clint *CLINT) Load32(paddr uint64) (uint32, error) {
	v, err := clint.load(paddr, 4)
	if err != nil {
		return 0, err
	}
	return uint32(v), nil
}

// Load64 implements MMIO.Load64.
func (clint *CLINT) Load64(paddr uint64) (uint64, error) {
	return clint.load(paddr, 8)
}

// Store8 implements MMIO.Store8.
func (clint *CLINT) Store8(paddr uint64, v uint8) error {
	return clint.store(paddr, 1, uint64(v))
}

// Store16 implements MMIO.Store16.
func (clint *CLINT) Store16(paddr uint64, v uint16) error {
	return clint.store(paddr, 2, uint64(v))
}

// Store32 implements MMIO.Store32.
func (clint *CLINT) Store32(paddr uint64, v uint32) error {
	return clint.store(paddr, 4, uint64(v))
}

// Store64 implements MMIO.Store64.
func (clint *CLINT) Store64(paddr uint64, v uint64) error {
	return clint.store(paddr, 8, v)
}

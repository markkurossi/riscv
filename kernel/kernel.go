//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package kernel implements the emulator kernel.
package kernel

import (
	"github.com/markkurossi/riscv"
)

// Kernel implements emulator kernel.
type Kernel struct {
	riscv.Params

	NextPID uint64

	VMA       []*VMA
	HeapStart uint64
	HeapEnd   uint64
	MmapStart uint64
	MmapEnd   uint64
}

// NewProcess creates a new process.
func (kern *Kernel) NewProcess(tg *Process) *Process {
	proc := &Process{
		Kernel: kern,
		PID:    kern.NextPID,
		Ktrace: kern.Ktrace,
	}
	kern.NextPID++

	if tg != nil {
		proc.TGID = tg.TGID
	} else {
		proc.TGID = proc.PID
	}

	return proc
}

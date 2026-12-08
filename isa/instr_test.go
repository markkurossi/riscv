//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package isa

import (
	"fmt"
	"testing"
)

func TestOpNameLen(t *testing.T) {
	var maxLen int
	var max []string

	var checkInfo = func(name string) {
		l := len(name)
		if l > maxLen {
			maxLen = l
			max = nil
		}
		if l == maxLen {
			max = append(max, name)
		}
	}

	for _, name := range Opcodes {
		checkInfo(name)
	}
	for _, name := range VpuOpcodes {
		checkInfo(name)
	}
	if maxLen != maxOpNameLen {
		t.Errorf("maxOpNameLen=%v but len(%v)=%v", maxOpNameLen, max, maxLen)
	}
}

func TestOpCount(t *testing.T) {
	if Debug != 215 {
		t.Errorf("max op %v = %d", Debug, int(Debug))
	}
}

func TestVpuOpCount(t *testing.T) {
	last := VwsllVi
	if last != 153 {
		t.Errorf("max op %v = %d", last, int(last))
	}
}

const (
	NumFPU  = 84
	NumVPU  = 643
	NumBase = 228
)

func TestOpCounts(t *testing.T) {
	var opCounts = func(class string, total, impl int) {
		fmt.Printf("| %s | %5v | %4v | %6.2f |\n",
			class, total, impl, float64(impl)/float64(total)*100)
	}

	fmt.Printf("| Class | Count | Impl |      %% |\n")
	fmt.Printf("|:-----:|------:|-----:|-------:|\n")

	fpu := FclassD - Flw + 1
	base := Vpu - fpu

	opCounts("Base ", NumBase, int(base))
	opCounts("FPU  ", NumFPU, int(fpu))
	opCounts("VPU  ", NumVPU, int(VwsllVi))
}

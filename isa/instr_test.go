//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package isa

import (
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
	if Debug != 214 {
		t.Errorf("max op %v = %d", Vpu, int(Vpu))
	}
}

func TestVpuOpCount(t *testing.T) {
	last := VwsllVi
	if last != 151 {
		t.Errorf("max op %v = %d", last, int(last))
	}
}

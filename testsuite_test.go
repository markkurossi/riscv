//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package riscv

import (
	"bytes"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/markkurossi/riscv/cpu"
	"github.com/markkurossi/riscv/dev"
	"github.com/markkurossi/riscv/isa"
	"github.com/markkurossi/riscv/memory"
)

var (
	instret uint64
	runtime time.Duration
)

var skipISA = map[string]uint64{
	"Makefile":                         0,
	"hypervisor-p-2-stage_translation": 0,
	"hypervisor-p-2-stage_translation_implicit_load_error":           0,
	"hypervisor-p-2-stage_translation_implicit_load_error_hs":        0,
	"hypervisor-svadu-p-2-stage_translation_implicit_store_error":    0,
	"hypervisor-svadu-p-2-stage_translation_implicit_store_error_hs": 0,
	"rv64si-p-dirty":       0,
	"rv64ssvnapot-p-napot": 0,

	// Zbb - basic bit manipulation.
	"rv64uzbb-p-rolw": 0,
	"rv64uzbb-p-rorw": 0,

	// Zbc - carry-less multiplication
	"rv64uzbc-p-clmul":  0,
	"rv64uzbc-p-clmulh": 0,
	"rv64uzbc-p-clmulr": 0,

	// Zbkb - bit-manipulation for Cryptography
	"rv64uzbkb-p-brev8": 0,
	"rv64uzbkb-p-pack":  0,
	"rv64uzbkb-p-packh": 0,
	"rv64uzbkb-p-packw": 0,

	// Zbkx - crossbar permutations
	"rv64uzbkx-p-xperm4": 0,
	"rv64uzbkx-p-xperm8": 0,

	// Zfh extension - 16 bit floating points.
	"rv64uzfh-p-fadd":     0,
	"rv64uzfh-p-fclass":   0,
	"rv64uzfh-p-fcmp":     0,
	"rv64uzfh-p-fcvt":     0,
	"rv64uzfh-p-fcvt_w":   0,
	"rv64uzfh-p-fdiv":     0,
	"rv64uzfh-p-fmadd":    0,
	"rv64uzfh-p-fmin":     0,
	"rv64uzfh-p-ldst":     0,
	"rv64uzfh-p-move":     0,
	"rv64uzfh-p-recoding": 0,

	// page cache zeroing bugs.
	"rv64mzicbo-p-zero": 1,

	// Floating point entropy fixes.
	"rv64ud-p-fadd":   3,
	"rv64ud-p-fcmp":   10,
	"rv64ud-p-fcvt":   12,
	"rv64ud-p-fcvt_w": 2,
	"rv64ud-p-fdiv":   2,
	"rv64ud-p-fmadd":  3,
	"rv64ud-p-fmin":   20,
	"rv64ud-p-ldst":   3,
	"rv64ud-p-move":   40,
	"rv64uf-p-fadd":   3,
	"rv64uf-p-fclass": 10,
	"rv64uf-p-fcmp":   10,
	"rv64uf-p-fcvt_w": 2,
	"rv64uf-p-fdiv":   2,
	"rv64uf-p-fmadd":  3,
	"rv64uf-p-fmin":   20,
	"rv64uf-p-move":   3,
}

func TestISA(t *testing.T) {
	testSuite(t, "testdata/isa", skipISA)
}

var skipVPU = map[string]uint64{
	// Floating point entropy fixes.

	"vfadd_vv-0": 24,
	"vfadd_vv-1": 25,
	"vfadd_vv-2": 7,
	"vfadd_vv-3": 5,
	"vfadd_vv-4": 5,

	"vfsub_vv-0": 28,
	"vfsub_vv-1": 29,
	"vfsub_vv-2": 15,
	"vfsub_vv-3": 7,
	"vfsub_vv-4": 7,

	"vfdiv_vv-0": 14,
	"vfdiv_vv-1": 14,
	"vfdiv_vv-2": 6,
	"vfdiv_vv-3": 7,
	"vfdiv_vv-4": 7,

	"vfmul_vv-0": 26,
	"vfmul_vv-1": 27,
	"vfmul_vv-2": 11,
	"vfmul_vv-3": 7,
	"vfmul_vv-4": 7,

	"vfmadd_vv-0": 28,
	"vfmadd_vv-1": 29,
	"vfmadd_vv-2": 15,
	"vfmadd_vv-3": 7,
	"vfmadd_vv-4": 7,

	"vfnmsub_vv-0": 24,
	"vfnmsub_vv-1": 25,
	"vfnmsub_vv-2": 7,
	"vfnmsub_vv-3": 7,
	"vfnmsub_vv-4": 7,

	"vfmacc_vv-0": 26,
	"vfmacc_vv-1": 27,
	"vfmacc_vv-2": 11,
	"vfmacc_vv-3": 7,
	"vfmacc_vv-4": 7,

	"vfcvt_f_xu_v-0": 14,
	"vfcvt_f_xu_v-1": 122,
	"vfcvt_f_xu_v-2": 74,
	"vfcvt_f_xu_v-3": 2,

	"vfcvt_f_x_v-0": 14,
	"vfcvt_f_x_v-1": 122,
	"vfcvt_f_x_v-2": 74,
	"vfcvt_f_x_v-3": 2,

	"vfncvt_f_f_w-0": 16,
	"vfncvt_f_f_w-1": 47,

	"vfncvt_rtz_x_f_w-0": 225,
}

func TestVPU(t *testing.T) {
	testSuite(t, "testdata/vpu", skipVPU)
	t.Logf("instret: %v, runtime: %v, MIPS: %.2f\n",
		instret, runtime,
		float64(instret/1000000.0)/float64(runtime/time.Second))

}

func testSuite(t *testing.T, dir string, skip map[string]uint64) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var count, success, known, unimplemented, failure, panic int
	for _, entry := range entries {
		name := entry.Name()
		file := filepath.Join(dir, name)
		if strings.HasSuffix(file, ".dump") {
			continue
		}
		fi, err := os.Stat(file)
		if err != nil {
			t.Errorf("%v: %v", name, err)
			continue
		}
		if fi.IsDir() {
			continue
		}
		expect, ok := skip[name]
		if ok && expect == 0 {
			continue
		}
		count++
		ok, assertion, err := runTest(t, file)
		if err != nil {
			t.Logf("%v: %v", entry.Name(), err)
			panic++
		} else if ok {
			success++
		} else if assertion == expect {
			known++
		} else if assertion > 600 {
			t.Errorf("%v: unimpl %v", file, assertion)
			unimplemented++
		} else {
			t.Errorf("%v: assertion %v", file, assertion)
			failure++
		}
	}
	t.Logf("%v tests, %v ok, %v known, %v unimpl, %v fail, %v panic",
		count, success, known, unimplemented, failure, panic)
}

func runTest(t *testing.T, file string) (bool, uint64, error) {
	mem := memory.New(memory.RAMBase, 0x2000000)

	hart := cpu.New(mem)
	hart.SetMode(isa.ModeM)

	htif, entry, err := loadELF(hart, mem, file)
	if err != nil {
		return false, 0, err
	}

	hart.PC = entry

	err = hart.Run()
	if err != nil {
		return false, 0, err
	}

	instret += hart.Instret
	runtime += hart.Runtime

	if htif.ExitStatus != 1 {
		return false, htif.ExitStatus >> 1, nil
	}

	return true, 0, nil
}

func loadELF(hart *cpu.CPU, mem *memory.Memory, file string) (
	*dev.HTIF, uint64, error) {

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, 0, err
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	for _, prog := range f.Progs {
		switch prog.Type {
		case elf.PT_LOAD:
			if !mem.Contains(prog.Paddr) ||
				!mem.Contains(prog.Paddr+prog.Memsz-1) {
				return nil, 0, fmt.Errorf("prog out of range: %x...%x",
					prog.Paddr, prog.Paddr+prog.Memsz)
			}
			n, err := prog.ReadAt(mem.RAM[mem.Offset(prog.Paddr):], 0)
			if n == 0 && err != nil {
				return nil, 0, err
			}
		}
	}
	symbols, err := f.Symbols()
	if err != nil {
		return nil, 0, err
	}
	var toAddr, toSize, fromAddr, fromSize uint64
	for _, sym := range symbols {
		switch sym.Name {
		case "tohost":
			toAddr = sym.Value
			toSize = sym.Size
		case "fromhost":
			fromAddr = sym.Value
			fromSize = sym.Size
		}
	}
	if false {
		fmt.Printf("Entry: %x\n", f.Entry)
		fmt.Printf("Symbols:\n")
		fmt.Printf(" - tohost  : %x/%x\n", toAddr, toSize)
		fmt.Printf(" - fromhost: %x/%x\n", fromAddr, fromSize)
	}

	if toAddr == 0 {
		return nil, 0, fmt.Errorf("tohost undefined")
	}

	var start uint64
	var size uint64

	if toAddr < fromAddr {
		start = toAddr
		size = fromAddr + fromSize - toAddr
	} else {
		start = fromAddr
		size = toAddr + toSize - fromAddr
	}

	htif := dev.NewHTIF(hart, start, size, toAddr, fromAddr, mem)

	hart.MMU.Overlay = htif

	return htif, f.Entry, nil
}

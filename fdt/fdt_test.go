//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package fdt implements Flattened Device Tree (FDT).
package fdt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
)

const (
	RAMBaseAddr    = 0x80000000
	ClintBaseAddr  = 0x02000000
	ClintSize      = 0x000c0000
	VIRTIOBaseAddr = 0x40010000
	VIRTIOSize     = 0x1000
	VirtualIOIrq   = 1
	PLICBaseAddr   = 0x40100000
	PLICSize       = 0x00400000
	RtcFreq        = 10000000
)

func TestFDT(t *testing.T) {

	curPHandle := uint32(1)

	fdt := New()

	fdt.Root.
		PropU32("#address-cells", 2).
		PropU32("#size-cells", 2).
		PropStr("compatible", "ucbbar,riscvemu-bar_dev").
		PropStr("model", "ucbbar,riscvemu-bare")

	cpus := fdt.Root.ChildNode("cpus").
		PropU32("#address-cells", 1).
		PropU32("#size-cells", 0).
		PropU32("timebase-frequency", RtcFreq)

	maxXLen := 128 * 1024 * 1024
	misa := 19
	isaString := fmt.Sprintf("rv%d", maxXLen)
	for i := 0; i < 26; i++ {
		if misa&(1<<i) != 0 {
			isaString += string('a' + byte(i))
		}
	}
	cpus.ChildAddrNode("cpu", 0).
		PropStr("device_type", "cpu").
		PropU32("reg", 0).
		PropStr("status", "okay").
		PropStr("compatible", "riscv").
		PropStr("riscv,isa", isaString).
		PropStr("mmu-type", "riscv,sv48").
		PropU32("clock-frequency", 2000000000)

	intCPHandle := curPHandle
	curPHandle++

	cpus.ChildNode("interrupt-controller").
		PropU32("#interrupt-cells", 1).
		Prop("interrupt-controller").
		PropStr("compatible", "riscv,cpu-intc").
		PropU32("phandle", intCPHandle)

	kernelStart := uint64(12)
	kernelSize := uint64(1024 * 1024 * 16)

	fdt.Root.ChildAddrNode("memory", RAMBaseAddr).
		PropStr("device_type", "memory").
		PropArr("reg",
			uint32(kernelStart>>32),
			uint32(kernelStart),
			uint32(kernelStart+kernelSize>>32),
			uint32(kernelStart+kernelSize))

	fdt.Root.ChildNode("htif").
		PropStr("compatible", "ucb,htif0")

	soc := fdt.Root.ChildNode("soc").
		PropU32("#address-cells", 2).
		PropU32("#size-cells", 2).
		PropStrLst("compatible", "ucbbar,riscvemu-bar-soc", "simple-bus")

	soc.ChildAddrNode("clint", ClintBaseAddr).
		PropStr("compatible", "riscv,clint0").
		PropArr("interrupts-extended",
			intCPHandle, 3,
			intCPHandle, 7).
		PropArrU64("reg", ClintBaseAddr, ClintSize)

	plicPHandle := curPHandle

	soc.ChildAddrNode("plic", PLICBaseAddr).
		PropU32("#interrupt-cells", 1).
		Prop("interrupt-controller").
		PropStr("compatible", "riscv,plic0").
		PropU32("riscv,ndev", 31).
		PropArrU64("reg", PLICBaseAddr, PLICSize).
		PropArr("interrupts-extended",
			intCPHandle, 9,
			intCPHandle, 11).
		PropU32("phandle", plicPHandle)

	for i := 0; i < 3; i++ {
		soc.ChildAddrNode("virtio", uint64(VIRTIOBaseAddr+i*VIRTIOSize)).
			PropStr("compatible", "virtio,mmio").
			PropArrU64("reg", uint64(VIRTIOBaseAddr+i*VIRTIOSize), VIRTIOSize).
			PropArr("interrupts-extended", plicPHandle, VirtualIOIrq+uint32(i))
	}

	fdt.Root.ChildNode("chosen").
		PropStr("bootargs", "loglevel=3 console=hvc0 root=/dev/vda rw").
		PropArrU64("riscv,kernel-start", kernelStart).
		PropArrU64("riscv,kernel-end", kernelStart+kernelSize).
		PropArrU64("linux,initrd-start", 10).
		PropArrU64("linux,initrd-end", 10+30)

	data := fdt.Flatten()

	if false {
		fmt.Printf("binary:\n%s", hex.Dump(data))
	}

	expected := []byte{
		0xf9, 0x61, 0x0d, 0xff, 0x2d, 0x5e, 0x4b, 0xd2,
		0xd1, 0x8f, 0x1b, 0x6f, 0x11, 0xfd, 0xd0, 0xf2,
		0xa8, 0xff, 0x4c, 0x7b, 0x62, 0x82, 0x1b, 0x15,
		0x30, 0x9c, 0x21, 0x7e, 0x45, 0x4f, 0xd7, 0x6f,
	}

	sum := sha256.Sum256(data)
	if !bytes.Equal(sum[:], expected) {
		t.Errorf("got %x, expected %x", sum, expected)
	}

	os.WriteFile("test.dtb", data, 0666)
}

//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package fdt implements Flattened Device Tree (FDT) creation and
// serialization.
package fdt

import (
	"bytes"
	"encoding/binary"
)

var (
	bo = binary.BigEndian

	tagBeginNode = []byte{0x00, 0x00, 0x00, 0x01}
	tagEndNode   = []byte{0x00, 0x00, 0x00, 0x02}
	tagProp      = []byte{0x00, 0x00, 0x00, 0x03}
	tagNop       = []byte{0x00, 0x00, 0x00, 0x04}
	tagEnd       = []byte{0x00, 0x00, 0x00, 0x09}
)

// FDT implements a flattened device tree.
type FDT struct {
	MemReserve []ReserveEntry
	Root       *Node
	strings    *bytes.Buffer
	stringIdx  map[string]uint32
	buf        [8]byte
}

// New creates a new flattened device tree.
func New() *FDT {
	return &FDT{
		Root: NewNode(""),
	}
}

// ReserveEntry implements a memory reservation block.
type ReserveEntry struct {
	Address uint64
	Size    uint64
}

// Flatten serializes the device tree.
func (fdt *FDT) Flatten() []byte {
	fdt.strings = new(bytes.Buffer)
	fdt.stringIdx = make(map[string]uint32)

	out := new(bytes.Buffer)

	// Allocate header.
	for i := 0; i < 5; i++ {
		out.Write(fdt.buf[:])
	}

	// Memory reservation block. The list is terminated by and empty
	// entry.
	offMemRsvmap := out.Len()
	fdt.MemReserve = append(fdt.MemReserve, ReserveEntry{})
	for _, mem := range fdt.MemReserve {
		fdt.putUint64(out, mem.Address)
		fdt.putUint64(out, mem.Size)
	}

	offDTStruct := out.Len()
	fdt.Root.flatten(fdt, out)
	out.Write(tagEnd)
	sizeDTStruct := out.Len() - offDTStruct

	align(out, 4)

	offDTStrings := out.Len()
	stringsBlock := fdt.strings.Bytes()
	sizeDTStrings := len(stringsBlock)
	out.Write(stringsBlock)

	align(out, 4)

	data := out.Bytes()

	// Populate header.
	bo.PutUint32(data[0:], 0xd00dfeed)             // magic
	bo.PutUint32(data[4:], uint32(len(data)))      // totalsize
	bo.PutUint32(data[8:], uint32(offDTStruct))    // off_dt_struct
	bo.PutUint32(data[12:], uint32(offDTStrings))  // off_dt_strings
	bo.PutUint32(data[16:], uint32(offMemRsvmap))  // off_mem_rsvmap
	bo.PutUint32(data[20:], 17)                    // version
	bo.PutUint32(data[24:], 16)                    // last_comp_version
	bo.PutUint32(data[28:], 0)                     // boot_cpuid_phys
	bo.PutUint32(data[32:], uint32(sizeDTStrings)) // size_dt_strings
	bo.PutUint32(data[36:], uint32(sizeDTStruct))  // size_dt_struct

	return data
}

func align(o *bytes.Buffer, n int) {
	for o.Len()%n != 0 {
		o.WriteByte(0)
	}
}

func (fdt *FDT) putUint32(o *bytes.Buffer, v uint32) {
	bo.PutUint32(fdt.buf[:], v)
	o.Write(fdt.buf[:4])
}

func (fdt *FDT) putUint64(o *bytes.Buffer, v uint64) {
	bo.PutUint64(fdt.buf[:], v)
	o.Write(fdt.buf[:8])
}

func (fdt *FDT) intern(name string) uint32 {
	idx, ok := fdt.stringIdx[name]
	if !ok {
		idx = uint32(fdt.strings.Len())
		fdt.stringIdx[name] = idx

		fdt.strings.Write([]byte(name))
		fdt.strings.WriteByte(0)
	}
	return idx
}

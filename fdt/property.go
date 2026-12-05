//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package fdt

import (
	"bytes"
)

// Property implements node properties.
type Property interface {
	flatten(fdt *FDT, o *bytes.Buffer)
}

var (
	_ Property = &prop{}
	_ Property = &propU32{}
	_ Property = &propU64{}
	_ Property = &propStr{}
	_ Property = &propArr{}
	_ Property = &propStrLst{}
)

type prop struct {
	name string
}

func (p prop) flatten(fdt *FDT, o *bytes.Buffer) {
	nameoff := fdt.intern(p.name)

	fdt.putUint32(o, 0)
	fdt.putUint32(o, nameoff)
}

type propU32 struct {
	name string
	v    uint32
}

func (p propU32) flatten(fdt *FDT, o *bytes.Buffer) {
	nameoff := fdt.intern(p.name)

	fdt.putUint32(o, 4)
	fdt.putUint32(o, nameoff)
	fdt.putUint32(o, p.v)
}

type propU64 struct {
	name string
	v    uint64
}

func (p propU64) flatten(fdt *FDT, o *bytes.Buffer) {
	nameoff := fdt.intern(p.name)

	fdt.putUint32(o, 8)
	fdt.putUint32(o, nameoff)
	fdt.putUint64(o, p.v)
}

type propStr struct {
	name string
	v    string
}

func (p propStr) flatten(fdt *FDT, o *bytes.Buffer) {
	nameoff := fdt.intern(p.name)
	data := []byte(p.v)
	data = append(data, 0)

	fdt.putUint32(o, uint32(len(data)))
	fdt.putUint32(o, nameoff)
	o.Write(data)
	align(o, 4)
}

type propArr struct {
	name string
	arr  []uint32
}

func (p propArr) flatten(fdt *FDT, o *bytes.Buffer) {
	nameoff := fdt.intern(p.name)

	fdt.putUint32(o, uint32(len(p.arr)*4))
	fdt.putUint32(o, nameoff)

	for _, v := range p.arr {
		fdt.putUint32(o, v)
	}
}

type propStrLst struct {
	name string
	lst  []string
}

func (p propStrLst) flatten(fdt *FDT, o *bytes.Buffer) {
	nameoff := fdt.intern(p.name)

	var data []byte
	for _, str := range p.lst {
		data = append(data, []byte(str)...)
		data = append(data, 0)
	}

	fdt.putUint32(o, uint32(len(data)))
	fdt.putUint32(o, nameoff)
	o.Write(data)
	align(o, 4)
}

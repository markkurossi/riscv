//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

//go:build amd64 || arm64

package memory

import (
	"unsafe"
)

// Uint16 gets uint16 value from the buffer buf offset ofs.
func Uint16(buf []byte, ofs uint64) uint16 {
	ptr := unsafe.Add(unsafe.Pointer(unsafe.SliceData(buf)), ofs)
	return *(*uint16)(ptr)
}

// Uint32 gets uint32 value from the buffer buf offset ofs.
func Uint32(buf []byte, ofs uint64) uint32 {
	ptr := unsafe.Add(unsafe.Pointer(unsafe.SliceData(buf)), ofs)
	return *(*uint32)(ptr)
}

// Uint64 gets uint64 value from the buffer buf offset ofs.
func Uint64(buf []byte, ofs uint64) uint64 {
	ptr := unsafe.Add(unsafe.Pointer(unsafe.SliceData(buf)), ofs)
	return *(*uint64)(ptr)
}

// PutUint16 puts uint16 value to the buffer buf offset ofs.
func PutUint16(buf []byte, ofs uint64, v uint16) {
	ptr := unsafe.Add(unsafe.Pointer(unsafe.SliceData(buf)), ofs)
	*(*uint16)(ptr) = v
}

// PutUint32 puts uint32 value to the buffer buf offset ofs.
func PutUint32(buf []byte, ofs uint64, v uint32) {
	ptr := unsafe.Add(unsafe.Pointer(unsafe.SliceData(buf)), ofs)
	*(*uint32)(ptr) = v
}

// PutUint64 puts uint64 value to the buffer buf offset ofs.
func PutUint64(buf []byte, ofs, v uint64) {
	ptr := unsafe.Add(unsafe.Pointer(unsafe.SliceData(buf)), ofs)
	*(*uint64)(ptr) = v
}

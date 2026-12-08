//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

// Package virtio implements the Virtual I/O Device (VIRTIO) Version 1.1.
package virtio

//lint:file-ignore ST1003 to match the C coding style for constants.

import (
	"encoding/binary"
	"fmt"
	"strings"
	"sync"

	"github.com/markkurossi/riscv/dev"
	"github.com/markkurossi/riscv/isa"
	"github.com/markkurossi/riscv/logger"
	"github.com/markkurossi/riscv/memory"
	"github.com/markkurossi/riscv/mmu"
)

var (
	vioBO = binary.LittleEndian
)

// Virtio constants.
const (
	Magic    = 0x74726976 // "virt"
	Version  = 0x2
	VendorID = 0x476f4d55 // "GoMU"

	VIRTIO_F_INDIRECT_DESC = 28
	VIRTIO_F_VERSION_1     = 32

	queueNumMax = 512
)

const (
	// ACKNOWLEDGE indicates that the guest OS has found the device
	// and recognized it as a valid virtio device.
	ACKNOWLEDGE uint32 = 1

	// DRIVER indicates that the guest OS knows how to drive the
	// device. Note: There could be a significant (or infinite) delay
	// before setting this bit. For example, under Linux, drivers can
	// be loadable modules.
	DRIVER uint32 = 2

	// FAILED indicates that something went wrong in the guest, and it
	// has given up on the device. This could be an internal error, or
	// the driver didn’t like the device for some reason, or even a
	// fatal error during device operation.
	FAILED uint32 = 128

	// FEATURES_OK indicates that the driver has acknowledged all the
	// features it understands, and feature negotiation is complete.
	FEATURES_OK uint32 = 8

	// DRIVER_OK indicates that the driver is set up and ready to
	// drive the device.
	DRIVER_OK uint32 = 4

	// DEVICE_NEEDS_RESET indicates that the device has experienced an
	// error from which it can’t recover.
	DEVICE_NEEDS_RESET uint32 = 64
)

func statusString(status uint32) string {
	var result []string

	if status&ACKNOWLEDGE != 0 {
		result = append(result, "ACKNOWLEDGE")
	}
	if status&DRIVER != 0 {
		result = append(result, "DRIVER")
	}
	if status&FAILED != 0 {
		result = append(result, "FAILED")
	}
	if status&FEATURES_OK != 0 {
		result = append(result, "FEATURES_OK")
	}
	if status&DRIVER_OK != 0 {
		result = append(result, "DRIVER_OK")
	}
	if status&DEVICE_NEEDS_RESET != 0 {
		result = append(result, "DEVICE_NEEDS_RESET")
	}

	return strings.Join(result, ",")
}

// FileSize specifies a file (or data transfer) size in bytes.
type FileSize uint64

func (s FileSize) String() string {
	if s > 1000*1000*1000*1000 {
		return fmt.Sprintf("%d TB", s/(1000*1000*1000*1000))
	} else if s > 1000*1000*1000 {
		return fmt.Sprintf("%d GB", s/(1000*1000*1000))
	} else if s > 1000*1000 {
		return fmt.Sprintf("%d MB", s/(1000*1000))
	} else if s > 1000 {
		return fmt.Sprintf("%d kB", s/1000)
	} else {
		return fmt.Sprintf("%d B", s)
	}
}

var (
	_ mmu.MMIO = &MMIO{}
)

// MMIO implements the virtio MMIO transport.
type MMIO struct {
	logger.Log
	M        sync.Mutex
	C        *sync.Cond
	DeviceID uint32
	Features uint32
	Hart     isa.Hart
	Start    uint64
	End      uint64
	Plic     *dev.PLIC
	IRQ      uint32
	Mem      *memory.Memory
	Handler  Handler

	// CompatMode accepts non-compliant drivers:
	//  - MMIO version 2 not negotiating VIRTIO_F_VERSION_1 (Xv6)
	CompatMode bool

	// VendorID provides an override for the MMIO vendor ID. This
	// value is used if it is non-zero. Otherwise the global VendorID
	// value is used.
	VendorID uint32

	shmSel uint32
	SHM    map[uint32]*mmu.SHM

	deviceFeaturesSel uint32
	driverFeaturesSel uint32
	driverFeatures    [2]uint32
	status            uint32
	interruptStatus   uint32

	queueSel uint32
	queues   []*Queue
}

// AssignSHM assignes shared memory regions into memory, starting from
// the address base.
func (vio *MMIO) AssignSHM(base uint64) uint64 {
	for _, shm := range vio.SHM {
		shm.Start += base
		shm.End += base

		base = shm.End
	}

	return base
}

// DriverOK tests if the driver is OK and ready to process device
// events.
func (vio *MMIO) DriverOK() bool {
	return vio.status&DRIVER_OK != 0
}

// Handler defines the virtio device handler.
type Handler interface {
	Ready()
	Reset() error
	DeviceStats()
	ExecuteDescriptorChain(vq *Queue, idx uint16) (uint32, error)
}

// Device returns the MMIO device.
func (vio *MMIO) Device() *MMIO {
	return vio
}

// Init initializes the MMIO transport with numQueues queues.
func (vio *MMIO) Init(numQueues int) {
	vio.C = sync.NewCond(&vio.M)

	for idx := range numQueues {
		vio.queues = append(vio.queues, &Queue{
			MMIO:  vio,
			Index: uint32(idx),
		})
	}
}

// Stats print device statistics.
func (vio *MMIO) Stats() {
	vio.Handler.DeviceStats()
}

// Halt implements mmu.MMIO.Halt.
func (vio *MMIO) Halt() error {
	return nil
}

// Contains implements mmu.MMIO.Contains.
func (vio *MMIO) Contains(paddr, size uint64) bool {
	return vio.Start <= paddr && paddr+size <= vio.End
}

// Load8 implements mmu.MMIO.Load8.
func (vio *MMIO) Load8(paddr uint64) (uint8, error) {
	return 0, fmt.Errorf("MMIO.Load8(%x)", paddr-vio.Start)
}

// Load16 implements mmu.MMIO.Load16.
func (vio *MMIO) Load16(paddr uint64) (uint16, error) {
	return 0, fmt.Errorf("MMIO.Load16(%x)", paddr-vio.Start)
}

// Load32 implements mmu.MMIO.Load32.
func (vio *MMIO) Load32(paddr uint64) (uint32, error) {
	offset := paddr - vio.Start
	vio.Debugf("Load32(%v)", mmioReg(offset))

	vio.M.Lock()
	defer vio.M.Unlock()

	switch offset {
	case 0x000:
		return Magic, nil
	case 0x004:
		return Version, nil
	case 0x008:
		return vio.DeviceID, nil

	case 0x00c:
		if vio.VendorID != 0 {
			return vio.VendorID, nil
		}
		return VendorID, nil

	case 0x010: // DeviceFeatures
		switch vio.deviceFeaturesSel {
		case 0:
			// Bits 0-31: device specific features.
			return vio.Features, nil
		case 1:
			// Bits 32-63: Generic VirtIO features.
			// Bit 32 is VIRTIO_F_VERSION_1 (1 << 0 of this upper page)
			return 1 << 0, nil
		}

	case 0x034: // QueueNumMax
		if vio.queueSel < uint32(len(vio.queues)) {
			return queueNumMax, nil
		}
		return 0, nil

	case 0x044: // QueueReady
		if vio.queueSel < uint32(len(vio.queues)) {
			return vio.queues[vio.queueSel].Ready, nil
		}
		return 0, nil

	case 0x060: // InterruptStatus
		return vio.interruptStatus, nil

	case 0x070: // Status
		vio.Debugf("Load32(%v) => %v[0x%x]\n", mmioReg(offset),
			statusString(vio.status), vio.status)
		return vio.status, nil

		// Shared memory region 64 bit long length.
		//
		// These registers return the length of the shared memory
		// region in bytes, as defined by the device for the region
		// selected by the SHMSel register. The lower 32 bits of the
		// length are read from SHMLenLow and the higher 32 bits from
		// SHMLenHigh. Reading from a non-existent region (i.e. where
		// the ID written to SHMSel is unused) results in a length of
		// -1.

	case 0x0b0: // SHMLenLow
		shm, ok := vio.SHM[vio.shmSel]
		if !ok {
			return 0xffffffff, nil
		}
		l := shm.End - shm.Start
		v := uint32(l)
		vio.Debugf("Load32(%v) => %x\n", mmioReg(offset), v)
		return v, nil

	case 0x0b4: // SHMLenHigh
		shm, ok := vio.SHM[vio.shmSel]
		if !ok {
			return 0xffffffff, nil
		}
		l := shm.End - shm.Start
		v := uint32(l >> 32)
		vio.Debugf("Load32(%v) => %x\n", mmioReg(offset), v)
		return v, nil

		// Shared memory region 64 bit long physical address
		//
		// The driver reads these registers to discover the base
		// address of the region in physical address space. This
		// address is chosen by the device (or other part of the
		// VMM). The lower 32 bits of the address are read from
		// SHMBaseLow with the higher 32 bits from
		// SHMBaseHigh. Reading from a non-existent region (i.e. where
		// the ID written to SHMSel is unused) results in a base
		// address of 0xffffffffffffffff.

	case 0x0b8: // SHMBaseLow
		shm, ok := vio.SHM[vio.shmSel]
		if !ok {
			return 0xffffffff, nil
		}
		v := uint32(shm.Start)
		vio.Debugf("Load32(%v) => %x\n", mmioReg(offset), v)
		return v, nil

	case 0x0bc: // SHMBaseHigh
		shm, ok := vio.SHM[vio.shmSel]
		if !ok {
			return 0xffffffff, nil
		}
		v := uint32(shm.Start >> 32)
		vio.Debugf("Load32(%v) => %x\n", mmioReg(offset), v)
		return v, nil
	}
	return 0, nil
}

// Load64 implements mmu.MMIO.Load64.
func (vio *MMIO) Load64(paddr uint64) (uint64, error) {
	return 0, fmt.Errorf("MMIO.Load64(%x)", paddr-vio.Start)
}

// Store8 implements mmu.MMIO.Store8.
func (vio *MMIO) Store8(paddr uint64, v uint8) error {
	return fmt.Errorf("MMIO.Store8(%x, 0x%02x)", paddr-vio.Start, v)
}

// Store16 implements mmu.MMIO.Store16.
func (vio *MMIO) Store16(paddr uint64, v uint16) error {
	return fmt.Errorf("MMIO.Store16(%x, 0x%04x)", paddr-vio.Start, v)
}

// Store32 implements mmu.MMIO.Store32.
func (vio *MMIO) Store32(paddr uint64, v uint32) error {
	offset := paddr - vio.Start
	vio.Debugf("Store32(%v, 0x%08x)", mmioReg(offset), v)

	vio.M.Lock()
	defer vio.M.Unlock()

	switch offset {
	case 0x014: // DeviceFeaturesSel
		vio.deviceFeaturesSel = v

	case 0x024: // DriverFeaturesSel
		vio.driverFeaturesSel = v

	case 0x020: // DriverFeatures
		if vio.driverFeaturesSel < 2 {
			vio.driverFeatures[vio.driverFeaturesSel] = v
		}

	case 0x030: // QueueSel
		vio.queueSel = v

	case 0x038: // QueueNum (Guest setting chosen queue size)
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].Num = v
		}

	case 0x044: // QueueReady
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].Ready = v
		}

	case 0x050: // QueueNotify
		vio.ProcessQueue(v)

	case 0x064: // InterruptACK The guest writes a bitmask of the bits
		vio.Debugf("InterruptACK status=%x", vio.interruptStatus)

		// it has acknowledged and wants cleared
		vio.interruptStatus &^= v
		vio.Debugf("interruptStatus: %x\n", vio.interruptStatus)

		// If the guest has cleared all active interrupts, we can
		// de-assert the PLIC line
		if vio.interruptStatus == 0 {
			// Lower the interrupt line
			vio.Debugf("clearing PLIC interrupt %v", vio.IRQ)
			vio.Plic.SetInterruptRequest(vio.IRQ, false)
		} else {
			vio.Debugf("setting PLIC interrupt %v", vio.IRQ)
			vio.Plic.SetInterruptRequest(vio.IRQ, true)
		}

	case 0x070: // Status
		if v == 0 {
			// Guest requested a device reset

			if err := vio.Handler.Reset(); err != nil {
				return err
			}
			vio.Plic.Reset(vio.IRQ)

			vio.deviceFeaturesSel = 0
			vio.driverFeaturesSel = 0
			vio.driverFeatures[0] = 0
			vio.driverFeatures[1] = 0
			vio.status = 0
			vio.interruptStatus = 0
			vio.queueSel = 0

			for idx := range vio.queues {
				vio.queues[idx].Num = 0
				vio.queues[idx].Ready = 0
				vio.queues[idx].DescPhys = 0
				vio.queues[idx].AvailPhys = 0
				vio.queues[idx].UsedPhys = 0
				vio.queues[idx].lastAvailIdx = 0
			}

			return nil
		}

		// Standard status update protocol sequence
		vio.status |= v

		if v&FEATURES_OK != 0 {
			// Validate that the driver acknowledged
			// VIRTIO_F_VERSION_1 (bit 32 -> page 1, bit 0).
			if (vio.driverFeatures[1] & 1) == 0 {
				if vio.CompatMode {
					// Version 2 driver did not negotiate
					// VIRTIO_F_VERSION_1. Report an error but accept
					// features; this allows us to run Xv6.
					vio.Errorf("VIRTIO_F_VERSION_1 not negotiated; " +
						"allowing for compat mode")
				} else {
					vio.status &= ^FEATURES_OK
				}
			}
		}
		if v&DRIVER_OK != 0 {
			vio.Handler.Ready()
		}

		// Buffer Base Address Registers (rv64 writes lower then upper halves)

	case 0x080: // QueueDescLow
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].DescPhys =
				(vio.queues[vio.queueSel].DescPhys & 0xffffffff00000000) |
					uint64(v)
		}

	case 0x084: // QueueDescHigh
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].DescPhys =
				(vio.queues[vio.queueSel].DescPhys & 0x00000000ffffffff) |
					(uint64(v) << 32)
		}

	case 0x090: // QueueDriverLow (Available Ring)
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].AvailPhys =
				(vio.queues[vio.queueSel].AvailPhys & 0xffffffff00000000) |
					uint64(v)
		}

	case 0x094: // QueueDriverHigh
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].AvailPhys =
				(vio.queues[vio.queueSel].AvailPhys & 0x00000000ffffffff) |
					(uint64(v) << 32)
		}

	case 0x0a0: // QueueDeviceLow (Used Ring)
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].UsedPhys =
				(vio.queues[vio.queueSel].UsedPhys & 0xffffffff00000000) |
					uint64(v)
		}

	case 0x0a4: // QueueDeviceHigh
		if vio.queueSel < uint32(len(vio.queues)) {
			vio.queues[vio.queueSel].UsedPhys =
				(vio.queues[vio.queueSel].UsedPhys & 0x00000000ffffffff) |
					(uint64(v) << 32)
		}

	case 0x0ac: // SHMSel
		vio.shmSel = v
	}
	return nil
}

// Store64 implements mmu.MMIO.Store64.
func (vio *MMIO) Store64(paddr uint64, v uint64) error {
	return fmt.Errorf("MMIO.Store64(%x, 0x%016x)", paddr-vio.Start, v)
}

func (vio *MMIO) guestData(addr, l uint64) ([]byte, error) {
	if !vio.Mem.Contains(addr) {
		return nil, fmt.Errorf("invalid addr %x", addr)
	}
	ofs := vio.Mem.Offset(addr)
	return vio.Mem.RAM[ofs : ofs+l], nil
}

func (vio *MMIO) readGuestUint8(addr uint64) (uint8, error) {
	if !vio.Mem.Contains(addr) {
		return 0, fmt.Errorf("invalid addr %x", addr)
	}
	return vio.Mem.RAM[vio.Mem.Offset(addr)], nil
}

func (vio *MMIO) readGuestUint16(addr uint64) (uint16, error) {
	if !vio.Mem.Contains(addr) {
		return 0, fmt.Errorf("invalid addr %x", addr)
	}
	return vio.Mem.BO.Uint16(vio.Mem.RAM[vio.Mem.Offset(addr):]), nil
}

func (vio *MMIO) readGuestUint32(addr uint64) (uint32, error) {
	if !vio.Mem.Contains(addr) {
		return 0, fmt.Errorf("invalid addr %x", addr)
	}
	return vio.Mem.BO.Uint32(vio.Mem.RAM[vio.Mem.Offset(addr):]), nil
}

func (vio *MMIO) readGuestUint64(addr uint64) (uint64, error) {
	if !vio.Mem.Contains(addr) {
		return 0, fmt.Errorf("invalid addr %x", addr)
	}
	return vio.Mem.BO.Uint64(vio.Mem.RAM[vio.Mem.Offset(addr):]), nil
}

func (vio *MMIO) writeGuestUint8(addr uint64, v uint8) error {
	if !vio.Mem.Contains(addr) {
		return fmt.Errorf("invalid addr %x", addr)
	}
	vio.Mem.RAM[vio.Mem.Offset(addr)] = v

	return nil
}

func (vio *MMIO) writeGuestUint16(addr uint64, v uint16) error {
	if !vio.Mem.Contains(addr) {
		return fmt.Errorf("invalid addr %x", addr)
	}
	vio.Mem.BO.PutUint16(vio.Mem.RAM[vio.Mem.Offset(addr):], v)

	return nil
}

func (vio *MMIO) writeGuestUint32(addr uint64, v uint32) error {
	if !vio.Mem.Contains(addr) {
		return fmt.Errorf("invalid addr %x", addr)
	}
	vio.Mem.BO.PutUint32(vio.Mem.RAM[vio.Mem.Offset(addr):], v)

	return nil
}

// ProcessQueue processes the next request from the virtio queue idx.
func (vio *MMIO) ProcessQueue(idx uint32) {
	vio.Debugf("ProcessQueue(%v)", idx)

	if idx >= uint32(len(vio.queues)) {
		vio.Errorf("invalid queue index  %v", idx)
		return
	}

	vq := vio.queues[idx]
	if vq.Ready == 0 {
		vio.Debugf("queue %v not ready", idx)
		return
	}
	availIdxAddr := vq.AvailPhys + 2

	// Read the boundary target limit from the driver.
	availIdx, err := vio.readGuestUint16(availIdxAddr)
	if err != nil {
		vio.Errorf("guest memory access: %v", err)
		return
	}

	// Read the baseline state of the used index ring counter before
	// looping.
	usedIdxAddr := vq.UsedPhys + 2
	usedIdx, err := vio.readGuestUint16(usedIdxAddr)
	if err != nil {
		vio.Errorf("guest memory access: %v", err)
		return
	}

	var processedAny bool

	// Process all pending descriptors currently batched in this pass.
	for vq.lastAvailIdx != availIdx {
		ringOffset := uint64(uint32(vq.lastAvailIdx) % vq.Num)
		ringElementPhys := vq.AvailPhys + 4 + (ringOffset * 2)
		descHeadIdx, err := vio.readGuestUint16(ringElementPhys)
		if err != nil {
			vio.Errorf("guest memory access: %v", err)
			return
		}

		transferred, err := vio.Handler.ExecuteDescriptorChain(vq, descHeadIdx)
		if err != nil {
			vio.Errorf("execute descriptor chain: %v", err)
			return
		}
		if transferred == 0 {
			// Asynchronous processing, this entry is not completed.
			vio.Debugf("chain idx=%v asynchronous processing", descHeadIdx)
		} else {
			// Descriptor completed synchronously.
			elemAddr := vq.UsedPhys + 4 + (uint64(uint32(usedIdx)%vq.Num) * 8)
			vio.writeGuestUint32(elemAddr, uint32(descHeadIdx))
			vio.writeGuestUint32(elemAddr+4, transferred)

			usedIdx++
			processedAny = true
		}

		vq.lastAvailIdx++
	}

	if processedAny {
		// Flush the index batch change back to guest memory.
		vio.writeGuestUint16(usedIdxAddr, usedIdx)

		// Read the guest's Available Ring flags (offset 0 of
		// AvailPhys) to see if they have suppressed interrupts.
		availFlags, err := vio.readGuestUint16(vq.AvailPhys)
		if err != nil {
			vio.Errorf("guest memory access: %v", err)
			return
		}

		// Bit 0 of avail ring flags is VIRTQ_AVAIL_F_NO_INTERRUPT (1)
		if (availFlags & 1) == 0 {
			// Only inject the interrupt if the driver hasn't
			// explicitly suppressed it!
			vio.interruptStatus |= 0x1
			vio.Plic.SetInterruptRequest(vio.IRQ, true)
		}
	}
}

// CompleteDescriptor completes descriptor desc with transferred tx
// bytes. The MMIO.M must be held when this is called.
func (vio *MMIO) CompleteDescriptor(vq *Queue, desc uint16, tx uint32) {
	// Get used ring index.
	usedIdxAddr := vq.UsedPhys + 2
	usedIdx, err := vio.readGuestUint16(usedIdxAddr)
	if err != nil {
		vio.Errorf("read guest memory: %v", err)
		return
	}

	// Write completed descriptor to used ring.
	elemAddr := vq.UsedPhys + 4 + (uint64(uint32(usedIdx)%vq.Num) * 8)
	err = vio.writeGuestUint32(elemAddr, uint32(desc))
	if err != nil {
		vio.Errorf("write guest memory: %v", err)
		return
	}
	err = vio.writeGuestUint32(elemAddr+4, tx)
	if err != nil {
		vio.Errorf("write guest memory: %v", err)
		return
	}

	// Notify guest about this completed request.
	usedIdx++
	err = vio.writeGuestUint16(usedIdxAddr, usedIdx)
	if err != nil {
		vio.Errorf("write guest memory: %v", err)
		return
	}

	// Check if guest has suppressed interrupts.
	availFlags, err := vio.readGuestUint16(vq.AvailPhys)
	if err != nil {
		vio.Errorf("read guest memory: %v", err)
		return
	}

	if availFlags&1 == 0 {
		vio.interruptStatus |= 0x1
		vio.Plic.SetInterruptRequest(vio.IRQ, true)
	}
}

var mmioRegs = map[uint64]string{
	0x000: "Magic",
	0x004: "Version",
	0x008: "DeviceID",
	0x00c: "VendorID",
	0x010: "DeviceFeatures",
	0x014: "DeviceFeaturesSel",
	0x020: "DriverFeatures",
	0x024: "DriverFeaturesSel",
	0x030: "QueueSel",
	0x034: "QueueNumMax",
	0x038: "QueueNum",
	0x044: "QueueReady",
	0x050: "QueueNotify",
	0x060: "InterruptStatus",
	0x064: "InterruptACK",
	0x070: "Status",
	0x080: "QueueDescLow",
	0x084: "QueueDescHigh",
	0x090: "QueueDriverLow",
	0x094: "QueueDriverHigh",
	0x0a0: "QueueDeviceLow",
	0x0a4: "QueueDeviceHigh",
	0x0ac: "SHMSel",
	0x0b0: "SHMLenLow",
	0x0b4: "SHMLenHigh",
	0x0b8: "SHMBaseLow",
	0x0bc: "SHMBaseHigh",
	0x0fc: "ConfigGeneration",
}

func mmioReg(ofs uint64) string {
	name, ok := mmioRegs[ofs]
	if ok {
		return fmt.Sprintf("%v[0x%03x]", name, ofs)
	}
	return fmt.Sprintf("0x%03x", ofs)
}

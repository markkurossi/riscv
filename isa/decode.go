//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package isa

import (
	"encoding/binary"
	"fmt"
)

var (
	bo       = binary.LittleEndian
	rvcTable [65536]Instr
)

func init() {
	for i := 0; i < 65536; i++ {
		instr, err := DecodeC(uint16(i))
		if err == nil {
			rvcTable[i] = instr
		}
	}
}

// DecodeCFast implements a fast O(1) decoding of the compressed
// instruction raw. The fast decoding uses a pre-computed
// 65536-element array that maps raw instruction values into the
// decoded instructions.
func DecodeCFast(raw uint16) Instr {
	return rvcTable[raw]
}

var compressedRegisters = [8]Register{
	S0, S1, A0, A1, A2, A3, A4, A5,
}

// DecodeC decodes the compressed instruction raw.
func DecodeC(raw uint16) (Instr, error) {
	var instr Instr

	if raw&0b11 == 0b11 || raw == 0 {
		return instr, fmt.Errorf("illegal 16-bit instruction: raw=%04x", raw)
	}

	rds1 := Register(raw >> 7 & 0b11111)
	rs2 := Register(raw >> 2 & 0b11111)
	funct3 := raw >> 13 & 0b111

	// Switch by quadrants.
	switch raw & 0b11 {
	case 0b00: // Quadrant 0
		switch funct3 {
		case 0b000: // C.ADDI4SPN
			instr.Imm = int32(raw&0b1000000)>>4 |
				int32(raw&0b100000)>>2 |
				int32(raw&0b11000_00000000)>>7 |
				int32(raw&0b111_10000000)>>1
			instr.Rd = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = Sp
			instr.Op = Addi

		case 0b001: // C.FLD
			instr.Rd = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b1100000)<<1
			instr.Op = Fld

		case 0b010: // C.LW
			instr.Rd = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b1000000)>>4 |
				int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b100000)<<1
			instr.Op = Lw

		case 0b011: // C.LD
			instr.Rd = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b1100000)<<1
			instr.Op = Ld

		case 0b100:
			// "Zc*" Extension for Code Size Reduction.
			//
			// At this point, we have resolved quadrant Q0 [1:0] and
			// funct3 [15:13].
			f3 := raw >> 10 & 0b111
			switch f3 {
			case 0b000: // C.LBU
				instr.Rd = compressedRegisters[raw>>2&0b111]
				instr.Rs1 = compressedRegisters[raw>>7&0b111]
				instr.Imm = int32(raw>>6&0b1) | int32(raw>>4&0b10)
				instr.Op = Lbu

			case 0b001: // C.LHU / C.LH
				instr.Rd = compressedRegisters[raw>>2&0b111]
				instr.Rs1 = compressedRegisters[raw>>7&0b111]
				instr.Imm = int32(raw >> 4 & 0b10)
				if raw&0b1000000 == 0 {
					instr.Op = Lhu
				} else {
					instr.Op = Lh
				}

			case 0b010: // C.SB
				instr.Rs1 = compressedRegisters[raw>>7&0b111]
				instr.Rs2 = compressedRegisters[raw>>2&0b111]
				instr.Imm = int32(raw>>6&0b1) | int32(raw>>4&0b10)
				instr.Op = Sb

			case 0b011: // C.SH
				if raw&0b1000000 == 0 {
					instr.Rs1 = compressedRegisters[raw>>7&0b111]
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Imm = int32(raw >> 4 & 0b10)
					instr.Op = Sh
				} else {
					return instr, fmt.Errorf("zc*: Q0/%03b/%03b, raw=%04x",
						funct3, f3, raw)
				}

			default:
				return instr, fmt.Errorf("zc*: Q0/%03b, raw=%04x",
					funct3, raw)
			}

		case 0b101: // C.FSD
			instr.Rs2 = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b1100000)<<1
			instr.Op = Fsd

		case 0b110: // C.SW
			instr.Rs2 = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b1000000)>>4 |
				int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b100000)<<1
			instr.Op = Sw

		case 0b111: // C.SD
			instr.Rs2 = compressedRegisters[raw>>2&0b111]
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b1100000)<<1
			instr.Op = Sd

		default:
			return instr, fmt.Errorf("c: Q0/%03b, raw=%04x", funct3, raw)
		}

	case 0b01: // Quadrant 1
		switch funct3 {
		case 0b000: // C.ADDI / C.NOP
			instr.Rd = rds1
			instr.Rs1 = rds1
			instr.Imm = int32(raw&0b1111100)>>2 |
				int32(raw&0b10000_00000000)>>7
			if instr.Imm&0b100000 != 0 {
				// XXX change all sign extends to use this pattern
				instr.Imm |= ^int32(0b111111)
			}
			instr.Op = Addi

		case 0b001: // C.ADDIW
			instr.Rd = rds1
			instr.Rs1 = rds1
			instr.Imm = int32(raw&0b1111100)>>2 |
				int32(raw&0b10000_00000000)>>7
			if instr.Imm&0b100000 != 0 {
				instr.Imm |= ^int32(0b111111)

			}
			instr.Op = Addiw

		case 0b010: // C.LI
			instr.Rd = rds1
			instr.Rs1 = Zero
			instr.Imm = int32(raw&0b1111100)>>2 |
				int32(raw&0b10000_00000000)>>7
			if instr.Imm&0b100000 != 0 {
				instr.Imm |= ^int32(0b111111)
			}
			instr.Op = Addi

		case 0b011: // C.ADDI16SP / C.LUI
			instr.Rd = rds1
			if rds1 == 2 {
				// C.ADDI16SP
				instr.Imm = int32(raw&0b1000000)>>2 |
					int32(raw&0b100)<<3 |
					int32(raw&0b100000)<<1 |
					int32(raw&0b11000)<<4 |
					int32(raw&0b10000_00000000)>>3
				if instr.Imm&0b1000000000 != 0 {
					instr.Imm |= int32(-1) << 10
				}
				instr.Rs1 = Sp
				instr.Op = Addi
			} else {
				// C.LUI
				instr.Rd = rds1
				instr.Imm = int32(raw&0b1111100)<<10 |
					int32(raw&0b10000_00000000)<<5
				if instr.Imm&0b10_00000000_00000000 != 0 {
					instr.Imm |= int32(-1) << 18
				}
				instr.Op = Lui
			}

		case 0b100:
			funct2 := raw >> 10 & 0b11
			switch funct2 {
			case 0b00: // C.SRLI
				instr.Rd = compressedRegisters[raw>>7&0b111]
				instr.Rs1 = instr.Rd
				instr.Imm = int32(raw&0b1111100)>>2 |
					int32(raw&0b10000_00000000)>>7
				instr.Op = Srli

			case 0b01: // C.SRAI
				instr.Rd = compressedRegisters[raw>>7&0b111]
				instr.Rs1 = instr.Rd
				instr.Imm = int32(raw&0b1111100)>>2 |
					int32(raw&0b10000_00000000)>>7
				instr.Op = Srai

			case 0b10: // C.ANDI
				instr.Rd = compressedRegisters[raw>>7&0b111]
				instr.Rs1 = instr.Rd
				instr.Imm = int32(raw&0b1111100)>>2 |
					int32(raw&0b10000_00000000)>>7
				if instr.Imm&0b100000 != 0 {
					instr.Imm |= int32(-1) << 6
				}
				instr.Op = Andi

			case 0b11:
				f3 := (raw >> 5 & 0b11) | (raw >> 10 & 0b100)
				switch f3 {
				case 0b000: // C.SUB
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = Sub

				case 0b001: // C.XOR
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = Xor

				case 0b010: // C.OR
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = Or

				case 0b011: // C.AND
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = And

				case 0b100: // C.SUBW
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = Subw

				case 0b101: // C.ADDW
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = Addw

				case 0b110: // C.MUL
					// "Zc*" Extension for Code Size Reduction.
					instr.Rd = compressedRegisters[raw>>7&0b111]
					instr.Rs1 = instr.Rd
					instr.Rs2 = compressedRegisters[raw>>2&0b111]
					instr.Op = Mul

				case 0b111:
					// "Zc*" Extension for Code Size Reduction.
					//
					// At this point, we have resolved quadrant Q1 [1:0] and
					// bits [15:10] and [6:5].
					switch raw >> 2 & 0b111 {
					case 0b000: // C.ZEXT.B
						instr.Rd = compressedRegisters[raw>>7&0b111]
						instr.Rs1 = instr.Rd
						instr.Rs2 = Zero
						instr.Imm = 0xff
						instr.Op = Andi

					case 0b001: // C.SEXT.B
						instr.Rd = compressedRegisters[raw>>7&0b111]
						instr.Rs1 = instr.Rd
						instr.Rs2 = Zero
						instr.Op = SextB

					case 0b010: // C.ZEXT.H
						instr.Rd = compressedRegisters[raw>>7&0b111]
						instr.Rs1 = instr.Rd
						instr.Rs2 = Zero
						instr.Imm = 0xffff
						instr.Op = Andi

					case 0b011: // C.SEXT.H
						instr.Rd = compressedRegisters[raw>>7&0b111]
						instr.Rs1 = instr.Rd
						instr.Rs2 = Zero
						instr.Op = SextH

					case 0b100: // C.ZEXT.W
						instr.Rd = compressedRegisters[raw>>7&0b111]
						instr.Rs1 = instr.Rd
						instr.Rs2 = Zero
						instr.Op = AddUw

					case 0b101: // C.NOT
						instr.Rd = compressedRegisters[raw>>7&0b111]
						instr.Rs1 = instr.Rd
						instr.Rs2 = Zero
						instr.Imm = -1
						instr.Op = Xori

					default:
						return instr,
							fmt.Errorf("zcb: Q1/100/11/%03b, raw=%04x", f3, raw)
					}

				default:
					return instr, fmt.Errorf("c: Q1/100/11/%03b, raw=%04x",
						f3, raw)
				}

			default:
				return instr,
					fmt.Errorf("c: Q1/%03b/%02b, raw=%04x", funct3, funct2, raw)
			}

		case 0b101: // C.J
			instr.Imm = int32(raw&0b111000)>>2 |
				int32(raw&0b1000_00000000)>>7 |
				int32(raw&0b100)<<3 |
				int32(raw&0b10000000)>>1 |
				int32(raw&0b1000000)<<1 |
				int32(raw&0b110_00000000)>>1 |
				int32(raw&0b1_00000000)<<2 |
				int32(raw&0b10000_00000000)>>1
			if instr.Imm&0b1000_00000000 != 0 {
				instr.Imm |= ^int32(0b1111_11111111)
			}
			instr.Op = Jal

		case 0b110, 0b111: // C.BEQZ / C.BNEZ
			instr.Rs1 = compressedRegisters[raw>>7&0b111]
			instr.Imm = int32(raw&0b11000)>>2 |
				int32(raw&0b1100_00000000)>>7 |
				int32(raw&0b100)<<3 |
				int32(raw&0b1100000)<<1 |
				int32(raw&0b10000_00000000)>>4
			if instr.Imm&0b1_00000000 != 0 {
				instr.Imm |= ^int32(0b11111111)
			}
			if funct3 == 0b110 {
				// C.BEQZ
				instr.Op = Beq
			} else {
				// C.BNEZ
				instr.Op = Bne
			}

		default:
			return instr,
				fmt.Errorf("c: Q1/%03b, raw=%04x", funct3, raw)
		}

	case 0b10: // Quadrant 2
		switch funct3 {
		case 0b000: // C.SLLI
			instr.Rd = rds1
			instr.Rs1 = rds1
			instr.Imm = int32(raw&0b1111100)>>2 |
				int32(raw&0b10000_00000000)>>7
			instr.Op = Slli

		case 0b001: // C.FLDSP
			instr.Imm = int32(raw&0b11100)<<4 |
				int32(raw&0b1100000)>>2 |
				int32(raw&0b10000_00000000)>>7
			instr.Rd = rds1
			instr.Rs1 = Sp
			instr.Op = Fld

		case 0b010: // C.LWSP
			instr.Imm = int32(raw&0b1110000)>>2 |
				int32(raw&0b10000_00000000)>>7 |
				int32(raw&0b1100)<<4
			instr.Rd = rds1
			instr.Rs1 = Sp
			instr.Op = Lw

		case 0b011: // C.LDSP
			instr.Imm = int32(raw&0b11100)<<4 |
				int32(raw&0b1100000)>>2 |
				int32(raw&0b10000_00000000)>>7
			instr.Rd = rds1
			instr.Rs1 = Sp
			instr.Op = Ld

		case 0b100:
			if raw&0b10000_00000000 == 0 {
				if rds1 != 0 {
					if rs2 == 0 {
						// C.JR
						instr.Rs1 = rds1
						instr.Op = Jalr
					} else {
						// C.MV
						instr.Rd = rds1
						instr.Rs2 = rs2
						instr.Op = Add
					}
				} else {
					return instr, fmt.Errorf("c: Q2, raw=%04x", raw)
				}
			} else {
				if rds1 == 0 {
					if rs2 == 0 {
						// C.EBREAK
						instr.Op = Ebreak
					} else {
						return instr, fmt.Errorf("c: Q2, raw=%04x", raw)
					}
				} else {
					if rs2 == 0 {
						// C.JALR
						instr.Rd = Ra
						instr.Rs1 = rds1
						instr.Op = Jalr
					} else {
						// C.ADD
						instr.Rd = rds1
						instr.Rs1 = rds1
						instr.Rs2 = rs2
						instr.Op = Add
					}
				}
			}

		case 0b101: // C.FSDSP
			instr.Rs1 = Sp
			instr.Rs2 = rs2
			instr.Imm = int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b11_10000000)>>1
			instr.Op = Fsd

		case 0b110: // C.SWSP
			instr.Rs1 = Sp
			instr.Rs2 = rs2
			instr.Imm = int32(raw&0b11110_00000000)>>7 |
				int32(raw&0b01_10000000)>>1
			instr.Op = Sw

		case 0b111: // C.SDSP
			instr.Rs1 = Sp
			instr.Rs2 = rs2
			instr.Imm = int32(raw&0b11100_00000000)>>7 |
				int32(raw&0b11_10000000)>>1
			instr.Op = Sd

		default:
			return instr, fmt.Errorf("c: Q2/%03b, raw=%04x", funct3, raw)
		}

	default:
		return instr, fmt.Errorf("c: Q%v, raw=%04x", raw&0b11, raw)
	}

	return instr, nil
}

// Decode decodes RISC-V instructions from data and returns the
// decoded program.
func Decode(raw uint32) (Instr, error) {
	var instr Instr

	if raw&0b11 != 0b11 {
		return instr, fmt.Errorf("illegal 32-bit instruction: %04x", raw)
	}

	opcode := uint8(raw)
	group := Group(opcode & 0b1111111)

	instr.Rd = Register(raw >> 7 & 0b0011111)
	instr.Rs1 = Register(raw >> 15 & 0b0011111)
	instr.Rs2 = Register(raw >> 20 & 0b0011111)

	funct3 := uint8(raw >> 12 & 0b0000111)
	funct7 := uint8(raw >> 25 & 0b1111111)

	switch group {
	case GroupAUIPC:
		instr.typeU(raw)
		instr.Op = Auipc

	case GroupLUI:
		instr.typeU(raw)
		instr.Op = Lui

	case GroupSTORE:
		instr.typeS(raw)
		switch funct3 {
		case 0:
			instr.Op = Sb
		case 1:
			instr.Op = Sh
		case 2:
			instr.Op = Sw
		case 3:
			instr.Op = Sd
		default:
			return instr, fmt.Errorf("invalid STORE instr %x", raw)
		}

	case GroupLOAD:
		instr.typeI(raw)
		switch funct3 {
		case 0:
			instr.Op = Lb
		case 1:
			instr.Op = Lh
		case 2:
			instr.Op = Lw
		case 3:
			instr.Op = Ld
		case 4:
			instr.Op = Lbu
		case 5:
			instr.Op = Lhu
		case 6:
			instr.Op = Lwu
		default:
			return instr, fmt.Errorf("invalid LOAD instr %x", raw)
		}

	case GroupOPIMM:
		instr.typeI(raw)
		switch funct3 {
		case 0b000:
			instr.Op = Addi

		case 0b001:
			funct6 := raw >> 26
			switch funct6 {
			case 0b000000:
				instr.Op = Slli
			case 0b001010:
				instr.Op = Bseti
			case 0b010010:
				instr.Op = Bclri
			case 0b011000:
				switch raw >> 20 & 0b111111 {
				case 0b000000:
					instr.Op = Clz
				case 0b000001:
					instr.Op = Ctz
				case 0b000010:
					instr.Op = Cpop
				case 0b000100:
					instr.Op = SextB
				case 0b000101:
					instr.Op = SextH
				default:
					return instr, fmt.Errorf("%v/%03b/%06b/%06b: raw=%x",
						group, funct3, funct6, raw>>20&0b111111, raw)
				}
			case 0b011010:
				instr.Op = Binvi
			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct6, raw)
			}
			instr.Imm &= 0b111111

		case 0b010:
			instr.Op = Slti
		case 0b011:
			instr.Op = Sltiu
		case 0b100:
			instr.Op = Xori

		case 0b101:
			switch funct7 >> 1 {
			case 0b000000:
				instr.Op = Srli

			case 0b001010:
				instr.Op = OrcB

			case 0b010000:
				instr.Op = Srai

			case 0b010010:
				instr.Op = Bexti

			case 0b011000:
				// XXX for rori, the shmat is 6 bits but below masks 7
				// bits, which is ok as our lowest bit is zero. Check
				// the formats above if imm is 6 or 7 bits.
				instr.Op = Rori

			case 0b011010:
				switch raw >> 20 & 0b111111 {
				case 0b111000:
					instr.Op = Rev8

				default:
					return instr, fmt.Errorf("%v/%03b/%06b/%06b: raw=%x",
						group, funct3, funct7>>1, raw>>20&0b111111, raw)
				}

			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct7>>1, raw)
			}
			instr.Imm &= 0b1111111

		case 0b110:
			// ORI / CMO extension's prefetch.{i,r,w}.
			if instr.Rd == 0 {
				switch instr.Rs2 {
				case 0b00000:
					instr.Op = PrefetchI
				case 0b00001:
					instr.Op = PrefetchR
				case 0b00011:
					instr.Op = PrefetchW
				default:
					instr.Op = Ori
				}
			} else {
				instr.Op = Ori
			}
		case 0b111:
			instr.Op = Andi
		}

	case GroupOPIMM32:
		instr.typeI(raw)
		switch funct3 {
		case 0b000:
			instr.Op = Addiw
		case 0b001:
			funct6 := raw >> 26
			instr.Imm &= 0b111111
			switch funct6 {
			case 0b000000:
				instr.Op = Slliw
			case 0b000010:
				instr.Op = SlliUW
			case 0b011000:
				switch instr.Rs2 {
				case 0b00000:
					instr.Op = Clzw
				case 0b00001:
					instr.Op = Ctzw
				case 0b00010:
					instr.Op = Cpopw
				default:
					return instr, fmt.Errorf("%v/%03b/%06b/%05b, raw=%x",
						group, funct3, funct6, instr.Rs2, raw)
				}
			default:
				return instr, fmt.Errorf("%v/%03b/%06b, raw=%x",
					group, funct3, funct6, raw)
			}
		case 0b101:
			switch funct7 {
			case 0b0000000:
				instr.Op = Srliw
			case 0b0100000:
				instr.Op = Sraiw
				instr.Imm &= 0b111111
			case 0b0110000:
				instr.Op = Roriw
				instr.Imm &= 0b11111
			default:
				return instr, fmt.Errorf("%v/%03b/%07b, raw=%x",
					group, funct3, funct7, raw)
			}
		}

	case GroupSYSTEM:
		switch funct3 {
		case 0:
			if raw>>25 == 0b1001 {
				instr.Op = SfenceVMA
			} else {
				// Trap/return.
				switch raw >> 20 {
				case 0x0:
					instr.Op = Ecall
				case 0x1:
					instr.Op = Ebreak
				case 0x102:
					instr.Op = Sret
				case 0x105:
					instr.Op = Wfi
				case 0x302:
					instr.Op = Mret
				default:
					return instr,
						fmt.Errorf("invalid SYSTEM trap/return: raw=%08x", raw)
				}
			}

			// CSR mappings.
		case 1:
			instr.Op = Csrrw
			// Imm is csr.
			instr.Imm = int32(raw >> 20 & 0b1111_11111111)
		case 2:
			instr.Op = Csrrs
			// Imm is csr.
			instr.Imm = int32(raw >> 20 & 0b1111_11111111)
		case 3:
			instr.Op = Csrrc
			// Imm is csr.
			instr.Imm = int32(raw >> 20 & 0b1111_11111111)
		case 5:
			instr.Op = Csrrwi
			// Rs1 is zimm
			// Imm is csr
			instr.Imm = int32(raw >> 20 & 0b1111_11111111)
		case 6:
			instr.Op = Csrrsi
			// Rs1 is zimm
			// Imm is csr
			instr.Imm = int32(raw >> 20 & 0b1111_11111111)
		case 7:
			instr.Op = Csrrci
			// Rs1 is zimm
			// Imm is csr
			instr.Imm = int32(raw >> 20 & 0b1111_11111111)

		default:
			return instr, fmt.Errorf("invalid SYSTEM: raw=%08x", raw)
		}

	case GroupJAL:
		instr.typeJ(raw)
		instr.Op = Jal

	case GroupJALR:
		instr.typeI(raw)
		instr.Op = Jalr

	case GroupBRANCH:
		instr.typeB(raw)
		switch funct3 {
		case 0:
			instr.Op = Beq
		case 1:
			instr.Op = Bne
		case 4:
			instr.Op = Blt
		case 5:
			instr.Op = Bge
		case 6:
			instr.Op = Bltu
		case 7:
			instr.Op = Bgeu
		}

	case GroupOP:
		switch funct7 {
		case 0b0000000:
			switch funct3 {
			case 0:
				instr.Op = Add
			case 1:
				instr.Op = Sll
			case 2:
				instr.Op = Slt
			case 3:
				instr.Op = Sltu
			case 4:
				instr.Op = Xor
			case 5:
				instr.Op = Srl
			case 6:
				instr.Op = Or
			case 7:
				instr.Op = And
			default:
				return instr,
					fmt.Errorf("%v/%07b/%03b: raw=%08x",
						group, funct7, funct3, raw)
			}

			// The 'M' Extension (Multiply/Divide)
		case 0b0000001:
			switch funct3 {
			case 0:
				instr.Op = Mul
			case 1:
				instr.Op = Mulh
			case 2:
				instr.Op = Mulhsu
			case 3:
				instr.Op = Mulhu
			case 4:
				instr.Op = Div
			case 5:
				instr.Op = Divu
			case 6:
				instr.Op = Rem
			case 7:
				instr.Op = Remu
			default:
				return instr,
					fmt.Errorf("invalid group OP M-ext funct3: %v, raw=%08x",
						funct3, raw)
			}

			// The 'B' Extension for Bit Manipulation.
		case 0b0000101:
			switch funct3 {
			case 0b100:
				instr.Op = Min

			case 0b101:
				instr.Op = Minu

			case 0b110:
				instr.Op = Max

			case 0b111:
				instr.Op = Maxu

			default:
				return instr,
					fmt.Errorf("%v: B-extension: funct3=%03b, raw=%08x",
						group, funct3, raw)
			}

			// Zicond Extension (Conditional Integer Operations).
		case 0b0000111:
			switch funct3 {
			case 0b101:
				instr.Op = CzeroEqz
			case 0b111:
				instr.Op = CzeroNez
			default:
				return instr,
					fmt.Errorf("zicond: funct3=%03b, raw=%08x", funct3, raw)
			}

			// Zbs (Single-Bit Instructions) extension.
		case 0b0010100:
			switch funct3 {
			case 0b001:
				instr.Op = Bset
			default:
				return instr,
					fmt.Errorf("%v zbs: funct3=%03b, raw=%08x",
						group, funct3, raw)
			}

		case 0b0100000:
			switch funct3 {
			case 0b000:
				instr.Op = Sub
			case 0b100:
				instr.Op = Xnor
			case 0b101:
				instr.Op = Sra
			case 0b110:
				instr.Op = Orn
			case 0b111:
				instr.Op = Andn
			default:
				return instr, fmt.Errorf("%v/%07b/%03b: raw=%08x",
					group, funct7, funct3, raw)
			}

			// Zbs Extension for Single-bit instructions.
		case 0b0100100:
			switch funct3 {
			case 0b001:
				instr.Op = Bclr
			case 0b101:
				instr.Op = Bext
			default:
				return instr, fmt.Errorf("%v/%07b/%03b: raw=%08x",
					group, funct7, funct3, raw)
			}
			// Zbb Basic Bit Manipulation.
		case 0b0110000:
			switch funct3 {
			case 0b001:
				instr.Op = Rol
			case 0b101:
				instr.Op = Ror
			default:
				return instr, fmt.Errorf("%v/%07b/%03b: raw=%08x",
					group, funct7, funct3, raw)
			}

		case 0b0110100:
			switch funct3 {
			case 0b001:
				instr.Op = Binv
			default:
				return instr, fmt.Errorf("%v/%07b/%03b: raw=%08x",
					group, funct7, funct3, raw)
			}

			// Zba (Address Generation Instructions) extension.

		case 0b0010000:
			switch funct3 {
			case 0b010:
				instr.Op = Sh1add
			case 0b100:
				instr.Op = Sh2add
			case 0b110:
				instr.Op = Sh3add
			default:
				return instr,
					fmt.Errorf("invalid group OP Zba funct3: %03b, raw=%08x",
						funct3, raw)
			}

		default:
			return instr, fmt.Errorf("%v/%07b: raw=%08x", group, funct7, raw)
		}

	case GroupOP32:
		switch funct7 {
		case 0:
			switch funct3 {
			case 0:
				instr.Op = Addw
			case 1:
				instr.Op = Sllw
			case 5:
				instr.Op = Srlw
			default:
				return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
					group, funct7, raw)
			}

		case 1:
			switch funct3 {
			case 0:
				instr.Op = Mulw
			case 4:
				instr.Op = Divw
			case 5:
				instr.Op = Divuw
			case 6:
				instr.Op = Remw
			case 7:
				instr.Op = Remuw
			default:
				return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
					group, funct7, raw)
			}

		case 0b0000100:
			switch funct3 {
			case 0b000:
				instr.Op = AddUw
			case 0b100: // ZextH: X(rsdc) = EXTZ(X(rsdc)[15..0])
				instr.Imm = 0xffff
				instr.Op = Andi
			default:
				return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
					group, funct7, raw)
			}

		case 16:
			switch funct3 {
			case 2:
				instr.Op = Sh1addUw
			case 4:
				instr.Op = Sh2addUw
			case 6:
				instr.Op = Sh3addUw
			default:
				return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
					group, funct7, raw)
			}

		case 32:
			switch funct3 {
			case 0:
				instr.Op = Subw
			case 5:
				instr.Op = Sraw
			default:
				return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
					group, funct7, raw)
			}

		case 48:
			switch funct3 {
			case 1:
				instr.Op = Rolw
			case 5:
				instr.Op = Rorw
			default:
				return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
					group, funct7, raw)
			}

		default:
			return instr, fmt.Errorf("group %v: funct7=%v, raw=%x",
				group, funct7, raw)
		}

	case GroupMISCMEM:
		switch funct3 {
		case 0b000:
			instr.Op = Fence
		case 0b001:
			instr.Op = FenceI

		case 0b010: // CBO
			funct12 := raw >> 20
			switch funct12 {
			case 0b000000000000:
				instr.Op = CboInval
			case 0b000000000001:
				instr.Op = CboClean
			case 0b000000000010:
				instr.Op = CboFlush
			case 0b000000000100:
				instr.Op = CboZero
			default:
				return instr, fmt.Errorf("%v/%03b/%012b: raw=%x",
					group, funct3, funct12, raw)
			}

		default:
			return instr, fmt.Errorf("%v/%03b: raw=%x",
				group, funct3, raw)
		}

	case GroupAMO:
		funct5 := raw >> 27 & 0b11111
		// aq := raw >> 26 & 0b1
		// rl := raw >> 25 & 0b1
		// funct3 is width: .W/.D
		switch funct5 {
		case 0b00000:
			switch funct3 {
			case 2:
				instr.Op = AmoaddW
			case 3:
				instr.Op = AmoaddD
			}

		case 0b00001:
			switch funct3 {
			case 2:
				instr.Op = AmoswapW
			case 3:
				instr.Op = AmoswapD
			}

		case 0b00010:
			switch funct3 {
			case 2:
				instr.Op = LrW
			case 3:
				instr.Op = LrD
			}

		case 0b00011:
			switch funct3 {
			case 2:
				instr.Op = ScW
			case 3:
				instr.Op = ScD
			}

		case 0b00100:
			switch funct3 {
			case 2:
				instr.Op = AmoxorW
			case 3:
				instr.Op = AmoxorD
			}

		case 0b01000:
			switch funct3 {
			case 2:
				instr.Op = AmoorW
			case 3:
				instr.Op = AmoorD
			}

		case 0b01100:
			switch funct3 {
			case 2:
				instr.Op = AmoandW
			case 3:
				instr.Op = AmoandD
			}

		case 0b10000:
			switch funct3 {
			case 2:
				instr.Op = AmominW
			case 3:
				instr.Op = AmominD
			}

		case 0b10100:
			switch funct3 {
			case 2:
				instr.Op = AmomaxW
			case 3:
				instr.Op = AmomaxD
			}

		case 0b11000:
			switch funct3 {
			case 2:
				instr.Op = AmominuW
			case 3:
				instr.Op = AmominuD
			}

		case 0b11100:
			switch funct3 {
			case 2:
				instr.Op = AmomaxuW
			case 3:
				instr.Op = AmomaxuD
			}

		default:
			return instr, fmt.Errorf("AMO/%05b/%03b: raw=%08x",
				funct5, funct3, raw)
		}

	case GroupLOADFP:
		instr.Imm = int32(raw) >> 20

		// The mop and lumop fields for vector loads.

		// The vector addressing modes are encoded using the 2-bit
		// mop[1:0] field.
		//
		// Table 9. encoding for loads:
		//
		//   mop [1:0] | Description       | Opcodes
		//   ----------+-------------------+-------------
		//   0 0       | unit-stride       | VLE<EEW>
		//   0 1       | indexed-unordered | VLUXEI<EEW>
		//   1 0       | strided           | VLSE<EEW>
		//   1 1       | indexed-ordered   | VLOXEI<EEW>
		mop := raw >> 26 & 0b11

		// Additional unit-stride vector addressing modes are encoded
		// using the 5-bit lumop and sumop fields in the unit-stride
		// load and store instruction encodings respectively.
		//
		// Table 12. sumop:
		//
		//   sumop[4:0] | Description
		//   -----------+----------------------------------
		//   0 0 0 0 0  | unit-stride store
		//   0 1 0 0 0  | unit-stride, whole register store
		//   0 1 0 1 1  | unit-stride, mask store, EEW=8
		//   x x x x x  | other encodings reserved
		lumop := int32(raw >> 20 & 0b11111)

		switch funct3 {
		case 0b010:
			instr.Op = Flw

		case 0b011:
			instr.Op = Fld

			// Vector loads.

		case 0b000:
			switch mop {
			case 0b00: // unit-stride - vle<eew>
				switch lumop {
				case 0b00000, 0b10000: // vle8ff.v - lumop is checked at VPU
					instr.Imm = lumop
					instr.SetVPU(Vle8V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				case 0b01000:
					instr.SetVPU(Vl1re8V, uint32(raw>>28&0b1110))
				case 0b01011:
					instr.SetVPU(VlmV, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, lumop, raw)
				}

			case 0b01: // indexed-unordered vsuxei<eew>
				instr.SetVPU(Vluxei8V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			case 0b10: // strided - vlse<eew>
				instr.SetVPU(Vlse8V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		case 0b101:
			switch mop {
			case 0b00: // unit-stride - vle<eew>
				switch lumop {
				case 0b00000, 0b10000:
					instr.Imm = lumop
					instr.SetVPU(Vle16V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				case 0b01000:
					instr.SetVPU(Vl1re16V, uint32(raw>>28&0b1110))
				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, lumop, raw)
				}

			case 0b10: // strided - vlse<eew>
				instr.SetVPU(Vlse16V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		case 0b110:
			switch mop {
			case 0b00: // unit-stride - vle<eew>
				switch lumop {
				case 0b00000, 0b10000:
					instr.Imm = lumop
					instr.SetVPU(Vle32V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				case 0b01000:
					instr.SetVPU(Vl1re32V, uint32(raw>>28&0b1110))
				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, lumop, raw)
				}

			case 0b01: // indexed-unordered - vluxei<eew>
				instr.SetVPU(Vluxei32V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			case 0b10: // strided - vlse<eew>
				instr.SetVPU(Vlse32V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		case 0b111:
			switch mop {
			case 0b00: // unit-stride - vle<eew>
				switch lumop {
				case 0b00000, 0b10000: // unit-stride load/fault-only-first
					instr.Imm = lumop
					instr.SetVPU(Vle64V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

				case 0b01000: // unit-stride, whole register load
					instr.SetVPU(Vlnfre64V,
						uint32((raw>>28&0b1110)|(raw>>25&0b1)))

				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, lumop, raw)
				}
			case 0b01: // indexed-unordered - vluxei<eew>
				instr.SetVPU(Vluxei64V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			case 0b10: // strided - vlse<eew>
				instr.SetVPU(Vlse64V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		default:
			return instr, fmt.Errorf("%v/%03b: raw=%08x", group, funct3, raw)
		}

	case GroupSTOREFP:
		// The mop and sumop fields for vector stores.

		// The vector addressing modes are encoded using the 2-bit
		// mop[1:0] field.
		//
		// Table 10. encoding for stores:
		//
		//   mop [1:0] | Description       | Opcodes
		//   ----------+-------------------+-------------
		//   0 0       | unit-stride       | VSE<EEW>
		//   0 1       | indexed-unordered | VSUXEI<EEW>
		//   1 0       | strided           | VSSE<EEW>
		//   1 1       | indexed-ordered   | VSOXEI<EEW>
		mop := raw >> 26 & 0b11

		// Additional unit-stride vector addressing modes are encoded
		// using the 5-bit lumop and sumop fields in the unit-stride
		// load and store instruction encodings respectively.
		//
		// Table 12. sumop:
		//
		//   sumop[4:0] | Description
		//   -----------+----------------------------------
		//   0 0 0 0 0  | unit-stride store
		//   0 1 0 0 0  | unit-stride, whole register store
		//   0 1 0 1 1  | unit-stride, mask store, EEW=8
		//   x x x x x  | other encodings reserved
		sumop := int32(raw >> 20 & 0b11111)

		switch funct3 {
		case 0b010:
			instr.Imm = int32(raw&0b1111_10000000)>>7 |
				int32(raw&0b11111110_00000000_00000000_00000000)>>20
			instr.Op = Fsw

		case 0b011:
			instr.Imm = int32(raw&0b1111_10000000)>>7 |
				int32(raw&0b11111110_00000000_00000000_00000000)>>20
			instr.Op = Fsd

			// Vector stores.

		case 0b000:
			switch mop {
			case 0b00: // unit-stride - vse<eew>
				switch sumop {
				case 0b00000:
					instr.SetVPU(Vse8V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				case 0b01000:
					instr.SetVPU(Vs1rV, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				case 0b01011:
					instr.SetVPU(VsmV, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				default:
					return instr, fmt.Errorf("%v/%03b/%05b, raw=%08x",
						group, funct3, sumop, raw)
				}

			case 0b10: // strided - vsse<eew>
				instr.SetVPU(Vsse8V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		case 0b101:
			switch mop {
			case 0b00: // unit-stride - vse<eew>
				switch sumop {
				case 0b00000:
					instr.SetVPU(Vse16V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, sumop, raw)
				}

			case 0b10: // strided - vsse<eew>
				instr.SetVPU(Vsse16V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		case 0b110:
			switch mop {
			case 0b00: // unit-stride - vle<eew>
				switch sumop {
				case 0b00000:
					instr.SetVPU(Vse32V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, sumop, raw)
				}

			case 0b10: // strided - vsse<eew>
				instr.SetVPU(Vsse32V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			case 0b11: // indexed-ordered - vsoxei<eew>
				instr.SetVPU(Vsoxei32V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		case 0b111:
			switch mop {
			case 0b00: // unit-stride - vle<eew>
				switch sumop {
				case 0b00000:
					instr.SetVPU(Vse64V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))
				default:
					return instr, fmt.Errorf("%v/%03b/%02b/%05b, raw=%08x",
						group, funct3, mop, sumop, raw)
				}

			case 0b01: // indexed-unordered - vsuxei<eew>
				instr.SetVPU(Vsuxei64V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			case 0b10: // strided - vsse<eew>
				instr.SetVPU(Vsse64V, uint32((raw>>28&0b1110)|(raw>>25&0b1)))

			default:
				return instr, fmt.Errorf("%v/%03b/%02b, raw=%08x",
					group, funct3, mop, raw)
			}

		default:
			return instr, fmt.Errorf("STORE-FP: funct3=%03b", funct3)
		}

	case GroupOPFP:
		switch funct7 {
		case 0b0000000:
			instr.Op = FaddS
		case 0b0000001:
			instr.Op = FaddD
		case 0b0000100:
			instr.Op = FsubS
		case 0b0000101:
			instr.Op = FsubD
		case 0b0001000:
			instr.Op = FmulS
		case 0b0001001:
			instr.Op = FmulD
		case 0b0001100:
			instr.Op = FdivS
		case 0b0001101:
			instr.Op = FdivD

		case 0b0010000:
			switch funct3 {
			case 0b000:
				instr.Op = FsgnjS
			case 0b001:
				instr.Op = FsgnjnS
			case 0b010:
				instr.Op = FsgnjxS
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b0010100:
			switch funct3 {
			case 0b000:
				instr.Op = FminS
			case 0b001:
				instr.Op = FmaxS
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b0010101:
			switch funct3 {
			case 0b000:
				instr.Op = FminD
			case 0b001:
				instr.Op = FmaxD
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b0101100:
			instr.Op = FsqrtS

		case 0b0101101:
			instr.Op = FsqrtD

		case 0b1010000:
			switch funct3 {
			case 0b000:
				instr.Op = FleS
			case 0b001:
				instr.Op = FltS
			case 0b010:
				instr.Op = FeqS
			case 0b100:
				instr.Op = FleqS
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b1010001:
			switch funct3 {
			case 0b000:
				instr.Op = FleD
			case 0b001:
				instr.Op = FltD
			case 0b010:
				instr.Op = FeqD
			case 0b100:
				instr.Op = FleqD
			case 0b101:
				instr.Op = FltqD
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b1100000:
			funct5 := raw >> 20 & 0b11111
			switch funct5 {
			case 0b00000:
				instr.Op = FcvtWS
			case 0b00001:
				instr.Op = FcvtWuS
			case 0b00010:
				instr.Op = FcvtLS
			case 0b00011:
				instr.Op = FcvtLUS
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%05b: raw=%08x",
					funct7, funct5, raw)
			}

		case 0b1100001:
			funct5 := raw >> 20 & 0b11111
			switch funct5 {
			case 0b00000:
				instr.Op = FcvtWD
			case 0b00001:
				instr.Op = FcvtWuD
			case 0b00010:
				instr.Op = FcvtLD
			case 0b00011:
				instr.Op = FcvtLuD
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%05b: raw=%08x",
					funct7, funct5, raw)
			}

		case 0b1101000:
			funct5 := raw >> 20 & 0b11111
			switch funct5 {
			case 0b00000:
				instr.Op = FcvtSW
			case 0b00001:
				instr.Op = FcvtSWu
			case 0b0010:
				instr.Op = FcvtSL
			case 0b00011:
				instr.Op = FcvtSLu
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%05b: raw=%08x",
					funct7, funct5, raw)
			}

		case 0b1101001:
			funct5 := raw >> 20 & 0b11111
			switch funct5 {
			case 0b00000:
				instr.Op = FcvtDW
			case 0b00001:
				instr.Op = FcvtDWu
			case 0b00010:
				instr.Op = FcvtDL
			case 0b00011:
				instr.Op = FcvtDLu
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%05b: raw=%08x",
					funct7, funct5, raw)
			}

		case 0b1110000:
			switch funct3 {
			case 0b000:
				instr.Op = FmvXW
			case 0b001:
				instr.Op = FclassS
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b1110001:
			switch funct3 {
			case 0b000:
				instr.Op = FmvXD
			case 0b001:
				instr.Op = FclassD
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b1111000:
			switch instr.Rs2 {
			case 0b00000:
				instr.Op = FmvWX
			case 0b00001:
				instr.Op = FliS
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%05b: raw=%08x",
					funct7, instr.Rs2, raw)
			}
		case 0b1111001:
			switch instr.Rs2 {
			case 0b00000:
				instr.Op = FmvDX
			case 0b00001:
				instr.Op = FliD
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%05b: raw=%08x",
					funct7, instr.Rs2, raw)
			}

		case 0b0010001:
			switch funct3 {
			case 0b000:
				instr.Op = FsgnjD
			case 0b001:
				instr.Op = FsgnjnD
			case 0b010:
				instr.Op = FsgnjxD
			default:
				return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
					funct7, funct3, raw)
			}

		case 0b0100000:
			instr.Op = FcvtSD

		case 0b0100001:
			instr.Op = FcvtDS

		default:
			return instr, fmt.Errorf("OP-FP/%07b/%03b: raw=%08x",
				funct7, funct3, raw)
		}

	case GroupMADD:
		instr.Imm = int32(funct7 >> 2) // rs3
		switch funct7 & 0b11 {
		case 0b00:
			instr.Op = FmaddS
		case 0b01:
			instr.Op = FmaddD
		default:
			return instr, fmt.Errorf("MADD: funct2=%02b", funct7&0b11)
		}

	case GroupOPV:
		switch funct3 {
		case 0b000: // OPIVV
			switch funct7 >> 1 {
			case 0b000000:
				instr.SetVPU(VaddVv, uint32(funct7&0b1))

			case 0b000001: // Zvbb
				instr.SetVPU(VandnVv, uint32(funct7&0b1))

			case 0b000010:
				instr.SetVPU(VsubVv, uint32(funct7&0b1))

			case 0b000100:
				instr.SetVPU(VminuVv, uint32(funct7&0b1))

			case 0b000101:
				instr.SetVPU(VminVv, uint32(funct7&0b1))

			case 0b000110:
				instr.SetVPU(VmaxuVv, uint32(funct7&0b1))

			case 0b000111:
				instr.SetVPU(VmaxVv, uint32(funct7&0b1))

			case 0b001001:
				instr.SetVPU(VandVv, uint32(funct7&0b1))

			case 0b001011:
				instr.SetVPU(VxorVv, uint32(funct7&0b1))

			case 0b001010:
				instr.SetVPU(VorVv, uint32(funct7&0b1))

			case 0b001100:
				if instr.Rd == instr.Rs1 {
					return instr, fmt.Errorf("vrgather.vv: vd == vs1")
				}
				if instr.Rd == instr.Rs2 {
					return instr, fmt.Errorf("vrgather.vv: vd == vs2")
				}
				instr.SetVPU(VrgatherVv, uint32(funct7&0b1))

			case 0b001110:
				instr.SetVPU(Vrgatherei16Vv, uint32(funct7&0b1))

			case 0b010111:
				if funct7&0b1 == 1 {
					instr.SetVPU(VmvVV, 0)
				} else {
					instr.SetVPU(VmergeVvm, 0)
				}

			case 0b011000:
				instr.SetVPU(VmseqVv, uint32(funct7&0b1))

			case 0b011001:
				instr.SetVPU(VmsneVv, uint32(funct7&0b1))

			case 0b011010:
				instr.SetVPU(VmsltuVv, uint32(funct7&0b1))

			case 0b011011:
				instr.SetVPU(VmsltVv, uint32(funct7&0b1))

			case 0b011100:
				instr.SetVPU(VmsleuVv, uint32(funct7&0b1))

			case 0b011101:
				instr.SetVPU(VmsleVv, uint32(funct7&0b1))

			case 0b100010:
				instr.SetVPU(VssubuVv, uint32(funct7&0b1))

			case 0b100101:
				instr.SetVPU(VsllVv, uint32(funct7&0b1))

			case 0b101000:
				instr.SetVPU(VsrlVv, uint32(funct7&0b1))

			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct7>>1, raw)
			}

		case 0b001: // OPFVV
			switch funct7 >> 1 {
			case 0b000000:
				instr.SetVPU(VfaddVv, uint32(funct7&0b1))

			case 0b000010:
				instr.SetVPU(VfsubVv, uint32(funct7&0b1))

			case 0b001001:
				instr.SetVPU(VfsgnjnVv, uint32(funct7&0b1))

			case 0b010000:
				// Table 24. VWFUNARY0 encoding space:
				//   vs1   | name
				//   ------+-----------------
				//   00000 | vfmv.f.s
				//   ------+-----------------
				//   single-width converts
				//   ------+-----------------
				//   00000 | vfcvt.xu.f.v
				//   00001 | vfcvt.x.f.v
				//   00010 | vfcvt.f.xu.v
				//   00011 | vfcvt.f.x.v
				//   00110 | vfcvt.rtz.xu.f.v
				//   00111 | vfcvt.rtz.x.f.v
				//   ------+-----------------
				//   widening converts
				//   ------+-----------------
				//   01000 | vfwcvt.xu.f.v
				//   01001 | vfwcvt.x.f.v
				//   01010 | vfwcvt.f.xu.v
				//   01011 | vfwcvt.f.x.v
				//   01100 | vfwcvt.f.f.v
				//   01110 | vfwcvt.rtz.xu.f.v
				//   01111 | vfwcvt.rtz.x.f.v
				//   ------+-----------------
				//   narrowing converts
				//   ------+-----------------
				//   10000 | vfncvt.xu.f.w
				//   10001 | vfncvt.x.f.w
				//   10010 | vfncvt.f.xu.w
				//   10011 | vfncvt.f.x.w
				//   10100 | vfncvt.f.f.w
				//   10101 | vfncvt.rod.f.f.w
				//   10110 | vfncvt.rtz.xu.f.w
				//   10111 | vfncvt.rtz.x.f.w
				switch instr.Rs1 {
				case 0b00000:
					instr.SetVPU(VfmvFS, uint32(funct7&0b1))
				default:
					return instr, fmt.Errorf("%v/%03b/%06b, vs1=%05b, raw=%x",
						group, funct3, funct7>>1, int(instr.Rs1), raw)
				}

			case 0b010010:
				// Table 25. VFUNARY0 encoding space:
				//
				//   vs1   | name
				//   ------+-----------------
				//   single-width converts
				//   ------+-----------------
				//   00000 | vfcvt.xu.f.v
				//   00001 | vfcvt.x.f.v
				//   00010 | vfcvt.f.xu.v
				//   00011 | vfcvt.f.x.v
				//   00110 | vfcvt.rtz.xu.f.v
				//   00111 | vfcvt.rtz.x.f.v
				//   ------+-----------------
				//   widening converts
				//   ------+-----------------
				//   01000 | vfwcvt.xu.f.v
				//   01001 | vfwcvt.x.f.v
				//   01010 | vfwcvt.f.xu.v
				//   01011 | vfwcvt.f.x.v
				//   01100 | vfwcvt.f.f.v
				//   01110 | vfwcvt.rtz.xu.f.v
				//   01111 | vfwcvt.rtz.x.f.v
				//   ------+-----------------
				//   narrowing converts
				//   ------+-----------------
				//   10000 | vfncvt.xu.f.w
				//   10001 | vfncvt.x.f.w
				//   10010 | vfncvt.f.xu.w
				//   10011 | vfncvt.f.x.w
				//   10100 | vfncvt.f.f.w
				//   10101 | vfncvt.rod.f.f.w
				//   10110 | vfncvt.rtz.xu.f.w
				//   10111 | vfncvt.rtz.x.f.w
				switch instr.Rs1 {
				case 0b00010:
					instr.SetVPU(VfcvtFXuV, uint32(funct7&0b1))
				case 0b00011:
					instr.SetVPU(VfcvtFXV, uint32(funct7&0b1))
				case 0b01011:
					instr.SetVPU(VfwcvtFXV, uint32(funct7&0b1))
				case 0b10100:
					instr.SetVPU(VfncvtFFW, uint32(funct7&0b1))
				case 0b10111:
					instr.SetVPU(VfncvtRtzXFW, uint32(funct7&0b1))
				default:
					return instr, fmt.Errorf("%v/%03b/%06b, vs1=%05b, raw=%x",
						group, funct3, funct7>>1, int(instr.Rs1), raw)
				}

			case 0b100000:
				instr.SetVPU(VfdivVv, uint32(funct7&0b1))

			case 0b100100:
				instr.SetVPU(VfmulVv, uint32(funct7&0b1))

			case 0b101000:
				instr.SetVPU(VfmaddVv, uint32(funct7&0b1))

			case 0b101011:
				instr.SetVPU(VfnmsubVv, uint32(funct7&0b1))

			case 0b101100:
				instr.SetVPU(VfmaccVv, uint32(funct7&0b1))

			default:
				return instr, fmt.Errorf("%v/%03b/%06b, raw=%x",
					group, funct3, funct7>>1, raw)
			}

		case 0b010: // OPMVV
			switch funct7 >> 1 {
			case 0b000000:
				instr.SetVPU(VredsumVs, uint32(funct7&0b1))

			case 0b000001:
				instr.SetVPU(VredandVs, uint32(funct7&0b1))

			case 0b000010:
				instr.SetVPU(VredorVs, uint32(funct7&0b1))

			case 0b000011:
				instr.SetVPU(VredxorVs, uint32(funct7&0b1))

			case 0b000101:
				instr.SetVPU(VredminVs, uint32(funct7&0b1))

			case 0b000110:
				instr.SetVPU(VredmaxuVs, uint32(funct7&0b1))

			case 0b000111:
				instr.SetVPU(VredmaxVs, uint32(funct7&0b1))

			case 0b010000:
				switch instr.Rs1 {
				// Table 21. VWXUNARY0 encoding space:
				//
				// 	 vs1   | instruction
				// 	 ------+------------
				// 	 00000 | vmv.x.s
				// 	 10000 | vcpop.m - was vpopc
				// 	 10001 | vfirst
				case 0b00000:
					instr.SetVPU(VmvXS, 0)
				case 0b10000:
					instr.SetVPU(VcpopM, uint32(funct7&0b1))
				case 0b10001:
					instr.SetVPU(VfirstM, uint32(funct7&0b1))
				default:
					return instr, fmt.Errorf("%v/%03b/%06b, vs1=%05b, raw=%x",
						group, funct3, funct7>>1, int(instr.Rs1), raw)
				}

			case 0b010010:
				switch instr.Rs1 {
				// Table 22. VXUNARY0 encoding space:
				//
				// 	 vs1   | instruction
				// 	 ------+------------
				// 	 00010 | vzext.vf8
				// 	 00011 | vsext.vf8
				// 	 00100 | vzext.vf4
				// 	 00101 | vsext.vf4
				// 	 00110 | vzext.vf2
				// 	 00111 | vsext.vf2
				//   01110 | vcpop.v
				case 0b00010:
					instr.SetVPU(VzextVf8, uint32(funct7&0b1))
				case 0b00011:
					instr.SetVPU(VsextVf8, uint32(funct7&0b1))
				case 0b00100:
					instr.SetVPU(VzextVf4, uint32(funct7&0b1))
				case 0b00101:
					instr.SetVPU(VsextVf4, uint32(funct7&0b1))
				case 0b00110:
					instr.SetVPU(VzextVf2, uint32(funct7&0b1))
				case 0b00111:
					instr.SetVPU(VsextVf2, uint32(funct7&0b1))
				case 0b01110:
					instr.SetVPU(VcpopV, uint32(funct7&0b1))
				default:
					return instr, fmt.Errorf("%v/%03b/%06b, vs1=%05b, raw=%x",
						group, funct3, funct7>>1, int(instr.Rs1), raw)
				}

			case 0b010100:
				// Table 27. VMUNARY0 encoding space:
				//
				// 	 vs1   | instruction
				// 	 ------+------------
				// 	 00001 | vmsbf
				// 	 00010 | vmsof
				// 	 00011 | vmsif
				// 	 10000 | viota
				// 	 10001 | vid
				switch instr.Rs1 {
				case 0b00001:
					instr.SetVPU(VmsbfM, uint32(funct7&0b1))
				case 0b00011:
					instr.SetVPU(VmsifM, uint32(funct7&0b1))
				case 0b10000:
					instr.SetVPU(ViotaM, uint32(funct7&0b1))
				case 0b10001:
					instr.SetVPU(VidV, uint32(funct7&0b1))
				default:
					return instr, fmt.Errorf("%v/%03b/%06b, vs1=%05b, raw=%x",
						group, funct3, funct7>>1, int(instr.Rs1), raw)
				}

			case 0b010111:
				instr.SetVPU(VcompressVm, uint32(funct7&0b1))

			case 0b011000:
				instr.SetVPU(VmandnMm, uint32(funct7&0b1))

			case 0b011001:
				instr.SetVPU(VmandMm, uint32(funct7&0b1))

			case 0b011010:
				instr.SetVPU(VmorMm, uint32(funct7&0b1))

			case 0b011011:
				instr.SetVPU(VmxorMm, uint32(funct7&0b1))

			case 0b011101:
				instr.SetVPU(VmnandMm, uint32(funct7&0b1))

			case 0b100100:
				instr.SetVPU(VmulhuVv, uint32(funct7&0b1))

			case 0b100101:
				instr.SetVPU(VmulVv, uint32(funct7&0b1))

			case 0b100111:
				instr.SetVPU(VmulhVv, uint32(funct7&0b1))

			case 0b101001:
				instr.SetVPU(VmaddVv, uint32(funct7&0b1))

			case 0b101011:
				instr.SetVPU(VnmsubVv, uint32(funct7&0b1))

			case 0b101101:
				instr.SetVPU(VmaccVv, uint32(funct7&0b1))

			case 0b110000:
				instr.SetVPU(VwadduVv, uint32(funct7&0b1))

			case 0b110010:
				instr.SetVPU(VwsubuVv, uint32(funct7&0b1))

			case 0b110011:
				instr.SetVPU(VwsubVv, uint32(funct7&0b1))

			case 0b110100:
				instr.SetVPU(VwadduWv, uint32(funct7&0b1))

			case 0b110101:
				instr.SetVPU(VwaddWv, uint32(funct7&0b1))

			case 0b110110:
				instr.SetVPU(VwsubuWv, uint32(funct7&0b1))

			case 0b110111:
				instr.SetVPU(VwsubWv, uint32(funct7&0b1))

			case 0b111011:
				instr.SetVPU(VwmulVv, uint32(funct7&0b1))

			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct7>>1, raw)
			}

		case 0b011: // OPIVI
			switch funct7 >> 1 {
			case 0b000000:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VaddVi, uint32(funct7&0b1))

			case 0b000011:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VrsubVi, uint32(funct7&0b1))

			case 0b001001:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VandVi, uint32(funct7&0b1))

			case 0b001010:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VorVi, uint32(funct7&0b1))

			case 0b001011:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VxorVi, uint32(funct7&0b1))

			case 0b001100:
				if instr.Rd == instr.Rs2 {
					return instr, fmt.Errorf("vrgather.vi: vd == vs2")
				}
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VrgatherVi, uint32(funct7&0b1))

			case 0b001110:
				if instr.Rd == instr.Rs2 {
					return instr, fmt.Errorf("vslideup.vi: vd == vs2")
				}
				instr.Imm = int32(raw >> 15 & 0b11111)
				instr.SetVPU(VslideupVi, uint32(funct7&0b1))

			case 0b001111:
				instr.Imm = int32(raw >> 15 & 0b11111)
				instr.SetVPU(VslidedownVi, uint32(funct7&0b1))

			case 0b010111:
				instr.Imm = int32(raw<<12) >> 27
				if funct7&1 == 1 {
					instr.SetVPU(VmvVI, 0)
				} else {
					instr.SetVPU(VmergeVim, 0)
				}

			case 0b011000:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VmseqVi, uint32(funct7&0b1))

			case 0b011001:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VmsneVi, uint32(funct7&0b1))

			case 0b011100:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VmsleuVi, uint32(funct7&0b1))

			case 0b011101:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VmsleVi, uint32(funct7&0b1))

			case 0b011110:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VmsgtuVi, uint32(funct7&0b1))

			case 0b011111:
				instr.Imm = int32(raw<<12) >> 27
				instr.SetVPU(VmsgtVi, uint32(funct7&0b1))

			case 0b100101:
				instr.Imm = int32(instr.Rs1)
				instr.SetVPU(VsllVi, uint32(funct7&0b1))

			case 0b100111:
				instr.SetVPU(VmvnfrV, 0)

			case 0b101000:
				instr.Imm = int32(instr.Rs1)
				instr.SetVPU(VsrlVi, uint32(funct7&0b1))

			case 0b101001:
				instr.Imm = int32(instr.Rs1)
				instr.SetVPU(VsraVi, uint32(funct7&0b1))

			case 0b101100:
				instr.Imm = int32(instr.Rs1)
				instr.SetVPU(VnsrlWi, uint32(funct7&0b1))

			case 0b101101:
				instr.Imm = int32(instr.Rs1)
				instr.SetVPU(VnsraWi, uint32(funct7&0b1))

			case 0b110101:
				instr.Imm = int32(instr.Rs1)
				instr.SetVPU(VwsllVi, uint32(funct7&0b1))

			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct7>>1, raw)
			}

		case 0b100: // OPIVX
			switch funct7 >> 1 {
			case 0b000000:
				instr.SetVPU(VaddVx, uint32(funct7&0b1))

			case 0b000010:
				instr.SetVPU(VsubVx, uint32(funct7&0b1))

			case 0b000011:
				instr.SetVPU(VrsubVx, uint32(funct7&0b1))

			case 0b001001:
				instr.SetVPU(VandVx, uint32(funct7&0b1))

			case 0b001010:
				instr.SetVPU(VorVx, uint32(funct7&0b1))

			case 0b001100:
				instr.SetVPU(VrgatherVx, uint32(funct7&0b1))

			case 0b001111:
				instr.SetVPU(VslidedownVx, uint32(funct7&0b1))

			case 0b100101:
				instr.SetVPU(VsllVx, uint32(funct7&0b1))

			case 0b010111:
				instr.SetVPU(VmvVX, uint32(funct7&0b1))

			case 0b011000:
				instr.SetVPU(VmseqVx, uint32(funct7&0b1))

			case 0b011010:
				instr.SetVPU(VmsltuVx, uint32(funct7&0b1))

			case 0b101000:
				instr.SetVPU(VsrlVx, uint32(funct7&0b1))

			case 0b101001:
				instr.SetVPU(VsraVx, uint32(funct7&0b1))

			case 0b101100:
				instr.SetVPU(VnsrlWx, uint32(funct7&0b1))

			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct7>>1, raw)
			}

		case 0b101: // OPFVF
			switch funct7 >> 1 {
			case 0b010000:
				// Table 23. VRFUNARY0 encoding space:
				//
				//   vs2   | instruction
				// 	 ------+------------
				// 	 00000 | vfmv.s.f
				switch instr.Rs2 {
				case 0b00000:
					instr.SetVPU(VfmvSF, uint32(funct7&0b1))
				default:
					return instr, fmt.Errorf("%v/%03b/%06b, vs2=%05b, raw=%x",
						group, funct3, funct7>>1, int(instr.Rs2), raw)
				}
			case 0b010111:
				if funct7&0b1 == 0 {
					// vm=0
					instr.SetVPU(VfmergeVfm, 0)
				} else {
					// vm = 1
					instr.SetVPU(VfmvVF, 0)
				}
			case 0b011100:
				instr.SetVPU(VmfneVf, uint32(funct7&0b1))
			default:
				return instr, fmt.Errorf("%v/%03b/%06b: %07b, raw=%x",
					group, funct3, funct7>>1, funct7, raw)
			}

		case 0b110: // OPMVX
			switch funct7 >> 1 {
			case 0b010000:
				instr.SetVPU(VmvSX, uint32(funct7&0b1))

			case 0b001111:
				instr.SetVPU(Vslide1downVx, uint32(funct7&0b1))

			case 0b100101:
				instr.SetVPU(VmulVx, uint32(funct7&0b1))

			case 0b101001:
				instr.SetVPU(VmaddVx, uint32(funct7&0b1))

			case 0b101101:
				instr.SetVPU(VmaccVx, uint32(funct7&0b1))

			case 0b111000:
				instr.SetVPU(VwmuluVx, uint32(funct7&0b1))

			case 0b111100:
				instr.SetVPU(VwmaccuVx, uint32(funct7&0b1))

			default:
				return instr, fmt.Errorf("%v/%03b/%06b: raw=%x",
					group, funct3, funct7>>1, raw)
			}

		case 0b111:
			if raw&(1<<31) == 0 {
				instr.Imm = int32((raw >> 20) & 0b111_11111111)
				instr.SetVPU(Vsetvli, 0)
			} else if raw&(1<<30) != 0 {
				instr.Imm = int32((raw >> 20) & 0b011_11111111)
				// Rs1 is uimm[4:0]
				instr.SetVPU(Vsetivli, 0)
			} else {
				instr.SetVPU(Vsetvl, 0)
			}

		default:
			return instr, fmt.Errorf("%v/%03b: raw=%x", group, funct3, raw)
		}

	case GroupMSUB:
		funct2 := raw >> 25 & 0b11
		switch funct2 {
		case 0b00:
			instr.Imm = int32(raw >> 27 & 0b11111)
			instr.Op = FmsubS
		case 0b01:
			instr.Imm = int32(raw >> 27 & 0b11111)
			instr.Op = FmsubD
		default:
			return instr, fmt.Errorf("%v: funct2=%02b, raw=%08x",
				group, funct2, raw)
		}

	case GroupNMSUB:
		funct2 := raw >> 25 & 0b11
		switch funct2 {
		case 0b00:
			instr.Imm = int32(raw >> 27 & 0b11111)
			instr.Op = FnmsubS
		case 0b01:
			instr.Imm = int32(raw >> 27 & 0b11111)
			instr.Op = FnmsubD
		default:
			return instr, fmt.Errorf("%v: funct2=%02b, raw=%08x",
				group, funct2, raw)
		}

	case GroupNMADD:
		funct2 := raw >> 25 & 0b11
		switch funct2 {
		case 0b00:
			instr.Imm = int32(raw >> 27 & 0b11111)
			instr.Op = FnmaddS
		case 0b01:
			instr.Imm = int32(raw >> 27 & 0b11111)
			instr.Op = FnmaddD
		default:
			return instr, fmt.Errorf("%v: funct2=%02b, raw=%08x",
				group, funct2, raw)
		}

	default:
		if group>>2 == 0b111 {
			return instr,
				fmt.Errorf("extended-length instructions not supported")
		}
		return instr, fmt.Errorf("group %v not implemented yet: raw=%08x",
			group, raw)
	}

	return instr, nil
}

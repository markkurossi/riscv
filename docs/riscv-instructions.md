# RISC-V Instructions

## Base Instructions

### add

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  000  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### addi

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  000  |  rd  | 0010011 |
|       |       | func3 |      | OP-IMM  |

### addiw

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:---------:|
| imm12 |  rs1  |  000  |  rd  |  0011011  |
|       |       | func3 |      | OP-IMM-32 |

### addw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  000  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### amoadd.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00000 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoadd.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00000 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoand.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 01100 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoand.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 01100 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amomax.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 10100 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amomax.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 10100 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amomaxu.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 11100 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amomaxu.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 11100 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amomin.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 10000 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amomin.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 10000 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amominu.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 11000 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amominu.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 11000 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoor.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 01000 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoor.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 01000 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoswap.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00001 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoswap.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00001 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoxor.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00100 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### amoxor.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00100 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### and

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  111  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### andi

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  111  |  rd  | 0010011 |
|       |       | func3 |      | OP-IMM  |

### andn

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  111  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### auipc

| 31:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:----:|:-------:|
| imm20 |  rd  | 0010111 |
|       |      |  AUIPC  |

### bclr

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100100 |  rs2  |  rs1  |  001  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### beq

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  000  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### beqz

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi | 00000 |  rs1  |  000  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bext

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100100 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### bge

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  101  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bgeu

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  111  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bgez

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi | 00000 |  rs1  |  101  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bgt

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  100  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bgtu

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  110  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bgtz

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:--------:|:--------:|:-------:|
| bimm12hi |  rs2  | 00000100 | bimm12lo | 1100011 |
|          |       |          |          | BRANCH  |

### binv

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110100 |  rs2  |  rs1  |  001  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### ble

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  101  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bleu

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  111  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### blez

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:--------:|:--------:|:-------:|
| bimm12hi |  rs2  | 00000101 | bimm12lo | 1100011 |
|          |       |          |          | BRANCH  |

### blt

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  100  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bltu

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  110  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bltz

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi | 00000 |  rs1  |  100  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bne

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi |  rs2  |  rs1  |  001  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bnez

| 31&nbsp;&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------:|:-----:|:-----:|:-----:|:--------:|:-------:|
| bimm12hi | 00000 |  rs1  |  001  | bimm12lo | 1100011 |
|          |       |       | func3 |          | BRANCH  |

### bset

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010100 |  rs2  |  rs1  |  001  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### c.add

| 15:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:--------:|:---:|
| 1001  | rd_rs1_n0 | c_rs2_n0 | 10  |
|       |           |          |     |

### c.addi

| 15:13 | 12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:----------:|:---------:|:----------:|:---:|
|  000  | c_nzimm6hi | rd_rs1_n0 | c_nzimm6lo | 01  |
|       |            |           |            |     |

### c.addi16sp

| 15:13 | 12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:-----------:|:---:|
|  011  | c_nzimm10hi | 00010 | c_nzimm10lo | 01  |
|       |             |       |             |     |

### c.addi4spn

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;2 | 1:0 |
|:-----:|:----------:|:----:|:---:|
|  000  | c_nzuimm10 | rd_p | 00  |
|       |            |      |     |

### c.addiw

| 15:13 | 12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:--------:|:---------:|:--------:|:---:|
|  001  | c_imm6hi | rd_rs1_n0 | c_imm6lo | 01  |
|       |          |           |          |     |

### c.addw

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100111 | rd_rs1_p | 01  | rs2_p | 01  |
|        |          |     |       |     |

### c.and

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100011 | rd_rs1_p | 11  | rs2_p | 01  |
|        |          |     |       |     |

### c.andi

| 15:13 | 12 | 11:10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:--------:|:-----:|:--------:|:--------:|:---:|
|  100  | c_imm6hi |  10   | rd_rs1_p | c_imm6lo | 01  |
|       |          |       |          |          |     |

### c.beqz

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:-----:|:---------:|:---:|
|  110  | c_bimm9hi | rs1_p | c_bimm9lo | 01  |
|       |           |       |           |     |

### c.bnez

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:-----:|:---------:|:---:|
|  111  | c_bimm9hi | rs1_p | c_bimm9lo | 01  |
|       |           |       |           |     |

### c.ebreak

| 15&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:----------------:|
| 1001000000000010 |
|                  |

### c.j

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-------:|:---:|
|  101  | c_imm12 | 01  |
|       |         |     |

### c.jalr

| 15:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--------:|:---------:|
| 1001  | c_rs1_n0 |  0000010  |
|       |          | {Group 2} |

### c.jr

| 15:12 | 11&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:------:|:---------:|
| 1000  | rs1_n0 |  0000010  |
|       |        | {Group 2} |

### c.lbu

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;2 | 1:0 |
|:------:|:-----:|:-------:|:----:|:---:|
| 100000 | rs1_p | c_uimm2 | rd_p | 00  |
|        |       |         |      |     |

### c.ld

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:-----:|:---------:|:----:|:---:|
|  011  | c_uimm8hi | rs1_p | c_uimm8lo | rd_p | 00  |
|       |           |       |           |      |     |

### c.ldsp

| 15:13 | 12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:-----------:|:---:|
|  011  | c_uimm9sphi | rd_n0 | c_uimm9splo | 10  |
|       |             |       |             |     |

### c.lh

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6 | 5 | 4&nbsp;&nbsp;2 | 1:0 |
|:------:|:-----:|:-:|:-------:|:----:|:---:|
| 100001 | rs1_p | 1 | c_uimm1 | rd_p | 00  |
|        |       |   |         |      |     |

### c.lhu

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6 | 5 | 4&nbsp;&nbsp;2 | 1:0 |
|:------:|:-----:|:-:|:-------:|:----:|:---:|
| 100001 | rs1_p | 0 | c_uimm1 | rd_p | 00  |
|        |       |   |         |      |     |

### c.li

| 15:13 | 12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:--------:|:-----:|:--------:|:---:|
|  010  | c_imm6hi | rd_n0 | c_imm6lo | 01  |
|       |          |       |          |     |

### c.lui

| 15:13 | 12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:-----------:|:---:|
|  011  | c_nzimm18hi | rd_n2 | c_nzimm18lo | 01  |
|       |             |       |             |     |

### c.lw

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:-----:|:---------:|:----:|:---:|
|  010  | c_uimm7hi | rs1_p | c_uimm7lo | rd_p | 00  |
|       |           |       |           |      |     |

### c.lwsp

| 15:13 | 12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:-----------:|:---:|
|  010  | c_uimm8sphi | rd_n0 | c_uimm8splo | 10  |
|       |             |       |             |     |

### c.mul

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100111 | rd_rs1_p | 10  | rs2_p | 01  |
|        |          |     |       |     |

### c.mv

| 15:12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----:|:--------:|:---:|
| 1000  | rd_n0 | c_rs2_n0 | 10  |
|       |       |          |     |

### c.nop

| 15:13 | 12 | 11&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:----------:|:-----:|:----------:|:---:|
|  000  | c_nzimm6hi | 00000 | c_nzimm6lo | 01  |
|       |            |       |            |     |

### c.not

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--------:|:----------:|
| 100111 | rd_rs1_p |  1110101   |
|        |          | {Group 75} |

### c.or

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100011 | rd_rs1_p | 10  | rs2_p | 01  |
|        |          |     |       |     |

### c.sb

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:-----:|:-------:|:-----:|:---:|
| 100010 | rs1_p | c_uimm2 | rs2_p | 00  |
|        |       |         |       |     |

### c.sd

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:-----:|:---------:|:-----:|:---:|
|  111  | c_uimm8hi | rs1_p | c_uimm8lo | rs2_p | 00  |
|       |           |       |           |       |     |

### c.sdsp

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:---:|
|  111  | c_uimm9sp_s | c_rs2 | 10  |
|       |             |       |     |

### c.sext.b

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--------:|:----------:|
| 100111 | rd_rs1_p |  1100101   |
|        |          | {Group 65} |

### c.sext.h

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--------:|:----------:|
| 100111 | rd_rs1_p |  1101101   |
|        |          | {Group 6d} |

### c.sh

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6 | 5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:-----:|:-:|:-------:|:-----:|:---:|
| 100011 | rs1_p | 0 | c_uimm1 | rs2_p | 00  |
|        |       |   |         |       |     |

### c.slli

| 15:13 | 12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:---------:|:-----------:|:---:|
|  000  | c_nzuimm6hi | rd_rs1_n0 | c_nzuimm6lo | 10  |
|       |             |           |             |     |

### c.srai

| 15:13 | 12 | 11:10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:--------:|:-----------:|:---:|
|  100  | c_nzuimm6hi |  01   | rd_rs1_p | c_nzuimm6lo | 01  |
|       |             |       |          |             |     |

### c.srli

| 15:13 | 12 | 11:10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:--------:|:-----------:|:---:|
|  100  | c_nzuimm6hi |  00   | rd_rs1_p | c_nzuimm6lo | 01  |
|       |             |       |          |             |     |

### c.sub

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100011 | rd_rs1_p | 00  | rs2_p | 01  |
|        |          |     |       |     |

### c.subw

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100111 | rd_rs1_p | 00  | rs2_p | 01  |
|        |          |     |       |     |

### c.sw

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:---------:|:-----:|:---------:|:-----:|:---:|
|  110  | c_uimm7hi | rs1_p | c_uimm7lo | rs2_p | 00  |
|       |           |       |           |       |     |

### c.swsp

| 15:13 | 12&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:-----:|:-----------:|:-----:|:---:|
|  110  | c_uimm8sp_s | c_rs2 | 10  |
|       |             |       |     |

### c.xor

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6:5 | 4&nbsp;&nbsp;&nbsp;2 | 1:0 |
|:------:|:--------:|:---:|:-----:|:---:|
| 100011 | rd_rs1_p | 01  | rs2_p | 01  |
|        |          |     |       |     |

### c.zext.b

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--------:|:----------:|
| 100111 | rd_rs1_p |  1100001   |
|        |          | {Group 61} |

### c.zext.h

| 15&nbsp;&nbsp;10 | 9&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--------:|:----------:|
| 100111 | rd_rs1_p |  1101001   |
|        |          | {Group 69} |

### clz

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000000 |  rs1  |  001  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### clzw

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:---------:|
| 011000000000 |  rs1  |  001  |  rd  |  0011011  |
|              |       | func3 |      | OP-IMM-32 |

### cpop

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000010 |  rs1  |  001  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### cpopw

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:---------:|
| 011000000010 |  rs1  |  001  |  rd  |  0011011  |
|              |       | func3 |      | OP-IMM-32 |

### csrc

| 31:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:---------------:|
|  csr  |  rs1  | 011000001110011 |
|       |       |                 |

### csrci

| 31:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:---------------:|
|  csr  | zimm5 | 111000001110011 |
|       |       |                 |

### csrr

| 31:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--------:|:----:|:-------:|
|  csr  | 00000010 |  rd  | 1110011 |
|       |          |      | SYSTEM  |

### csrrc

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
|  csr  |  rs1  |  011  |  rd  | 1110011 |
|       |       | func3 |      | SYSTEM  |

### csrrci

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
|  csr  | zimm5 |  111  |  rd  | 1110011 |
|       |       | func3 |      | SYSTEM  |

### csrrs

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
|  csr  |  rs1  |  010  |  rd  | 1110011 |
|       |       | func3 |      | SYSTEM  |

### csrrsi

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
|  csr  | zimm5 |  110  |  rd  | 1110011 |
|       |       | func3 |      | SYSTEM  |

### csrrw

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
|  csr  |  rs1  |  001  |  rd  | 1110011 |
|       |       | func3 |      | SYSTEM  |

### csrrwi

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
|  csr  | zimm5 |  101  |  rd  | 1110011 |
|       |       | func3 |      | SYSTEM  |

### csrs

| 31:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:---------------:|
|  csr  |  rs1  | 010000001110011 |
|       |       |                 |

### csrsi

| 31:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:---------------:|
|  csr  | zimm5 | 110000001110011 |
|       |       |                 |

### csrw

| 31:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:---------------:|
|  csr  |  rs1  | 001000001110011 |
|       |       |                 |

### csrwi

| 31:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:---------------:|
|  csr  | zimm5 | 101000001110011 |
|       |       |                 |

### ctz

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000001 |  rs1  |  001  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### ctzw

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:---------:|
| 011000000001 |  rs1  |  001  |  rd  |  0011011  |
|              |       | func3 |      | OP-IMM-32 |

### czero.eqz

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000111 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### czero.nez

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000111 |  rs2  |  rs1  |  111  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### div

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  100  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### divu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### divuw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  101  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### divw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  100  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### ebreak

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000000100000000000001110011 |
|                                  |

### ecall

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000000000000000000001110011 |
|                                  |

### fence

| 31:28 | 27:24 | 23:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:--------:|
|  fm   | pred  | succ  |  rs1  |  000  |  rd  | 0001111  |
|       |       |       |       | func3 |      | MISC-MEM |

### fence.i

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:--------:|
| imm12 |  rs1  |  001  |  rd  | 0001111  |
|       |       | func3 |      | MISC-MEM |

### fence.tso

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:--------:|
| 100000110011 |  rs1  |  000  |  rd  | 0001111  |
|              |       | func3 |      | MISC-MEM |

### hfence.gvma

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0110001 |  rs2  |  rs1  | 000000001110011 |
|  func7  |       |       |                 |

### hfence.vvma

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0010001 |  rs2  |  rs1  | 000000001110011 |
|  func7  |       |       |                 |

### hlv.b

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000000 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlv.bu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000001 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlv.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011011000000 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlv.h

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011001000000 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlv.hu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011001000001 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlv.w

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011010000000 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlv.wu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011010000001 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlvx.hu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011001000011 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hlvx.wu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011010000011 |  rs1  |  100  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### hsv.b

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0110001 |  rs2  |  rs1  | 100000001110011 |
|  func7  |       |       |                 |

### hsv.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0110111 |  rs2  |  rs1  | 100000001110011 |
|  func7  |       |       |                 |

### hsv.h

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0110011 |  rs2  |  rs1  | 100000001110011 |
|  func7  |       |       |                 |

### hsv.w

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0110101 |  rs2  |  rs1  | 100000001110011 |
|  func7  |       |       |                 |

### j

| 31&nbsp;&nbsp;12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:------------:|
| jimm20 | 000001101111 |
|        |              |

### jal

| 31&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:----:|:-------:|
| jimm20 |  rd  | 1101111 |
|        |      |   JAL   |

### jal.pseudo

| 31&nbsp;&nbsp;12 | 11&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:------------:|
| jimm20 | 000011101111 |
|        |              |

### jalr

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  000  |  rd  | 1100111 |
|       |       | func3 |      |  JALR   |

### jalr.pseudo

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:---------------:|
| 000000000000 |  rs1  | 000000011100111 |
|              |       |                 |

### jr

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:---------------:|
| 000000000000 |  rs1  | 000000001100111 |
|              |       |                 |

### lb

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  000  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### lbu

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  100  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### ld

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  011  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### lh

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  001  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### lhu

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  101  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### lr.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00010 | aq | rl | 00000 |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### lr.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00010 | aq | rl | 00000 |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### lui

| 31:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:----:|:-------:|
| imm20 |  rd  | 0110111 |
|       |      |   LUI   |

### lw

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  010  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### lwu

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  110  |  rd  | 0000011 |
|       |       | func3 |      |  LOAD   |

### max

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000101 |  rs2  |  rs1  |  110  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### maxu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000101 |  rs2  |  rs1  |  111  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### min

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000101 |  rs2  |  rs1  |  100  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### minu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000101 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### mul

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  000  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### mulh

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  001  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### mulhsu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  010  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### mulhu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  011  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### mulw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  000  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### mv

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000000 |  rs1  |  000  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### neg

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 0100000 |  rs2  | 00000000 |  rd  | 0110011 |
|  func7  |       |          |      |   OP    |

### nop

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000000000000000000000010011 |
|                                  |

### or

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  110  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### orc.b

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 001010000111 |  rs1  |  101  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### ori

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  110  |  rd  | 0010011 |
|       |       | func3 |      | OP-IMM  |

### orn

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  110  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### pause

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000001000000000000000000001111 |
|                                  |

### rem

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  110  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### remu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  111  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### remuw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  111  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### remw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  110  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### ret

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000000000001000000001100111 |
|                                  |

### rev8

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011010111000 |  rs1  |  101  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### rol

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110000 |  rs2  |  rs1  |  001  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### rolw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110000 |  rs2  |  rs1  |  001  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### ror

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110000 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### rori

| 31&nbsp;&nbsp;26 | 25&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:------:|:-----:|:-----:|:----:|:-------:|
| 011000 | shamtd |  rs1  |  101  |  rd  | 0010011 |
| func6  |        |       | func3 |      | OP-IMM  |

### roriw

| 31&nbsp;&nbsp;&nbsp;25 | 24&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:------:|:-----:|:-----:|:----:|:---------:|
| 0110000 | shamtw |  rs1  |  101  |  rd  |  0011011  |
|  func7  |        |       | func3 |      | OP-IMM-32 |

### rorw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110000 |  rs2  |  rs1  |  101  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### sb

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:-------:|
| imm12hi |  rs2  |  rs1  |  000  | imm12lo | 0100011 |
|         |       |       | func3 |         |  STORE  |

### sbreak

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000000100000000000001110011 |
|                                  |

### sc.d

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00011 | aq | rl |  rs2  |  rs1  |  011  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### sc.w

| 31:27 | 26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:--:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 00011 | aq | rl |  rs2  |  rs1  |  010  |  rd  | 0101111 |
|       |    |    |       |       | func3 |      |   AMO   |

### scall

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000000000000000000001110011 |
|                                  |

### sd

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:-------:|
| imm12hi |  rs2  |  rs1  |  011  | imm12lo | 0100011 |
|         |       |       | func3 |         |  STORE  |

### seqz

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000001 |  rs1  |  011  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### sext.b

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000100 |  rs1  |  001  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### sext.h

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000000101 |  rs1  |  001  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### sext.w

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:---------:|
| 000000000000 |  rs1  |  000  |  rd  |  0011011  |
|              |       | func3 |      | OP-IMM-32 |

### sfence.inval.ir

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00011000000100000000000001110011 |
|                                  |

### sfence.vma

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0001001 |  rs2  |  rs1  | 000000001110011 |
|  func7  |       |       |                 |

### sfence.w.inval

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00011000000000000000000001110011 |
|                                  |

### sgtz

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 0000000 |  rs2  | 00000010 |  rd  | 0110011 |
|  func7  |       |          |      |   OP    |

### sh

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:-------:|
| imm12hi |  rs2  |  rs1  |  001  | imm12lo | 0100011 |
|         |       |       | func3 |         |  STORE  |

### sh1add

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010000 |  rs2  |  rs1  |  010  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### sh2add

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010000 |  rs2  |  rs1  |  100  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### sh3add

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010000 |  rs2  |  rs1  |  110  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### sinval.vma

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:---------------:|
| 0001011 |  rs2  |  rs1  | 000000001110011 |
|  func7  |       |       |                 |

### sll

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  001  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### slli

| 31&nbsp;&nbsp;26 | 25&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:------:|:-----:|:-----:|:----:|:-------:|
| 000000 | shamtd |  rs1  |  001  |  rd  | 0010011 |
| func6  |        |       | func3 |      | OP-IMM  |

### slliw

| 31&nbsp;&nbsp;&nbsp;25 | 24&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:------:|:-----:|:-----:|:----:|:---------:|
| 0000000 | shamtw |  rs1  |  001  |  rd  |  0011011  |
|  func7  |        |       | func3 |      | OP-IMM-32 |

### sllw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  001  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### slt

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  010  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### slti

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  010  |  rd  | 0010011 |
|       |       | func3 |      | OP-IMM  |

### sltiu

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  011  |  rd  | 0010011 |
|       |       | func3 |      | OP-IMM  |

### sltu

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  011  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### sltz

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000000 |  rs1  |  010  |  rd  | 0110011 |
|              |       | func3 |      |   OP    |

### snez

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 0000000 |  rs2  | 00000011 |  rd  | 0110011 |
|  func7  |       |          |      |   OP    |

### sra

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### srai

| 31&nbsp;&nbsp;26 | 25&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:------:|:-----:|:-----:|:----:|:-------:|
| 010000 | shamtd |  rs1  |  101  |  rd  | 0010011 |
| func6  |        |       | func3 |      | OP-IMM  |

### sraiw

| 31&nbsp;&nbsp;&nbsp;25 | 24&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:------:|:-----:|:-----:|:----:|:---------:|
| 0100000 | shamtw |  rs1  |  101  |  rd  |  0011011  |
|  func7  |        |       | func3 |      | OP-IMM-32 |

### sraw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  101  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### sret

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00010000001000000000000001110011 |
|                                  |

### srl

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  101  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### srli

| 31&nbsp;&nbsp;26 | 25&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:------:|:-----:|:-----:|:----:|:-------:|
| 000000 | shamtd |  rs1  |  101  |  rd  | 0010011 |
| func6  |        |       | func3 |      | OP-IMM  |

### srliw

| 31&nbsp;&nbsp;&nbsp;25 | 24&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:------:|:-----:|:-----:|:----:|:---------:|
| 0000000 | shamtw |  rs1  |  101  |  rd  |  0011011  |
|  func7  |        |       | func3 |      | OP-IMM-32 |

### srlw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  101  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### sub

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  000  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### subw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  000  |  rd  | 0111011 |
|  func7  |       |       | func3 |      |  OP-32  |

### sw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:-------:|
| imm12hi |  rs2  |  rs1  |  010  | imm12lo | 0100011 |
|         |       |       | func3 |         |  STORE  |

### wrs.nto

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000000110100000000000001110011 |
|                                  |

### wrs.sto

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------------------:|
| 00000001110100000000000001110011 |
|                                  |

### xnor

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  rs2  |  rs1  |  100  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### xor

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  100  |  rd  | 0110011 |
|  func7  |       |       | func3 |      |   OP    |

### xori

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  100  |  rd  | 0010011 |
|       |       | func3 |      | OP-IMM  |

### zext.b

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000011111111 |  rs1  |  111  |  rd  | 0010011 |
|              |       | func3 |      | OP-IMM  |

### zext.h

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000010000000 |  rs1  |  100  |  rd  | 0111011 |
|              |       | func3 |      |  OP-32  |

## Floating Point Instructions

### fabs.d

**fabs.d: unknown field rs2=rs1**

### fabs.s

**fabs.s: unknown field rs2=rs1**

### fadd.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000001 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fadd.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000000 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fclass.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000100000 |  rs1  |  001  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fclass.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000000000 |  rs1  |  001  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fcvt.d.l

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100100010 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.d.lu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100100011 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.d.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010000100000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.d.w

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100100000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.d.wu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100100001 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.h.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010001000000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.l.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000100010 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.l.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000000010 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.lu.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000100011 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.lu.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000000011 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.s.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010000000001 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.s.h

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010000000010 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.s.l

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100000010 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.s.lu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100000011 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.s.w

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100000000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.s.wu

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110100000001 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.w.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000100000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.w.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000000000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.wu.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000100001 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fcvt.wu.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 110000000001 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fdiv.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0001101 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fdiv.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0001100 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### feq.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1010001 |  rs2  |  rs1  |  010  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### feq.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1010000 |  rs2  |  rs1  |  010  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fld

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  011  |  rd  | 0000111 |
|       |       | func3 |      | LOAD-FP |

### fle.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1010001 |  rs2  |  rs1  |  000  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fle.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1010000 |  rs2  |  rs1  |  000  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### flh

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  001  |  rd  | 0000111 |
|       |       | func3 |      | LOAD-FP |

### flt.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1010001 |  rs2  |  rs1  |  001  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### flt.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1010000 |  rs2  |  rs1  |  001  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### flw

| 31:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:----:|:-------:|
| imm12 |  rs1  |  010  |  rd  | 0000111 |
|       |       | func3 |      | LOAD-FP |

### fmadd.d

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  01   |  rs2  |  rs1  |  rm   |  rd  | 1000011 |
|       |       |       |       |       |      |  MADD   |

### fmadd.s

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  00   |  rs2  |  rs1  |  rm   |  rd  | 1000011 |
|       |       |       |       |       |      |  MADD   |

### fmax.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010101 |  rs2  |  rs1  |  001  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fmax.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010100 |  rs2  |  rs1  |  001  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fmin.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010101 |  rs2  |  rs1  |  000  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fmin.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010100 |  rs2  |  rs1  |  000  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fmsub.d

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  01   |  rs2  |  rs1  |  rm   |  rd  | 1000111 |
|       |       |       |       |       |      |  MSUB   |

### fmsub.s

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  00   |  rs2  |  rs1  |  rm   |  rd  | 1000111 |
|       |       |       |       |       |      |  MSUB   |

### fmul.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0001001 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fmul.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0001000 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fmv.d

**fmv.d: unknown field rs2=rs1**

### fmv.d.x

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111100100000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.h.x

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111101000000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.s

**fmv.s: unknown field rs2=rs1**

### fmv.s.x

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111100000000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.w.x

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111100000000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.x.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000100000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.x.h

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111001000000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.x.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000000000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fmv.x.w

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000000000 |  rs1  |  000  |  rd  | 1010011 |
|              |       | func3 |      |  OP-FP  |

### fneg.d

**fneg.d: unknown field rs2=rs1**

### fneg.s

**fneg.s: unknown field rs2=rs1**

### fnmadd.d

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  01   |  rs2  |  rs1  |  rm   |  rd  | 1001111 |
|       |       |       |       |       |      |  NMADD  |

### fnmadd.s

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  00   |  rs2  |  rs1  |  rm   |  rd  | 1001111 |
|       |       |       |       |       |      |  NMADD  |

### fnmsub.d

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  01   |  rs2  |  rs1  |  rm   |  rd  | 1001011 |
|       |       |       |       |       |      |  NMSUB  |

### fnmsub.s

| 31:27 | 26:25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-----:|:-----:|:-----:|:-----:|:----:|:-------:|
|  rs3  |  00   |  rs2  |  rs1  |  rm   |  rd  | 1001011 |
|       |       |       |       |       |      |  NMSUB  |

### frcsr

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------:|:----:|:-------:|
| 00000000001100000010 |  rd  | 1110011 |
|                      |      | SYSTEM  |

### frflags

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------:|:----:|:-------:|
| 00000000000100000010 |  rd  | 1110011 |
|                      |      | SYSTEM  |

### frrm

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--------------------:|:----:|:-------:|
| 00000000001000000010 |  rd  | 1110011 |
|                      |      | SYSTEM  |

### fscsr

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000011 |  rs1  |  001  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### fsd

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:--------:|
| imm12hi |  rs2  |  rs1  |  011  | imm12lo | 0100111  |
|         |       |       | func3 |         | STORE-FP |

### fsflags

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000001 |  rs1  |  001  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### fsflagsi

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000001 | zimm5 |  101  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### fsgnj.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010001 |  rs2  |  rs1  |  000  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fsgnj.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010000 |  rs2  |  rs1  |  000  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fsgnjn.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010001 |  rs2  |  rs1  |  001  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fsgnjn.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010000 |  rs2  |  rs1  |  001  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fsgnjx.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010001 |  rs2  |  rs1  |  010  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fsgnjx.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0010000 |  rs2  |  rs1  |  010  |  rd  | 1010011 |
|  func7  |       |       | func3 |      |  OP-FP  |

### fsh

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:--------:|
| imm12hi |  rs2  |  rs1  |  001  | imm12lo | 0100111  |
|         |       |       | func3 |         | STORE-FP |

### fsqrt.d

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010110100000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fsqrt.s

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010110000000 |  rs1  |  rm   |  rd  | 1010011 |
|              |       |       |      |  OP-FP  |

### fsrm

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000010 |  rs1  |  001  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### fsrmi

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000000010 | zimm5 |  101  |  rd  | 1110011 |
|              |       | func3 |      | SYSTEM  |

### fsub.d

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000101 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fsub.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0000100 |  rs2  |  rs1  |  rm   |  rd  | 1010011 |
|  func7  |       |       |       |      |  OP-FP  |

### fsw

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11&nbsp;&nbsp;&nbsp;&nbsp;7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:-------:|:--------:|
| imm12hi |  rs2  |  rs1  |  010  | imm12lo | 0100111  |
|         |       |       | func3 |         | STORE-FP |

## Vector Instructions

### vaadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vaadd.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vaaddu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vaaddu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vadc.vim

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  vs2  | simm5 |  011  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vadc.vvm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vadc.vxm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100000 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vadd.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vadd.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vand.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vand.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vand.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vandn.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vandn.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vasub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vasub.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vasubu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vasubu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vbrev.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01010010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vbrev8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01000010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vclz.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01100010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vcompress.vm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0101111 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vcpop.m

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010000 | vm |  vs2  | 10000010 |  rd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vcpop.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01110010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vctz.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01101010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vdiv.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vdiv.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vdivu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vdivu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfadd.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfclass.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010011 | vm |  vs2  | 10000001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfcvt.f.x.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00011001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfcvt.f.xu.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00010001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfcvt.rtz.x.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00111001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfcvt.rtz.xu.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00110001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfcvt.x.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00001001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfcvt.xu.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00000001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfdiv.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfdiv.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfirst.m

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010000 | vm |  vs2  | 10001010 |  rd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfmacc.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101100 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmacc.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101100 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmadd.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmax.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000110 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmax.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000110 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmerge.vfm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0101110 |  vs2  |  rs1  |  101  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vfmin.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000100 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmin.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000100 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmsac.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101110 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmsac.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101110 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmsub.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmul.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100100 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmul.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100100 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfmv.f.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 0100001 |  vs2  | 00000001 |  rd  | 1010111 |
|  func7  |       |          |      |  OP-V   |

### vfmv.s.f

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010000100000 |  rs1  |  101  |  vd  | 1010111 |
|              |       | width |      |  OP-V   |

### vfmv.v.f

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010111100000 |  rs1  |  101  |  vd  | 1010111 |
|              |       | width |      |  OP-V   |

### vfncvt.f.f.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10100001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.f.x.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10011001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.f.xu.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10010001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.rod.f.f.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10101001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.rtz.x.f.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10111001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.rtz.xu.f.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10110001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.x.f.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10001001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfncvt.xu.f.w

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 10000001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfnmacc.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmacc.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmadd.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmsac.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmsac.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmsub.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfnmsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfrdiv.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfrec7.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010011 | vm |  vs2  | 00101001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfredmax.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000111 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfredmin.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000101 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfredosum.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfredusum.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfrsqrt7.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010011 | vm |  vs2  | 00100001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfrsub.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100111 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsgnj.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsgnj.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsgnjn.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsgnjn.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsgnjx.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsgnjx.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfslide1down.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001111 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfslide1up.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001110 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsqrt.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010011 | vm |  vs2  | 00000001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfsub.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwadd.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwadd.wf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110100 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwadd.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110100 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwcvt.f.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01100001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwcvt.f.x.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01011001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwcvt.f.xu.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01010001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwcvt.rtz.x.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01111001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwcvt.rtz.xu.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01110001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwcvt.x.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01001001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwcvt.xu.f.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01000001 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vfwmacc.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111100 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwmacc.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111100 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwmsac.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111110 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwmsac.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111110 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwmul.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwmul.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwnmacc.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111101 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwnmacc.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111101 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwnmsac.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111111 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwnmsac.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111111 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwredosum.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwredusum.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwsub.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwsub.wf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110110 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vfwsub.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110110 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vid.v

| 31&nbsp;&nbsp;26 | 25 | 24&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-------------:|:----:|:-------:|
| 010100 | vm | 0000010001010 |  vd  | 1010111 |
| func6  |    |               |      |  OP-V   |

### viota.m

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010100 | vm |  vs2  | 10000010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vl1re16.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000101000 |  rs1  |  101  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl1re32.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000101000 |  rs1  |  110  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl1re64.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000101000 |  rs1  |  111  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl1re8.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000101000 |  rs1  |  000  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl2re16.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 001000101000 |  rs1  |  101  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl2re32.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 001000101000 |  rs1  |  110  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl2re64.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 001000101000 |  rs1  |  111  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl2re8.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 001000101000 |  rs1  |  000  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl4re16.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000101000 |  rs1  |  101  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl4re32.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000101000 |  rs1  |  110  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl4re64.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000101000 |  rs1  |  111  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl4re8.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 011000101000 |  rs1  |  000  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl8re16.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000101000 |  rs1  |  101  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl8re32.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000101000 |  rs1  |  110  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl8re64.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000101000 |  rs1  |  111  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vl8re8.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 111000101000 |  rs1  |  000  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vle16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vle8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlm.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 000000101011 |  rs1  |  000  |  vd  | 0000111 |
|              |       | width |      | LOAD-FP |

### vloxei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg2ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg2ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg2ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg2ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg3ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg3ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg3ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg3ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg4ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg4ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg4ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg4ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg5ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg5ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg5ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg5ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg6ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg6ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg6ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg6ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg7ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg7ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg7ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg7ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg8ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111011 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg8ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111011 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg8ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111011 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vloxseg8ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111011 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlse16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlse32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlse64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlse8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg2e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg3e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg4e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg5e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg6e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg7e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 00000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e16ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 10000 |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 00000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e32ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 10000 |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 00000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e64ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 10000 |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 00000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlseg8e8ff.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm | 10000 |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg2e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg2e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg2e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg2e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg3e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg3e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg3e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg3e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg4e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg4e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg4e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg4e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg5e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg5e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg5e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg5e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg6e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg6e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg6e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg6e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg7e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg7e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg7e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg7e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg8e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111010 | vm |  rs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg8e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111010 | vm |  rs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg8e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111010 | vm |  rs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vlsseg8e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111010 | vm |  rs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg2ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg2ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg2ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg2ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg3ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg3ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg3ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg3ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg4ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg4ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg4ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg4ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg5ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg5ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg5ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg5ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg6ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg6ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg6ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg6ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg7ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg7ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg7ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg7ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg8ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111001 | vm |  vs2  |  rs1  |  101  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg8ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111001 | vm |  vs2  |  rs1  |  110  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg8ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111001 | vm |  vs2  |  rs1  |  111  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vluxseg8ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111001 | vm |  vs2  |  rs1  |  000  |  vd  | 0000111 |
| func6  |    |       |       | width |      | LOAD-FP |

### vmacc.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmacc.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmadc.vi

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100011 |  vs2  | simm5 |  011  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmadc.vim

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100010 |  vs2  | simm5 |  011  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmadc.vv

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100011 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmadc.vvm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100010 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmadc.vx

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100011 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmadc.vxm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100010 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmadd.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmand.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110011 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmandn.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110001 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmax.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000111 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmax.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000111 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmaxu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000110 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmaxu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000110 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmerge.vim

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0101110 |  vs2  | simm5 |  011  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmerge.vvm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0101110 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmerge.vxm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0101110 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmfeq.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfeq.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfge.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011111 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfgt.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011101 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfle.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfle.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmflt.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmflt.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfne.vf

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011100 | vm |  vs2  |  rs1  |  101  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmfne.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011100 | vm |  vs2  |  vs1  |  001  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmin.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000101 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmin.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000101 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vminu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000100 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vminu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000100 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmnand.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0111011 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmnor.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0111101 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmor.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110101 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmorn.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0111001 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmsbc.vv

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100111 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmsbc.vvm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100110 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmsbc.vx

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100111 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmsbc.vxm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100110 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmsbf.m

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010100 | vm |  vs2  | 00001010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vmseq.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmseq.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmseq.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011000 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsgt.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011111 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsgt.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011111 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsgtu.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011110 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsgtu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011110 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsif.m

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010100 | vm |  vs2  | 00011010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vmsle.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011101 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsle.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011101 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsle.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011101 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsleu.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011100 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsleu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011100 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsleu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011100 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmslt.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmslt.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011011 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsltu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011010 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsltu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011010 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsne.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsne.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsne.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 011001 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmsof.m

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010100 | vm |  vs2  | 00010010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vmul.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100101 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmul.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100101 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmulh.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100111 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmulh.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100111 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmulhsu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100110 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmulhsu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100110 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmulhu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100100 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmulhu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100100 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vmv.s.x

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010000100000 |  rs1  |  110  |  vd  | 1010111 |
|              |       | width |      |  OP-V   |

### vmv.v.i

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010111100000 | simm5 |  011  |  vd  | 1010111 |
|              |       | width |      |  OP-V   |

### vmv.v.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010111100000 |  vs1  |  000  |  vd  | 1010111 |
|              |       | width |      |  OP-V   |

### vmv.v.x

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:-------:|
| 010111100000 |  rs1  |  100  |  vd  | 1010111 |
|              |       | width |      |  OP-V   |

### vmv.x.s

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 0100001 |  vs2  | 00000010 |  rd  | 1010111 |
|  func7  |       |          |      |  OP-V   |

### vmv1r.v

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 1001111 |  vs2  | 00000011 |  vd  | 1010111 |
|  func7  |       |          |      |  OP-V   |

### vmv2r.v

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 1001111 |  vs2  | 00001011 |  vd  | 1010111 |
|  func7  |       |          |      |  OP-V   |

### vmv4r.v

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 1001111 |  vs2  | 00011011 |  vd  | 1010111 |
|  func7  |       |          |      |  OP-V   |

### vmv8r.v

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:--------:|:----:|:-------:|
| 1001111 |  vs2  | 00111011 |  vd  | 1010111 |
|  func7  |       |          |      |  OP-V   |

### vmxnor.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0111111 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vmxor.mm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0110111 |  vs2  |  vs1  |  010  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vnclip.wi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnclip.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnclip.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnclipu.wi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101110 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnclipu.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101110 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnclipu.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101110 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnmsac.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnmsac.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101111 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnmsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnmsub.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnsra.wi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnsra.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnsra.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101101 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnsrl.wi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101100 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnsrl.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101100 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vnsrl.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101100 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vor.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vor.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vor.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001010 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredand.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000001 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredmax.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000111 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredmaxu.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000110 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredmin.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000101 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredminu.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000100 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredor.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredsum.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000000 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vredxor.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrem.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrem.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vremu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vremu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrev8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 01001010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vrgather.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001100 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrgather.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001100 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrgather.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001100 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrgatherei16.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001110 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrol.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010101 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrol.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010101 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vror.vi

| 31:27 | 26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:-------:|:--:|:-----:|:-------:|:-----:|:----:|:-------:|
| 01010 | zimm6hi | vm |  vs2  | zimm6lo |  011  |  vd  | 1010111 |
|       |         |    |       |         | width |      |  OP-V   |

### vror.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010100 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vror.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 010100 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrsub.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vrsub.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000011 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vs1r.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:--------:|
| 000000101000 |  rs1  |  000  | vs3  | 0100111  |
|              |       | width |      | STORE-FP |

### vs2r.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:--------:|
| 001000101000 |  rs1  |  000  | vs3  | 0100111  |
|              |       | width |      | STORE-FP |

### vs4r.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:--------:|
| 011000101000 |  rs1  |  000  | vs3  | 0100111  |
|              |       | width |      | STORE-FP |

### vs8r.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:--------:|
| 111000101000 |  rs1  |  000  | vs3  | 0100111  |
|              |       | width |      | STORE-FP |

### vsadd.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsadd.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100001 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsaddu.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsaddu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsaddu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100000 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsbc.vvm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100100 |  vs2  |  vs1  |  000  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vsbc.vxm

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 0100100 |  vs2  |  rs1  |  100  |  vd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vse16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vse32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vse64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vse8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsetivli

| 31:30 | 29&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-----:|:------:|:-----:|:-----:|:----:|:-------:|
|  11   | zimm10 | zimm5 |  111  |  rd  | 1010111 |
|       |        |       | width |      |  OP-V   |

### vsetvl

| 31&nbsp;&nbsp;&nbsp;25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:-------:|:-----:|:-----:|:-----:|:----:|:-------:|
| 1000000 |  rs2  |  rs1  |  111  |  rd  | 1010111 |
|  func7  |       |       | width |      |  OP-V   |

### vsetvli

| 31 | 30&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:--:|:------:|:-----:|:-----:|:----:|:-------:|
| 0  | zimm11 |  rs1  |  111  |  rd  | 1010111 |
|    |        |       | width |      |  OP-V   |

### vsext.vf2

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00111010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vsext.vf4

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00101010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vsext.vf8

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00011010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vslide1down.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001111 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vslide1up.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001110 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vslidedown.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001111 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vslidedown.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001111 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vslideup.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001110 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vslideup.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001110 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsll.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100101 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsll.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100101 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsll.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100101 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsm.v

| 31&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------------:|:-----:|:-----:|:----:|:--------:|
| 000000101011 |  rs1  |  000  | vs3  | 0100111  |
|              |       | width |      | STORE-FP |

### vsmul.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100111 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsmul.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100111 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsoxei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg2ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg2ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg2ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg2ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg3ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg3ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg3ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg3ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg4ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg4ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg4ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg4ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg5ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg5ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg5ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg5ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg6ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg6ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg6ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg6ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg7ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg7ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg7ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg7ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg8ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111011 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg8ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111011 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg8ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111011 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsoxseg8ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111011 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsra.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsra.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsra.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101001 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsrl.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsrl.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsrl.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101000 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsse16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsse32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsse64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsse8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg2e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg2e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg2e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg2e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg3e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg3e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg3e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg3e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg4e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg4e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg4e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg4e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg5e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg5e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg5e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg5e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg6e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg6e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg6e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg6e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg7e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg7e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg7e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg7e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg8e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111000 | vm | 00000 |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg8e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111000 | vm | 00000 |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg8e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111000 | vm | 00000 |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsseg8e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111000 | vm | 00000 |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssra.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssra.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssra.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101011 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssrl.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssrl.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssrl.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 101010 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssseg2e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg2e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg2e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg2e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg3e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg3e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg3e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg3e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg4e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg4e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg4e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg4e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg5e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg5e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg5e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg5e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg6e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg6e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg6e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg6e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg7e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg7e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg7e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg7e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg8e16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111010 | vm |  rs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg8e32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111010 | vm |  rs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg8e64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111010 | vm |  rs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssseg8e8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111010 | vm |  rs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vssub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssub.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100011 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssubu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vssubu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 100010 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsub.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 000010 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vsuxei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 000001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg2ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg2ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg2ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg2ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 001001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg3ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg3ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg3ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg3ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 010001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg4ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg4ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg4ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg4ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 011001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg5ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg5ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg5ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg5ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 100001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg6ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg6ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg6ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg6ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 101001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg7ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg7ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg7ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg7ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 110001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg8ei16.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111001 | vm |  vs2  |  rs1  |  101  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg8ei32.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111001 | vm |  vs2  |  rs1  |  110  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg8ei64.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111001 | vm |  vs2  |  rs1  |  111  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vsuxseg8ei8.v

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:--------:|
| 111001 | vm |  vs2  |  rs1  |  000  | vs3  | 0100111  |
| func6  |    |       |       | width |      | STORE-FP |

### vwadd.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwadd.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwadd.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110101 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwadd.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110101 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwaddu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwaddu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwaddu.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110100 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwaddu.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110100 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmacc.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111101 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmacc.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111101 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmaccsu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111111 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmaccsu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111111 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmaccu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111100 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmaccu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111100 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmaccus.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111110 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmul.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111011 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmul.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111011 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmulsu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111010 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmulsu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111010 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmulu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwmulu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 111000 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwredsum.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110001 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwredsumu.vs

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110000 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsll.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110101 | vm |  vs2  | zimm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsll.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110101 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsll.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110101 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsub.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsub.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110011 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsub.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110111 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsub.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110111 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsubu.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsubu.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110010 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsubu.wv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110110 | vm |  vs2  |  vs1  |  010  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vwsubu.wx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 110110 | vm |  vs2  |  rs1  |  110  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vxor.vi

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  | simm5 |  011  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vxor.vv

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  vs1  |  000  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vxor.vx

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19:15 | 14:12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:-----:|:-----:|:----:|:-------:|
| 001011 | vm |  vs2  |  rs1  |  100  |  vd  | 1010111 |
| func6  |    |       |       | width |      |  OP-V   |

### vzext.vf2

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00110010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vzext.vf4

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00100010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |

### vzext.vf8

| 31&nbsp;&nbsp;26 | 25 | 24:20 | 19&nbsp;&nbsp;&nbsp;&nbsp;12 | 11:7 | 6&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;0 |
|:------:|:--:|:-----:|:--------:|:----:|:-------:|
| 010010 | vm |  vs2  | 00010010 |  vd  | 1010111 |
| func6  |    |       |          |      |  OP-V   |


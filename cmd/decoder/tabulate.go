//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package main

import (
	"fmt"
)

type Table struct {
	Columns []*Column
}

func (t *Table) AddColumn(col *Column) {
	t.Columns = append(t.Columns, col)
}

type Span struct {
	L  string
	M  string
	R  string
	H  string
	HL string
	HR string
}

func (span Span) Defined() bool {
	return len(span.L)+len(span.M)+len(span.R)+len(span.H) > 0
}

type Style struct {
	Pad string
	Hdr Span
	Top Span
	Val Span
	Btn Span
	Ftr Span
}

var styleUC = Style{
	Pad: " ",
	Hdr: Span{
		L: " ",
		M: " ",
	},
	Top: Span{
		L:  "\u250c",
		M:  "\u252c",
		R:  "\u2510",
		H:  "\u2500",
		HL: "\u2500",
		HR: "\u2500",
	},
	Val: Span{
		L: "\u2502",
		M: "\u2502",
		R: "\u2502",
	},
	Btn: Span{
		L:  "\u2514",
		M:  "\u2534",
		R:  "\u2518",
		H:  "\u2500",
		HL: "\u2500",
		HR: "\u2500",
	},
	Ftr: Span{
		L: " ",
		M: " ",
		R: "",
	},
}

var styleMarkdown = Style{
	Pad: "&nbsp;",

	Hdr: Span{
		L: "|",
		M: "|",
		R: "|",
	},
	Top: Span{
		L:  "|",
		M:  "|",
		R:  "|",
		H:  "-",
		HL: ":",
		HR: ":",
	},
	Val: Span{
		L: "|",
		M: "|",
		R: "|",
	},
	Ftr: Span{
		L: "|",
		M: "|",
		R: "|",
	},
}

func (t *Table) Print(style Style) {
	// Bit ranges.
	for i, col := range t.Columns {
		if i == 0 {
			fmt.Print(style.Hdr.L)
		} else {
			fmt.Print(style.Hdr.M)
		}
		fmt.Print(" ") // lpad

		if len(col.LSB) == 0 {
			col.center(col.MSB)
		} else {
			pad := col.Width() - (len(col.MSB) + len(col.LSB))

			fmt.Print(col.MSB)
			if pad == 1 {
				fmt.Print(":")
			} else {
				for range pad {
					fmt.Print(style.Pad)
				}
			}
			fmt.Print(col.LSB)
		}
		fmt.Print(" ") // rpad
	}
	fmt.Println(style.Hdr.R)

	// Top border.
	for i, col := range t.Columns {
		if i == 0 {
			fmt.Print(style.Top.L)
		} else {
			fmt.Print(style.Top.M)
		}
		fmt.Print(style.Top.HL)
		for range col.Width() {
			fmt.Print(style.Top.H)
		}
		fmt.Print(style.Top.HR)
	}
	fmt.Println(style.Top.R)

	// Values.
	for i, col := range t.Columns {
		if i == 0 {
			fmt.Print(style.Val.L)
		} else {
			fmt.Print(style.Val.M)
		}
		fmt.Print(" ")
		col.center(col.Value)
		fmt.Print(" ")
	}
	fmt.Println(style.Val.R)

	// Bottom border.
	if style.Btn.Defined() {
		for i, col := range t.Columns {
			if i == 0 {
				fmt.Print(style.Btn.L)
			} else {
				fmt.Print(style.Btn.M)
			}
			fmt.Print(style.Btn.HL)
			for range col.Width() {
				fmt.Print(style.Btn.H)
			}
			fmt.Print(style.Btn.HR)
		}
		fmt.Println(style.Btn.R)
	}

	// Description.
	for i, col := range t.Columns {
		if i == 0 {
			fmt.Print(style.Ftr.L)
		} else {
			fmt.Print(style.Ftr.M)
		}
		fmt.Print(" ")
		col.center(col.Desc)
		fmt.Print(" ") // rpad
	}
	fmt.Println(style.Ftr.R)
}

type Column struct {
	MSB   string
	LSB   string
	Value string
	Desc  string

	width int
}

func (col *Column) Width() int {
	if col.width == 0 {
		if len(col.LSB) > 0 {
			col.width = len(col.MSB) + 1 + len(col.LSB)
		} else {
			col.width = len(col.MSB)
		}

		if len(col.Value) > col.width {
			col.width = len(col.Value)
		}
		if len(col.Desc) > col.width {
			col.width = len(col.Desc)
		}
	}
	return col.width
}

func (col Column) center(val string) {
	pad := col.width - len(val)

	for range pad / 2 {
		fmt.Print(" ")
	}
	pad -= pad / 2

	fmt.Print(val)
	for range pad {
		fmt.Print(" ")
	}
}

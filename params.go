//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package riscv

import (
	"path/filepath"
)

// Params define the common RISC-V emulator parameters.
type Params struct {
	Verbose  bool
	Ktrace   bool
	CPUtrace bool
	CSR802   string
	Profile  bool
	Color    bool
	Cooked   bool
	FSRoot   string
}

// MakePath creates a absolute path for the pathname in params.FSRoot.
func (params Params) MakePath(pathname string) string {
	return filepath.Join(params.FSRoot, pathname)
}

// Copyright (C) 2025 T-Force I/O
// This file is part of TFcl
//
// TFcl is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// TFcl is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with TFcl. If not, see <https://www.gnu.org/licenses/>.

package exec

import (
	"bytes"
	"os"
	"os/exec"
)

type Options interface {
	Compile() ([]string, error)
}

// Execute a command and wait for it to finish.
// Passthrough will redirect the app stdin, stdout, and stderr to current process.
func Run(execuable string, opts Options, passthrough bool) (string, error) {
	args, err := opts.Compile()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(execuable, args...)
	if passthrough {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return "", cmd.Run()
	}

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err = cmd.Run()
	return buf.String(), err
}

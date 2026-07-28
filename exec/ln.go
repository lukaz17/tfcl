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
	"errors"
)

// LnOptions defines configurable options to execute `ln` command.
type LnOptions struct {
	Args            []string
	Backup          bool
	Force           bool
	LinkName        string
	NoDereference   bool
	NoTargetDir     bool
	Relative        bool
	Symbolic        bool
	TargetDirectory string
	Verbose         bool
}

// Compile the options into command arugments slice.
func (c *LnOptions) Compile() ([]string, error) {
	if c.TargetDirectory != "" && c.NoTargetDir {
		return nil, errors.New("ln: --target-directory and --no-target-directory are mutually exclusive")
	}

	args := []string{}

	if c.Backup {
		args = append(args, "-b")
	}
	if c.Force {
		args = append(args, "-f")
	}
	if c.NoDereference {
		args = append(args, "-n")
	}
	if c.Relative {
		args = append(args, "-r")
	}
	if c.Symbolic {
		args = append(args, "-s")
	}
	if c.NoTargetDir {
		args = append(args, "-T")
	}
	if c.Verbose {
		args = append(args, "-v")
	}
	if c.TargetDirectory != "" {
		args = append(args, "-t", c.TargetDirectory)
	}

	args = append(args, c.Args...)

	if c.TargetDirectory == "" && c.LinkName != "" {
		args = append(args, c.LinkName)
	}

	return args, nil
}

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

package engine

import (
	"path/filepath"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/tforceaio/tfcl/exec"
)

// LnModule handles execution of the ln command.
type LnModule struct {
	logger zerolog.Logger
}

// Return a new LnModule.
func NewLnModule(logger zerolog.Logger, cmdName string) *LnModule {
	return &LnModule{
		logger: logger.With().Str("module", "ln").Str("cmd", cmdName).Logger(),
	}
}

// Execute the ln command with the given source, target, and options.
func (m *LnModule) Execute(source, target string, symbolic, force bool) error {
	if err := ValidateString(source, "source"); err != nil {
		return err
	}
	if err := ValidateString(target, "target"); err != nil {
		return err
	}
	if err := ValidateFileExists(source); err != nil {
		return err
	}

	m.logger.Info().
		Bool("force", force).
		Str("source", source).
		Bool("symbolic", symbolic).
		Str("target", target).
		Msg("Creating link...")

	absSource, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return err
	}

	opts := &exec.LnOptions{
		Force:    force,
		Symbolic: symbolic,
		Args:     []string{absSource, absTarget},
	}

	_, err = exec.Run("ln", opts, true)
	if err != nil {
		return err
	}

	m.logger.Info().Msg("Created link successfully.")
	return nil
}

// Decorator to log error occurred when calling handlers.
func (m *LnModule) logError(err error) {
	logProgramError(m.logger, err)
}

// Define Cobra Command for LnModule.
func LnCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ln [flags] <source> <target>",
		Short: "Create links between files.",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			cfg := InitApp()
			flags := ParseLnFlags(cmd, nil)
			m := NewLnModule(cfg.Logger, "ln")
			m.logError(m.Execute(args[0], args[1], flags.Symbolic, flags.Force))
		},
	}

	cmd.Flags().BoolP("force", "f", false, "Remove existing destination files")
	cmd.Flags().BoolP("symbolic", "s", false, "Create symbolic link instead of hard link")

	return cmd
}

// LnFlags contains all flags used by LnModule.
type LnFlags struct {
	Force    bool
	Symbolic bool
}

// Extract all flags from a Cobra Command.
func ParseLnFlags(cmd *cobra.Command, args []string) *LnFlags {
	force, _ := cmd.Flags().GetBool("force")
	symbolic, _ := cmd.Flags().GetBool("symbolic")

	return &LnFlags{
		Force:    force,
		Symbolic: symbolic,
	}
}

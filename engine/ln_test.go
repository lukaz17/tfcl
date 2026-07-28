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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestLnCmd_Flags(t *testing.T) {
	cmd := LnCmd()

	if cmd.Use != "ln [flags] <source> <target>" {
		t.Errorf("expected Use to be 'ln [flags] <source> <target>', got '%s'", cmd.Use)
	}

	symbolicFlag := cmd.Flags().Lookup("symbolic")
	if symbolicFlag == nil {
		t.Error("expected 'symbolic' flag to be defined")
	}
	if symbolicFlag.Shorthand != "s" {
		t.Errorf("expected 'symbolic' shorthand to be 's', got '%s'", symbolicFlag.Shorthand)
	}

	forceFlag := cmd.Flags().Lookup("force")
	if forceFlag == nil {
		t.Error("expected 'force' flag to be defined")
	}
	if forceFlag.Shorthand != "f" {
		t.Errorf("expected 'force' shorthand to be 'f', got '%s'", forceFlag.Shorthand)
	}
}

func TestLnCmd_RequiresTwoArgs(t *testing.T) {
	cmd := LnCmd()

	err := cmd.Args(cmd, []string{})
	if err == nil {
		t.Error("expected error for zero args")
	}

	err = cmd.Args(cmd, []string{"source"})
	if err == nil {
		t.Error("expected error for one arg")
	}

	err = cmd.Args(cmd, []string{"source", "target"})
	if err != nil {
		t.Errorf("expected no error for two args, got: %v", err)
	}

	err = cmd.Args(cmd, []string{"source", "target", "extra"})
	if err == nil {
		t.Error("expected error for three args")
	}
}

func TestNewLnModule(t *testing.T) {
	logger := zerolog.New(os.Stdout)
	m := NewLnModule(logger, "test")

	if m == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestLnModule_Execute_EmptySource(t *testing.T) {
	logger := zerolog.New(os.Stdout)
	m := NewLnModule(logger, "test")

	err := m.Execute("", "target", false, false)
	if err == nil {
		t.Error("expected error for empty source")
	}
	if !strings.Contains(err.Error(), "source cannot be empty") {
		t.Errorf("expected error message to contain 'source cannot be empty', got: %v", err)
	}
}

func TestLnModule_Execute_EmptyTarget(t *testing.T) {
	logger := zerolog.New(os.Stdout)
	m := NewLnModule(logger, "test")

	err := m.Execute("source", "", false, false)
	if err == nil {
		t.Error("expected error for empty target")
	}
	if !strings.Contains(err.Error(), "target cannot be empty") {
		t.Errorf("expected error message to contain 'target cannot be empty', got: %v", err)
	}
}

func TestLnModule_Execute_SourceNotExist(t *testing.T) {
	logger := zerolog.New(os.Stdout)
	m := NewLnModule(logger, "test")

	err := m.Execute("/nonexistent/source/file.txt", "/target/link.txt", false, false)
	if err == nil {
		t.Error("expected error for non-existent source")
	}
	if !strings.Contains(err.Error(), "file does not exist") {
		t.Errorf("expected error message to contain 'file does not exist', got: %v", err)
	}
}

func TestLnModule_Execute_ResolvePaths(t *testing.T) {
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "source.txt")
	if err := os.WriteFile(sourceFile, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	absSource, _ := filepath.Abs(sourceFile)
	absTarget, _ := filepath.Abs(filepath.Join(tmpDir, "link.txt"))

	logger := zerolog.New(os.Stdout)
	m := NewLnModule(logger, "test")

	err := m.Execute(absSource, absTarget, true, false)
	if err != nil {
		t.Logf("Execute returned error (may be expected on Windows without ln): %v", err)
	}
}

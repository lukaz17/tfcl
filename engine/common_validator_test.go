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
	"testing"
)

func TestValidateString_Empty(t *testing.T) {
	err := ValidateString("", "test")
	if err == nil {
		t.Error("expected error for empty value")
	}
	if err.Error() != "test cannot be empty" {
		t.Errorf("expected error message 'test cannot be empty', got '%s'", err.Error())
	}
}

func TestValidateString_NotEmpty(t *testing.T) {
	err := ValidateString("value", "test")
	if err != nil {
		t.Errorf("expected no error for non-empty value, got: %v", err)
	}
}

func TestValidateFileExists_Exists(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	err := ValidateFileExists(tmpFile)
	if err != nil {
		t.Errorf("expected no error for existing file, got: %v", err)
	}
}

func TestValidateFileExists_NotExists(t *testing.T) {
	err := ValidateFileExists("/nonexistent/path/file.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

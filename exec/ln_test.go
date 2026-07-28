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
	"reflect"
	"testing"
)

func TestBuild_HardLink(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"src.txt"},
		LinkName: "link.txt",
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_SymbolicLink(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"src.txt"},
		LinkName: "link.txt",
		Symbolic: true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-s", "src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_Force(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"src.txt"},
		LinkName: "link.txt",
		Symbolic: true,
		Force:    true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-f", "-s", "src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_Relative(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"../src.txt"},
		LinkName: "link.txt",
		Relative: true,
		Symbolic: true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-r", "-s", "../src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_NoDereference(t *testing.T) {
	c := &LnOptions{
		Args:          []string{"src"},
		LinkName:      "link",
		NoDereference: true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-n", "src", "link"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_TargetDirectory(t *testing.T) {
	c := &LnOptions{
		Args:            []string{"a.txt", "b.txt"},
		TargetDirectory: "/tmp/links",
		Symbolic:        true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-s", "-t", "/tmp/links", "a.txt", "b.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_NoTargetDir(t *testing.T) {
	c := &LnOptions{
		Args:        []string{"src"},
		LinkName:    "link",
		NoTargetDir: true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-T", "src", "link"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_MutuallyExclusive_TargetDirAndNoTargetDir(t *testing.T) {
	c := &LnOptions{
		Args:            []string{"src"},
		LinkName:        "link",
		TargetDirectory: "/tmp/links",
		NoTargetDir:     true,
	}
	_, err := c.Compile()
	if err == nil {
		t.Error("expected error for mutually exclusive flags, got nil")
	}
}

func TestBuild_Backup(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"src.txt"},
		LinkName: "link.txt",
		Backup:   true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-b", "src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_Verbose(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"src.txt"},
		LinkName: "link.txt",
		Verbose:  true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-v", "src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_AllFlags(t *testing.T) {
	c := &LnOptions{
		Args:     []string{"src.txt"},
		LinkName: "link.txt",
		Symbolic: true,
		Force:    true,
		Backup:   true,
		Verbose:  true,
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-b", "-f", "-s", "-v", "src.txt", "link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_MultipleTargets(t *testing.T) {
	c := &LnOptions{
		Args:            []string{"a.txt", "b.txt", "c.txt"},
		TargetDirectory: "/dest",
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-t", "/dest", "a.txt", "b.txt", "c.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

func TestBuild_NoTargets(t *testing.T) {
	c := &LnOptions{
		LinkName: "link.txt",
	}
	got, err := c.Compile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// No targets, only link name
	want := []string{"link.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build() = %v, want %v", got, want)
	}
}

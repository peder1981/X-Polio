// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

//go:build windows

package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/UserExistsError/conpty"
)

// ptySession — see ptysession_posix_test.go for the shared doc comment.
type ptySession interface {
	Write(p []byte) (int, error)
	Read(p []byte) (int, error)
	Wait() error
	Close() error
}

type windowsPTYSession struct {
	cpty *conpty.ConPty
}

// startPTYSession attaches outPath to a real Windows ConPty (the same
// pseudo-console API a real terminal emulator uses) via UserExistsError/conpty
// — pure Go over golang.org/x/sys/windows syscalls, no cgo. commandLine is a
// single string (Win32 CreateProcess convention, not argv); outPath is quoted
// defensively since Go's t.TempDir() can contain spaces on some CI runners.
func startPTYSession(t *testing.T, outPath string, env []string, cols, rows int) ptySession {
	t.Helper()
	cpty, err := conpty.Start(
		fmt.Sprintf("%q", outPath),
		conpty.ConPtyDimensions(cols, rows),
		conpty.ConPtyEnv(env),
	)
	if err != nil {
		t.Fatalf("conpty.Start: %v", err)
	}
	return &windowsPTYSession{cpty: cpty}
}

func (s *windowsPTYSession) Write(p []byte) (int, error) { return s.cpty.Write(p) }
func (s *windowsPTYSession) Read(p []byte) (int, error)  { return s.cpty.Read(p) }

func (s *windowsPTYSession) Wait() error {
	code, err := s.cpty.Wait(context.Background())
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("processo saiu com código %d", code)
	}
	return nil
}

func (s *windowsPTYSession) Close() error { return s.cpty.Close() }

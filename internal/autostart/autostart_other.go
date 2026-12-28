//go:build !windows && !linux

package autostart

func On(Program) error { return ErrUnsupported }

func Off(string) error { return ErrUnsupported }

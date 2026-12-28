//go:build !windows && !linux

package main

func endWithThisProcess() (letGo func(), err error) { return func() {}, nil }

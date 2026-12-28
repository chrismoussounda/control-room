//go:build !windows && !linux

package load

import "errors"

func memoryRoom() (Room, error) { return Room{}, errors.ErrUnsupported }

func diskRoom(string) (Room, error) { return Room{}, errors.ErrUnsupported }

func processes() ([]process, error) { return nil, errors.ErrUnsupported }

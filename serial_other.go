//go:build !windows && !darwin

package main

import "errors"

func OpenSerial(name string, baud, stopBits int) (Port, error) {
	return nil, errors.New("seriële poorten alleen ondersteund op Windows in deze build")
}

func ListPorts() []string { return nil }

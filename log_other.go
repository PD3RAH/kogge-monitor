// KOGGE Monitor - luistert mee met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

//go:build !windows

package main

import "os"

// Buiten Windows staat het foutkanaal gewoon open; daar valt niets te vangen.
func vangFoutenOp(*os.File) {}

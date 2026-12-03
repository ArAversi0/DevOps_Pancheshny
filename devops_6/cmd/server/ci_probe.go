package main

import "os"

// CIProbe is temporary and is never called.
func CIProbe() {
	os.Chdir(".")
}

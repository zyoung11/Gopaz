//go:build !windows

package main

import "fmt"

// appendDML is unavailable outside Windows: DirectML is a Windows-only API.
func appendDML(so uintptr, opt SessionOptions) error {
	return fmt.Errorf("the DirectML provider is only available on Windows")
}

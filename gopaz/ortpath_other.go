//go:build !windows

package main

import "unsafe"

// ortPath returns the model path as an ORTCHAR_T pointer (UTF-8 on Unix).
func ortPath(s string) unsafe.Pointer {
	return unsafe.Pointer(cstr(s))
}

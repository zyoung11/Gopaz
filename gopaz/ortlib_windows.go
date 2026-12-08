//go:build windows

package main

import "syscall"

// libHandle is a loaded dynamic library handle.
type libHandle = *syscall.LazyDLL

// ortLibName is the file name of the ONNX Runtime shared library.
func ortLibName() string { return "onnxruntime.dll" }

// ortLibEnvVar is the environment variable used to find dependent libraries.
func ortLibEnvVar() string { return "PATH" }

// tensorRTLibNames lists the TensorRT runtime libraries to look for.
func tensorRTLibNames() []string { return []string{"nvinfer_10.dll", "nvinfer.dll"} }

// openLib loads a dynamic library.
func openLib(path string) (libHandle, error) {
	dll := syscall.NewLazyDLL(path)
	if err := dll.Load(); err != nil {
		return nil, err
	}
	return dll, nil
}

// sym resolves an exported symbol to its function address.
func sym(h libHandle, name string) (uintptr, error) {
	proc := h.NewProc(name)
	if err := proc.Find(); err != nil {
		return 0, err
	}
	return proc.Addr(), nil
}

// syscallN calls a function pointer with uintptr arguments.
func syscallN(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}

// newCallback wraps a Go function as a C callback.
func newCallback(fn func(a1, a2, a3, a4, a5, a6 uintptr) uintptr) uintptr {
	return syscall.NewCallback(fn)
}

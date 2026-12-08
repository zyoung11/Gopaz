//go:build !windows

package main

import "github.com/ebitengine/purego"

// libHandle is a loaded dynamic library handle.
type libHandle = uintptr

// ortLibName is the file name of the ONNX Runtime shared library.
func ortLibName() string { return "libonnxruntime.so" }

// ortLibEnvVar is the environment variable used to find dependent libraries.
func ortLibEnvVar() string { return "LD_LIBRARY_PATH" }

// tensorRTLibNames lists the TensorRT runtime libraries to look for.
func tensorRTLibNames() []string {
	return []string{"libnvinfer.so.10", "libnvinfer.so", "nvinfer_10.so", "nvinfer.so"}
}

// openLib loads a dynamic library.
func openLib(path string) (libHandle, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

// sym resolves an exported symbol to its function address.
func sym(h libHandle, name string) (uintptr, error) {
	return purego.Dlsym(h, name)
}

// syscallN calls a function pointer with uintptr arguments.
func syscallN(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := purego.SyscallN(fn, args...)
	return r
}

// newCallback wraps a Go function as a C callback.
func newCallback(fn func(a1, a2, a3, a4, a5, a6 uintptr) uintptr) uintptr {
	return purego.NewCallback(fn)
}

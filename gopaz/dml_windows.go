//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// appendDML appends the DirectML execution provider.
func appendDML(so uintptr, opt SessionOptions) error {
	if err := check(call(ortIdxDisableMemPattern, so), "DisableMemPattern"); err != nil {
		return err
	}
	if err := check(call(ortIdxSetSessionExecutionMode, so, 0), "SetSessionExecutionMode"); err != nil {
		return err
	}
	if ortDLL == nil {
		return fmt.Errorf("onnxruntime library is not initialized")
	}
	if dllPath != "" {
		dmlPath := filepath.Join(filepath.Dir(dllPath), "DirectML.dll")
		if _, err := os.Stat(dmlPath); err == nil {
			if _, err := openLib(dmlPath); err != nil {
				return fmt.Errorf("load DirectML: %w", err)
			}
		}
	}
	proc, err := sym(ortDLL, "OrtSessionOptionsAppendExecutionProvider_DML")
	if err != nil {
		return fmt.Errorf("AppendDML: %w", err)
	}
	st := syscallN(proc, so, uintptr(opt.DMLDeviceID))
	return check(st, "AppendDML")
}

//go:build linux

package main

import (
	"os"
	"testing"
	"unsafe"
)

// TestLinuxORT smoke-tests the purego loader against a real libonnxruntime.so
// via initORT, then loads and runs a tiny Add model to exercise the bindings.
func TestLinuxORT(t *testing.T) {
	p := os.Getenv("GOPAZ_ORT_SO")
	if p == "" {
		t.Skip("GOPAZ_ORT_SO not set")
	}
	t.Setenv("GOPAZ_ORT_DLL", p)
	if err := initORT(ProviderCPU); err != nil {
		t.Fatalf("initORT: %v", err)
	}
	env, err := NewEnv()
	if err != nil {
		t.Fatalf("NewEnv: %v", err)
	}
	defer env.Destroy()
	t.Log("onnxruntime initialized and environment created")

	model := os.Getenv("GOPAZ_ORT_MODEL")
	if model == "" {
		return
	}
	s, err := NewSession(env, model, SessionOptions{})
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer s.Destroy()
	inA := []float32{1, 2, 3}
	inB := []float32{10, 20, 30}
	ta, err := NewTensorRef([]int64{1, 3}, Float, unsafe.Pointer(&inA[0]), len(inA), inA)
	if err != nil {
		t.Fatalf("NewTensorRef A: %v", err)
	}
	defer ta.Destroy()
	tb, err := NewTensorRef([]int64{1, 3}, Float, unsafe.Pointer(&inB[0]), len(inB), inB)
	if err != nil {
		t.Fatalf("NewTensorRef B: %v", err)
	}
	defer tb.Destroy()
	out, err := s.Run([]string{"A", "B"}, []*Tensor{ta, tb}, []string{"C"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	defer out[0].Destroy()
	got := unsafe.Slice((*float32)(out[0].Data()), 3)
	want := []float32{11, 22, 33}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("output[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	t.Logf("Add model output: %v", got)
}

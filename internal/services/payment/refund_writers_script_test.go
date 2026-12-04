package payment

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRefundWritersScriptRejectsUnknownFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte("package bad\nfunc f(){ x.Refund(ctx, nil) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "../../../scripts/check-refund-writers.sh")
	cmd.Env = append(os.Environ(), "REFUND_WRITERS_ROOT="+dir)
	if err := cmd.Run(); err == nil {
		t.Fatal("script must reject an unexpected Payment refund call")
	}
}

func TestRefundWritersScriptCleanRootPasses(t *testing.T) {
	cmd := exec.Command("sh", "../../../scripts/check-refund-writers.sh")
	if err := cmd.Run(); err != nil {
		t.Fatalf("clean scan: %v", err)
	}
}

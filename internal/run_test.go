package internal

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRunLatestWithoutSDK(t *testing.T) {
	if os.Getenv("SMART_GO_DL_TEST_NO_SDK") == "1" {
		TryRunGo(context.Background(), "go")
		t.Fatal("go alias returned without an SDK")
	}

	// 别名命令会直接退出进程。用空目录隔离子进程的 PATH 和默认 SDK 目录。
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestRunLatestWithoutSDK$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SMART_GO_DL_TEST_NO_SDK=1",
		"PATH="+dir, "HOME="+dir, "USERPROFILE="+dir)
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 ||
		strings.Count(string(out), "no Go SDK found") != 1 ||
		!strings.Contains(string(out), "smart-go-dl install go1.25") {
		t.Fatalf("expected missing SDK diagnostic, got %v\n%s", err, out)
	}
}

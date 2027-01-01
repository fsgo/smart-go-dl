package internal

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/fsgo/cmdutil/gosdk"
)

var goCMDReg = regexp.MustCompile(`^go1\.\d+`)

// TryRunGo 尝试运行 go 命令，如 go env
func TryRunGo(ctx context.Context, name string) {
	name = strings.TrimRight(filepath.Base(name), exe())
	if name == "go" || name == "go.latest" {
		closeFile := TrySetLogFile("go")
		log.Println("TryRunGo：", name)
		defer closeFile()
		runLatest(ctx)
	}

	if goCMDReg.MatchString(name) {
		closeFile := TrySetLogFile("go")
		log.Println("TryRunGo：", name)
		defer closeFile()
		run(ctx, name)
	}
}

func runLatest(ctx context.Context) {
	sd := &gosdk.SDK{
		ExtDirs: []string{SDKRootDir()},
	}
	// List 按版本从高到低排序，未安装 SDK 时列表可能为空。
	bins := sd.List(ctx)
	if len(bins) == 0 {
		if output := log.Writer(); output != os.Stderr {
			log.SetOutput(io.MultiWriter(output, os.Stderr))
		}
		log.Fatalln("no Go SDK found; install one, for example: smart-go-dl install go1.25")
	}
	goBin := bins[0]
	log.Println("runLatest, goBin=", goBin)
	root := filepath.Dir(filepath.Dir(goBin))
	gosdk.RunGo(ctx, root)
}

func run(ctx context.Context, version string) {
	log.SetFlags(0)

	sd := &gosdk.SDK{
		ExtDirs: []string{SDKRootDir()},
	}

	goBin := sd.Find(ctx, version)
	if goBin == "" {
		log.Fatalln("not found", version)
	}

	if len(os.Args) == 2 && os.Args[1] == "download" {
		loadConfig()
		if err := installByArchive(version); err != nil {
			log.Fatalf("%s: install failed: %v", version, err)
		}
		os.Exit(0)
	}

	root := filepath.Dir(filepath.Dir(goBin))

	if _, err := os.Stat(filepath.Join(root, unpackedOkay)); err != nil {
		log.Fatalf("%s: not downloaded. Run '%s download' to install to %v", version, version, root)
	}

	gosdk.RunGo(ctx, root)
}

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	modeStruct = "struct"
	modeConst  = "const"
)

type config struct {
	mode     string
	file     string
	dir      string
	typeName string
	output   string
}

func parseConfig(args []string) (config, error) {
	var cfg config
	if wantsHelp(args) {
		printUsage(os.Stdout)
		return cfg, flag.ErrHelp
	}

	fs := flag.NewFlagSet("stringer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		printUsage(fs.Output())
	}
	fs.StringVar(&cfg.mode, "mode", modeStruct, "generation mode: struct or const")
	fs.StringVar(&cfg.file, "file", "", "Go source file; its package directory is parsed")
	fs.StringVar(&cfg.dir, "dir", "", "Go package directory to parse; defaults to the directory of -file or .")
	fs.StringVar(&cfg.typeName, "type", "", "target type; empty means all supported types in the package")
	fs.StringVar(&cfg.output, "output", "", "output file; default is <input>_string.go or stringer_string.go")

	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if cfg.mode != modeStruct && cfg.mode != modeConst {
		return cfg, fmt.Errorf("unsupported mode %q; use %q or %q", cfg.mode, modeStruct, modeConst)
	}
	if cfg.file == "" && cfg.dir == "" {
		cfg.dir = "."
	}
	return cfg, nil
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "-h", "--help", "-help", "help":
			return true
		}
	}
	return false
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "stringer - 为 Go struct 或 typed const 生成 String() 方法")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "用法:")
	fmt.Fprintln(w, "  stringer [参数]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "常用示例:")
	fmt.Fprintln(w, "  stringer -mode struct -file user.go")
	fmt.Fprintln(w, "  stringer -mode struct -file user.go -type User")
	fmt.Fprintln(w, "  stringer -mode const  -file status.go -type Status")
	fmt.Fprintln(w, "  stringer -dir ./model -mode struct -output model_string.go")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "参数:")
	fmt.Fprintln(w, "  -mode string")
	fmt.Fprintln(w, "        生成模式: struct 或 const，默认 struct")
	fmt.Fprintln(w, "  -file string")
	fmt.Fprintln(w, "        指定一个 Go 源文件；工具会解析该文件所在的整个 package")
	fmt.Fprintln(w, "  -dir string")
	fmt.Fprintln(w, "        指定 package 目录；当 -file 为空时默认 .")
	fmt.Fprintln(w, "  -type string")
	fmt.Fprintln(w, "        指定目标类型；为空时处理 package 中所有支持的类型")
	fmt.Fprintln(w, "  -output string")
	fmt.Fprintln(w, "        指定输出文件；默认是 <输入文件名>_string.go 或 stringer_string.go")
	fmt.Fprintln(w, "  -h, -help, --help")
	fmt.Fprintln(w, "        显示帮助信息")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "说明:")
	fmt.Fprintln(w, "  struct 模式会递归处理同 package 中被字段引用到的 struct。")
	fmt.Fprintln(w, "  const 模式会为 typed const 生成 switch 形式的 String() 方法。")
}

func (cfg config) packageDir() string {
	if cfg.dir != "" {
		return cfg.dir
	}
	if cfg.file != "" {
		dir := filepath.Dir(cfg.file)
		if dir != "" {
			return dir
		}
	}
	return "."
}

func defaultOutputName(cfg config) string {
	if cfg.file != "" {
		ext := filepath.Ext(cfg.file)
		base := strings.TrimSuffix(cfg.file, ext)
		return base + "_string.go"
	}

	name := "stringer_string.go"
	if cfg.typeName != "" {
		name = strings.ToLower(cfg.typeName) + "_string.go"
	}
	return filepath.Join(cfg.packageDir(), name)
}

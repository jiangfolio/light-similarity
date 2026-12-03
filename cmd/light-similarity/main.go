package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/lang"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "compare":
		cmdCompare(os.Args[2:])
	case "batch":
		cmdBatch(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `light-similarity CLI — 代码相似度检测

Usage:
  light-similarity compare <a> <b> [--lang <lang>] [--min-match N]
  light-similarity batch --dir <dir> [--lang <lang>] [--threshold F] [--top-k N]

`)
}

func cmdCompare(args []string) {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	langName := fs.String("lang", "", "language (or infer from extension)")
	minMatch := fs.Int("min-match", 12, "minimum match length M")
	flagArgs, files := splitArgs(args)
	if err := fs.Parse(flagArgs); err != nil {
		os.Exit(2)
	}
	files = append(files, fs.Args()...)
	if len(files) != 2 {
		fmt.Fprintln(os.Stderr, "compare needs exactly two files")
		os.Exit(2)
	}
	a, err := os.ReadFile(files[0])
	must(err)
	b, err := os.ReadFile(files[1])
	must(err)

	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: filepath.Base(files[0]), Files: []compare.FileInput{{Path: files[0], Content: a}}},
		{ID: filepath.Base(files[1]), Files: []compare.FileInput{{Path: files[1], Content: b}}},
	}, compare.EngineOptions{
		Language: *langName, MinMatch: *minMatch, Threshold: 0, TopK: 10,
		MaxConcurrent: 2, EnableLSH: false,
	})
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(res))
}

func cmdBatch(args []string) {
	fs := flag.NewFlagSet("batch", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dir := fs.String("dir", "", "directory of submissions (each subdir or each file)")
	langName := fs.String("lang", "", "language")
	threshold := fs.Float64("threshold", 0.3, "similarity threshold")
	topK := fs.Int("top-k", 100, "top K pairs")
	minMatch := fs.Int("min-match", 12, "minimum match length M")
	flagArgs, _ := splitArgs(args)
	if err := fs.Parse(flagArgs); err != nil {
		os.Exit(2)
	}
	if strings.TrimSpace(*dir) == "" {
		fmt.Fprintln(os.Stderr, "--dir required")
		os.Exit(2)
	}

	inputs, err := loadDir(*dir, *langName)
	must(err)
	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), inputs, compare.EngineOptions{
		Language: *langName, MinMatch: *minMatch, Threshold: *threshold, TopK: *topK,
		MaxConcurrent: 8, EnableLSH: true,
	})
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(res))
}

// loadDir 支持：子目录各为一份提交，或扁平单文件各为一份提交。
func loadDir(dir, language string) ([]compare.SubmissionInput, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var inputs []compare.SubmissionInput
	hasSubdir := false
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			hasSubdir = true
			break
		}
	}
	if hasSubdir {
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			sub := filepath.Join(dir, e.Name())
			files, err := collectFiles(sub, language)
			if err != nil {
				return nil, err
			}
			if len(files) == 0 {
				continue
			}
			inputs = append(inputs, compare.SubmissionInput{ID: e.Name(), Files: files})
		}
		return inputs, nil
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, compare.SubmissionInput{
			ID: e.Name(),
			Files: []compare.FileInput{{Path: p, Content: b}},
		})
	}
	return inputs, nil
}

func collectFiles(dir, language string) ([]compare.FileInput, error) {
	var out []compare.FileInput
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if language == "" {
			ext := strings.ToLower(filepath.Ext(path))
			switch ext {
			case ".java", ".py", ".go", ".c", ".h", ".cpp", ".cc", ".cxx", ".hpp", ".hh":
			default:
				return nil
			}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out = append(out, compare.FileInput{Path: path, Content: b})
		return nil
	})
	return out, err
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// splitArgs 允许「文件在前、flag 在后」混排：抽出 -x/--x 及其值，其余当位置参数。
func splitArgs(args []string) (flags, positionals []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			// 形如 --lang=java 已自带值；否则下一参数若非 flag 则视为值
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positionals = append(positionals, a)
	}
	return flags, positionals
}

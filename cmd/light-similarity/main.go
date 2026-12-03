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
	"github.com/jiangbyte/light-similarity/pkg/ingest"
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
  light-similarity compare <a> <b> [options]
  light-similarity batch --dir <dir>|--archive <path> [options]

Options (compare / batch):
  --lang --min-match --threshold --top-k
  --workers --tokenize-workers --ngram-size
  --enable-lsh --omit-matches
  --max-candidate-pairs --max-matches

`)
}

func cmdCompare(args []string) {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	p := registerCompareFlags(fs)
	// compare 默认：保留 matches、关 LSH、较小 top-k
	*p.topK = 10
	*p.enableLSH = false
	*p.omitMatches = false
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
	}, p.toEngineOpt(false))
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(res))
}

func cmdBatch(args []string) {
	fs := flag.NewFlagSet("batch", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dir := fs.String("dir", "", "directory of submissions")
	archive := fs.String("archive", "", "zip / tar.gz archive")
	p := registerCompareFlags(fs)
	// batch 默认：omit matches、开 LSH
	*p.enableLSH = true
	*p.omitMatches = true
	flagArgs, _ := splitArgs(args)
	if err := fs.Parse(flagArgs); err != nil {
		os.Exit(2)
	}
	if strings.TrimSpace(*dir) == "" && strings.TrimSpace(*archive) == "" {
		fmt.Fprintln(os.Stderr, "--dir or --archive required")
		os.Exit(2)
	}
	if strings.TrimSpace(*dir) != "" && strings.TrimSpace(*archive) != "" {
		fmt.Fprintln(os.Stderr, "--dir and --archive are mutually exclusive")
		os.Exit(2)
	}

	opt := ingest.Options{Language: *p.lang}
	var inputs []compare.SubmissionInput
	var err error
	if *archive != "" {
		data, rerr := os.ReadFile(*archive)
		must(rerr)
		format, ferr := ingest.DetectFormat(*archive)
		must(ferr)
		inputs, err = ingest.LoadArchiveBytes(data, format, opt)
	} else {
		inputs, err = ingest.LoadDir(*dir, opt)
	}
	must(err)

	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), inputs, p.toEngineOpt(true))
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(res))
}

type cliParams struct {
	lang              *string
	minMatch          *int
	threshold         *float64
	topK              *int
	workers           *int
	tokenizeWorkers   *int
	ngramSize         *int
	maxCandidatePairs *int
	maxMatches        *int
	enableLSH         *bool
	omitMatches       *bool
}

func registerCompareFlags(fs *flag.FlagSet) *cliParams {
	return &cliParams{
		lang:              fs.String("lang", "", "language"),
		minMatch:          fs.Int("min-match", 12, "minimum match length M"),
		threshold:         fs.Float64("threshold", 0.3, "similarity threshold"),
		topK:              fs.Int("top-k", 100, "top K pairs"),
		workers:           fs.Int("workers", 8, "GST worker concurrency"),
		tokenizeWorkers:   fs.Int("tokenize-workers", 0, "tokenize workers (0=reuse workers)"),
		ngramSize:         fs.Int("ngram-size", 5, "n-gram size"),
		maxCandidatePairs: fs.Int("max-candidate-pairs", 50000, "max candidate pairs before GST"),
		maxMatches:        fs.Int("max-matches", 0, "max match tiles (0=unlimited)"),
		enableLSH:         fs.Bool("enable-lsh", true, "enable MinHash LSH"),
		omitMatches:       fs.Bool("omit-matches", true, "omit match tiles in output"),
	}
}

func (p *cliParams) toEngineOpt(batch bool) compare.EngineOptions {
	tok := *p.tokenizeWorkers
	if tok <= 0 {
		tok = *p.workers
	}
	_ = batch
	return compare.EngineOptions{
		Language:          *p.lang,
		MinMatch:          *p.minMatch,
		Threshold:         *p.threshold,
		TopK:              *p.topK,
		MaxConcurrent:     *p.workers,
		TokenizeWorkers:   tok,
		NGramSize:         *p.ngramSize,
		EnableLSH:         *p.enableLSH,
		OmitMatches:       *p.omitMatches,
		MaxCandidatePairs: *p.maxCandidatePairs,
		MaxMatches:        *p.maxMatches,
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func splitArgs(args []string) (flags, positionals []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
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

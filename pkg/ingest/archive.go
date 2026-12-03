package ingest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"strings"

	"github.com/jiangbyte/light-similarity/pkg/compare"
)

// Format 压缩包格式。
type Format int

const (
	FormatAuto Format = iota
	FormatZip
	FormatTarGz
)

// DetectFormat 按文件名后缀判断格式。
func DetectFormat(filename string) (Format, error) {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return FormatZip, nil
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return FormatTarGz, nil
	default:
		return FormatAuto, fmt.Errorf("unsupported archive type: %s (want .zip / .tar.gz / .tgz)", filename)
	}
}

// LoadArchive 从 zip / tar.gz 字节流加载提交。
func LoadArchive(r io.ReaderAt, size int64, format Format, opt Options) ([]compare.SubmissionInput, error) {
	opt = opt.withDefaults()
	if size <= 0 {
		return nil, fmt.Errorf("empty archive")
	}
	if size > int64(opt.MaxArchiveBytes)*2 {
		// 压缩前体积粗上限，避免超大包
		return nil, fmt.Errorf("archive too large: %d bytes", size)
	}
	var files []fileEntry
	var err error
	switch format {
	case FormatZip:
		files, err = readZip(r, size, opt)
	case FormatTarGz:
		files, err = readTarGz(r, size, opt)
	default:
		return nil, fmt.Errorf("unknown archive format")
	}
	if err != nil {
		return nil, err
	}
	out, err := groupEntries(files, opt)
	if err != nil {
		return nil, err
	}
	if len(out) < 2 {
		return nil, fmt.Errorf("need at least 2 submissions, got %d", len(out))
	}
	return out, nil
}

// LoadArchiveBytes 便捷：整包读入内存。
func LoadArchiveBytes(data []byte, format Format, opt Options) ([]compare.SubmissionInput, error) {
	return LoadArchive(bytes.NewReader(data), int64(len(data)), format, opt)
}

func readZip(r io.ReaderAt, size int64, opt Options) ([]fileEntry, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("zip open: %w", err)
	}
	var files []fileEntry
	var total int
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		cleaned, err := cleanEntryPath(f.Name)
		if err != nil {
			continue
		}
		if !isSourceFile(cleaned, opt.Language) {
			continue
		}
		if len(files) >= opt.MaxEntries {
			return nil, fmt.Errorf("too many archive entries: max %d", opt.MaxEntries)
		}
		if f.UncompressedSize64 > uint64(opt.MaxSourceBytes) {
			return nil, fmt.Errorf("file too large in zip: %s", cleaned)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, int64(opt.MaxSourceBytes)+1))
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		if len(data) > opt.MaxSourceBytes {
			return nil, fmt.Errorf("file too large in zip: %s", cleaned)
		}
		total += len(data)
		if total > opt.MaxArchiveBytes {
			return nil, fmt.Errorf("uncompressed archive exceeds MaxArchiveBytes (%d)", opt.MaxArchiveBytes)
		}
		files = append(files, fileEntry{Path: cleaned, Content: data})
	}
	return files, nil
}

func readTarGz(r io.ReaderAt, size int64, opt Options) ([]fileEntry, error) {
	section := io.NewSectionReader(r, 0, size)
	gz, err := gzip.NewReader(section)
	if err != nil {
		return nil, fmt.Errorf("gzip open: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var files []fileEntry
	var total int
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("tar read: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		cleaned, err := cleanEntryPath(hdr.Name)
		if err != nil {
			continue
		}
		if !isSourceFile(cleaned, opt.Language) {
			continue
		}
		if len(files) >= opt.MaxEntries {
			return nil, fmt.Errorf("too many archive entries: max %d", opt.MaxEntries)
		}
		if hdr.Size > int64(opt.MaxSourceBytes) {
			return nil, fmt.Errorf("file too large in tar: %s", cleaned)
		}
		data, err := io.ReadAll(io.LimitReader(tr, int64(opt.MaxSourceBytes)+1))
		if err != nil {
			return nil, err
		}
		if len(data) > opt.MaxSourceBytes {
			return nil, fmt.Errorf("file too large in tar: %s", cleaned)
		}
		total += len(data)
		if total > opt.MaxArchiveBytes {
			return nil, fmt.Errorf("uncompressed archive exceeds MaxArchiveBytes (%d)", opt.MaxArchiveBytes)
		}
		files = append(files, fileEntry{Path: cleaned, Content: data})
	}
	return files, nil
}

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func main() {
	inputDir := flag.String("input", "input", "folder of PDFs to merge")
	outputDir := flag.String("output", "output", "folder for the merged PDF")
	flag.Parse()

	if err := run(*inputDir, *outputDir); err != nil {
		fmt.Fprintf(os.Stderr, "pdf-merger: %v\n", err)
		os.Exit(1)
	}
}

func run(inputDir, outputDir string) error {
	files, err := pdfsIn(inputDir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no PDF files in %s", inputDir)
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output folder: %w", err)
	}

	outPath := filepath.Join(outputDir, "merged.pdf")
	if err := api.MergeCreateFile(context.Background(), files, outPath, false, nil); err != nil {
		return fmt.Errorf("merge: %w", err)
	}

	for _, name := range files {
		if err := os.Remove(name); err != nil {
			return fmt.Errorf("merged file written, but could not delete %s: %w", name, err)
		}
	}

	fmt.Printf("merged %d files into %s\n", len(files), outPath)
	for i, name := range files {
		fmt.Printf("  %d. %s\n", i+1, filepath.Base(name))
	}
	return nil
}

func pdfsIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read input folder: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.EqualFold(filepath.Ext(name), ".pdf") {
			files = append(files, filepath.Join(dir, name))
		}
	}

	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(filepath.Base(files[i])) < strings.ToLower(filepath.Base(files[j]))
	})
	return files, nil
}

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
)

func walkAndProcess(dir string) error {
	skipDirsSlice := strings.Split(skipDirs, ",")
	assetsExtSlice := strings.Split(assetsExt, ",")

	if err := os.MkdirAll(outputFolder, 0755); err != nil {
		log.Err.Fatal("create output directory", err)
	}

	var mdFiles []string

	// create directories, copy assets, collect markdown files
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if slices.Contains(skipDirsSlice, d.Name()) || path == outputFolder {
				log.Info.Printf("skipped blacklisted directory %q", path)
				return filepath.SkipDir
			}

			dest := filepath.Join(outputFolder, path)
			if err := os.MkdirAll(dest, 0755); err != nil {
				return err
			}
			log.OK.Println("created directory", dest)
			return nil
		}

		ext := filepath.Ext(path)
		switch {
		case ext == ".md":
			mdFiles = append(mdFiles, path)
		case slices.Contains(assetsExtSlice, strings.TrimPrefix(ext, ".")):
			dest := filepath.Join(outputFolder, path)
			file.MustCopy(path, dest)
			log.OK.Printf("copied %q to %q", path, dest)
		default:
			log.Info.Printf("skipped %q as it doesn't seem to be a markdown file", path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	// every page needs the full tree, so build it before converting
	htmlPaths := make([]string, len(mdFiles))
	for i, path := range mdFiles {
		htmlPaths[i] = filepath.ToSlash(strings.TrimSuffix(path, ".md") + ".html")
	}
	tree := BuildTree(htmlPaths)

	// convert
	for i, path := range mdFiles {
		mdData, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		htmlData, err := convertMarkdownToHTML(Page{Tree: tree}, mdData)
		if err != nil {
			log.Err.Printf("convert %q to html: %v", path, err)
			continue
		}

		outputPath := filepath.Join(outputFolder, htmlPaths[i])
		if err := os.WriteFile(outputPath, htmlData, 0644); err != nil {
			log.Err.Printf("write %q: %v", outputPath, err)
			continue
		}
		log.OK.Println("created file", outputPath)
	}

	return nil
}

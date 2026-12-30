package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
)

func walkAndProcess(dir string) error {
	skipDirsSlice := strings.Split(skipDirs, ",")
	assetsExtSlice := strings.Split(assetsExt, ",")

	if err := os.MkdirAll(outputFolder, 0744); err != nil {
		log.Err.Fatal("create output directory", err)
	}

	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			// skip directory if contains in skipDirsSlice
			if slices.Contains(skipDirsSlice, d.Name()) {
				log.Info.Println("skip creating directory due to blacklisted name")
				return filepath.SkipDir
			}

			// create a directory inside our outputFolder with same directory name in target folder
			d := filepath.Join(outputFolder, path)
			if err := os.MkdirAll(d, 0744); err != nil { // rwx r-- r--
				return err
			}

			log.OK.Println("created directory", d)
			return nil
		}

		if !strings.HasSuffix(path, ".md") {

			if slices.Contains(assetsExtSlice, strings.Split(path, ".")[1]) {
				destPath := filepath.Join(outputFolder, path)
				file.MustCopy(path, destPath)
				log.OK.Printf("copied %q to %q", path, destPath)

				return nil
			}

			log.Info.Printf("skipped %q as it doesn't seem to be a markdown file", path)
			return nil
		}

		mdData := must.Eval(os.ReadFile(path))

		htmlData, err := convertMarkdownToHTML(mdData)
		if err != nil {
			log.Err.Printf("convert %q to html: %v", path, err)
			return nil
		}

		htmlPath := strings.TrimSuffix(path, ".md") + ".html"
		outputPath := filepath.Join(outputFolder, htmlPath)

		if err := os.WriteFile(outputPath, htmlData, 0644); err != nil {
			log.Err.Printf("write %q: %v", htmlData, outputPath)
			return nil
		}

		log.OK.Println("created file", outputPath)

		return nil
	})
}

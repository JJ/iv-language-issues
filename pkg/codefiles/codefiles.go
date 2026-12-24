// Package codefiles identifies programming source files within a directory tree
// using github.com/go-enry/go-enry/v2 and maps their git-blamed line ranges
// to issue references in commit messages.
package codefiles

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/go-enry/go-enry/v2"
)

const maxFileReadBytes = 16 * 1024 // 16 MiB cap when reading file contents for language detection.

// Find recursively walks dir and returns the paths of regular files that
// effectively contain programming source code, in lexical order.
//
// If dir is empty, Find defaults to the current working directory (".").
// Returned paths preserve dir as their prefix (for example, "pkg/foo.go" when
// dir is "." or "" and "/abs/pkg/foo.go" when dir is "/abs").
//
// Find skips non-regular files (such as symbolic links) and excludes files and
// directories classified by go-enry as dotfiles, vendor code, documentation,
// configuration, images, binary data, or generated code. Only files whose
// detected language has type enry.Programming are included.
//
// An error is returned if dir does not exist, is not a directory, or if
// walking or reading files fails.
func Find(dir string) ([]string, error) {
	if dir == "" {
		dir = "."
	}

	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", dir)
	}

	var codeFiles []string
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}

		slashPath := filepath.ToSlash(relPath)

		if d.IsDir() {
			if shouldSkipDir(slashPath) {
				return filepath.SkipDir
			}
			return nil
		}

		if !d.Type().IsRegular() || isNonCodePath(slashPath) {
			return nil
		}

		isCode, err := isCodeFile(path, slashPath)
		if err != nil {
			return err
		}
		if isCode {
			codeFiles = append(codeFiles, path)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return codeFiles, nil
}

func shouldSkipDir(slashPath string) bool {
	dirPath := slashPath + "/"
	return enry.IsDotFile(dirPath) || enry.IsVendor(dirPath) || enry.IsDocumentation(dirPath)
}

func isNonCodePath(slashPath string) bool {
	return enry.IsDotFile(slashPath) ||
		enry.IsVendor(slashPath) ||
		enry.IsDocumentation(slashPath) ||
		enry.IsConfiguration(slashPath) ||
		enry.IsImage(slashPath)
}

func isCodeFile(path, slashPath string) (bool, error) {
	content, err := readLimitedFile(path, maxFileReadBytes)
	if err != nil {
		return false, fmt.Errorf("read %q: %w", path, err)
	}

	if enry.IsBinary(content) || enry.IsGenerated(slashPath, content) {
		return false, nil
	}

	lang := enry.GetLanguage(filepath.Base(path), content)
	if lang == enry.OtherLanguage {
		return false, nil
	}

	return enry.GetLanguageType(lang) == enry.Programming, nil
}

func readLimitedFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return io.ReadAll(io.LimitReader(f, limit))
}

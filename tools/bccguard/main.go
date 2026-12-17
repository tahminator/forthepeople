package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

const (
	bccName   = "bcc"
	bccPrefix = bccName + ":"
)

var (
	skippedDirs = map[string]bool{
		".git":         true,
		"js":           true,
		"node_modules": true,
		"testdata":     true,
		"vendor":       true,
	}

	builderAllowed = []string{"internal/mail/mime/"}
)

func main() {
	root := "."

	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	violations, err := check(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	for _, violation := range violations {
		fmt.Println(violation)
	}

	if len(violations) > 0 {
		fmt.Fprintf(os.Stderr, "%d Bcc header violation(s) found\n", len(violations))
		os.Exit(1)
	}
}

func check(root string) ([]string, error) {
	var violations []string

	fileSet := token.NewFileSet()

	rootDir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = rootDir.Close()
	}()

	err = fs.WalkDir(rootDir.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if path != "." && skippedDirs[entry.Name()] {
				return fs.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		source, err := rootDir.ReadFile(path)
		if err != nil {
			return err
		}

		found, err := checkFile(fileSet, path, source)
		if err != nil {
			return err
		}

		violations = append(violations, found...)

		return nil
	})

	return violations, err
}

func checkFile(fileSet *token.FileSet, path string, source []byte) ([]string, error) {
	if under(path, builderAllowed) {
		return nil, nil
	}

	file, err := parser.ParseFile(fileSet, path, source, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	var found []string

	report := func(node ast.Node, message string) {
		found = append(found, fmt.Sprintf("%s: %s", fileSet.Position(node.Pos()), message))
	}

	ast.Inspect(file, func(node ast.Node) bool {
		lit, ok := node.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}

		value, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}

		lower := strings.ToLower(value)
		switch {
		case lower == bccName:
			report(lit, "only internal/mail/mime may name the Bcc header")
		case strings.Contains(lower, bccPrefix):
			report(lit, "only internal/mail/mime may write a Bcc header line")
		}

		return true
	})

	return found, nil
}

func under(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

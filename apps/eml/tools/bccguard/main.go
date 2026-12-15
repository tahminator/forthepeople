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
	file, err := parser.ParseFile(fileSet, path, source, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	if under(path, builderAllowed) {
		return nil, nil
	}

	var found []string

	report := func(node ast.Node, message string) {
		found = append(found, fmt.Sprintf("%s: %s", fileSet.Position(node.Pos()), message))
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			for _, arg := range node.Args {
				if value, ok := stringLiteral(arg); ok && strings.EqualFold(strings.TrimSpace(value), bccName) {
					report(arg, "only internal/mail/mime may name the Bcc header; pass Bcc as envelope recipients and build the message with mime.Build")
				}
			}
		case *ast.BasicLit:
			if value, ok := stringLiteral(node); ok && strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), bccPrefix) {
				report(node, "only internal/mail/mime may write a Bcc header line; build the message with mime.Build")
			}
		}

		return true
	})

	return found, nil
}

func stringLiteral(expr ast.Expr) (string, bool) {
	literal, ok := expr.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}

	value, err := strconv.Unquote(literal.Value)
	if err != nil {
		return "", false
	}

	return value, true
}

func under(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

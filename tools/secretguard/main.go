package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var skippedDirs = map[string]bool{
	".git":         true,
	"js":           true,
	"node_modules": true,
	"vendor":       true,
}

var (
	revealAllowed = []string{
		"internal/secret/",
		"apps/cal/internal/service/",
		"apps/cal/internal/calendar/",
		"apps/cal/internal/travel/",
		"apps/eml/internal/service/",
		"apps/eml/internal/mail/",
		"apps/eml/internal/cal/",
		"apps/eml/internal/parcel/",
		"apps/fin/internal/service/",
		"apps/sklcreds/internal/service/",
		"apps/sklcreds/internal/handler/",
		"apps/sklcreds/internal/mcpserver/",
		"apps/spot/internal/service/",
		"apps/spot/internal/spotify/",
		"apps/spot/internal/handler/",
		"apps/spot/cmd/desktop/internal/hosted/",
		"apps/spot/cmd/desktop/internal/keychain/",
		"apps/spot/cmd/desktop/internal/server/",
	}

	ciphertextAllowed = []string{
		"apps/cal/internal/domain/",
		"apps/cal/internal/repository/",
		"apps/cal/internal/service/",
		"apps/eml/internal/domain/",
		"apps/eml/internal/repository/",
		"apps/eml/internal/service/",
		"apps/fin/internal/domain/",
		"apps/fin/internal/repository/",
		"apps/fin/internal/service/",
		"apps/fin/cmd/sandbox-reset-login/",
		"apps/sklcreds/internal/domain/",
		"apps/sklcreds/internal/repository/",
		"apps/sklcreds/internal/service/",
		"apps/spot/internal/domain/",
		"apps/spot/internal/repository/",
		"apps/spot/internal/service/",
	}

	sensitiveNames = map[string]bool{
		"Password":     true,
		"RefreshToken": true,
		"AccessToken":  true,
		"SecretKey":    true,
		"Token":        true,
	}

	logMethods = map[string]bool{
		"Debug": true, "DebugContext": true,
		"Info": true, "InfoContext": true,
		"Warn": true, "WarnContext": true,
		"Error": true, "ErrorContext": true,
		"Log": true, "LogAttrs": true,
		"Print": true, "Printf": true, "Println": true,
		"Fatal": true, "Fatalf": true, "Fatalln": true,
		"Panic": true, "Panicf": true, "Panicln": true,
	}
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
		fmt.Fprintf(os.Stderr, "%d secret handling violation(s) found\n", len(violations))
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

	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if path != root && skippedDirs[entry.Name()] {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		source, err := rootDir.ReadFile(rel)
		if err != nil {
			return err
		}

		found, err := checkFile(fileSet, filepath.ToSlash(rel), source)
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

	var found []string

	report := func(node ast.Node, message string) {
		found = append(found, fmt.Sprintf("%s: %s", fileSet.Position(node.Pos()), message))
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			if isReveal(node) && !under(path, revealAllowed) {
				report(node, "only internal/service, internal/secret and provider packages may call Reveal on a secret; pass the secret.String along instead")
			}

			if isLogCall(node) {
				for _, arg := range node.Args {
					if name, ok := sensitiveIn(arg); ok {
						report(arg, fmt.Sprintf("never log %s", name))
					}
				}
			}
		case *ast.SelectorExpr:
			if strings.HasSuffix(node.Sel.Name, "Ciphertext") && !under(path, ciphertextAllowed) {
				report(node, fmt.Sprintf("%s is only for the service and repository layers; map DTOs explicitly without it", node.Sel.Name))
			}
		}

		return true
	})

	return found, nil
}

func isReveal(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)

	return ok && selector.Sel.Name == "Reveal" && len(call.Args) == 0
}

func isLogCall(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !logMethods[selector.Sel.Name] {
		return false
	}

	if pkg, ok := selector.X.(*ast.Ident); ok && (pkg.Name == "fmt" || pkg.Name == "errors" || pkg.Name == "t") {
		return false
	}

	return true
}

func sensitiveIn(expr ast.Expr) (string, bool) {
	var name string

	ast.Inspect(expr, func(node ast.Node) bool {
		if name != "" {
			return false
		}

		switch node := node.(type) {
		case *ast.CallExpr:
			if isReveal(node) {
				name = "a revealed secret"
			}
		case *ast.SelectorExpr:
			if sensitiveNames[node.Sel.Name] || strings.HasSuffix(node.Sel.Name, "Ciphertext") {
				name = node.Sel.Name
			}
		case *ast.Ident:
			lower := strings.ToLower(node.Name)
			if lower == "password" || lower == "token" || lower == "refreshtoken" || lower == "secretkey" {
				name = node.Name
			}
		}

		return name == ""
	})

	return name, name != ""
}

func under(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

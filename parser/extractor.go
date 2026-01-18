package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// MethodInfo holds information about a method
type MethodInfo struct {
	StructName string // The struct this method belongs to
	Signature  string // The method signature (name + params + returns)
}

// PackageCache caches parsed package information
type PackageCache struct {
	mu    sync.RWMutex
	cache map[string]*PackageInfo
}

// PackageInfo holds parsed package information
type PackageInfo struct {
	Dir     string                            // Package directory
	Methods map[string]map[string]*MethodInfo // Struct name -> Method name -> MethodInfo
}

// NewPackageCache creates a new package cache
func NewPackageCache() *PackageCache {
	return &PackageCache{
		cache: make(map[string]*PackageInfo),
	}
}

// goListOutput represents the JSON output from `go list -json`
type goListOutput struct {
	Dir string `json:"Dir"`
}

// GetPackageDir uses `go list` to get the directory of a package
func GetPackageDir(pkgPath string) (string, error) {
	cmd := exec.Command("go", "list", "-json", pkgPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("go list failed for %s: %s", pkgPath, string(exitErr.Stderr))
		}
		return "", fmt.Errorf("go list failed for %s: %w", pkgPath, err)
	}

	var result goListOutput
	if err := json.Unmarshal(output, &result); err != nil {
		return "", fmt.Errorf("failed to parse go list output: %w", err)
	}

	return result.Dir, nil
}

// LoadPackage loads and parses a package, extracting ALL methods from ALL structs
func (c *PackageCache) LoadPackage(pkgPath string) (*PackageInfo, error) {
	// Check cache first
	c.mu.RLock()
	if info, ok := c.cache[pkgPath]; ok {
		c.mu.RUnlock()
		return info, nil
	}
	c.mu.RUnlock()

	// Get package directory
	dir, err := GetPackageDir(pkgPath)
	if err != nil {
		return nil, err
	}

	// Parse the package
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi fs.FileInfo) bool {
		name := fi.Name()
		return !strings.HasSuffix(name, "_test.go")
	}, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse package %s: %w", pkgPath, err)
	}

	// Extract ALL methods from ALL structs
	// methods is: struct name -> method name -> MethodInfo
	methods := make(map[string]map[string]*MethodInfo)

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				funcDecl, ok := decl.(*ast.FuncDecl)
				if !ok || funcDecl.Recv == nil {
					continue
				}

				// Get receiver struct name
				structName := getReceiverStructName(funcDecl.Recv)
				if structName == "" {
					continue
				}

				methodName := funcDecl.Name.Name

				// Extract method signature
				sig, err := extractMethodSignature(fset, funcDecl)
				if err != nil {
					return nil, fmt.Errorf("failed to extract signature for %s.%s: %w",
						structName, methodName, err)
				}

				// Initialize map for this struct if needed
				if methods[structName] == nil {
					methods[structName] = make(map[string]*MethodInfo)
				}

				methods[structName][methodName] = &MethodInfo{
					StructName: structName,
					Signature:  sig,
				}
			}
		}
	}

	info := &PackageInfo{
		Dir:     dir,
		Methods: methods,
	}

	// Cache the result
	c.mu.Lock()
	c.cache[pkgPath] = info
	c.mu.Unlock()

	return info, nil
}

// getReceiverStructName extracts the struct name from a method receiver
func getReceiverStructName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}

	field := recv.List[0]
	return extractTypeName(field.Type)
}

// extractTypeName extracts the type name from an expression (handles *T and T)
func extractTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return extractTypeName(t.X)
	default:
		return ""
	}
}

// extractMethodSignature converts a FuncDecl to an interface method signature
func extractMethodSignature(fset *token.FileSet, funcDecl *ast.FuncDecl) (string, error) {
	var buf bytes.Buffer

	// Write method name
	buf.WriteString(funcDecl.Name.Name)

	// Write the function type (params and results)
	// We print the FuncType which gives us "func(...) ..." and then strip the "func" prefix
	var typeBuf bytes.Buffer
	if err := printer.Fprint(&typeBuf, fset, funcDecl.Type); err != nil {
		return "", err
	}

	// Remove "func" prefix from the signature
	sig := typeBuf.String()
	if strings.HasPrefix(sig, "func") {
		sig = sig[4:] // Remove "func"
	}

	buf.WriteString(sig)
	return buf.String(), nil
}

// ExtractMethods extracts the specified methods from a package
func (c *PackageCache) ExtractMethods(pkgPath string, structNames []string, methodNames []string) ([]string, error) {
	info, err := c.LoadPackage(pkgPath)
	if err != nil {
		return nil, err
	}

	// Build a set of struct names for quick lookup
	structSet := make(map[string]bool)
	for _, name := range structNames {
		structSet[name] = true
	}

	// Build available methods list for error messages
	var availableMethods []string
	for structName, methods := range info.Methods {
		if structSet[structName] {
			for methodName := range methods {
				availableMethods = append(availableMethods, fmt.Sprintf("%s.%s", structName, methodName))
			}
		}
	}

	var signatures []string
	for _, methodName := range methodNames {
		// Look for this method in all specified structs
		var foundMethod *MethodInfo
		var foundInStructs []string

		for _, structName := range structNames {
			if structMethods, ok := info.Methods[structName]; ok {
				if method, ok := structMethods[methodName]; ok {
					foundInStructs = append(foundInStructs, structName)
					foundMethod = method
				}
			}
		}

		// Check for ambiguous methods
		if len(foundInStructs) > 1 {
			return nil, fmt.Errorf("ambiguous method %s: found in multiple structs %v",
				methodName, foundInStructs)
		}

		if foundMethod == nil {
			return nil, fmt.Errorf("method %s not found in structs %v (available methods: %v)",
				methodName, structNames, availableMethods)
		}

		signatures = append(signatures, foundMethod.Signature)
	}

	return signatures, nil
}

// GetModulePath returns the module path from go.mod in the current directory or parent directories
func GetModulePath() (string, error) {
	cmd := exec.Command("go", "list", "-m")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get module path: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// ResolvePackagePath resolves a relative package path to a full import path
func ResolvePackagePath(relativePath string) (string, error) {
	modulePath, err := GetModulePath()
	if err != nil {
		return "", err
	}
	return filepath.Join(modulePath, relativePath), nil
}

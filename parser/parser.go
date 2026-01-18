package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// InterfaceDirective represents a parsed piccolo directive for an interface
type InterfaceDirective struct {
	FilePath      string            // Path to the file containing the interface
	InterfaceName string            // Name of the interface
	PackagePath   string            // Package path from // piccolo: package <path>
	StructNames   []string          // Struct names from // piccolo: struct A, B, C
	MethodNames   []string          // Method names from // piccolo: method X, Y, Z
	ImportAliases map[string]string // Import aliases from // piccolo: import-alias <pkg> <alias>
	HasMarkers    bool              // Whether // piccolo:start and // piccolo:end markers exist
	StartPos      int               // Byte position of interface body start (after '{')
	EndPos        int               // Byte position of interface body end (before '}')
	MarkerStart   int               // Byte position after // piccolo:start line (if markers exist)
	MarkerEnd     int               // Byte position before // piccolo:end line (if markers exist)
}

var (
	packageRegex     = regexp.MustCompile(`^//\s*piccolo:\s*package\s+(.+)$`)
	structRegex      = regexp.MustCompile(`^//\s*piccolo:\s*struct\s+(.+)$`)
	methodRegex      = regexp.MustCompile(`^//\s*piccolo:\s*method\s+(.+)$`)
	importAliasRegex = regexp.MustCompile(`^//\s*piccolo:\s*import-alias\s+(\S+)\s+(\S+)$`)
	startMarker      = regexp.MustCompile(`^\s*//\s*piccolo:start\s*$`)
	endMarker        = regexp.MustCompile(`^\s*//\s*piccolo:end\s*$`)
)

// ParseFile parses a Go file and returns all interface directives found
func ParseFile(filePath string) ([]*InterfaceDirective, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	// Read file content for marker detection
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var directives []*InterfaceDirective

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			interfaceType, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}

			// Check for piccolo comments above the type declaration
			directive := parseCommentGroup(genDecl.Doc, filePath)
			if directive == nil {
				continue
			}

			directive.InterfaceName = typeSpec.Name.Name

			// Get interface body positions
			directive.StartPos = fset.Position(interfaceType.Methods.Opening).Offset + 1
			directive.EndPos = fset.Position(interfaceType.Methods.Closing).Offset

			// Check for markers within the interface body
			bodyContent := string(content[directive.StartPos:directive.EndPos])
			directive.HasMarkers, directive.MarkerStart, directive.MarkerEnd = findMarkers(bodyContent, directive.StartPos)

			directives = append(directives, directive)
		}
	}

	return directives, nil
}

// parseCommentGroup extracts piccolo directives from a comment group
func parseCommentGroup(doc *ast.CommentGroup, filePath string) *InterfaceDirective {
	if doc == nil {
		return nil
	}

	var packagePath string
	var structNames []string
	var methodNames []string
	importAliases := make(map[string]string)

	for _, comment := range doc.List {
		text := comment.Text

		// Check for package directive
		if matches := packageRegex.FindStringSubmatch(text); matches != nil {
			packagePath = strings.TrimSpace(matches[1])
			continue
		}

		// Check for struct directive
		if matches := structRegex.FindStringSubmatch(text); matches != nil {
			names := parseCommaSeparated(matches[1])
			structNames = append(structNames, names...)
			continue
		}

		// Check for method directive
		if matches := methodRegex.FindStringSubmatch(text); matches != nil {
			names := parseCommaSeparated(matches[1])
			methodNames = append(methodNames, names...)
			continue
		}

		// Check for import-alias directive
		// Format: // piccolo: import-alias <original> <alias>
		if matches := importAliasRegex.FindStringSubmatch(text); matches != nil {
			original := strings.TrimSpace(matches[1])
			alias := strings.TrimSpace(matches[2])
			importAliases[original] = alias
			continue
		}
	}

	// Only return a directive if we have the required fields
	if packagePath == "" || len(structNames) == 0 || len(methodNames) == 0 {
		return nil
	}

	return &InterfaceDirective{
		FilePath:      filePath,
		PackagePath:   packagePath,
		StructNames:   structNames,
		MethodNames:   methodNames,
		ImportAliases: importAliases,
	}
}

// parseCommaSeparated splits a comma-separated string and trims whitespace
func parseCommaSeparated(s string) []string {
	parts := strings.Split(s, ",")
	var result []string
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// findMarkers looks for piccolo:start and piccolo:end markers in the interface body
// Returns whether markers exist and their positions relative to file start
func findMarkers(body string, baseOffset int) (hasMarkers bool, startPos, endPos int) {
	lines := strings.Split(body, "\n")
	var startLine, endLine int = -1, -1
	var startLineEnd, endLineStart int

	currentOffset := 0
	for i, line := range lines {
		lineStart := currentOffset
		lineEnd := currentOffset + len(line)

		if startMarker.MatchString(line) {
			startLine = i
			startLineEnd = lineEnd + 1 // +1 for newline
		}
		if endMarker.MatchString(line) {
			endLine = i
			endLineStart = lineStart
		}

		currentOffset = lineEnd + 1 // +1 for newline
	}

	if startLine != -1 && endLine != -1 && startLine < endLine {
		return true, baseOffset + startLineEnd, baseOffset + endLineStart
	}

	return false, 0, 0
}

// ScanDirectory recursively scans a directory for Go files with piccolo directives
func ScanDirectory(root string) ([]string, error) {
	var files []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden directories and vendor
		if info.IsDir() {
			name := info.Name()
			if strings.HasPrefix(name, ".") || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		// Only process Go files
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// QuickScanForDirectives does a fast text-based scan to check if a file might contain piccolo directives
func QuickScanForDirectives(filePath string) (bool, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, err
	}

	return strings.Contains(string(content), "piccolo: package"), nil
}

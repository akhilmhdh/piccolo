package generator

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/akhilmhdh/piccolo/parser"
)

// Generator handles the generation and injection of interface methods
type Generator struct {
	cache *parser.PackageCache
}

// New creates a new Generator
func New() *Generator {
	return &Generator{
		cache: parser.NewPackageCache(),
	}
}

// NewWithCache creates a new Generator with a shared cache
func NewWithCache(cache *parser.PackageCache) *Generator {
	return &Generator{
		cache: cache,
	}
}

// Process processes a single interface directive
func (g *Generator) Process(directive *parser.InterfaceDirective) error {
	// Resolve the package path
	fullPkgPath, err := parser.ResolvePackagePath(directive.PackagePath)
	if err != nil {
		return fmt.Errorf("failed to resolve package path %s: %w", directive.PackagePath, err)
	}

	// Extract method signatures
	signatures, err := g.cache.ExtractMethods(fullPkgPath, directive.StructNames, directive.MethodNames)
	if err != nil {
		return fmt.Errorf("failed to extract methods for interface %s: %w",
			directive.InterfaceName, err)
	}

	// Apply import aliases to signatures
	if len(directive.ImportAliases) > 0 {
		signatures = applyImportAliases(signatures, directive.ImportAliases)
	}

	// Generate the method block
	methodBlock := formatMethodBlock(signatures, directive.HasMarkers)

	// Read the file
	content, err := os.ReadFile(directive.FilePath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", directive.FilePath, err)
	}

	// Inject the methods
	var newContent string
	if directive.HasMarkers {
		newContent = injectBetweenMarkers(string(content), methodBlock, directive.MarkerStart, directive.MarkerEnd)
	} else {
		newContent = injectIntoInterface(string(content), methodBlock, directive.StartPos, directive.EndPos)
	}

	// Write back to file
	if err := os.WriteFile(directive.FilePath, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", directive.FilePath, err)
	}

	return nil
}

// applyImportAliases replaces package prefixes in signatures with their aliases
// For example, if aliases = {"types": "footypes"}, then "types.User" becomes "footypes.User"
func applyImportAliases(signatures []string, aliases map[string]string) []string {
	result := make([]string, len(signatures))
	for i, sig := range signatures {
		modified := sig
		for original, alias := range aliases {
			// Replace "original." with "alias." (package prefix replacement)
			modified = strings.ReplaceAll(modified, original+".", alias+".")
		}
		result[i] = modified
	}
	return result
}

// formatMethodBlock formats method signatures as an interface method block
func formatMethodBlock(signatures []string, hasMarkers bool) string {
	if len(signatures) == 0 {
		return ""
	}

	var builder strings.Builder
	indent := "\t"

	for i, sig := range signatures {
		builder.WriteString(indent)
		builder.WriteString(sig)
		if i < len(signatures)-1 || hasMarkers {
			builder.WriteString("\n")
		}
	}

	return builder.String()
}

// injectBetweenMarkers replaces content between piccolo:start and piccolo:end markers
func injectBetweenMarkers(content, methodBlock string, startPos, endPos int) string {
	before := content[:startPos]
	after := content[endPos:]

	return before + methodBlock + after
}

// injectIntoInterface replaces the entire interface body
func injectIntoInterface(content, methodBlock string, startPos, endPos int) string {
	before := content[:startPos]
	after := content[endPos:]

	// Add newline before methods if there's content
	if methodBlock != "" {
		methodBlock = "\n" + methodBlock + "\n"
	} else {
		methodBlock = "\n"
	}

	return before + methodBlock + after
}

// ProcessAll processes multiple directives
func (g *Generator) ProcessAll(directives []*parser.InterfaceDirective) []error {
	var errors []error

	for _, directive := range directives {
		if err := g.Process(directive); err != nil {
			errors = append(errors, err)
		}
	}

	return errors
}

// Result represents the result of processing a file
type Result struct {
	FilePath      string
	InterfaceName string
	Error         error
}

// ProcessDirective processes a single directive and returns a Result
func (g *Generator) ProcessDirective(directive *parser.InterfaceDirective) Result {
	err := g.Process(directive)
	return Result{
		FilePath:      directive.FilePath,
		InterfaceName: directive.InterfaceName,
		Error:         err,
	}
}

// ProcessFile processes all directives in a single file
// Directives are processed in reverse position order to avoid position shifting issues
func (g *Generator) ProcessFile(directives []*parser.InterfaceDirective) []Result {
	if len(directives) == 0 {
		return nil
	}

	// Sort directives by StartPos in descending order (process from bottom to top)
	sorted := make([]*parser.InterfaceDirective, len(directives))
	copy(sorted, directives)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].StartPos > sorted[j].StartPos
	})

	var results []Result
	for _, directive := range sorted {
		result := g.ProcessDirective(directive)
		results = append(results, result)
	}

	return results
}

// GroupByFile groups directives by their file path
func GroupByFile(directives []*parser.InterfaceDirective) map[string][]*parser.InterfaceDirective {
	groups := make(map[string][]*parser.InterfaceDirective)
	for _, d := range directives {
		groups[d.FilePath] = append(groups[d.FilePath], d)
	}
	return groups
}

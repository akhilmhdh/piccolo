package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/akhilmhdh/piccolo/generator"
	"github.com/akhilmhdh/piccolo/parser"
	"golang.org/x/sync/errgroup"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "gen":
		if err := runGen(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: piccolo <command>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  gen     Generate interface methods from struct methods")
	fmt.Println("  help    Show this help message")
	fmt.Println()
	fmt.Println("Example:")
	fmt.Println("  go tool piccolo gen")
}

func runGen() error {
	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	// Phase 1: Scan for Go files
	fmt.Println("Scanning for Go files...")
	files, err := parser.ScanDirectory(cwd)
	if err != nil {
		return fmt.Errorf("failed to scan directory: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("No Go files found.")
		return nil
	}

	// Phase 2: Find files with piccolo directives in parallel
	fmt.Printf("Checking %d files for piccolo directives...\n", len(files))

	type fileResult struct {
		path       string
		hasDirective bool
	}

	numWorkers := runtime.NumCPU()
	fileChan := make(chan string, len(files))
	resultChan := make(chan fileResult, len(files))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range fileChan {
				hasDirective, err := parser.QuickScanForDirectives(path)
				if err != nil {
					continue // Skip files that can't be read
				}
				resultChan <- fileResult{path: path, hasDirective: hasDirective}
			}
		}()
	}

	// Send files to workers
	for _, f := range files {
		fileChan <- f
	}
	close(fileChan)

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect files with directives
	var candidateFiles []string
	for result := range resultChan {
		if result.hasDirective {
			candidateFiles = append(candidateFiles, result.path)
		}
	}

	if len(candidateFiles) == 0 {
		fmt.Println("No piccolo directives found.")
		return nil
	}

	fmt.Printf("Found %d files with piccolo directives.\n", len(candidateFiles))

	// Phase 3: Parse files and collect directives
	var allDirectives []*parser.InterfaceDirective
	var parseErrors []error
	var directivesMu sync.Mutex

	g := new(errgroup.Group)
	g.SetLimit(numWorkers)

	for _, file := range candidateFiles {
		file := file // capture loop variable
		g.Go(func() error {
			directives, err := parser.ParseFile(file)
			if err != nil {
				directivesMu.Lock()
				parseErrors = append(parseErrors, fmt.Errorf("%s: %w", file, err))
				directivesMu.Unlock()
				return nil // Continue processing other files
			}

			directivesMu.Lock()
			allDirectives = append(allDirectives, directives...)
			directivesMu.Unlock()
			return nil
		})
	}

	g.Wait()

	if len(allDirectives) == 0 {
		if len(parseErrors) > 0 {
			fmt.Println("Errors occurred while parsing:")
			for _, err := range parseErrors {
				fmt.Fprintf(os.Stderr, "  %v\n", err)
			}
			return fmt.Errorf("failed to parse files")
		}
		fmt.Println("No interfaces with piccolo directives found.")
		return nil
	}

	fmt.Printf("Found %d interfaces to process.\n", len(allDirectives))

	// Phase 4: Process directives (extract methods and inject)
	// Group directives by file to handle multiple interfaces in the same file correctly
	cache := parser.NewPackageCache()
	gen := generator.NewWithCache(cache)

	fileGroups := generator.GroupByFile(allDirectives)

	var results []generator.Result
	var resultsMu sync.Mutex

	g2 := new(errgroup.Group)
	g2.SetLimit(numWorkers)

	for _, directives := range fileGroups {
		directives := directives // capture loop variable
		g2.Go(func() error {
			// Process all directives in this file sequentially (in reverse position order)
			fileResults := gen.ProcessFile(directives)
			resultsMu.Lock()
			results = append(results, fileResults...)
			resultsMu.Unlock()
			return nil
		})
	}

	g2.Wait()

	// Report results
	var successCount, errorCount int
	for _, result := range results {
		if result.Error != nil {
			errorCount++
			fmt.Fprintf(os.Stderr, "Error processing %s.%s: %v\n",
				result.FilePath, result.InterfaceName, result.Error)
		} else {
			successCount++
			fmt.Printf("✓ Updated %s: %s\n", result.FilePath, result.InterfaceName)
		}
	}

	fmt.Printf("\nProcessed %d interfaces: %d succeeded, %d failed\n",
		len(results), successCount, errorCount)

	if errorCount > 0 {
		return fmt.Errorf("%d interfaces failed to process", errorCount)
	}

	return nil
}

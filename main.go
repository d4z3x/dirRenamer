package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
)

func main() {
	// Parse command line flags
	config := DefaultConfig()
	flag.BoolVar(&config.DryRun, "dryrun", true, "Display results only without making changes")
	flag.BoolVar(&config.Verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&config.SkipConfirm, "yes", false, "Skip confirmation prompt in dry-run mode")
	flag.StringVar(&config.TargetDirectory, "dir", ".", "Target directory to process")
	flag.Parse()

	// Setup logging
	if !config.Verbose {
		log.SetFlags(0) // Remove timestamp from logs for cleaner output
	}

	log.Println("===+ Movie Directory Renamer +===")
	log.Println()

	// Validate configuration
	if err := config.ValidateConfig(); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Initialize API client
	apiClient, err := NewOmdbClient()
	if err != nil {
		log.Fatalf("Failed to initialize OMDB client: %v", err)
		log.Println("Please set OMNIAPIKEY environment variable with your API key from http://www.omdbapi.com")
		os.Exit(1)
	}

	// Display mode information
	if config.DryRun {
		log.Println("=== DRY RUN MODE ===")
		log.Println("No actual changes will be made to directories")
		log.Println("Use -dryrun=false to perform actual renames")
		log.Println()

		if !config.SkipConfirm {
			log.Print("Press Enter to continue...")
			reader := bufio.NewReader(os.Stdin)
			reader.ReadString('\n')
		}
	} else {
		log.Println("=== LIVE MODE ===")
		log.Println("WARNING: Directories will be renamed!")
		log.Println()
	}

	// Read directories
	entries, err := os.ReadDir(config.TargetDirectory)
	if err != nil {
		log.Fatalf("Failed to read directory: %v", err)
	}

	// Process each directory
	processed := 0
	renamed := 0
	skipped := 0
	errors := 0

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dirName := entry.Name()

		// Skip ignored directories
		if config.ShouldIgnore(dirName) {
			if config.Verbose {
				log.Printf("Skipping (ignored prefix): %s", dirName)
			}
			skipped++
			continue
		}

		processed++

		// Check if directory already has the correct format
		if isAlreadyFormatted(dirName) {
			if config.Verbose {
				log.Printf("Skipping (already formatted): %s", dirName)
			}
			skipped++
			continue
		}

		log.Println("---")
		log.Printf("Processing: %s", dirName)

		// Clean and lookup movie name
		newName, err := CleanupMovieName(dirName, apiClient)
		if err != nil {
			log.Printf("  Error: %v", err)
			errors++
			continue
		}

		// Check if name would change
		if dirName == newName {
			if config.Verbose {
				log.Printf("  No change needed")
			}
			skipped++
			continue
		}

		log.Printf("  Rename to: %s", newName)

		// Perform rename if not in dry-run mode
		if !config.DryRun {
			oldPath := fmt.Sprintf("%s/%s", config.TargetDirectory, dirName)
			newPath := fmt.Sprintf("%s/%s", config.TargetDirectory, newName)

			// Check if target already exists
			if _, err := os.Stat(newPath); err == nil {
				log.Printf("  Error: Target directory already exists: %s", newName)
				errors++
				continue
			}

			if err := os.Rename(oldPath, newPath); err != nil {
				log.Printf("  Error renaming: %v", err)
				errors++
				continue
			}

			log.Printf("  ✓ Renamed successfully")
			renamed++
		} else {
			renamed++
		}
	}

	// Print summary
	log.Println()
	log.Println("=== Summary ===")
	log.Printf("Directories processed: %d", processed)
	log.Printf("Renamed: %d", renamed)
	log.Printf("Skipped: %d", skipped)
	log.Printf("Errors: %d", errors)

	if config.DryRun && renamed > 0 {
		log.Println()
		log.Println("To perform actual renames, run with -dryrun=false")
	}
}

// isAlreadyFormatted checks if a directory name is already in the correct format
// Expected format: "Movie Title (YYYY)" or "Movie Title"
func isAlreadyFormatted(name string) bool {
	// Check for format: "Movie Title (YYYY)"
	pattern := regexp.MustCompile(`^[A-Z][^(]*\s*\((\d{4})\)$`)
	return pattern.MatchString(name)
}

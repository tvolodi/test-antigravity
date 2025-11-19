package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Simple validator to check if Specs and Tests link to valid Requirements.

func main() {
	fmt.Println("Starting Documentation Validation...")

	reqIDs, err := getIDs("docs/requirements", "id: (REQ-\\d+)")
	if err != nil {
		fmt.Printf("Error reading requirements: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Found %d Requirements.\n", len(reqIDs))

	specIDs, err := getIDs("docs/specs", "id: (SPEC-\\d+)")
	if err != nil {
		fmt.Printf("Error reading specs: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Found %d Specs.\n", len(specIDs))

	// Validate Specs link to Reqs
	err = validateLinks("docs/specs", "linked_reqs: \\[(.*)\\]", reqIDs)
	if err != nil {
		fmt.Printf("Spec Validation Failed: %v\n", err)
		os.Exit(1)
	}

	// Validate Tests link to Reqs or Specs
	// For simplicity, just checking Reqs for now as per template
	err = validateLinks("docs/tests", "linked_reqs: \\[(.*)\\]", reqIDs)
	if err != nil {
		fmt.Printf("Test Validation Failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Validation Successful! All artifacts are properly linked.")
}

func getIDs(dir string, pattern string) (map[string]bool, error) {
	ids := make(map[string]bool)
	re := regexp.MustCompile(pattern)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".md") {
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				matches := re.FindStringSubmatch(scanner.Text())
				if len(matches) > 1 {
					ids[matches[1]] = true
					break // Assume one ID per file
				}
			}
		}
		return nil
	})
	return ids, err
}

func validateLinks(dir string, pattern string, validIDs map[string]bool) error {
	re := regexp.MustCompile(pattern)

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".md") {
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				matches := re.FindStringSubmatch(scanner.Text())
				if len(matches) > 1 {
					links := strings.Split(matches[1], ",")
					for _, link := range links {
						link = strings.TrimSpace(link)
						if link == "" {
							continue
						}
						if !validIDs[link] {
							return fmt.Errorf("File %s links to invalid ID: %s", path, link)
						}
					}
				}
			}
		}
		return nil
	})
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

// Search phrase regex (case insensitive)
var searchRegex = regexp.MustCompile(`(?i)hello world`)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <directory>")
		return
	}
	dir := os.Args[1]

	files := make(chan string)
	results := make(chan string)
	var wg sync.WaitGroup

	// Start worker goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go searchWorker(files, results, &wg)
	}

	// Walk the directory and send files to be searched
	go func() {
		filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error accessing %s: %v\n", path, err)
				return nil
			}
			if !info.IsDir() {
				files <- path
			}
			return nil
		})
		close(files)
	}()

	// Collect results asynchronously
	go func() {
		wg.Wait()
		close(results)
	}()

	// Print matched files
	for result := range results {
		fmt.Println(result)
	}
}

func searchWorker(files <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for file := range files {
		if containsMatch(file) {
			results <- file
		}
	}
}

func containsMatch(filePath string) bool {
	f, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file %s: %v\n", filePath, err)
		return false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// Increase buffer size
	const maxBufferSize = 1024 * 1024 // 1MB
	buf := make([]byte, maxBufferSize)
	scanner.Buffer(buf, maxBufferSize)

	for scanner.Scan() {
		if searchRegex.MatchString(scanner.Text()) {
			return true
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", filePath, err)
	}

	return false
}

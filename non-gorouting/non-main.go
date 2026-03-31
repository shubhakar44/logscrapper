package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	//"sync"
)

func processFiles(path string, substring string) int {
	file, err := os.Open(path)
	counter := 0
	if err != nil {
		fmt.Printf("Error occured while %s", path)
		return 0
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 {
			if strings.Contains(line, substring) {
				counter += 1
			}
		}
	}
	return counter
}

func main() {
	//var wg sync.WaitGroup
	pattern := flag.String("pattern", "Error", "Pattern to scrape in the logs")
	directoryPath := flag.String("path", "./logs", "path of the log directory to be scraped")
	flag.Parse()
	timeStart := time.Now()

	rootDir := *directoryPath
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("Failed to read %s", path)
			return err
		}
		if !d.IsDir() {
			err := processFiles(path, *pattern)
			fmt.Printf("%s Patterns found in %s is %d \n\n", *pattern, path, err)
			return nil
		}
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
	//wg.Wait()

	diff := time.Since(timeStart)

	fmt.Printf("Total time taken is %fs", float64(diff.Seconds()))

}

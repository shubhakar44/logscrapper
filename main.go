package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"context"
	"os/signal"
)

type FileStates struct {
	patternCount int
	path         string
	err          error
}

func processFiles(path string, subString string) FileStates {
	file, err := os.Open(path)
	counter := 0
	if err != nil {
		fmt.Printf("Error occured while %s", path)
		return FileStates{patternCount: 0, path: "", err: err}
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 {
			if strings.Contains(line, subString) {
				counter += 1
			}
		}
	}

	return FileStates{patternCount: counter, path: path, err: nil}
}

func worker(jobQueue <-chan string, resultChan chan<- FileStates, wg *sync.WaitGroup, pattern string, ctx context.Context) {
	defer wg.Done()
	for job := range jobQueue {
		select {
		case <-ctx.Done():
			return
		default:
			resultChan <- processFiles(job, pattern)
		}
	}
}

func main() {
	wg := sync.WaitGroup{}
	logWg := sync.WaitGroup{}
	pattern := flag.String("pattern", "Error", "Pattern to scrape in the logs")
	directoryPath := flag.String("path", "./logs", "path of the log directory to be scraped")
	flag.Parse()
	timeStart := time.Now()
	jobQueue := make(chan string, 10)
	resultChannel := make(chan FileStates, 1000)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	for w := 1; w <= runtime.NumCPU(); w++ {
		wg.Add(1)
		go worker(jobQueue, resultChannel, &wg, *pattern, ctx)
	}

	rootDir := *directoryPath
	go func() {
		err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Printf("Failed to read %s", path)
				return err
			}
			if !d.IsDir() {
				jobQueue <- path

				return nil
			}
			return nil
		})
		close(jobQueue)
		if err != nil {
			fmt.Println("Error while walking through the directory")
		}
	}()


	logWg.Add(1)
	go func() {
		defer logWg.Done()
		for msg := range resultChannel {
			if msg.err == nil {
				fmt.Printf("%s Patterns found in %s is %d \n\n", *pattern, msg.path, msg.patternCount)
			} else {
				fmt.Printf("Error occured while processing %s \n\n", msg.path)
			}
		}
	}()

	wg.Wait()
	close(resultChannel)
	logWg.Wait()

	diff := time.Since(timeStart)

	fmt.Printf("Total time taken is %fs", float64(diff.Seconds()))

}

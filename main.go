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
	"sync"
	"time"
)

type Ch struct {
	c int
	p string
}

func processFiles (path string,subString string) int {
	file, err := os.Open(path)
	counter:=0
	if err != nil {
		fmt.Printf("Error occured while %s", path)
		return 0
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if (len(line) > 0) {
			if (strings.Contains(line,subString)) {
				counter+=1
			}
		}
	}
	
	return counter
}

func logger(ch <- chan Ch, pattern string) {
	fmt.Println("Waiting for message")

	for msg := range ch {
		fmt.Printf("%s Patterns found in %s is %d \n\n", pattern, msg.p, msg.c)
	}
}

func main() {
	wg := sync.WaitGroup{}
	pattern:= flag.String("pattern", "Error", "Pattern to scrape in the logs")
	directoryPth:= flag.String("path","./logs","path of the log directory to be scraped")
	flag.Parse()
	time_start:= time.Now()
	printMessage := make(chan Ch, 1)

	rootDir:=*directoryPth
	err:=filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Printf("Failed to read %s", path)
				return err
			}
			if (!d.IsDir()) {
				wg.Add(1)
				go func() {
					defer wg.Done()
					var c = processFiles(path,*pattern)
					printMessage <- Ch{ c: c, p: path}
					//fmt.Printf("%s Patterns found in %s is %d \n\n", *pattern, path, c)
				}()
				return nil
			}
			return nil
	})

	go logger(printMessage, *pattern)

	if err != nil {
		log.Fatal(err)
	}
	wg.Wait()
	close(printMessage)
	

	diff:=time.Since(time_start)

	fmt.Printf("Total time taken is %fs",  float64(diff.Seconds()))
	
}
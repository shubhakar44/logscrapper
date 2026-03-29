package main
import (
	"fmt"
	"flag"
	"path/filepath"
	"io/fs"
	"log"
	"os"
	"bufio"
	"strings"
)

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

func main() {
	pattern:= flag.String("pattern", "Error", "Pattern to scrape in the logs")
	directoryPth:= flag.String("path","./logs","path of the log directory to be scraped")
	flag.Parse()

	rootDir:=*directoryPth
	err:=filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Printf("Failed to read %s", path)
				return err
			}
			if (!d.IsDir()) {
				err:=processFiles(path,*pattern)
				fmt.Printf("%s Patterns found in %s is %d \n\n", *pattern, path, err)
				return nil
			}
			return nil
	})

	if err != nil {
		log.Fatal(err)
	}
	
}
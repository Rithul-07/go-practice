package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Result struct {
	URL      string
	fileName string
	Err      error
}

func main() {
	urls := os.Args[1:]
	var wg sync.WaitGroup

	results := make(chan Result, len(urls))
	start := time.Now()
	for i, url := range urls {
		wg.Add(1)

		go func() {
			defer wg.Done()
			fileName := fmt.Sprintf("file_%d.dat", i)
			err := downloadFile(url, fileName)
			results <- Result{URL: url, fileName: fileName, Err: err}

		}()

	}
	wg.Wait()
	close(results)

	for res := range results {
		if res.Err != nil {
			fmt.Printf("Fail %s : %v\n", res.URL, res.Err)
		} else {
			fmt.Printf("OK %s -> %s \n", res.URL, res.fileName)
		}
	}
	fmt.Printf("done in %v\n", time.Since(start))
}

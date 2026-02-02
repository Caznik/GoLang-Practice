package main

import (
	"fmt"
	"sync"

	web_analyzer "github.com/Caznik/web-health-verifier/web-analyzer"
)

var urls = []string{"http://example.com", "http://adasfasdsdasddwe.com/", "https://pkg.go.dev/", "https://www.hola.com/", "https://www.elmundo.es/"}

func main() {
	var wg sync.WaitGroup
	webRequestChannel := make(chan string)

	for _, urlValue := range urls {
		wg.Add(1) // Tell the WaitGroup to wait for one more task

		go func(u string) {
			defer wg.Done() // Tell the WaitGroup this task is finished
			webHealthChecker := web_analyzer.NewWebHealthChecker(u)
			webHealthChecker.ExecuteAnalysis(webRequestChannel)
		}(urlValue)
	}

	// Start a goroutine to close the channel once all workers are done
	go func() {
		wg.Wait()
		close(webRequestChannel)
	}()

	// Print results as they arrive
	for result := range webRequestChannel {
		fmt.Println(result)
	}

}

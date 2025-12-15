package main

import (
	"fmt"
	"net/http"
)

type Result struct {
	URL    string
	Status string
	Error  error
}

// Worker function
// Runs inside a goroutine
// Each goroutine does one job and reports back through a channel.
func checkURL(url string, results chan<- Result) {
	res, err := http.Get(url)

	if err != nil {
		results <- Result{URL: url, Error: err}
		return
	}
	defer res.Body.Close()

	results <- Result{
		URL:    url,
		Status: res.Status,
	}
}

func main() {
	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://golang.org",
		"https://bad-url.example",
	}

	const workers = 2
	// Channeld connect concurrent to goroutine, allowing the program to send values in channels from one goroutine and receive then in another
	// jobs carries work (url) to workers
	// results carries completed work back to main
	jobs := make(chan string)
	results := make(chan Result)

	// Limiting the amount of spawned goroutines (bounded concurreny)
	for range workers {
		go func() {
			for url := range jobs {
				// Goroutine runs concurrently to prevent slow/inefficient code
				//Each worker runs forever until the jobs channel is closed
				go checkURL(url, results)
			}
		}()
	}

	// This goroutine sends URLs into jobs channel
	// When done it closes the channel to signal "no work work"
	go func() {
		for _, url := range urls {
			jobs <- url
		}

		close(jobs)
	}()

	// main goroutine wiats here until it receives one result for each URL
	for range urls {
		result := <-results
		fmt.Println(result.URL, result.Status, result.Error)
	}
}

/*
	Next steps for this project:
	- Rewrite this using sync.WaitGroup
	- Show a broken version and explain why it deadlocks
	- Convert this into a Gin HTTP endpoint
	- Tie this to Postgres + Docker Compose
	- Explain how the Go scheduler works
*/

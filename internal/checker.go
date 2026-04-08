package internal

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func SetupClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

func CheckURL(client *http.Client, url string) Result {
	start := time.Now()
	response, err := client.Get(url)
	duration := time.Since(start)

	result := Result{
		URL:      url,
		Duration: duration,
	}

	if err != nil {
		result.Err = err
		return result
	}
	result.StatusCode = response.StatusCode
	defer response.Body.Close()
	return result

	// fmt.Printf(
	// 	"%-10s %s\n"+
	// 		"%-10s %d\n"+
	// 		"%-10s %d\n"+
	// 		"%-10s %d\n"+
	// 		"%-10s %d\n"+
	// 		"%-10s %.2f MB\n",
	// 	"Path:", path,
	// 	"Entries:", stats.FileCount+stats.DirCount+stats.SkipCount,
	// 	"Files:", stats.FileCount,
	// 	"Dirs:", stats.DirCount,
	// 	"Skipped:", stats.SkipCount,
	// 	"Size:", float64(stats.TotalSize)/1024/1024,
	// )
}

func worker(client *http.Client, urls <-chan string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for url := range urls {
		result := CheckURL(client, url)
		results <- result
	}
}

func formatError(err error) string {
	if err == nil {
		return ""
	}

	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err.Error()
	}

	return err.Error()
}

func FormatResult(result Result) string {
	state := "OK"
	code := strconv.Itoa(result.StatusCode)
	duration := result.Duration.Round(time.Millisecond)

	if result.Err != nil {
		state = "FAIL"
		code = "---"
		return fmt.Sprintf("%-6s %-4s %-10v %s | %s\n", state, code, duration, result.URL, formatError(result.Err))
	}

	return fmt.Sprintf("%-6s %-4s %-10v %s\n", state, code, duration, result.URL)
}

func BeginProcess(client *http.Client, args ParsedArgs) <-chan Result {
	urls := make(chan string)
	results := make(chan Result)

	var wg sync.WaitGroup

	for i := 0; i < args.Workers; i++ {
		wg.Add(1)
		go worker(client, urls, results, &wg)
	}

	go func() {
		for _, url := range args.URLs {
			urls <- url
		}
		close(urls)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

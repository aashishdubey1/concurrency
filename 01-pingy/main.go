package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	StatusText string
	OK         bool
	Latency    time.Duration
	Err        string
}

type Summary struct {
	Total       int
	Succeeded   int
	Failed      int
	SlowestTime time.Duration
	TotalTime   time.Duration
}

func main() {
	urls, err := getURLs("./01-pingy/url.txt")
	if err != nil {
		fmt.Println("error getting urls ", err)
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	var results = make([]Result, len(urls))
	var wg sync.WaitGroup

	start := time.Now()
	for i, u := range urls {
		wg.Add(1)
		go func(idx int, url string) {
			defer wg.Done()
			results[idx] = checkURL(client, u)
		}(i, u)
	}
	wg.Wait()
	taken := time.Since(start)
	generateSummary(results, taken)
}

func getURLs(file string) ([]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		url := strings.TrimSpace(scanner.Text())
		if url != "" {
			urls = append(urls, url)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

func checkURL(client *http.Client, url string) Result {
	var result Result
	result.URL = url

	start := time.Now()
	res, err := client.Get(url)
	result.Latency = time.Since(start)

	if err != nil {
		result.Err = err.Error()
		return result
	}
	defer res.Body.Close()

	_, _ = io.Copy(io.Discard, res.Body)

	result.StatusCode = res.StatusCode
	result.StatusText = res.Status
	result.OK = res.StatusCode >= 200 && res.StatusCode < 300

	if !result.OK {
		result.Err = fmt.Sprintf("non 2xx status: %s", res.Status)
	}

	return result
}

func generateSummary(results []Result, totalTime time.Duration) {
	summary := Summary{
		Total:     len(results),
		TotalTime: totalTime,
	}

	for _, v := range results {
		if v.Latency > summary.SlowestTime {
			summary.SlowestTime = v.Latency
		}

		if v.OK {
			summary.Succeeded++
			fmt.Printf("[OK]   %d (%v) - %s\n", v.StatusCode, v.Latency.Round(time.Millisecond), v.URL)
		} else {
			summary.Failed++
			fmt.Printf("[FAIL] %d (%v) - %s\n", v.StatusCode, v.Latency.Round(time.Millisecond), v.URL)
		}
	}

	fmt.Printf("\nSummary: %d/%d succeeded, %d failed | total time: %v\n",
		summary.Succeeded,
		summary.Total,
		summary.Failed,
		summary.TotalTime.Round(time.Millisecond),
	)

}

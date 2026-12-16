package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Result struct {
	StatusCode int
	StatusText string
	OK         bool
	Latency    time.Duration
	Err        string
}

func checkURL(url string) Result {
	var result Result
	start := time.Now()
	res, err := http.Get(url)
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

func main() {

	result := checkURL("https://jsonplaceholder.typicode.com/todos/1")
	fmt.Println(result)

}

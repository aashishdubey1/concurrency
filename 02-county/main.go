package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

func main() {

	lineCh := make(chan string)
	wordCh := make(chan []string)
	resultCh := make(chan map[string]int)

	start := time.Now()

	go reader("./02-county/data", lineCh)
	go splitter(lineCh, wordCh)
	go counter(wordCh, resultCh)

	freqMap := <-resultCh

	timeTaken := time.Since(start)

	printer(freqMap)
	fmt.Println(timeTaken)
}

func reader(dir string, lineCh chan<- string) {
	defer close(lineCh)
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}

		path := filepath.Join(dir, entry.Name())

		file, err := os.Open(path)
		if err != nil {
			log.Fatal(err)
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				lineCh <- line
			}
		}

		err = scanner.Err()
		if err != nil {
			log.Fatal(err)
		}
		file.Close()
	}
}

func splitter(lines <-chan string, wordCh chan<- []string) {
	defer close(wordCh)
	cleaner := regexp.MustCompile(`[^a-zA-Z\\s]+`)
	for line := range lines {
		cleaned := cleaner.ReplaceAllString(strings.ToLower(line), " ")
		lineWords := strings.Fields(cleaned)
		wordCh <- lineWords
	}
}

func counter(wordCh <-chan []string, resultCh chan<- map[string]int) {
	defer close(resultCh)
	wordsMap := make(map[string]int)

	for words := range wordCh {
		for _, v := range words {
			wordsMap[v]++
		}
	}

	resultCh <- wordsMap
}

func printer(wordsMap map[string]int) {

	words := make([]string, 0, len(wordsMap))

	for word := range wordsMap {
		words = append(words, word)
	}

	sort.Slice(words, func(i, j int) bool {
		return wordsMap[words[i]] > wordsMap[words[j]]
	})

	limit := min(20, len(words))

	highFreqWords := words[:limit]

	for _, v := range highFreqWords {
		fmt.Println(v, wordsMap[v])
	}
}

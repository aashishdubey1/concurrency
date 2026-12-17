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
	start := time.Now()
	lines := reader("./02-county/data")
	words := splitter(lines)
	wordMap := counter(words)
	timeTaken := time.Since(start)
	printer(wordMap)
	fmt.Println(timeTaken)
}

func reader(dir string) []string {
	lines := []string{}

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
				lines = append(lines, line)
			}
		}

		err = scanner.Err()
		if err != nil {
			log.Fatal(err)
		}

		file.Close()
	}
	return lines
}

func splitter(lines []string) []string {
	words := []string{}
	cleaner := regexp.MustCompile(`[^a-zA-Z\\s]+`)

	for _, line := range lines {
		cleaned := cleaner.ReplaceAllString(strings.ToLower(line), " ")
		lineWords := strings.Fields(cleaned)
		words = append(words, lineWords...)
	}

	return words
}

func counter(words []string) map[string]int {
	wordsMap := make(map[string]int)

	for _, v := range words {
		wordsMap[v]++
	}

	return wordsMap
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

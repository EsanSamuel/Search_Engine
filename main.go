package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	index := NewIndex()
	visited := make(map[string]bool)

	seedURLs := []string{
		"https://golang.org",
	}

	queue := seedURLs
	docID := 0
	maxPages := 10

	for len(queue) > 0 && docID < maxPages {
		url := queue[0]
		queue = queue[1:]

		if visited[url] {
			continue
		}
		visited[url] = true

		doc, links, err := crawl(url)
		if err != nil {
			continue
		}

		doc.ID = docID
		index.Add(doc)
		docID++

		queue = append(queue, links...)
	}

	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		results := index.Search(q)
		fmt.Println(results)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	log.Println("Search engine running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

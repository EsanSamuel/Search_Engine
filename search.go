package main

import "sort"

type Result struct {
	Document *Document `json:"document"`
	Score    int       `json:"score"`
}

func (i *Index) Search(query string) []Result {
	words := Tokenize(query)
	scores := make(map[int]int)

	for _, w := range words {
		for docID, freq := range i.Terms[w] {
			scores[docID] += freq
		}
	}

	var results []Result
	for docID, score := range scores {
		results = append(results, Result{
			Document: i.Docs[docID],
			Score:    score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

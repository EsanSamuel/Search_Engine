package main

import (
	"strings"
	"unicode"
)

type Index struct {
	Docs  map[int]*Document
	Terms map[string]map[int]int
}

/* Terms.Golang: {
 0: 5 // In the first document ID golang appears 5 times
 1: 2 // In the second document ID golang appears 2 times
 3: 6 // In the third document ID golang appears 6 times
}*/

func NewIndex() *Index {
	return &Index{
		Docs:  make(map[int]*Document),
		Terms: make(map[string]map[int]int),
	}
}

func Tokenize(text string) []string {
	text = strings.ToLower(text)

	return strings.FieldsFunc(text, func(r rune) bool { return unicode.IsLetter(r) })
}

func (i *Index) Add(doc *Document) {
	i.Docs[doc.ID] = doc

	words := Tokenize(doc.Title + "" + doc.Content)

	// Here im looping over each tokenized words array and assigning the number of times they appear in a document struct
	// i.Terms["golang"][0] = 5 i.e Golang appears 5 times in first document
	for _, w := range words {
		if i.Terms[w] == nil {
			i.Terms[w] = make(map[int]int)
		}
		i.Terms[w][doc.ID]++
	}
}

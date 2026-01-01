package main

import (
	"strings"
	"unicode"
)

type Index struct {
	Docs  map[int]*Document
	Terms map[string]map[int]int
}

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

	for _, w := range words {
		if i.Terms[w] == nil {
			i.Terms[w] = make(map[int]int)
		}
		i.Terms[w][doc.ID]++
	}
}

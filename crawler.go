package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Document struct {
	ID      int
	URL     string
	Title   string
	Content string
}

func crawl(url string) (*Document, []string, error) {
	response, err := http.Get(url)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()

	// Scrape data from html page
	doc, err := goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		return nil, nil, err
	}

	// Find title tag
	title := strings.TrimSpace(doc.Find("title").Text())

	content := strings.TrimSpace(doc.Find("main").Text())
	if content == "" {
		content = strings.TrimSpace(doc.Find("article").Text())
	}
	if content == "" {
		content = strings.TrimSpace(doc.Find("body").Text())
	}

	if len(content) < 200 {
		return nil, nil, fmt.Errorf("content too short")
	}

	fmt.Println("Title:", title)
	fmt.Println("Content preview:", content[:min(200, len(content))])

	var links []string
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		if strings.HasPrefix(href, "http") {
			links = append(links, href)
		}
	})

	return &Document{
		URL:     url,
		Title:   title,
		Content: content,
	}, links, nil
}

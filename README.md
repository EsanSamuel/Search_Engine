# Search Engine

This project implements a basic web crawler and search engine in Go. It crawls a starting set of URLs, extracts relevant content, builds an inverted index of the scraped data, and provides a simple HTTP API for querying the indexed content.

## Description

The application functions as a rudimentary search engine. It initiates a web crawl from predefined seed URLs, fetching web pages, extracting their titles, and content (prioritizing `<main>`, `<article>`, then `<body>` tags). Discovered links are added to a queue for further crawling, up to a specified maximum number of pages. The extracted content is then tokenized and added to an in-memory inverted index. Finally, it exposes an HTTP endpoint to search the indexed documents, ranking results based on the frequency of query terms.

## Features

*   **Web Crawling**: Fetches web pages, extracts text content, and identifies outbound links for further exploration.
*   **Content Extraction**: Prioritizes scraping content from `<main>`, `<article>`, or `<body>` HTML elements.
*   **Document Indexing**: Builds an in-memory inverted index that maps terms to the documents they appear in and their frequency.
*   **Text Tokenization**: Converts text to lowercase and splits it into individual words based on non-letter characters.
*   **Simple Search API**: Provides an `/search` HTTP endpoint to query the indexed documents.
*   **Relevance Scoring**: Ranks search results by the cumulative frequency of query terms within each document.
*   **JSON Output**: Search results are returned in JSON format.

## Installation

This project requires Go to be installed on your system. The Go version specified in `go.mod` is `1.25.5`.

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/EsanSamuel/Search_Engine.git
    cd Search_Engine
    ```

2.  **Download dependencies**:
    ```bash
    go mod download
    ```

3.  **Build the application (optional)**:
    ```bash
    go build -o search_engine .
    ```

## Usage

To run the search engine:

1.  **Start the application**:
    ```bash
    go run main.go
    ```
    The application will start crawling from `https://golang.org` and listen for HTTP requests on port `8080`. You will see log messages indicating the crawling progress.

    ```
    Search engine running on :8080
    ```

2.  **Query the search engine**:
    Once the server is running, you can send HTTP GET requests to the `/search` endpoint with a `q` parameter for your query.

    Example using `curl`:
    ```bash
    curl "http://localhost:8080/search?q=golang"
    ```

    Example response (output may vary based on crawled content):
    ```json
    [
      {
        "document": {
          "ID": 0,
          "URL": "https://golang.org",
          "Title": "The Go Programming Language",
          "Content": "..."
        },
        "score": 10
      },
      {
        "document": {
          "ID": 1,
          "URL": "https://golang.org/doc/",
          "Title": "Documentation - The Go Programming Language",
          "Content": "..."
        },
        "score": 5
      }
    ]
    ```

The crawler is configured to crawl a maximum of 10 pages, starting from `https://golang.org`.

## Folder Structure Explanation

```
/
├── main.go         // Main application entry point. Initializes the crawler, builds the index, and sets up the HTTP server.
├── crawl.go        // Contains the `crawl` function responsible for fetching web pages, parsing HTML, extracting content, and discovering links.
├── index.go        // Defines the `Index` data structure and methods for tokenizing text and adding documents to the inverted index.
├── search.go       // Implements the `Search` method on the `Index` to query documents and calculate relevance scores.
├── go.mod          // Go module definition, including the module path and direct/indirect dependencies.
└── go.sum          // Automatically generated file containing cryptographic checksums for module dependencies.
```

## Technologies

*   **Go**: The primary programming language used for the entire application.
    *   Specific version: `1.25.5`
    *   Standard library packages: `net/http`, `fmt`, `strings`, `unicode`, `encoding/json`, `log`, `sort`.
*   **[PuerkitoBio/goquery](https://github.com/PuerkitoBio/goquery)**: A Go package that brings a jQuery-like syntax and set of features to the Go language, used for parsing and manipulating HTML documents.

## License

No license information provided.
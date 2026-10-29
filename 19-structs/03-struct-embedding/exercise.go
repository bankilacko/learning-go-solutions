package structembedding

import "encoding/json"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// Author represents information about the author's details.
type Author struct {
    Name    string `json:"name"`
    Address string `json:"address"`
}

// Book represents information about a book.
type Book struct {
    Title string `json:"title"`
    Author `json:"author"`
    Pages int    `json:"pages"`
    ISBN  string `json:"ISBN"`
}

// Article represents information about an article.
type Article struct {
    Title   string `json:"title"`
    Author  `json:"author"`
    Journal string `json:"journal"`
    Year    int    `json:"year"`
}

// ParseBook parses the given JSON data into a Book struct.
func ParseBook(jsonData []byte) (Book, error) {
    var book Book
    err := json.Unmarshal(jsonData, &book)
    return book, err
}

// ParseArticle parses the given JSON data into an Article struct.
func ParseArticle(jsonData []byte) (Article, error) {
    var article Article
    err := json.Unmarshal(jsonData, &article)
    return article, err
}

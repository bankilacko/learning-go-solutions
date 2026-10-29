package structsinterfaces

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// Printable defines methods for printable items.
type Printable interface {
    Info() string
    PageNum() int
}

// Book represents a book.
type Book struct {
    Author string
    Title  string
    Pages  int
}

// Magazine represents a magazine.
type Magazine struct {
    Title string
    Issue string
    Pages int
}

// NewBook creates a new book.
func NewBook(Author, Title string, Pages int) Book {
    return Book{
        Author: Author,
        Title:  Title,
        Pages:  Pages,
    }
}

// NewMagazine creates a new magazine.
func NewMagazine(Title, Issue string, Pages int) Magazine {
    return Magazine{
        Title: Title,
        Issue: Issue,
        Pages: Pages,
    }
}

// Info returns the textual information, excluding the page count.
func (b Book) Info() string {
    return b.Author + ", " + b.Title
}

// PageNum returns the number of pages.
func (b Book) PageNum() int {
    return b.Pages
}

// Info returns the textual information, excluding the page count.
func (m Magazine) Info() string {
    return m.Title + ", " + m.Issue
}

// PageNum returns the number of pages.
func (m Magazine) PageNum() int {
    return m.Pages
}

package main

import (
	"bytes"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /posts/{slug}", PostHandler(FileReader{}))

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

type SlugReader interface {
	Read(slug string) (string, error)
}

type FileReader struct{}

func (fr FileReader) Read(slug string) (string, error) {
	f, err := os.Open(slug + ".md")
	if err != nil {
		return "", err
	}

	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// PostPage is the data rendered by post.gohtml.
type PostPage struct {
	Title   string
	Author  string
	Date    string
	Content template.HTML // goldmark output, must not be escaped
}

func PostHandler(sl SlugReader) http.HandlerFunc {
	p := parser.New(parser.WithExtensions(highlighting.NewParser()))
	renderer := html.New(html.WithExtensions(
		highlighting.NewHTMLRenderer(highlighting.WithStyle("nordic")),
	))
	tmpl := template.Must(template.ParseFiles("post.gohtml"))

	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		postMarkdown, err := sl.Read(slug)
		if err != nil {
			// TODO: Handle different errors in the future
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		frontMatter, body := parseFrontMatter(postMarkdown)
		title := frontMatter["title"]
		if title == "" {
			title = slug
		}
		author := frontMatter["author"]
		if author == "" {
			author = "Unknown"
		}
		date := frontMatter["date"]

		node := p.Parse([]byte(body))
		var buf bytes.Buffer
		if err := renderer.Render(&buf, []byte(body), node); err != nil {
			http.Error(w, "Failed to render post", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page := PostPage{
			Title:   title,
			Author:  author,
			Date:    date,
			Content: template.HTML(buf.String()),
		}
		if err := tmpl.Execute(w, page); err != nil {
			log.Printf("execute template: %v", err)
		}
	}
}

// parseFrontMatter extracts "key: value" pairs from a leading block
// delimited by --- lines, where each entry is written as a markdown
// comment, e.g. "# Title: My Post". Keys are lowercased. It returns the
// pairs along with the remaining markdown body. If there is no
// well-formed front matter block, the source is returned unchanged as
// the body.
func parseFrontMatter(src string) (map[string]string, string) {
	fm := map[string]string{}
	lines := strings.Split(src, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return fm, src
	}
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			return fm, strings.Join(lines[i+1:], "\n")
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		if key, value, ok := strings.Cut(line, ":"); ok {
			fm[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
		}
	}
	// Unterminated front matter block: treat everything as body.
	return fm, src
}

package main

import (
	"fmt"
	"html/template"
	"net/http"
)

var tmpl *template.Template

func main() {
	tmpl = template.Must(template.ParseFiles("templates/index.html"))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// GET / - shows the form
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	tmpl.Execute(w, nil)
}

// POST /ascii-art - generates the art and shows result
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	bannerName := r.FormValue("banner")

	if text == "" || bannerName == "" {
		http.Error(w, "400 Bad Request - missing text or banner", http.StatusBadRequest)
		return
	}

	if err := ValidateInput(text); err != nil {
		http.Error(w, "400 Bad Request - "+err.Error(), http.StatusBadRequest)
		return
	}

	banner, err := LoadBanner(bannerName + ".txt")
	if err != nil {
		http.Error(w, "404 Not Found - "+err.Error(), http.StatusNotFound)
		return
	}

	result := GenerateArt(text, banner)
	if result == "" {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	tmpl.Execute(w, struct {
		Result string
	}{Result: result})
}

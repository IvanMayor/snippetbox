package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Snippetbox"))
}

func snippetView(w http.ResponseWriter, r *http.Request) {
	viewID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || viewID < 0 {
		http.NotFound(w, r)
		return
	}
	msg := fmt.Sprintf("Display a specific snippet... with ID: %d", viewID)
	w.Write([]byte(msg))
}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a form for creating a new snippet..."))
}

func snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Snippet Created!!!"))
}

func main() {
	fmt.Println("Preparing for start of the local server")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	mux.HandleFunc("GET /snippet/create", snippetCreate)
	mux.HandleFunc("POST /snippet/create", snippetCreatePost)

	fmt.Println("starting server on :4000")

	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}

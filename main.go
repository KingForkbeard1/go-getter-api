package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

// Quote structure for JSON output
type Quote struct {
	ID     int    json:"id"
	Text   string json:"text"
	Author string json:"author"
}

// Data source (Simulated Database)
var quotes = []Quote{
	{ID: 1, Text: "The only way to do great work is to love what you do.", Author: "Steve Jobs"},
	{ID: 2, Text: "Go is expressive, concise, clean, and efficient.", Author: "Go Documentation"},
	{ID: 3, Text: "Simplicity is the soul of efficiency.", Author: "Austin Freeman"},
	{ID: 4, Text: "Code is like humor. When you have to explain it, it’s bad.", Author: "Cory House"},
	{ID: 5, Text: "It works on my machine.", Author: "Anonymous Developer"},
}

// homeHandler handles the root request
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the Go-Getter API! Visit /quote to get inspired.")
}

// quoteHandler returns a random quote in JSON format
func quoteHandler(w http.ResponseWriter, r *http.Request) {
	// Set header to JSON
	w.Header().Set("Content-Type", "application/json")
	
	// Pick random quote
	randomIndex := rand.Intn(len(quotes))
	
	// Encode to JSON and send
	json.NewEncoder(w).Encode(quotes[randomIndex])
}

func main() {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	// Define routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/quote", quoteHandler)

	// DYNAMIC PORT CONFIGURATION (Required for Cloud/Render)
	// 1. Get the PORT environment variable
	port := os.Getenv("PORT")
	
	// 2. If it is empty (running locally), set it to 8080
	if port == "" {
		port = "8080"
	}

	fmt.Println("🚀 Server starting on port " + port)
	
	// 3. Listen on 0.0.0.0 to accept external connections
	err := http.ListenAndServe("0.0.0.0:"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
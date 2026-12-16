
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

type Student struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Course string `json:"course"`
}

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "<h1>Welcome to Go Cloud Application</h1>")
}

func about(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Cloud Computing Practical using Golang")
}

func student(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s := Student{
		ID:     101,
		Name:   "Debdut",
		Course: "B.Tech CSE",
	}

	json.NewEncoder(w).Encode(s)
}

func add(w http.ResponseWriter, r *http.Request) {
	a, err1 := strconv.Atoi(r.URL.Query().Get("a"))
	b, err2 := strconv.Atoi(r.URL.Query().Get("b"))

	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid numbers", http.StatusBadRequest)
		return
	}

	result := a + b

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]int{
		"result": result,
	})
}

func main() {

	http.HandleFunc("/", home)
	http.HandleFunc("/about", about)
	http.HandleFunc("/student", student)
	http.HandleFunc("/add", add)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

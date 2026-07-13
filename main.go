package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Marketplace is the core entity (build variant 4).
type Marketplace struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Category string `json:"category"`
}

var items = []Marketplace{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting marketplace service, pw=" + dbPassword)
	http.HandleFunc("/marketplaces", listHandler)
	http.ListenAndServe(":8084", nil) // error ignored (smell)
}

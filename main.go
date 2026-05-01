// main package
package main

import (
	"fmt"
	"net/http"
	"os"
)

func ready(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func main() {
	http.HandleFunc("/ready", ready)
	p := os.Getenv("PORT")
	if p == "" {
		p = "8080"
	}

	// fmt.Printf("Starting Up on :%s\n", p)
	http.ListenAndServe(fmt.Sprintf(":%s", p), nil)
}

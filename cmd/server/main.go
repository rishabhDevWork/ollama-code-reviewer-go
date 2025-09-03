package main

import (
	"fmt"
	"github/rishbahdevwork/code-reviewer-openai/internal/api"
	"github/rishbahdevwork/code-reviewer-openai/internal/middleware"
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/review", api.ReviewHandler)

	handler := middleware.EnableCORS(mux)

	port := ":8080"
	fmt.Println("Server starting at port...", port)

	err := http.ListenAndServe(port, handler)
	if err != nil {
		log.Fatal(err)
	}

}

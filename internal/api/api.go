package api

import (
	"encoding/json"
	"fmt"
	"github/rishbahdevwork/code-reviewer-openai/internal/models"
	"github/rishbahdevwork/code-reviewer-openai/internal/reviewer"
	"net/http"
)

func ReviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	var req models.Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Invalid Request", http.StatusBadRequest)
	}

	review, err := reviewer.AnalyzeCode(req.Language, req.Code)
	if err != nil {
		http.Error(w, "Error Analyzing code", http.StatusInternalServerError)
	}

	if err := json.NewEncoder(w).Encode(review); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

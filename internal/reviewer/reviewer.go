package reviewer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github/rishbahdevwork/code-reviewer-openai/internal/models"
	"io"
	"net/http"
)

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type ollamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func AnalyzeCode(language string, code string) (*models.Response, error) {

	reqBody := ollamaRequest{
		Model: "codellama",
		Prompt: fmt.Sprintf(`You are a strict code reviewer. Review the following %s code. 
							Identify issues, suggest improvements, and assign a risk rating ("High", "Medium", or "Low").

							Return ONLY valid JSON in the format:
							{
							"issues": ["..."],
							"suggestions": ["..."],
							"rating": "High|Medium|Low"
							}

							Code:
							%s
							`, language, code),
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, errors.New("ollama API Error : " + string(body))
	}

	var output string

	decoder := json.NewDecoder(resp.Body)
	for decoder.More() {
		msg := ollamaResponse{}
		err := decoder.Decode(&msg)
		if err != nil {
			return nil, err
		}

		output += msg.Response

		if msg.Done {
			break
		}
	}

	var parsed models.Response
	err = json.Unmarshal([]byte(output), &parsed)
	if err != nil {
		return &models.Response{
			Issues:      []string{output},
			Suggestions: []string{},
			Rating:      "Unrated",
		}, nil
	}

	return &parsed, nil

}

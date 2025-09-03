package models

type Request struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type Response struct {
	Issues      []string `json:"issues"`
	Suggestions []string `json:"suggestions"`
	Rating      string   `json:"rating"`
}

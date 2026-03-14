package main

type manager struct {
	tokens map[string]token
}

type token struct {
	Text     string `json:"token"`
	Username string `json:"username"`
}

func newToken(text, username string) *token {
	return &token{Text: text, Username: username}
}

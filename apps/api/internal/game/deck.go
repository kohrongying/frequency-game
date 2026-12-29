package game

import (
	_ "embed"
	"encoding/json"
)

type Category struct {
	Low  string `json:"low"`
	High string `json:"high"`
}

//go:embed deck.json
var deckJSON []byte

// LoadDeck returns the category deck shipped with the API.
func LoadDeck() ([]Category, error) {
	var deck []Category
	err := json.Unmarshal(deckJSON, &deck)
	return deck, err
}

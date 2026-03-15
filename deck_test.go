package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {
	d := newDeck()

	if len(d) != 20 {
		t.Errorf("Expected deck length of 20, but got %v", len(d))
	}
	if d[0] != "Ace of Heart" {
		t.Errorf("Expected first card of Ace of Hearts, but got %v", d[0])
	}
	if d[len(d)-1] != "Four of Clubs" {
		t.Errorf("Expected last card of Four of Clubs, but got %v", d[len(d)-1])
	}
}

func TestSaveToFileNewDeckFromFile(t *testing.T) {
	cards := newDeck()
	cards.toSaveFile("_deckTesting")

	loadDeck := newDeckFromFile("_deckTesting")

	if len(loadDeck) != 20 {
		t.Errorf("Expected number of cards to be 20, but got %v", len(loadDeck))
	}

	os.Remove("_deckTesting")
}

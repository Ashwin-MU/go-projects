package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// Create a new type of "deck"
// Which is a slice of string
type deck []string

// Creates a new deck of cards
func newDeck() deck {
	cards := deck{}

	cardsShape := []string{"Heart", "Spade", "Diamond", "Clubs"}
	cardsPos := []string{"Ace", "One", "Two", "Three", "Four"}

	for _, shape := range cardsShape {
		for _, position := range cardsPos {
			cards = append(cards, position+" of "+shape)
		}
	}

	return cards
}

// prints value of type deck
func (d deck) print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}

// return sub slice of strings return deck of handSize and remaing cards
func deal(d deck, handSize int) (deck, deck) {
	return d[:handSize], d[handSize:]
}

// converts deck type to strings
func (d deck) toStrings() string {
	return strings.Join([]string(d), ",")
}

// saves a text file with values of type deck as strings
func (d deck) toSaveFile(filename string) error {
	return os.WriteFile(filename, []byte(d.toStrings()), 0o666)
}

// Creates a new deck from a file
func newDeckFromFile(filename string) deck {
	bs, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("error", err)
		os.Exit(1)
	}
	s := strings.Split(string(bs), ",")

	return deck(s)
}

// Shuffles the position of cards
func (d deck) shuffle() {
	source := rand.NewSource(time.Now().UnixNano())
	r := rand.New(source)

	for i := range d {
		newPosition := r.Intn(len(d) - 1)
		d[i], d[newPosition] = d[newPosition], d[i]
	}
}

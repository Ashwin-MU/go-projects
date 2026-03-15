package main

func main() {
	cards := newDeckFromFile("List of cards")
	cards.shuffle()
	cards.print()
}

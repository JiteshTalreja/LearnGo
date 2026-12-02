package main

// import "fmt"

var cards deck

func main() {

	cards = newDeck()
	cards.shuffle()
	cards.printCards()
	// hand, remainingDeck := deal(cards, 3)

	// hand.printCards()
	// remainingDeck.printCards()

	// cards.saveToFile("myDeck")

	// fmt.Println([]byte(hand.toString()))
}

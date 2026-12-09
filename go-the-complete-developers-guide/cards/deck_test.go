package main

import (
	"reflect"
	"testing"
)

func TestNewDeck(t *testing.T) {
	d := newDeck()
	if len(d) != 52 {
		t.Errorf("Expected Deck length of 52 but got %d", len(d))
	}
	if reflect.TypeOf(d).Name() != "deck" {
		t.Errorf("Expected type deck but got %T", d)
	}

	if d[0] != "Ace of Hearts" {
		t.Errorf("Expected first card of Ace of hearts but got %v", d[0])
	}
}

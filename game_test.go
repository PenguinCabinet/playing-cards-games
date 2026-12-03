package main

import (
	"math/rand"
	"testing"
)

func TestNewBoardCreatesEightPairs(t *testing.T) {
	board := NewBoard(rand.New(rand.NewSource(1)))
	if len(board.cards) != 16 {
		t.Fatalf("got %d cards, want 16", len(board.cards))
	}

	counts := make(map[int]int)
	for _, card := range board.cards {
		counts[card.face]++
	}
	for face, count := range counts {
		if count != 2 {
			t.Errorf("face %d appears %d times, want 2", face, count)
		}
	}
	if len(counts) != 8 {
		t.Errorf("got %d distinct faces, want 8", len(counts))
	}
}

func TestFlipMatchesPair(t *testing.T) {
	board := Board{cards: []Card{{face: 3}, {face: 3}}, first: -1, second: -1}

	if !board.Flip(0) || !board.Flip(1) {
		t.Fatal("expected both cards to flip")
	}
	if !board.cards[0].matched || !board.cards[1].matched {
		t.Fatal("matching cards should stay face up")
	}
	if board.moves != 1 {
		t.Errorf("got %d moves, want 1", board.moves)
	}
	if !board.Complete() {
		t.Error("board with all cards matched should be complete")
	}
}

func TestMismatchedCardsTurnBackAfterDelay(t *testing.T) {
	board := Board{cards: []Card{{face: 1}, {face: 2}, {face: 1}}, first: -1, second: -1}

	board.Flip(0)
	board.Flip(1)
	if !board.cards[0].revealed || !board.cards[1].revealed {
		t.Fatal("mismatched cards should remain visible during the delay")
	}
	if board.Flip(2) {
		t.Fatal("should not accept another card while a mismatch is visible")
	}

	board.Update(1)
	if board.cards[0].revealed || board.cards[1].revealed {
		t.Fatal("mismatched cards should turn back after the delay")
	}
	if board.Flip(2) != true {
		t.Error("should accept a card after the mismatch is cleared")
	}
}

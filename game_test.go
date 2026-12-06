package main

import (
	"bytes"
	"image"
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

func TestCardBoundsArrangeBoardWithinScreen(t *testing.T) {
	first := cardBounds(0)
	last := cardBounds(15)
	if first.Min.X != (screenWidth-(4*cardWidth+3*cardGap))/2 || first.Min.Y != cardsTop {
		t.Errorf("unexpected first card position: %v", first.Min)
	}
	if last.Max.X > screenWidth || last.Max.Y > screenHeight {
		t.Errorf("last card is outside the screen: %v", last)
	}
	if got := cardBounds(4); got.Min.Y != first.Min.Y+cardHeight+cardGap {
		t.Errorf("second row starts at %d, want %d", got.Min.Y, first.Min.Y+cardHeight+cardGap)
	}
	if got := image.Rect(first.Min.X, first.Min.Y, first.Min.X+cardWidth, first.Min.Y+cardHeight); first != got {
		t.Errorf("first card bounds = %v, want %v", first, got)
	}
}

func TestCenteredTextX(t *testing.T) {
	for _, test := range []struct {
		width int
		want  int
	}{
		{width: 100, want: 430},
		{width: screenWidth, want: 0},
		{width: 1200, want: -120},
	} {
		if got := centeredTextX(test.width); got != test.want {
			t.Errorf("centeredTextX(%d) = %d, want %d", test.width, got, test.want)
		}
	}
}

func TestEmbeddedCardImagesDecode(t *testing.T) {
	for _, filename := range cardImageFiles {
		data, err := cardAssets.ReadFile("assets/cards/" + filename)
		if err != nil {
			t.Fatalf("read %s: %v", filename, err)
		}
		decoded, format, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode %s: %v", filename, err)
		}
		if format != "png" || decoded.Bounds().Empty() {
			t.Errorf("%s: format=%q, bounds=%v", filename, format, decoded.Bounds())
		}
	}
}

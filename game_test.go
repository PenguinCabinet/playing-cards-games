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

	if board.Flip(0) != FlipOpened || board.Flip(1) != FlipMatched {
		t.Fatal("expected cards to reveal as a matching pair")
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
	if board.Flip(1) != FlipMismatch {
		t.Fatal("expected cards not to match")
	}
	if !board.cards[0].revealed || !board.cards[1].revealed {
		t.Fatal("mismatched cards should remain visible during the delay")
	}
	if board.Flip(2) != FlipRejected {
		t.Fatal("should not accept another card while a mismatch is visible")
	}

	if !board.Update(1) {
		t.Fatal("mismatch should resolve after the delay")
	}
	if board.cards[0].revealed || board.cards[1].revealed {
		t.Fatal("mismatched cards should turn back after the delay")
	}
	if board.Flip(2) != FlipOpened {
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

func TestResultButtonsAreVisibleAndSeparate(t *testing.T) {
	buttons := resultButtonBounds()
	if buttons[0].Overlaps(buttons[1]) {
		t.Fatal("result buttons should not overlap")
	}
	for _, button := range buttons {
		if button.Min.X < 0 || button.Max.X > screenWidth || button.Min.Y < 0 || button.Max.Y > screenHeight {
			t.Errorf("result button is outside the screen: %v", button)
		}
	}
}

func TestTitleStartButtonBounds(t *testing.T) {
	button := titleStartBounds()
	if !image.Pt(screenWidth/2, 498).In(button) {
		t.Fatal("start button should include its center")
	}
	if image.Pt(100, 100).In(button) {
		t.Fatal("clicking outside the start button must not start the game")
	}
}

func TestAIDifficultySliderMapsAndClampsValues(t *testing.T) {
	for _, level := range []int{0, 1, 25, 50, 75, 99, 100} {
		if got := aiDifficultyAtX(aiDifficultyKnobX(level)); got != level {
			t.Errorf("slider round trip for %d%% = %d%%", level, got)
		}
	}
	track := difficultySliderTrackBounds()
	if got := aiDifficultyAtX(track.Min.X - 20); got != 0 {
		t.Errorf("slider value left of track = %d, want 0", got)
	}
	if got := aiDifficultyAtX(track.Max.X + 20); got != 100 {
		t.Errorf("slider value right of track = %d, want 100", got)
	}
}

func TestEmbeddedCardImagesDecode(t *testing.T) {
	filenames := append(cardImageFiles[:], cardBackFile)
	for _, filename := range filenames {
		data, err := cardAssets.ReadFile(cardImageDir + filename)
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

func TestAIAlwaysUsesRememberedPairAt100(t *testing.T) {
	game := &MatchGame{
		board:    Board{cards: []Card{{face: 1}, {face: 2}, {face: 1}, {face: 3}}, first: -1, second: -1},
		aiLevel:  100,
		aiMemory: []int{1, -1, 1, -1},
		rng:      rand.New(rand.NewSource(1)),
	}

	pair := game.chooseAIPair()
	if game.board.cards[pair[0]].face != game.board.cards[pair[1]].face {
		t.Fatalf("AI selected non-matching cards %v at level 100", pair)
	}
}

func TestAIUsesRememberedPairAboutHalfTheTimeAt50(t *testing.T) {
	cards := []Card{{face: 0}, {face: 0}}
	for face := 1; face < 9; face++ {
		cards = append(cards, Card{face: face})
	}
	game := &MatchGame{
		board:    Board{cards: cards, first: -1, second: -1},
		aiLevel:  50,
		aiMemory: []int{0, 0, -1, -1, -1, -1, -1, -1, -1, -1},
		rng:      rand.New(rand.NewSource(42)),
	}

	knownPairChoices := 0
	for range 1000 {
		pair := game.chooseAIPair()
		if (pair[0] == 0 && pair[1] == 1) || (pair[0] == 1 && pair[1] == 0) {
			knownPairChoices++
		}
	}
	if knownPairChoices < 450 || knownPairChoices > 580 {
		t.Fatalf("AI chose its remembered pair %d/1000 times at 50%%", knownPairChoices)
	}
}

func TestAIChoosesDistinctCardsWhenMemoryIsUnknown(t *testing.T) {
	game := NewMatchGame(rand.New(rand.NewSource(1)), 100)
	for i := range game.aiMemory {
		game.aiMemory[i] = -1
	}

	pair := game.chooseAIPair()
	if pair[0] == pair[1] || pair[0] < 0 || pair[1] >= len(game.board.cards) {
		t.Fatalf("invalid random card pair: %v", pair)
	}
}

func TestMatchGameAwardsPairAndChangesTurnAfterMiss(t *testing.T) {
	game := &MatchGame{
		board: Board{
			cards:  []Card{{face: 1}, {face: 2}, {face: 1}, {face: 3}, {face: 2}, {face: 3}},
			first:  -1,
			second: -1,
		},
		turn:     PlayerHuman,
		aiMemory: make([]int, 6),
	}

	_, _ = game.RevealHuman(0)
	if result, _ := game.RevealHuman(2); result != FlipMatched {
		t.Fatalf("got %v, want a matching pair", result)
	}
	if game.humanPairs != 1 || game.turn != PlayerHuman {
		t.Fatalf("match should award human a pair and keep the turn: pairs=%d turn=%d", game.humanPairs, game.turn)
	}

	_, _ = game.RevealHuman(1)
	if result, _ := game.RevealHuman(3); result != FlipMismatch {
		t.Fatalf("got %v, want mismatch", result)
	}
	game.Update(1)
	if game.turn != PlayerAI {
		t.Fatalf("turn after a resolved miss = %d, want AI", game.turn)
	}
	if game.aiMemory[1] != 2 || game.aiMemory[3] != 3 {
		t.Fatalf("AI did not remember revealed cards: %v", game.aiMemory)
	}
}

func TestAIPlaysRememberedPairAndKeepsTurnOnSuccess(t *testing.T) {
	game := &MatchGame{
		board: Board{
			cards:  []Card{{face: 1}, {face: 1}, {face: 2}, {face: 3}},
			first:  -1,
			second: -1,
		},
		turn:     PlayerAI,
		aiLevel:  100,
		aiMemory: []int{1, 1, -1, -1},
		aiPlan:   [2]int{-1, -1},
		rng:      rand.New(rand.NewSource(7)),
	}

	if result, _ := game.Update(0); result != FlipOpened {
		t.Fatalf("first AI flip = %v, want opened", result)
	}
	result, pair := game.Update(0.5)
	if result != FlipMatched {
		t.Fatalf("second AI flip = %v, want match", result)
	}
	if game.aiPairs != 1 || game.turn != PlayerAI || pair[0] == pair[1] {
		t.Fatalf("AI match state: pairs=%d turn=%d pair=%v", game.aiPairs, game.turn, pair)
	}
}

func TestMatchEffectBurstsAndExpires(t *testing.T) {
	var effect MatchEffect
	effect.Burst(image.Pt(10, 20), image.Pt(30, 40))
	if len(effect.sparks) != 64 {
		t.Fatalf("successful match created %d particles, want 64", len(effect.sparks))
	}
	colors := make(map[int]bool)
	for _, spark := range effect.sparks {
		colors[spark.colorID] = true
	}
	if len(colors) < 8 {
		t.Fatalf("effect uses %d colors, want a colorful burst", len(colors))
	}
	effect.Update(effectDuration)
	if len(effect.sparks) != 0 {
		t.Fatalf("effect still has %d particles after its lifetime", len(effect.sparks))
	}
}

package main

import (
	"image"
	"math/rand"
	"testing"
)

func baccaratTestCard(rank int) PokerCard {
	return PokerCard{Rank: rank, Suit: 0}
}

func TestBaccaratCardValuesAndTotals(t *testing.T) {
	cases := []struct {
		rank int
		want int
	}{
		{2, 2}, {9, 9}, {10, 0}, {11, 0}, {12, 0}, {13, 0}, {14, 1},
	}
	for _, tc := range cases {
		if got := baccaratCardValue(baccaratTestCard(tc.rank)); got != tc.want {
			t.Errorf("value of rank %d = %d, want %d", tc.rank, got, tc.want)
		}
	}

	hand := []PokerCard{baccaratTestCard(14), baccaratTestCard(9)}
	if got := baccaratTotal(hand); got != 0 {
		t.Errorf("ace + nine total = %d, want 0", got)
	}
	hand = []PokerCard{baccaratTestCard(13), baccaratTestCard(12), baccaratTestCard(7)}
	if got := baccaratTotal(hand); got != 7 {
		t.Errorf("two court cards + seven total = %d, want 7", got)
	}
}

func TestBaccaratNaturalStopsBothHands(t *testing.T) {
	deck := []PokerCard{
		baccaratTestCard(4), baccaratTestCard(4), // player 8
		baccaratTestCard(4), baccaratTestCard(5), // banker 9
		baccaratTestCard(2), baccaratTestCard(2),
	}
	round := playBaccaratRound(deck)
	if len(round.playerHand) != 2 || len(round.bankerHand) != 2 {
		t.Fatalf("natural should not draw: player %d cards, banker %d cards", len(round.playerHand), len(round.bankerHand))
	}
	if round.playerTotal != 8 || round.bankerTotal != 9 {
		t.Fatalf("natural totals = %d/%d, want 8/9", round.playerTotal, round.bankerTotal)
	}
	if round.winner != BaccaratBanker {
		t.Fatalf("natural winner = %v, want banker", round.winner)
	}
}

func TestBaccaratThirdCardTableau(t *testing.T) {
	roundDeck := func(player, banker []PokerCard, playerThird, bankerThird PokerCard) []PokerCard {
		return []PokerCard{player[0], banker[0], player[1], banker[1], playerThird, bankerThird}
	}
	cases := []struct {
		name            string
		player          []PokerCard
		banker          []PokerCard
		third           PokerCard
		bankerThirdCard PokerCard
		wantPlayer      int
		wantBanker      int
		playerCards     int
		bankerCards     int
		playerThird     int
		bankerThird     int
		winner          BaccaratBet
	}{
		{
			name:            "player stands on 6, banker draws on 5",
			player:          []PokerCard{baccaratTestCard(2), baccaratTestCard(4)},
			banker:          []PokerCard{baccaratTestCard(2), baccaratTestCard(3)},
			third:           baccaratTestCard(5),
			bankerThirdCard: baccaratTestCard(5),
			wantPlayer:      6, wantBanker: 0,
			playerCards: 2, bankerCards: 3,
			playerThird: -1, bankerThird: 5,
			winner: BaccaratPlayer,
		},
		{
			name:            "banker on 4 ignores player third of 8",
			player:          []PokerCard{baccaratTestCard(2), baccaratTestCard(3)},
			banker:          []PokerCard{baccaratTestCard(2), baccaratTestCard(2)},
			third:           baccaratTestCard(8),
			bankerThirdCard: baccaratTestCard(2),
			wantPlayer:      3, wantBanker: 4,
			playerCards: 3, bankerCards: 2,
			playerThird: 8, bankerThird: -1,
			winner: BaccaratBanker,
		},
		{
			name:            "banker on 3 ignores player third of 8",
			player:          []PokerCard{baccaratTestCard(2), baccaratTestCard(14)},
			banker:          []PokerCard{baccaratTestCard(2), baccaratTestCard(14)},
			third:           baccaratTestCard(8),
			bankerThirdCard: baccaratTestCard(2),
			wantPlayer:      1, wantBanker: 3,
			playerCards: 3, bankerCards: 2,
			playerThird: 8, bankerThird: -1,
			winner: BaccaratBanker,
		},
		{
			name:            "banker on 6 draws on player third of 7",
			player:          []PokerCard{baccaratTestCard(14), baccaratTestCard(2)},
			banker:          []PokerCard{baccaratTestCard(3), baccaratTestCard(3)},
			third:           baccaratTestCard(7),
			bankerThirdCard: baccaratTestCard(14),
			wantPlayer:      0, wantBanker: 7,
			playerCards: 3, bankerCards: 3,
			playerThird: 7, bankerThird: 1,
			winner: BaccaratBanker,
		},
		{
			name:            "banker on 6 stands against player third of 5",
			player:          []PokerCard{baccaratTestCard(14), baccaratTestCard(2)},
			banker:          []PokerCard{baccaratTestCard(3), baccaratTestCard(3)},
			third:           baccaratTestCard(5),
			bankerThirdCard: baccaratTestCard(2),
			wantPlayer:      8, wantBanker: 6,
			playerCards: 3, bankerCards: 2,
			playerThird: 5, bankerThird: -1,
			winner: BaccaratPlayer,
		},
		{
			name:            "banker on 7 always stands",
			player:          []PokerCard{baccaratTestCard(14), baccaratTestCard(2)},
			banker:          []PokerCard{baccaratTestCard(3), baccaratTestCard(4)},
			third:           baccaratTestCard(6),
			bankerThirdCard: baccaratTestCard(2),
			wantPlayer:      9, wantBanker: 7,
			playerCards: 3, bankerCards: 2,
			playerThird: 6, bankerThird: -1,
			winner: BaccaratPlayer,
		},
	}

	for _, tc := range cases {
		round := playBaccaratRound(roundDeck(tc.player, tc.banker, tc.third, tc.bankerThirdCard))
		if len(round.playerHand) != tc.playerCards || len(round.bankerHand) != tc.bankerCards {
			t.Errorf("%s: card counts = %d/%d, want %d/%d", tc.name, len(round.playerHand), len(round.bankerHand), tc.playerCards, tc.bankerCards)
		}
		if round.playerTotal != tc.wantPlayer || round.bankerTotal != tc.wantBanker {
			t.Errorf("%s: totals = %d/%d, want %d/%d", tc.name, round.playerTotal, round.bankerTotal, tc.wantPlayer, tc.wantBanker)
		}
		if round.playerThird != tc.playerThird || round.bankerThird != tc.bankerThird {
			t.Errorf("%s: third cards = %d/%d, want %d/%d", tc.name, round.playerThird, round.bankerThird, tc.playerThird, tc.bankerThird)
		}
		if round.winner != tc.winner {
			t.Errorf("%s: winner = %v, want %v", tc.name, round.winner, tc.winner)
		}
	}
}

func TestBaccaratPayouts(t *testing.T) {
	cases := []struct {
		bet    BaccaratBet
		amount int
		winner BaccaratBet
		want   int
	}{
		{BaccaratPlayer, 100, BaccaratPlayer, 100},
		{BaccaratBanker, 100, BaccaratBanker, 95},
		{BaccaratPlayer, 100, BaccaratBanker, -100},
		{BaccaratBanker, 100, BaccaratPlayer, -100},
		{BaccaratTie, 30, BaccaratTie, 240},
		{BaccaratTie, 30, BaccaratPlayer, -30},
		{BaccaratPlayer, 100, BaccaratTie, 0},
		{BaccaratBanker, 100, BaccaratTie, 0},
	}
	for _, tc := range cases {
		if got := baccaratNetChange(tc.bet, tc.amount, tc.winner); got != tc.want {
			t.Errorf("net for bet %v amount %d winner %v = %d, want %d", tc.bet, tc.amount, tc.winner, got, tc.want)
		}
	}
}

func TestBaccaratGameSettlesBetAndTracksHistory(t *testing.T) {
	game := NewBaccaratGame(rand.New(rand.NewSource(1)))
	game.SetBetAmount(50)
	if !game.Deal(BaccaratPlayer) {
		t.Fatal("first deal should succeed")
	}
	if game.rounds != 1 || len(game.history) != 1 {
		t.Fatalf("rounds/history = %d/%d, want 1/1", game.rounds, len(game.history))
	}
	if game.chips != baccaratStartingChips+game.lastNet {
		t.Fatalf("chips = %d, want %d", game.chips, baccaratStartingChips+game.lastNet)
	}
	if game.lastAmount != 50 || game.lastBet != BaccaratPlayer {
		t.Fatalf("settled bet = %v/%d, want player/50", game.lastBet, game.lastAmount)
	}
	if !game.Deal(BaccaratBanker) {
		t.Fatal("second deal should succeed")
	}
	if game.rounds != 2 || len(game.history) != 2 {
		t.Fatalf("rounds/history after second deal = %d/%d, want 2/2", game.rounds, len(game.history))
	}
}

func TestBaccaratBetLimitsAndBrokeState(t *testing.T) {
	game := NewBaccaratGame(rand.New(rand.NewSource(2)))
	game.SetBetAmount(1)
	if game.betAmount != baccaratMinBet {
		t.Fatalf("minimum bet = %d, want %d", game.betAmount, baccaratMinBet)
	}
	game.SetBetAmount(999999)
	if game.betAmount != baccaratStartingChips {
		t.Fatalf("maximum bet = %d, want %d", game.betAmount, baccaratStartingChips)
	}

	game.chips = baccaratMinBet - 1
	if game.Deal(BaccaratPlayer) {
		t.Fatal("deal should fail without enough chips")
	}
	if !game.finished {
		t.Fatal("game should be finished once chips are below the minimum bet")
	}
}

func TestBaccaratAllInBetIsClampedToChips(t *testing.T) {
	game := NewBaccaratGame(rand.New(rand.NewSource(3)))
	game.chips = 40
	game.betAmount = 100
	if !game.Deal(BaccaratTie) {
		t.Fatal("deal should succeed with a short stack")
	}
	if game.lastAmount != 40 {
		t.Fatalf("all-in amount = %d, want 40", game.lastAmount)
	}
}

func TestBaccaratLayoutBounds(t *testing.T) {
	amounts := baccaratAmountBounds()
	for i, bounds := range amounts {
		if bounds.Min.X < 0 || bounds.Max.X > screenWidth ||
			bounds.Min.Y < 0 || bounds.Max.Y > screenHeight {
			t.Errorf("amount button %d is outside the screen: %v", i, bounds)
		}
		for j := i + 1; j < len(amounts); j++ {
			if bounds.Overlaps(amounts[j]) {
				t.Errorf("amount buttons %d and %d overlap", i, j)
			}
		}
	}

	targets := baccaratTargetBounds()
	for i, bounds := range targets {
		if bounds.Min.X < 0 || bounds.Max.X > screenWidth ||
			bounds.Min.Y < 0 || bounds.Max.Y > screenHeight {
			t.Errorf("target button %d is outside the screen: %v", i, bounds)
		}
		for j := i + 1; j < len(targets); j++ {
			if bounds.Overlaps(targets[j]) {
				t.Errorf("target buttons %d and %d overlap", i, j)
			}
		}
	}

	// Cards must fit inside the table and stay clear of the result panel.
	table := image.Rect(120, 96, 840, 340)
	for side := 0; side < 2; side++ {
		for index := 0; index < 3; index++ {
			card := baccaratCardBounds(side, index)
			if !card.In(table) {
				t.Errorf("card %d/%d is outside the table: %v", side, index, card)
			}
		}
	}
}

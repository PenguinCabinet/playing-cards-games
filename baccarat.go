package main

import "math/rand"

const (
	baccaratStartingChips = 1000
	baccaratMinBet        = 10
	baccaratHistorySize   = 8
)

// BaccaratBet is both the side a player can bet on and the outcome of a coup.
type BaccaratBet int

const (
	BaccaratPlayer BaccaratBet = iota
	BaccaratBanker
	BaccaratTie
)

var baccaratBetNames = [...]string{"PLAYER", "BANKER", "TIE"}

type BaccaratRound struct {
	playerHand  []PokerCard
	bankerHand  []PokerCard
	playerTotal int
	bankerTotal int
	playerThird int
	bankerThird int
	winner      BaccaratBet
}

func (r BaccaratRound) natural() bool {
	return len(r.playerHand) == 2 && len(r.bankerHand) == 2 &&
		(r.playerTotal >= 8 || r.bankerTotal >= 8)
}

func baccaratCardValue(card PokerCard) int {
	switch {
	case card.Rank >= 2 && card.Rank <= 9:
		return card.Rank
	case card.Rank == 14:
		return 1
	default:
		return 0
	}
}

func baccaratTotal(cards []PokerCard) int {
	total := 0
	for _, card := range cards {
		total += baccaratCardValue(card)
	}
	return total % 10
}

// playBaccaratRound applies the fixed punto banco drawing tableau. The deck
// order is player, banker, player, banker, then up to one card per hand.
func playBaccaratRound(deck []PokerCard) BaccaratRound {
	round := BaccaratRound{
		playerHand:  []PokerCard{deck[0], deck[2]},
		bankerHand:  []PokerCard{deck[1], deck[3]},
		playerThird: -1,
		bankerThird: -1,
	}
	round.playerTotal = baccaratTotal(round.playerHand)
	round.bankerTotal = baccaratTotal(round.bankerHand)

	if round.playerTotal >= 8 || round.bankerTotal >= 8 {
		round.winner = baccaratWinner(round.playerTotal, round.bankerTotal)
		return round
	}

	nextCard := 4
	if round.playerTotal <= 5 {
		card := deck[nextCard]
		nextCard++
		round.playerHand = append(round.playerHand, card)
		round.playerThird = baccaratCardValue(card)
		round.playerTotal = baccaratTotal(round.playerHand)
	}

	bankerDraws := false
	if round.playerThird < 0 {
		// Player stood on 6 or 7; the banker follows the simple rule.
		bankerDraws = round.bankerTotal <= 5
	} else {
		switch {
		case round.bankerTotal <= 2:
			bankerDraws = true
		case round.bankerTotal == 3:
			bankerDraws = round.playerThird != 8
		case round.bankerTotal == 4:
			bankerDraws = round.playerThird >= 2 && round.playerThird <= 7
		case round.bankerTotal == 5:
			bankerDraws = round.playerThird >= 4 && round.playerThird <= 7
		case round.bankerTotal == 6:
			bankerDraws = round.playerThird == 6 || round.playerThird == 7
		}
	}
	if bankerDraws {
		card := deck[nextCard]
		round.bankerHand = append(round.bankerHand, card)
		round.bankerThird = baccaratCardValue(card)
		round.bankerTotal = baccaratTotal(round.bankerHand)
	}

	round.winner = baccaratWinner(round.playerTotal, round.bankerTotal)
	return round
}

func baccaratWinner(playerTotal, bankerTotal int) BaccaratBet {
	switch {
	case playerTotal > bankerTotal:
		return BaccaratPlayer
	case bankerTotal > playerTotal:
		return BaccaratBanker
	default:
		return BaccaratTie
	}
}

// baccaratNetChange returns the profit or loss for the given bet. A tie pushes
// Player and Banker stakes, and a winning Banker bet pays 95% after commission.
func baccaratNetChange(bet BaccaratBet, amount int, winner BaccaratBet) int {
	if winner == BaccaratTie {
		if bet == BaccaratTie {
			return amount * 8
		}
		return 0
	}
	if bet == BaccaratTie {
		return -amount
	}
	if bet != winner {
		return -amount
	}
	if bet == BaccaratBanker {
		return amount * 95 / 100
	}
	return amount
}

type BaccaratGame struct {
	playerHand  []PokerCard
	bankerHand  []PokerCard
	playerTotal int
	bankerTotal int
	playerThird int
	bankerThird int

	chips     int
	betAmount int

	lastBet    BaccaratBet
	lastAmount int
	lastWinner BaccaratBet
	lastNet    int
	roundOver  bool
	finished   bool
	rounds     int
	history    []BaccaratBet
	rng        *rand.Rand
}

func NewBaccaratGame(rng *rand.Rand) *BaccaratGame {
	return &BaccaratGame{
		chips:       baccaratStartingChips,
		betAmount:   baccaratMinBet,
		playerThird: -1,
		bankerThird: -1,
		rng:         rng,
	}
}

func (g *BaccaratGame) SetBetAmount(amount int) {
	if amount < baccaratMinBet {
		amount = baccaratMinBet
	}
	if amount > g.chips {
		amount = g.chips
	}
	g.betAmount = amount
}

// Deal resolves one coup and settles the selected bet. After a result, calling
// Deal again starts the next coup.
func (g *BaccaratGame) Deal(bet BaccaratBet) bool {
	if g.finished {
		return false
	}
	if g.chips < baccaratMinBet {
		g.finished = true
		return false
	}
	if bet < BaccaratPlayer || bet > BaccaratTie {
		return false
	}
	amount := g.betAmount
	if amount < baccaratMinBet {
		amount = baccaratMinBet
	}
	if amount > g.chips {
		amount = g.chips
	}
	if amount < baccaratMinBet {
		g.finished = true
		return false
	}

	round := playBaccaratRound(g.shuffledDeck())
	g.playerHand = round.playerHand
	g.bankerHand = round.bankerHand
	g.playerTotal = round.playerTotal
	g.bankerTotal = round.bankerTotal
	g.playerThird = round.playerThird
	g.bankerThird = round.bankerThird
	g.lastBet = bet
	g.lastAmount = amount
	g.lastWinner = round.winner
	g.lastNet = baccaratNetChange(bet, amount, round.winner)
	g.chips += g.lastNet
	g.betAmount = amount
	g.roundOver = true
	g.rounds++
	g.history = append(g.history, round.winner)
	if len(g.history) > baccaratHistorySize {
		g.history = g.history[len(g.history)-baccaratHistorySize:]
	}
	if g.chips < baccaratMinBet {
		g.finished = true
	}
	return true
}

func (g *BaccaratGame) shuffledDeck() []PokerCard {
	deck := make([]PokerCard, 0, 52)
	for suit := range pokerSuitNames {
		for rank := range pokerRankNames {
			deck = append(deck, PokerCard{Rank: rank + 2, Suit: suit})
		}
	}
	g.rng.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
	return deck
}

func (g *BaccaratGame) winningHandIsPlayer() bool {
	return g.roundOver && g.lastWinner == BaccaratPlayer
}

func (g *BaccaratGame) winningHandIsBanker() bool {
	return g.roundOver && g.lastWinner == BaccaratBanker
}

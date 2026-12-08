package main

import "math/rand"

const (
	speedHandSize           = 5
	speedStockSize          = 15
	speedLaneCount          = 2
	speedAIBaseDelay        = 1.15
	speedAIDifficultyFactor = 0.014
	speedAIJitter           = 0.25
)

// SpeedGame contains the shared, real-time state for a two-player game of
// Speed. Hands and stocks are indexed by Player; the end of each center slice
// is its face-up card.
type SpeedGame struct {
	hands       [2][]PokerCard
	stocks      [2][]PokerCard
	center      [speedLaneCount][]PokerCard
	reserve     [speedLaneCount][]PokerCard
	aiLevel     int
	aiWait      float64
	blockedFor  float64
	finished    bool
	winner      Player
	rng         *rand.Rand
	humanPlayed int
	aiPlayed    int
}

func NewSpeedGame(rng *rand.Rand, aiLevel int) *SpeedGame {
	if aiLevel < 0 {
		aiLevel = 0
	} else if aiLevel > 100 {
		aiLevel = 100
	}

	deck := make([]PokerCard, 0, 52)
	for suit := range pokerSuitNames {
		for rank := range pokerRankNames {
			deck = append(deck, PokerCard{Rank: rank + 2, Suit: suit})
		}
	}
	rng.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})

	game := &SpeedGame{aiLevel: aiLevel, rng: rng}
	offset := 0
	for player := range game.hands {
		game.hands[player] = append(game.hands[player], deck[offset:offset+speedHandSize]...)
		offset += speedHandSize
	}
	for player := range game.stocks {
		game.stocks[player] = append(game.stocks[player], deck[offset:offset+speedStockSize]...)
		offset += speedStockSize
	}
	for lane := range game.center {
		game.center[lane] = append(game.center[lane], deck[offset])
		game.reserve[lane] = append(game.reserve[lane], deck[offset+1:offset+6]...)
		offset += 6
	}
	game.aiWait = game.aiReactionDelay()
	return game
}

func (g *SpeedGame) CanPlay(player Player) bool {
	if player < PlayerHuman || player > PlayerAI {
		return false
	}
	for handIndex := range g.hands[player] {
		if g.CanPlayCard(player, handIndex) {
			return true
		}
	}
	return false
}

func (g *SpeedGame) CanPlayCard(player Player, handIndex int) bool {
	if player < PlayerHuman || player > PlayerAI || handIndex < 0 || handIndex >= len(g.hands[player]) {
		return false
	}
	card := g.hands[player][handIndex]
	for lane := range g.center {
		if speedCardsAdjacent(card, g.topCard(lane)) {
			return true
		}
	}
	return false
}

func (g *SpeedGame) CanAnyonePlay() bool {
	return g.CanPlay(PlayerHuman) || g.CanPlay(PlayerAI)
}

func (g *SpeedGame) topCard(lane int) PokerCard {
	pile := g.center[lane]
	return pile[len(pile)-1]
}

func speedCardsAdjacent(first, second PokerCard) bool {
	difference := first.Rank - second.Rank
	if difference < 0 {
		difference = -difference
	}
	return difference == 1 || difference == 12 // A and K are adjacent.
}

// PlayCard places a card from a player's hand onto a center lane and refills
// the hand from its stock immediately, up to five cards.
func (g *SpeedGame) PlayCard(player Player, handIndex, lane int) bool {
	if g.finished || player < PlayerHuman || player > PlayerAI || handIndex < 0 || handIndex >= len(g.hands[player]) ||
		lane < 0 || lane >= len(g.center) {
		return false
	}
	card := g.hands[player][handIndex]
	if !speedCardsAdjacent(card, g.topCard(lane)) {
		return false
	}

	g.hands[player] = append(g.hands[player][:handIndex], g.hands[player][handIndex+1:]...)
	g.center[lane] = append(g.center[lane], card)
	if player == PlayerHuman {
		g.humanPlayed++
	} else {
		g.aiPlayed++
	}
	for len(g.hands[player]) < speedHandSize && len(g.stocks[player]) > 0 {
		last := len(g.stocks[player]) - 1
		g.hands[player] = append(g.hands[player], g.stocks[player][last])
		g.stocks[player] = g.stocks[player][:last]
	}
	if len(g.hands[player]) == 0 && len(g.stocks[player]) == 0 {
		g.finished = true
		g.winner = player
	}
	g.blockedFor = 0
	return true
}

// AdvanceCenter flips one reserve card onto each center lane. When a reserve
// is exhausted, its played cards are shuffled to make a new reserve first.
// It is only legal after both players are out of moves.
func (g *SpeedGame) AdvanceCenter() bool {
	if g.finished || g.CanAnyonePlay() {
		return false
	}
	for lane := range g.center {
		if len(g.reserve[lane]) == 0 {
			g.reserve[lane] = append(g.reserve[lane], g.center[lane]...)
			g.center[lane] = g.center[lane][:0]
			g.rng.Shuffle(len(g.reserve[lane]), func(i, j int) {
				g.reserve[lane][i], g.reserve[lane][j] = g.reserve[lane][j], g.reserve[lane][i]
			})
		}
		last := len(g.reserve[lane]) - 1
		g.center[lane] = append(g.center[lane], g.reserve[lane][last])
		g.reserve[lane] = g.reserve[lane][:last]
	}
	g.blockedFor = 0
	g.aiWait = g.aiReactionDelay()
	return true
}

func (g *SpeedGame) Update(delta float64) {
	if g.finished {
		return
	}
	if !g.CanAnyonePlay() {
		g.blockedFor += delta
		if g.blockedFor >= 0.65 {
			g.AdvanceCenter()
		}
		return
	}
	g.blockedFor = 0
	if !g.CanPlay(PlayerAI) {
		g.aiWait = g.aiReactionDelay()
		return
	}
	g.aiWait -= delta
	if g.aiWait > 0 {
		return
	}
	if handIndex, lane, ok := g.chooseAIMove(); ok {
		g.PlayCard(PlayerAI, handIndex, lane)
	}
	g.aiWait = g.aiReactionDelay()
}

// aiReactionDelay is sampled at game start and after every AI play, so each
// successful move is followed by a full, difficulty-scaled pause.
func (g *SpeedGame) aiReactionDelay() float64 {
	// The difficulty slider controls how quickly the AI reacts and, at higher
	// levels, how often it prefers a move that leaves follow-up plays.
	minimum, maximum := speedAIReactionDelayBounds(g.aiLevel)
	return minimum + g.rng.Float64()*(maximum-minimum)
}

func speedAIReactionDelayBounds(level int) (minimum, maximum float64) {
	if level < 0 {
		level = 0
	} else if level > 100 {
		level = 100
	}
	minimum = speedAIBaseDelay + float64(100-level)*speedAIDifficultyFactor
	return minimum, minimum + speedAIJitter
}

func (g *SpeedGame) chooseAIMove() (handIndex, lane int, ok bool) {
	type move struct {
		handIndex int
		lane      int
		followups int
	}
	moves := make([]move, 0)
	for handIndex, card := range g.hands[PlayerAI] {
		for lane := range g.center {
			if !speedCardsAdjacent(card, g.topCard(lane)) {
				continue
			}
			followups := 0
			for otherIndex, other := range g.hands[PlayerAI] {
				if otherIndex != handIndex && speedCardsAdjacent(other, card) {
					followups++
				}
			}
			moves = append(moves, move{handIndex: handIndex, lane: lane, followups: followups})
		}
	}
	if len(moves) == 0 {
		return 0, 0, false
	}
	if g.aiLevel < 50 {
		selected := moves[g.rng.Intn(len(moves))]
		return selected.handIndex, selected.lane, true
	}

	best := make([]move, 0, len(moves))
	bestFollowups := -1
	for _, candidate := range moves {
		if candidate.followups > bestFollowups {
			bestFollowups = candidate.followups
			best = best[:0]
		}
		if candidate.followups == bestFollowups {
			best = append(best, candidate)
		}
	}
	selected := best[g.rng.Intn(len(best))]
	return selected.handIndex, selected.lane, true
}

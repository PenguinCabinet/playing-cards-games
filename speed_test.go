package main

import (
	"image"
	"math/rand"
	"testing"
)

func TestNewSpeedGameDealsAll52Cards(t *testing.T) {
	game := NewSpeedGame(rand.New(rand.NewSource(2)), 50)
	seen := make(map[PokerCard]bool)
	add := func(cards []PokerCard) {
		t.Helper()
		for _, card := range cards {
			if seen[card] {
				t.Fatalf("duplicate card in deal: %+v", card)
			}
			seen[card] = true
		}
	}
	for player := range game.hands {
		if len(game.hands[player]) != speedHandSize || len(game.stocks[player]) != speedStockSize {
			t.Fatalf("player %d has hand=%d stock=%d", player, len(game.hands[player]), len(game.stocks[player]))
		}
		add(game.hands[player])
		add(game.stocks[player])
	}
	for lane := range game.center {
		if len(game.center[lane]) != 1 || len(game.reserve[lane]) != 5 {
			t.Fatalf("lane %d has center=%d reserve=%d", lane, len(game.center[lane]), len(game.reserve[lane]))
		}
		add(game.center[lane])
		add(game.reserve[lane])
	}
	if len(seen) != 52 {
		t.Fatalf("dealt %d distinct cards, want 52", len(seen))
	}
	if game.aiLevel != 50 {
		t.Fatalf("AI level = %d, want 50", game.aiLevel)
	}
}

func TestSpeedCardsMustBeOneRankApartAndAceWraps(t *testing.T) {
	for _, test := range []struct {
		first, second int
		want          bool
	}{
		{first: 5, second: 6, want: true},
		{first: 6, second: 5, want: true},
		{first: 14, second: 2, want: true},
		{first: 2, second: 14, want: true},
		{first: 14, second: 13, want: true},
		{first: 8, second: 8, want: false},
		{first: 5, second: 7, want: false},
	} {
		got := speedCardsAdjacent(PokerCard{Rank: test.first}, PokerCard{Rank: test.second})
		if got != test.want {
			t.Errorf("ranks %d and %d adjacent = %v, want %v", test.first, test.second, got, test.want)
		}
	}
}

func TestSpeedPlayRefillsHandAndRejectsIllegalCards(t *testing.T) {
	game := &SpeedGame{
		hands: [2][]PokerCard{
			{{Rank: 7, Suit: 0}, {Rank: 2, Suit: 1}},
			{{Rank: 3, Suit: 2}},
		},
		stocks: [2][]PokerCard{
			{{Rank: 9, Suit: 0}, {Rank: 10, Suit: 0}},
			nil,
		},
		center: [2][]PokerCard{
			{{Rank: 6, Suit: 3}},
			{{Rank: 11, Suit: 2}},
		},
		rng: rand.New(rand.NewSource(1)),
	}

	if game.PlayCard(PlayerHuman, 1, 0) {
		t.Fatal("illegal card should not be accepted")
	}
	if len(game.hands[PlayerHuman]) != 2 || len(game.center[0]) != 1 {
		t.Fatal("rejected play changed the game")
	}
	if !game.PlayCard(PlayerHuman, 0, 0) {
		t.Fatal("rank 7 should be playable on rank 6")
	}
	if len(game.hands[PlayerHuman]) != 3 || game.hands[PlayerHuman][1].Rank != 10 || game.hands[PlayerHuman][2].Rank != 9 {
		t.Fatalf("hand refill was incorrect: hand=%v", game.hands[PlayerHuman])
	}
	if len(game.stocks[PlayerHuman]) != 0 || game.topCard(0).Rank != 7 || game.humanPlayed != 1 {
		t.Fatalf("play state: stock=%v top=%v played=%d", game.stocks[PlayerHuman], game.topCard(0), game.humanPlayed)
	}
}

func TestSpeedLastCardWinsOnlyAfterStockIsEmpty(t *testing.T) {
	game := &SpeedGame{
		hands: [2][]PokerCard{
			{{Rank: 8, Suit: 0}},
			{{Rank: 3, Suit: 1}},
		},
		center: [2][]PokerCard{
			{{Rank: 7, Suit: 0}},
			{{Rank: 10, Suit: 0}},
		},
		rng: rand.New(rand.NewSource(1)),
	}
	if !game.PlayCard(PlayerHuman, 0, 0) || !game.finished || game.winner != PlayerHuman {
		t.Fatalf("last card should finish the game for the human: finished=%v winner=%v", game.finished, game.winner)
	}
	if game.PlayCard(PlayerAI, 0, 1) {
		t.Fatal("moves should not be accepted after the game is over")
	}

	game.finished = false
	game.winner = PlayerHuman
	game.hands[PlayerHuman] = []PokerCard{{Rank: 8}, {Rank: 9}}
	game.stocks[PlayerHuman] = []PokerCard{{Rank: 11}}
	game.center[0] = []PokerCard{{Rank: 7}}
	if !game.PlayCard(PlayerHuman, 0, 0) || game.finished {
		t.Fatal("having a stock card should prevent an early win")
	}
	if len(game.hands[PlayerHuman]) != 2 || len(game.stocks[PlayerHuman]) != 0 {
		t.Fatalf("last stock card should replenish hand: hand=%d stock=%d", len(game.hands[PlayerHuman]), len(game.stocks[PlayerHuman]))
	}
}

func TestSpeedCenterOnlyAdvancesWhenBothPlayersAreBlocked(t *testing.T) {
	game := &SpeedGame{
		hands: [2][]PokerCard{
			{{Rank: 2, Suit: 0}},
			{{Rank: 9, Suit: 1}},
		},
		center: [2][]PokerCard{
			{{Rank: 6, Suit: 0}},
			{{Rank: 10, Suit: 0}},
		},
		reserve: [2][]PokerCard{
			{{Rank: 7, Suit: 0}},
			{{Rank: 8, Suit: 0}},
		},
		rng: rand.New(rand.NewSource(4)),
	}
	if game.AdvanceCenter() {
		t.Fatal("center should not advance while a player has a legal move")
	}
	game.hands[PlayerAI][0].Rank = 3
	if game.CanAnyonePlay() {
		t.Fatal("fixture should block both players")
	}
	if !game.AdvanceCenter() {
		t.Fatal("blocked game should flip new center cards")
	}
	if game.topCard(0).Rank != 7 || game.topCard(1).Rank != 8 {
		t.Fatalf("new center cards = %d, %d", game.topCard(0).Rank, game.topCard(1).Rank)
	}
	if len(game.reserve[0]) != 0 || len(game.reserve[1]) != 0 {
		t.Fatal("flipped reserve cards should be removed from reserve")
	}
}

func TestSpeedRecyclesCenterCardsIntoReserve(t *testing.T) {
	game := &SpeedGame{
		hands: [2][]PokerCard{
			{{Rank: 2, Suit: 0}},
			{{Rank: 12, Suit: 1}},
		},
		center: [2][]PokerCard{
			{{Rank: 4, Suit: 0}, {Rank: 5, Suit: 1}},
			{{Rank: 7, Suit: 2}, {Rank: 8, Suit: 3}},
		},
		rng: rand.New(rand.NewSource(4)),
	}
	if !game.AdvanceCenter() {
		t.Fatal("blocked game should recycle and flip center cards")
	}
	for lane := range game.center {
		if len(game.center[lane]) != 1 || len(game.reserve[lane]) != 1 {
			t.Fatalf("lane %d after recycle: center=%v reserve=%v", lane, game.center[lane], game.reserve[lane])
		}
		if game.topCard(lane).Rank == 0 {
			t.Fatalf("lane %d has an invalid face-up card", lane)
		}
	}
}

func TestSpeedAIChoosesAndPlaysLegalMove(t *testing.T) {
	game := &SpeedGame{
		hands: [2][]PokerCard{
			{{Rank: 2, Suit: 0}},
			{{Rank: 6, Suit: 1}, {Rank: 12, Suit: 0}},
		},
		stocks: [2][]PokerCard{
			nil,
			{{Rank: 8, Suit: 2}},
		},
		center: [2][]PokerCard{
			{{Rank: 5, Suit: 0}},
			{{Rank: 10, Suit: 0}},
		},
		aiLevel: 100,
		aiWait:  0,
		rng:     rand.New(rand.NewSource(1)),
	}
	handIndex, lane, ok := game.chooseAIMove()
	if !ok || !speedCardsAdjacent(game.hands[PlayerAI][handIndex], game.topCard(lane)) {
		t.Fatalf("AI chose an invalid move: hand=%d lane=%d ok=%v", handIndex, lane, ok)
	}
	game.Update(0.1)
	if game.aiPlayed != 1 || len(game.hands[PlayerAI]) != 2 {
		t.Fatalf("AI did not play and replenish: played=%d hand=%v", game.aiPlayed, game.hands[PlayerAI])
	}
	if game.aiWait < speedAIBaseDelay || game.aiWait >= speedAIBaseDelay+speedAIJitter {
		t.Fatalf("AI did not pause after playing at level 100: wait=%0.3fs", game.aiWait)
	}
}

func TestSpeedAIWaitDurationScalesWithDifficulty(t *testing.T) {
	waitFor := func(level int) float64 {
		game := &SpeedGame{
			aiLevel: level,
			rng:     rand.New(rand.NewSource(12)),
		}
		return game.aiReactionDelay()
	}
	easy, medium, hard := waitFor(0), waitFor(50), waitFor(100)
	if easy < 2.55 || easy >= 2.55+speedAIJitter {
		t.Errorf("0%% AI delay = %0.3fs, want 2.55..2.80s", easy)
	}
	if medium < 1.85 || medium >= 1.85+speedAIJitter {
		t.Errorf("50%% AI delay = %0.3fs, want 1.85..2.10s", medium)
	}
	if hard < 1.15 || hard >= 1.15+speedAIJitter {
		t.Errorf("100%% AI delay = %0.3fs, want 1.15..1.40s", hard)
	}
	if easy <= medium || medium <= hard {
		t.Fatalf("AI delay should shrink as difficulty rises: 0%%=%0.3fs 50%%=%0.3fs 100%%=%0.3fs", easy, medium, hard)
	}
}

func TestSpeedSpaceActionPlaysHumanCardWhenAvailable(t *testing.T) {
	state := &SpeedState{
		game: &SpeedGame{
			hands: [2][]PokerCard{
				{{Rank: 7, Suit: 0}},
				{{Rank: 2, Suit: 1}},
			},
			center: [2][]PokerCard{
				{{Rank: 6, Suit: 0}},
				{{Rank: 10, Suit: 0}},
			},
			rng: rand.New(rand.NewSource(3)),
		},
	}
	state.performSpeedAction()
	if state.game.humanPlayed != 1 || state.game.topCard(0).Rank != 7 {
		t.Fatalf("Space action did not play a legal human card: played=%d top=%d", state.game.humanPlayed, state.game.topCard(0).Rank)
	}
}

func TestSpeedSpaceActionAdvancesCenterWhenBlocked(t *testing.T) {
	state := &SpeedState{
		game: &SpeedGame{
			hands: [2][]PokerCard{
				{{Rank: 2, Suit: 0}},
				{{Rank: 3, Suit: 1}},
			},
			center: [2][]PokerCard{
				{{Rank: 6, Suit: 0}},
				{{Rank: 10, Suit: 0}},
			},
			reserve: [2][]PokerCard{
				{{Rank: 7, Suit: 0}},
				{{Rank: 8, Suit: 0}},
			},
			rng: rand.New(rand.NewSource(5)),
		},
	}
	state.performSpeedAction()
	if state.game.topCard(0).Rank != 7 || state.game.topCard(1).Rank != 8 {
		t.Fatalf("Space action did not advance both center piles: top=%d,%d", state.game.topCard(0).Rank, state.game.topCard(1).Rank)
	}
}

func TestSpeedLayoutIsVisibleAndControlsDoNotOverlap(t *testing.T) {
	button := speedAdvanceButtonBounds()
	for i := 0; i < speedHandSize; i++ {
		card := speedHandCardBounds(i)
		if card.Min.X < 0 || card.Max.X > screenWidth || card.Min.Y < 0 || card.Max.Y > screenHeight {
			t.Errorf("hand card %d is outside screen: %v", i, card)
		}
		if card.Overlaps(button) {
			t.Errorf("hand card %d overlaps center advance button: %v", i, card)
		}
		if i > 0 && card.Overlaps(speedHandCardBounds(i-1)) {
			t.Errorf("hand cards %d and %d overlap", i-1, i)
		}
	}
	if button.Overlaps(speedCenterCardBounds(0)) || button.Overlaps(speedCenterCardBounds(1)) {
		t.Fatalf("center advance button overlaps playing piles: %v", button)
	}
	for lane := 0; lane < speedLaneCount; lane++ {
		for _, bounds := range []image.Rectangle{speedCenterCardBounds(lane), speedReserveBounds(lane)} {
			if bounds.Min.X < 0 || bounds.Max.X > screenWidth || bounds.Min.Y < 0 || bounds.Max.Y > screenHeight {
				t.Errorf("speed pile is outside screen: %v", bounds)
			}
		}
	}
}

func TestSpeedRandomPlayConservesDeck(t *testing.T) {
	rng := rand.New(rand.NewSource(91))
	game := NewSpeedGame(rng, 50)
	for range 5000 {
		if game.finished {
			break
		}
		players := []Player{PlayerHuman, PlayerAI}
		rng.Shuffle(len(players), func(i, j int) {
			players[i], players[j] = players[j], players[i]
		})
		played := false
		for _, player := range players {
			moves := make([][2]int, 0)
			for handIndex, card := range game.hands[player] {
				for lane := range game.center {
					if speedCardsAdjacent(card, game.topCard(lane)) {
						moves = append(moves, [2]int{handIndex, lane})
					}
				}
			}
			if len(moves) == 0 {
				continue
			}
			move := moves[rng.Intn(len(moves))]
			if !game.PlayCard(player, move[0], move[1]) {
				t.Fatalf("generated legal move was rejected: player=%d move=%v", player, move)
			}
			played = true
			break
		}
		if !played && !game.AdvanceCenter() {
			t.Fatal("blocked game failed to advance its center cards")
		}
	}

	seen := make(map[PokerCard]bool, 52)
	add := func(cards []PokerCard) {
		t.Helper()
		for _, card := range cards {
			if seen[card] {
				t.Fatalf("duplicate card during play: %+v", card)
			}
			seen[card] = true
		}
	}
	for player := range game.hands {
		add(game.hands[player])
		add(game.stocks[player])
	}
	for lane := range game.center {
		add(game.center[lane])
		add(game.reserve[lane])
	}
	if len(seen) != 52 {
		t.Fatalf("only %d cards remain in game after random play", len(seen))
	}
}

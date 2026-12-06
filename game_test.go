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

func TestTitleGameButtonsAreSeparateAndClickable(t *testing.T) {
	buttons := titleGameButtonBounds()
	if buttons[0].Overlaps(buttons[1]) {
		t.Fatal("game selection buttons should not overlap")
	}
	for _, button := range buttons {
		if !image.Pt(button.Min.X+button.Dx()/2, button.Min.Y+button.Dy()/2).In(button) {
			t.Fatalf("button center is not clickable: %v", button)
		}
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
	for suit := range pokerSuitNames {
		for rank := range pokerRankNames {
			filename := pokerCardFilename(PokerCard{Rank: rank + 2, Suit: suit})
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
	data, err := cardAssets.ReadFile(cardImageDir + cardBackFile)
	if err != nil {
		t.Fatalf("read card back: %v", err)
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("decode card back: %v", err)
	}
}

func TestPokerHandRankingAndWheelStraight(t *testing.T) {
	straightFlush, ok := EvaluateBest([]PokerCard{
		{Rank: 10, Suit: 0}, {Rank: 11, Suit: 0}, {Rank: 12, Suit: 0}, {Rank: 13, Suit: 0}, {Rank: 14, Suit: 0},
	})
	if !ok || straightFlush.Category != 8 {
		t.Fatalf("royal flush category = %d, want 8", straightFlush.Category)
	}
	fourOfAKind, _ := EvaluateBest([]PokerCard{
		{Rank: 9, Suit: 0}, {Rank: 9, Suit: 1}, {Rank: 9, Suit: 2}, {Rank: 9, Suit: 3}, {Rank: 14, Suit: 0},
	})
	if straightFlush.Compare(fourOfAKind) <= 0 {
		t.Fatal("straight flush should beat four of a kind")
	}
	wheel, _ := EvaluateBest([]PokerCard{
		{Rank: 14, Suit: 0}, {Rank: 2, Suit: 1}, {Rank: 3, Suit: 2}, {Rank: 4, Suit: 3}, {Rank: 5, Suit: 0},
	})
	if wheel.Category != 4 || wheel.Kickers[0] != 5 {
		t.Fatalf("wheel straight = %+v, want high card 5", wheel)
	}
}

func TestPokerDealAndBettingRound(t *testing.T) {
	game := NewPokerGame(rand.New(rand.NewSource(12)), 100)
	if game.pot != 30 || game.stacks != [2]int{1490, 1480} || game.turn != PlayerHuman {
		t.Fatalf("unexpected heads-up blinds: pot=%d stacks=%v turn=%v", game.pot, game.stacks, game.turn)
	}
	if game.stacks[PlayerHuman]+10 != pokerStartingStack || game.smallBlindSize != 10 || game.bigBlindSize != 20 {
		t.Fatalf("unexpected starting tournament setup: stacks=%v blinds=%d/%d", game.stacks, game.smallBlindSize, game.bigBlindSize)
	}
	seen := make(map[PokerCard]bool)
	for _, card := range append(game.humanHole[:], game.aiHole[:]...) {
		if seen[card] {
			t.Fatalf("duplicate hole card: %+v", card)
		}
		seen[card] = true
	}

	if !game.HumanAct(PokerCheckCall) {
		t.Fatal("human should be able to call the big blind")
	}
	if game.actionNotice != "コール 10" || game.actionPause <= 0 {
		t.Fatalf("human action should be announced: notice=%q pause=%f", game.actionNotice, game.actionPause)
	}
	if game.turn != PlayerAI || game.toCall(PlayerAI) != 0 {
		t.Fatalf("AI should have the option after the call: turn=%v call=%d", game.turn, game.toCall(PlayerAI))
	}
	game.Update(pokerActionPause)
	if !game.act(PlayerAI, PokerCheckCall) {
		t.Fatal("AI should be able to check")
	}
	game.Update(pokerActionPause)
	if game.street != StreetFlop || len(game.community) != 3 || game.turn != PlayerAI {
		t.Fatalf("preflop did not advance to flop: street=%v board=%v turn=%v", game.street, game.community, game.turn)
	}
}

func TestHeadsUpBlindLevelsIncreaseEveryFiveHands(t *testing.T) {
	if small, big := blindsForHand(5); small != 10 || big != 20 {
		t.Fatalf("hand 5 blinds = %d/%d, want 10/20", small, big)
	}
	if small, big := blindsForHand(6); small != 15 || big != 30 {
		t.Fatalf("hand 6 blinds = %d/%d, want 15/30", small, big)
	}
}

func TestPokerTournamentBuyInAndWinnerPrize(t *testing.T) {
	app := &App{pokerWallets: [2]int{pokerStartingWalletCents, pokerStartingWalletCents}}
	game := app.enterPokerTournament(50)
	if game == nil {
		t.Fatal("players with enough funds should be able to enter")
	}
	if app.pokerWallets != [2]int{pokerStartingWalletCents - pokerBuyInCents, pokerStartingWalletCents - pokerBuyInCents} {
		t.Fatalf("buy-in not deducted from both players: %v", app.pokerWallets)
	}
	if game.stacks != [2]int{pokerStartingStack - 10, pokerStartingStack - 20} {
		t.Fatalf("tournament stacks after blinds = %v", game.stacks)
	}

	game.finished = true
	game.winner = PlayerHuman
	app.settlePokerTournament(game)
	if app.pokerWallets != [2]int{
		pokerStartingWalletCents - pokerBuyInCents + pokerPrizePoolCents,
		pokerStartingWalletCents - pokerBuyInCents,
	} {
		t.Fatalf("winner payout not applied: %v", app.pokerWallets)
	}
}

func TestPokerTournamentEntryRequiresBuyIn(t *testing.T) {
	app := &App{pokerWallets: [2]int{pokerBuyInCents - 1, pokerStartingWalletCents}}
	if game := app.enterPokerTournament(50); game != nil {
		t.Fatal("player below buy-in should not be able to enter")
	}
	if app.pokerWallets[PlayerHuman] != pokerBuyInCents-1 {
		t.Fatalf("failed entry should not charge wallet: %v", app.pokerWallets)
	}
}

func TestHeadsUpTournamentStartingStackAndBlindSchedule(t *testing.T) {
	game := NewPokerGame(rand.New(rand.NewSource(31)), 50)
	if game.stacks != [2]int{pokerStartingStack - 10, pokerStartingStack - 20} {
		t.Fatalf("starting stacks after blinds = %v", game.stacks)
	}
	if game.smallBlindSize != 10 || game.bigBlindSize != 20 {
		t.Fatalf("starting blinds = %d/%d, want 10/20", game.smallBlindSize, game.bigBlindSize)
	}
	if small, big := blindsForHand(6); small != 15 || big != 30 {
		t.Fatalf("hand 6 blinds = %d/%d, want 15/30", small, big)
	}
}

func TestTournamentBuyInAndWinnerPrize(t *testing.T) {
	app := &App{pokerWallets: [2]int{pokerStartingWalletCents, pokerStartingWalletCents}}
	game := app.enterPokerTournament(50)
	if game == nil {
		t.Fatal("players with sufficient wallets should be able to enter")
	}
	wantWallets := [2]int{pokerStartingWalletCents - pokerBuyInCents, pokerStartingWalletCents - pokerBuyInCents}
	if app.pokerWallets != wantWallets {
		t.Fatalf("wallets after entry = %v, want %v", app.pokerWallets, wantWallets)
	}

	game.finished = true
	game.winner = PlayerHuman
	app.settlePokerTournament(game)
	wantWallets[PlayerHuman] += pokerPrizePoolCents
	if app.pokerWallets != wantWallets {
		t.Fatalf("wallets after prize payout = %v, want %v", app.pokerWallets, wantWallets)
	}
}

func TestTournamentRequiresBuyInFromBothPlayers(t *testing.T) {
	for _, wallets := range [][2]int{
		{pokerBuyInCents - 1, pokerStartingWalletCents},
		{pokerStartingWalletCents, pokerBuyInCents - 1},
	} {
		app := &App{pokerWallets: wallets}
		if game := app.enterPokerTournament(50); game != nil {
			t.Fatalf("tournament should not start below the buy-in: wallets=%v", wallets)
		}
		if app.pokerWallets != wallets {
			t.Fatalf("failed registration charged a wallet: got %v, want %v", app.pokerWallets, wallets)
		}
	}
}

func TestPokerCheckdownReachesShowdown(t *testing.T) {
	game := NewPokerGame(rand.New(rand.NewSource(27)), 100)
	for range 30 {
		if game.handOver {
			break
		}
		if game.actionPause > 0 || game.handPause > 0 {
			game.Update(game.actionPause + game.handPause + 0.01)
			continue
		}
		switch game.turn {
		case PlayerHuman:
			if !game.HumanAct(PokerCheckCall) {
				t.Fatal("human check/call was rejected")
			}
		case PlayerAI:
			if !game.act(PlayerAI, PokerCheckCall) {
				t.Fatal("AI check/call was rejected")
			}
		}
	}
	if !game.handOver || !game.showdown || len(game.community) != 5 {
		t.Fatalf("checkdown did not reach showdown: handOver=%v showdown=%v board=%d", game.handOver, game.showdown, len(game.community))
	}
	if game.stacks[PlayerHuman]+game.stacks[PlayerAI] != 3000 {
		t.Fatalf("chips were not conserved: stacks=%v", game.stacks)
	}
}

func TestPokerFoldAwardsPotToOpponent(t *testing.T) {
	game := NewPokerGame(rand.New(rand.NewSource(8)), 50)
	if !game.HumanAct(PokerFold) {
		t.Fatal("human should be able to fold")
	}
	if !game.handOver || game.finished || game.winner != PlayerAI || game.stacks[PlayerAI] != 1510 {
		t.Fatalf("fold result: handOver=%v finished=%v winner=%v stacks=%v", game.handOver, game.finished, game.winner, game.stacks)
	}
}

func TestPokerStartsAnotherHandWithRemainingStacks(t *testing.T) {
	game := NewPokerGame(rand.New(rand.NewSource(15)), 50)
	if !game.HumanAct(PokerFold) {
		t.Fatal("human should be able to fold")
	}
	game.Update(pokerActionPause)
	if game.handPause <= 0 || game.finished {
		t.Fatalf("non-bust hand should show its result and continue: pause=%f finished=%v", game.handPause, game.finished)
	}
	game.Update(pokerHandPause)
	if game.finished || game.handOver || game.smallBlind != PlayerAI {
		t.Fatalf("next hand did not start with rotated blind: finished=%v handOver=%v blind=%v", game.finished, game.handOver, game.smallBlind)
	}
	if game.stacks[PlayerHuman]+game.stacks[PlayerAI]+game.pot != 3000 {
		t.Fatalf("chips were not carried into next hand: stacks=%v pot=%d", game.stacks, game.pot)
	}
}

func TestPokerMatchEndsWhenAStackReachesZero(t *testing.T) {
	game := &PokerGame{
		turn:       PlayerHuman,
		stacks:     [2]int{5, 100},
		streetBets: [2]int{0, 10},
		pot:        10,
	}
	if !game.HumanAct(PokerCheckCall) {
		t.Fatal("human should be able to call all remaining chips")
	}
	if !game.finished || game.winner != PlayerAI || game.stacks[PlayerHuman] != 0 {
		t.Fatalf("zero stack should end the match: finished=%v winner=%v stacks=%v", game.finished, game.winner, game.stacks)
	}
	if game.actionNotice != "コール 10" {
		t.Fatalf("final action should remain visible, got %q", game.actionNotice)
	}
}

func TestPlayersDoNotFoldWhenTheyCanCheck(t *testing.T) {
	game := &PokerGame{
		turn:   PlayerHuman,
		street: StreetFlop,
		stacks: [2]int{100, 100},
		rng:    rand.New(rand.NewSource(5)),
	}
	if game.HumanAct(PokerFold) {
		t.Fatal("fold should be rejected when checking is free")
	}
	for seed := int64(0); seed < 100; seed++ {
		game.rng = rand.New(rand.NewSource(seed))
		if action := game.chooseAIAction(); action == PokerFold {
			t.Fatalf("AI folded with no bet to call at seed %d", seed)
		}
	}
}

func TestPokerSmallBlindBustingEndsBeforeBigBlindIsPosted(t *testing.T) {
	game := newPokerHand(rand.New(rand.NewSource(19)), 50, [2]int{5, 5}, PlayerHuman, 1)
	if !game.finished || game.winner != PlayerAI || game.stacks[PlayerHuman] != 0 || game.stacks[PlayerAI] != 10 {
		t.Fatalf("small blind bust result: finished=%v winner=%v stacks=%v", game.finished, game.winner, game.stacks)
	}
}

func TestPokerShowdownAwardsBestHandAndSplitsTies(t *testing.T) {
	humanWins := &PokerGame{
		humanHole: [2]PokerCard{{Rank: 6, Suit: 0}, {Rank: 13, Suit: 0}},
		aiHole:    [2]PokerCard{{Rank: 14, Suit: 1}, {Rank: 14, Suit: 2}},
		community: []PokerCard{
			{Rank: 2, Suit: 0}, {Rank: 3, Suit: 1}, {Rank: 4, Suit: 2}, {Rank: 5, Suit: 3}, {Rank: 9, Suit: 0},
		},
		stacks: [2]int{900, 900},
		pot:    200,
	}
	humanWins.showdownResult()
	if humanWins.winner != PlayerHuman || humanWins.stacks[PlayerHuman] != 1100 {
		t.Fatalf("straight should win showdown: winner=%v stacks=%v", humanWins.winner, humanWins.stacks)
	}

	tie := &PokerGame{
		humanHole: [2]PokerCard{{Rank: 2, Suit: 1}, {Rank: 3, Suit: 2}},
		aiHole:    [2]PokerCard{{Rank: 4, Suit: 1}, {Rank: 5, Suit: 2}},
		community: []PokerCard{
			{Rank: 10, Suit: 0}, {Rank: 11, Suit: 0}, {Rank: 12, Suit: 0}, {Rank: 13, Suit: 0}, {Rank: 14, Suit: 0},
		},
		stacks: [2]int{900, 900},
		pot:    101,
	}
	tie.showdownResult()
	if !tie.tie || tie.stacks != [2]int{950, 951} {
		t.Fatalf("board royal flush should split pot: tie=%v stacks=%v", tie.tie, tie.stacks)
	}
}

func TestPokerAIUsesHandStrengthAtMaxDifficulty(t *testing.T) {
	game := &PokerGame{
		aiHole:  [2]PokerCard{{Rank: 14, Suit: 0}, {Rank: 14, Suit: 1}},
		aiLevel: 100,
		stacks:  [2]int{1000, 1000},
		rng:     rand.New(rand.NewSource(1)),
		turn:    PlayerAI,
		street:  StreetFlop,
		community: []PokerCard{
			{Rank: 2, Suit: 0}, {Rank: 7, Suit: 1}, {Rank: 10, Suit: 2},
		},
	}
	if action := game.chooseAIAction(); action != PokerRaise {
		t.Fatalf("AI with top pair at 100%% chose action %v, want raise", action)
	}
}

func TestCurrentHumanHandNameFallsBackToHighCard(t *testing.T) {
	game := &PokerGame{
		humanHole: [2]PokerCard{{Rank: 13, Suit: 0}, {Rank: 10, Suit: 1}},
		community: []PokerCard{{Rank: 2, Suit: 2}, {Rank: 5, Suit: 3}, {Rank: 8, Suit: 0}},
	}
	if got := currentHumanHandName(game); got != "ハイカード" {
		t.Fatalf("hand label = %q, want ハイカード", got)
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

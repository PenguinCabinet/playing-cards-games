package main

import (
	"bytes"
	"fmt"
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

func TestBetAmountTextCannotOverlapSlider(t *testing.T) {
	for _, textWidth := range []int{40, 80, 120, 160, 200} {
		label := image.Rect(pokerBetLabelX(textWidth), 576, pokerBetLabelX(textWidth)+textWidth, 600)
		if label.Overlaps(pokerBetSliderBounds()) || label.Overlaps(pokerBetSliderTrackBounds()) {
			t.Errorf("%dpx bet label overlaps slider: label=%v slider=%v", textWidth, label, pokerBetSliderBounds())
		}
	}
}

func TestPokerBetSliderBoundsAreOnScreenAndSeparateFromActions(t *testing.T) {
	slider := pokerBetSliderBounds()
	track := pokerBetSliderTrackBounds()
	if !track.In(slider) || !image.Pt(track.Max.X-1, track.Max.Y-1).In(slider) {
		t.Fatalf("bet slider hit area %v does not cover track %v", slider, track)
	}
	if slider.Max.Y > pokerActionButtonBounds()[2].Min.Y {
		t.Fatalf("bet slider should sit immediately above the bet button: slider=%v button=%v", slider, pokerActionButtonBounds()[2])
	}
	buttons := pokerBetMultiplierBounds()
	for i, button := range buttons {
		if button.Min.X < 0 || button.Max.X > screenWidth || button.Min.Y < 0 || button.Max.Y > screenHeight {
			t.Errorf("multiplier button %d outside screen: %v", i, button)
		}
		if button.Overlaps(slider) {
			t.Errorf("multiplier button %d overlaps slider hit area", i)
		}
		if button.Max.Y > pokerActionButtonBounds()[2].Min.Y {
			t.Errorf("multiplier button %d should be above bet action: %v", i, button)
		}
		if button.Overlaps(pokerActionButtonBounds()[0]) || button.Overlaps(pokerActionButtonBounds()[1]) || button.Overlaps(pokerActionButtonBounds()[2]) {
			t.Errorf("multiplier button %d overlaps action buttons", i)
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

func newHumanButtonPokerGame(seed int64, aiLevel int) *PokerGame {
	rng := rand.New(rand.NewSource(seed))
	startingStack := pokerStartingBankrollChips - pokerBuyInChips
	return newPokerHand(rng, aiLevel, [2]int{startingStack, startingStack}, PlayerHuman, 1, pokerPrizePoolChips)
}

func TestPokerDealAndBettingRound(t *testing.T) {
	game := newHumanButtonPokerGame(12, 100)
	smallBlind, bigBlind := pokerBlindSchedule[0][0], pokerBlindSchedule[0][1]
	if game.pot != smallBlind+bigBlind || game.stacks != [2]int{pokerStartingStack - smallBlind, pokerStartingStack - bigBlind} || game.turn != PlayerHuman {
		t.Fatalf("unexpected heads-up blinds: pot=%d stacks=%v turn=%v", game.pot, game.stacks, game.turn)
	}
	if game.stacks[PlayerHuman]+smallBlind != pokerStartingStack || game.smallBlindSize != smallBlind || game.bigBlindSize != bigBlind {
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
	if game.actionNotice != fmt.Sprintf("コール %d", bigBlind-smallBlind) || game.actionPause <= 0 {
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

func TestInitialButtonIsRandomAndHoleCardsAreDealtFromBigBlindFirst(t *testing.T) {
	seenBlind := map[Player]bool{}
	for seed := int64(0); seed < 32; seed++ {
		game := NewPokerGame(rand.New(rand.NewSource(seed)), 50)
		seenBlind[game.smallBlind] = true
		var buttonCards, bigBlindCards [2]PokerCard
		if game.smallBlind == PlayerHuman {
			buttonCards, bigBlindCards = game.humanHole, game.aiHole
		} else {
			buttonCards, bigBlindCards = game.aiHole, game.humanHole
		}
		if bigBlindCards[0] != game.deck[0] || buttonCards[0] != game.deck[1] || bigBlindCards[1] != game.deck[2] || buttonCards[1] != game.deck[3] {
			t.Fatalf("heads-up cards not dealt BB then button: SB=%v button=%v BB=%v deck=%v", game.smallBlind, buttonCards, bigBlindCards, game.deck[:4])
		}
	}
	if !seenBlind[PlayerHuman] || !seenBlind[PlayerAI] {
		t.Fatalf("first button should be randomized between players, got %v", seenBlind)
	}
}

func TestPreflopRaiseReturnsActionToButtonAndCallAdvances(t *testing.T) {
	game := newHumanButtonPokerGame(70, 100)
	if !game.HumanAct(PokerRaise) {
		t.Fatal("button/small blind should be able to raise first preflop")
	}
	game.Update(pokerActionPause)
	if game.turn != PlayerAI || game.toCall(PlayerAI) == 0 {
		t.Fatalf("preflop raise should give big blind a decision: turn=%v call=%d", game.turn, game.toCall(PlayerAI))
	}
	if !game.act(PlayerAI, PokerCheckCall) {
		t.Fatal("big blind should be able to call preflop raise")
	}
	game.Update(pokerActionPause)
	if game.street != StreetFlop || game.turn != PlayerAI {
		t.Fatalf("called preflop raise should deal flop and give BB first action: street=%v turn=%v", game.street, game.turn)
	}
}

func TestBetSliderHonorsRulesAndMultipliers(t *testing.T) {
	game := allInRoyalFixture(500, 500)
	game.bigBlindSize = 20
	game.lastFullRaise = 20
	minimum, maximum, ok := game.BetRange(PlayerHuman)
	if !ok || minimum != 20 || maximum != 500 {
		t.Fatalf("opening bet range = %d..%d ok=%v, want 20..500", minimum, maximum, ok)
	}
	for multiplier, want := range map[int]int{2: 40, 3: 60, 4: 80} {
		if !game.setHumanBetMultiplier(multiplier) || game.betTarget(PlayerHuman) != want {
			t.Errorf("%dx preset target = %d, want %d", multiplier, game.betTarget(PlayerHuman), want)
		}
	}
	if !game.setHumanBetTo(-10) || game.betTarget(PlayerHuman) != minimum {
		t.Fatalf("slider should clamp to min bet %d, got %d", minimum, game.betTarget(PlayerHuman))
	}
	if !game.setHumanBetTo(maximum+100) || game.betTarget(PlayerHuman) != maximum {
		t.Fatalf("slider should clamp to stack maximum %d, got %d", maximum, game.betTarget(PlayerHuman))
	}
	for _, target := range []int{minimum, 37, 251, maximum} {
		x := pokerBetSliderX(target, minimum, maximum)
		if got := pokerBetValueAtX(x, minimum, maximum); absInt(got-target) > 1 {
			t.Errorf("slider round trip %d -> %d -> %d", target, x, got)
		}
	}
	game.streetBets[PlayerAI] = 100
	game.lastFullRaise = 40
	minimum, maximum, ok = game.BetRange(PlayerHuman)
	if !ok || minimum != 140 || maximum != 500 {
		t.Fatalf("raise range = %d..%d ok=%v, want 140..500", minimum, maximum, ok)
	}
	game.stacks[PlayerHuman] = 80
	if _, _, ok := game.BetRange(PlayerHuman); ok || game.CallAction(PlayerHuman) != PokerAllIn {
		t.Fatal("when the outstanding call exceeds the stack, only the all-in call should remain")
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func TestHeadsUpTurnOrderForChecksBetsRaisesAndCalls(t *testing.T) {
	game := newHumanButtonPokerGame(71, 100)
	game.stacks = [2]int{5000, 5000}
	if game.turn != PlayerHuman {
		t.Fatalf("small blind/button should act first preflop, got %v", game.turn)
	}

	if !game.HumanAct(PokerCheckCall) {
		t.Fatal("small blind should be able to complete the big blind")
	}
	game.Update(pokerActionPause)
	if game.turn != PlayerAI {
		t.Fatalf("big blind should get its preflop option after the button calls, got %v", game.turn)
	}
	if !game.act(PlayerAI, PokerCheckCall) {
		t.Fatal("big blind should be able to check its option")
	}
	game.Update(pokerActionPause)
	if game.street != StreetFlop || game.turn != PlayerAI {
		t.Fatalf("big blind should act first on flop: street=%v turn=%v", game.street, game.turn)
	}

	if !game.act(PlayerAI, PokerCheckCall) {
		t.Fatal("big blind should be able to check the flop")
	}
	game.Update(pokerActionPause)
	if game.turn != PlayerHuman {
		t.Fatalf("button should act after big blind checks postflop, got %v", game.turn)
	}
	if !game.HumanAct(PokerCheckCall) {
		t.Fatal("button should be able to check behind")
	}
	game.Update(pokerActionPause)
	if game.street != StreetTurn || game.turn != PlayerAI {
		t.Fatalf("after two checks, turn street should start with big blind: street=%v turn=%v", game.street, game.turn)
	}

	if !game.act(PlayerAI, PokerRaise) {
		t.Fatal("big blind should be able to open the turn betting")
	}
	game.Update(pokerActionPause)
	if game.turn != PlayerHuman || game.toCall(PlayerHuman) == 0 {
		t.Fatalf("bet should pass action to button with a call due: turn=%v call=%d", game.turn, game.toCall(PlayerHuman))
	}
	if !game.HumanAct(PokerRaise) {
		t.Fatal("button should be able to raise after the big blind bets")
	}
	game.Update(pokerActionPause)
	if game.turn != PlayerAI || game.toCall(PlayerAI) == 0 {
		t.Fatalf("raise should reopen action to big blind: turn=%v call=%d", game.turn, game.toCall(PlayerAI))
	}
	if !game.act(PlayerAI, PokerRaise) {
		t.Fatal("big blind should be able to re-raise")
	}
	game.Update(pokerActionPause)
	if game.turn != PlayerHuman || game.toCall(PlayerHuman) == 0 {
		t.Fatalf("re-raise should return action to button: turn=%v call=%d", game.turn, game.toCall(PlayerHuman))
	}
	if !game.HumanAct(PokerCheckCall) {
		t.Fatal("button should be able to call the re-raise")
	}
	game.Update(pokerActionPause)
	if game.street != StreetRiver || game.turn != PlayerAI {
		t.Fatalf("a called re-raise should advance to river with big blind first: street=%v turn=%v", game.street, game.turn)
	}
}

func TestHeadsUpBlindLevelsIncreaseEveryFiveHands(t *testing.T) {
	if small, big := blindsForHand(5); small != pokerBlindSchedule[0][0] || big != pokerBlindSchedule[0][1] {
		t.Fatalf("hand 5 blinds = %d/%d, want %d/%d", small, big, pokerBlindSchedule[0][0], pokerBlindSchedule[0][1])
	}
	expected := pokerBlindSchedule[0]
	if len(pokerBlindSchedule) > 1 {
		expected = pokerBlindSchedule[len(pokerBlindSchedule)-1]
	}
	if small, big := blindsForHand(6); small != expected[0] || big != expected[1] {
		t.Fatalf("hand 6 blinds = %d/%d, want %d/%d", small, big, expected[0], expected[1])
	}
}

func TestHeadsUpTournamentStartingStackAndBlindSchedule(t *testing.T) {
	game := newHumanButtonPokerGame(31, 50)
	small, big := pokerBlindSchedule[0][0], pokerBlindSchedule[0][1]
	if game.stacks != [2]int{pokerStartingStack - small, pokerStartingStack - big} {
		t.Fatalf("starting stacks after blinds = %v", game.stacks)
	}
	if game.smallBlindSize != small || game.bigBlindSize != big {
		t.Fatalf("starting blinds = %d/%d, want %d/%d", game.smallBlindSize, game.bigBlindSize, small, big)
	}
}

func TestEntryFeeAndStartingStackShareChipBalance(t *testing.T) {
	if pokerStartingBankrollChips-pokerBuyInChips != pokerStartingStack {
		t.Fatalf("starting balance %d - entry fee %d should leave stack %d", pokerStartingBankrollChips, pokerBuyInChips, pokerStartingStack)
	}
	if pokerPrizePoolChips != 2*pokerPrizeContributionChips {
		t.Fatalf("two entry contributions should create a %d-chip prize pool", 2*pokerPrizeContributionChips)
	}
	game := newHumanButtonPokerGame(33, 50)
	small, big := pokerBlindSchedule[0][0], pokerBlindSchedule[0][1]
	if game.prizePool != pokerPrizePoolChips || game.stacks != [2]int{pokerStartingStack - small, pokerStartingStack - big} {
		t.Fatalf("single-balance tournament setup: stack=%v prizePool=%d", game.stacks, game.prizePool)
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
	game := newHumanButtonPokerGame(8, 50)
	if !game.HumanAct(PokerFold) {
		t.Fatal("human should be able to fold")
	}
	if !game.handOver || game.finished || game.winner != PlayerAI || game.stacks[PlayerAI] != pokerStartingStack+pokerBlindSchedule[0][0] {
		t.Fatalf("fold result: handOver=%v finished=%v winner=%v stacks=%v", game.handOver, game.finished, game.winner, game.stacks)
	}
}

func TestPokerStartsAnotherHandWithRemainingStacks(t *testing.T) {
	game := newHumanButtonPokerGame(15, 50)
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

func TestShortStackCanCallAllInAndWinTwiceItsMatchedWager(t *testing.T) {
	game := allInRoyalFixture(20, 100)
	game.stacks[PlayerAI] -= 30
	game.streetBets[PlayerAI] = 30
	game.contributions[PlayerAI] = 30
	game.pot = 30
	if game.CallAction(PlayerHuman) != PokerAllIn || pokerActionButtons(game)[1] != PokerAllIn {
		t.Fatal("the call button should be mapped to all-in when the opponent wager exceeds the stack")
	}
	if !game.HumanAct(PokerAllIn) {
		t.Fatal("short stack should be able to move all-in instead of folding")
	}
	if game.finished || !game.pendingRunout || game.stacks[PlayerHuman] != 0 {
		t.Fatalf("all-in call should run out the board, not award it immediately: finished=%v pendingRunout=%v stacks=%v", game.finished, game.pendingRunout, game.stacks)
	}
	game.Update(pokerActionPause)
	if !game.handOver || !game.showdown || game.finished {
		t.Fatalf("called all-in should run out the board without ending a non-bust match: handOver=%v showdown=%v finished=%v", game.handOver, game.showdown, game.finished)
	}
	if game.stacks[PlayerHuman] != 40 || game.stacks[PlayerAI] != 80 || game.pot != 0 {
		t.Fatalf("winning 20-chip all-in should return 40 chips: stacks=%v pot=%d", game.stacks, game.pot)
	}
}

func TestAllInIsOnlyOfferedToCoverAnOpponentWager(t *testing.T) {
	game := allInRoyalFixture(30, 100)
	game.stacks[PlayerAI] -= 50
	game.streetBets[PlayerAI] = 50
	game.contributions[PlayerAI] = 50
	game.pot = 50
	if game.CallAction(PlayerHuman) != PokerAllIn || pokerActionButtons(game)[1] != PokerAllIn {
		t.Fatal("short call should be offered as all-in")
	}
	if !game.HumanAct(PokerAllIn) {
		t.Fatal("short all-in call should be accepted")
	}
	game.Update(pokerActionPause)
	if !game.handOver || !game.showdown || game.finished {
		t.Fatalf("short call should run out the board without ending the match: handOver=%v showdown=%v finished=%v", game.handOver, game.showdown, game.finished)
	}
	if game.stacks[PlayerHuman] != 60 || game.stacks[PlayerAI] != 70 || game.pot != 0 {
		t.Fatalf("the unmatched 20 should return; matched 30 should form a 60-chip pot: stacks=%v pot=%d", game.stacks, game.pot)
	}

	game = allInRoyalFixture(30, 100)
	game.streetBets[PlayerAI] = 20
	game.contributions[PlayerAI] = 20
	game.pot = 20
	if game.CallAction(PlayerHuman) != PokerCheckCall || pokerActionButtons(game)[1] == PokerAllIn {
		t.Fatal("all-in call should not be offered when the current wager fits the stack")
	}
	if !game.HumanAct(PokerCheckCall) || game.stacks[PlayerHuman] == 0 {
		t.Fatal("a covered wager should be called normally without going all-in")
	}
}

func allInRoyalFixture(humanStack, aiStack int) *PokerGame {
	deck := make([]PokerCard, 52)
	for i := range deck {
		deck[i] = PokerCard{Rank: 2 + i%13, Suit: (i / 13) % 4}
	}
	deck[0] = PokerCard{Rank: 14, Suit: 3}
	deck[1] = PokerCard{Rank: 2, Suit: 0}
	deck[2] = PokerCard{Rank: 13, Suit: 3}
	deck[3] = PokerCard{Rank: 3, Suit: 1}
	deck[5] = PokerCard{Rank: 12, Suit: 3}
	deck[6] = PokerCard{Rank: 11, Suit: 3}
	deck[7] = PokerCard{Rank: 10, Suit: 3}
	deck[9] = PokerCard{Rank: 6, Suit: 2}
	deck[11] = PokerCard{Rank: 8, Suit: 1}
	return &PokerGame{
		humanHole:     [2]PokerCard{deck[0], deck[2]},
		aiHole:        [2]PokerCard{deck[1], deck[3]},
		deck:          deck,
		deckIndex:     8,
		street:        StreetFlop,
		community:     []PokerCard{deck[5], deck[6], deck[7]},
		turn:          PlayerHuman,
		stacks:        [2]int{humanStack, aiStack},
		bigBlindSize:  10,
		lastFullRaise: 10,
		betMultiplier: 2,
		prizePool:     pokerPrizePoolChips,
		rng:           rand.New(rand.NewSource(42)),
	}
}

func TestInsufficientRaiseDoesNotBecomeAllInUnlessCallExceedsStack(t *testing.T) {
	game := allInRoyalFixture(39, 100)
	game.streetBets[PlayerAI] = 30
	game.contributions[PlayerAI] = 30
	game.pot = 30
	if game.CanRaise(PlayerHuman) || pokerActionButtons(game)[2] != PokerRaise {
		t.Fatalf("39 chips cannot cover the minimum raise-to; raise is disabled rather than all-in: canRaise=%v action=%v", game.CanRaise(PlayerHuman), pokerActionButtons(game)[2])
	}
	if game.CallAction(PlayerHuman) != PokerCheckCall {
		t.Fatal("the call is covered by the stack and should remain a normal call")
	}
}

func TestAIUsesAllInWhenItsStackCannotCoverTheCall(t *testing.T) {
	game := allInRoyalFixture(100, 20)
	game.aiHole = [2]PokerCard{{Rank: 14, Suit: 3}, {Rank: 13, Suit: 3}}
	game.turn = PlayerAI
	game.streetBets[PlayerHuman] = 30
	game.contributions[PlayerHuman] = 30
	game.pot = 30
	game.aiLevel = 100
	if game.CallAction(PlayerAI) != PokerAllIn || game.chooseAIAction() != PokerAllIn {
		t.Fatalf("strong AI with a short stack should call all-in: callAction=%v chosen=%v", game.CallAction(PlayerAI), game.chooseAIAction())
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

func TestBlindPostedAllInDoesNotInstantlyLoseTheHand(t *testing.T) {
	game := newPokerHand(rand.New(rand.NewSource(19)), 50, [2]int{5, 5}, PlayerHuman, 1, 0)
	if game.finished || !game.pendingRunout || !game.allIn[PlayerHuman] || !game.allIn[PlayerAI] {
		t.Fatalf("short blinds should remain live until showdown: finished=%v pendingRunout=%v allIn=%v", game.finished, game.pendingRunout, game.allIn)
	}
	if game.stacks != [2]int{} || game.pot != 10 {
		t.Fatalf("both short blinds should be in the pot: stacks=%v pot=%d", game.stacks, game.pot)
	}
	game.Update(0)
	if !game.handOver || !game.showdown || !game.finished {
		t.Fatalf("forced all-ins should reach showdown and eliminate the losing stack: handOver=%v showdown=%v finished=%v", game.handOver, game.showdown, game.finished)
	}
	if game.stacks[PlayerHuman]+game.stacks[PlayerAI] != 10 || game.pot != 0 {
		t.Fatalf("short blind pot should be paid once: stacks=%v pot=%d", game.stacks, game.pot)
	}
}

func TestShortSmallBlindCanBeCalledAndUnmatchedBigBlindReturned(t *testing.T) {
	game := newPokerHand(rand.New(rand.NewSource(20)), 50, [2]int{5, 500}, PlayerHuman, 1, 0)
	if !game.allIn[PlayerHuman] || game.turn != PlayerAI || game.pendingRunout {
		t.Fatalf("short SB should be all-in while BB still gets action: allIn=%v turn=%v pending=%v", game.allIn, game.turn, game.pendingRunout)
	}
	if !game.act(PlayerAI, PokerCheckCall) {
		t.Fatal("big blind should be able to check against a short all-in blind")
	}
	if !game.pendingRunout {
		t.Fatal("BB check should run out the board when opponent is all-in")
	}
	game.Update(pokerActionPause)
	if !game.handOver || len(game.community) != 5 || game.pot != 0 {
		t.Fatalf("short blind should be matched and run to showdown: handOver=%v board=%d pot=%d", game.handOver, len(game.community), game.pot)
	}
	if game.stacks[PlayerHuman]+game.stacks[PlayerAI] != 505 {
		t.Fatalf("unmatched big blind must be returned: stacks=%v", game.stacks)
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
		t.Fatalf("odd chip should go to the big blind when human is button: tie=%v stacks=%v", tie.tie, tie.stacks)
	}

	tieWithAIButton := &PokerGame{
		humanHole: [2]PokerCard{{Rank: 2, Suit: 1}, {Rank: 3, Suit: 2}},
		aiHole:    [2]PokerCard{{Rank: 4, Suit: 1}, {Rank: 5, Suit: 2}},
		community: []PokerCard{
			{Rank: 10, Suit: 0}, {Rank: 11, Suit: 0}, {Rank: 12, Suit: 0}, {Rank: 13, Suit: 0}, {Rank: 14, Suit: 0},
		},
		stacks:     [2]int{900, 900},
		pot:        101,
		smallBlind: PlayerAI,
	}
	tieWithAIButton.showdownResult()
	if !tieWithAIButton.tie || tieWithAIButton.stacks != [2]int{951, 950} {
		t.Fatalf("odd chip should follow the button and go to human BB: tie=%v stacks=%v", tieWithAIButton.tie, tieWithAIButton.stacks)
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

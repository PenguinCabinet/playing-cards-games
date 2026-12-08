package main

import (
	"bytes"
	"fmt"
	"image"
	"math/rand"
	"testing"
)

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

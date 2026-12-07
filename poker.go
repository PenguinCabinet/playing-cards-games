package main

import (
	"fmt"
	"math/rand"
	"sort"
)

const (
	pokerStartingStack          = 1500
	pokerEntryFeeChips          = 5
	pokerPrizeContributionChips = 50
	pokerBuyInChips             = pokerEntryFeeChips + pokerPrizeContributionChips
	pokerStartingBankrollChips  = pokerStartingStack + pokerBuyInChips
	pokerPrizePoolChips         = pokerPrizeContributionChips * 2
	pokerActionPause            = 1.1
	pokerHandPause              = 1.4
)

var pokerBlindSchedule = [...][2]int{
	{100, 200},
}

const handsPerBlindLevel = 5

func blindsForHand(handNumber int) (int, int) {
	level := (handNumber - 1) / handsPerBlindLevel
	if level >= len(pokerBlindSchedule) {
		level = len(pokerBlindSchedule) - 1
	}
	return pokerBlindSchedule[level][0], pokerBlindSchedule[level][1]
}

type GameKind int

const (
	GameMemory GameKind = iota
	GameTexasHoldem
)

var pokerSuitNames = [...]string{"clubs", "diamonds", "hearts", "spades"}
var pokerRankNames = [...]string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "jack", "queen", "king", "ace"}

var memoryFaceCards = [...]PokerCard{
	{Rank: 14, Suit: 3},
	{Rank: 13, Suit: 2},
	{Rank: 12, Suit: 1},
	{Rank: 11, Suit: 0},
	{Rank: 10, Suit: 3},
	{Rank: 9, Suit: 2},
	{Rank: 8, Suit: 1},
	{Rank: 7, Suit: 0},
}

type PokerCard struct {
	Rank int
	Suit int
}

func pokerCardFilename(card PokerCard) string {
	return fmt.Sprintf("%s_of_%s.png", pokerRankNames[card.Rank-2], pokerSuitNames[card.Suit])
}

type HandValue struct {
	Category int
	Kickers  [5]int
}

func (h HandValue) Compare(other HandValue) int {
	if h.Category > other.Category {
		return 1
	}
	if h.Category < other.Category {
		return -1
	}
	for i := range h.Kickers {
		if h.Kickers[i] > other.Kickers[i] {
			return 1
		}
		if h.Kickers[i] < other.Kickers[i] {
			return -1
		}
	}
	return 0
}

var pokerHandNames = [...]string{
	"ハイカード",
	"ワンペア",
	"ツーペア",
	"スリーカード",
	"ストレート",
	"フラッシュ",
	"フルハウス",
	"フォーカード",
	"ストレートフラッシュ",
}

func EvaluateBest(cards []PokerCard) (HandValue, bool) {
	if len(cards) < 5 {
		return HandValue{}, false
	}
	best := HandValue{Category: -1}
	for a := 0; a < len(cards)-4; a++ {
		for b := a + 1; b < len(cards)-3; b++ {
			for c := b + 1; c < len(cards)-2; c++ {
				for d := c + 1; d < len(cards)-1; d++ {
					for e := d + 1; e < len(cards); e++ {
						value := evaluateFive([5]PokerCard{cards[a], cards[b], cards[c], cards[d], cards[e]})
						if value.Compare(best) > 0 {
							best = value
						}
					}
				}
			}
		}
	}
	return best, true
}

func evaluateFive(cards [5]PokerCard) HandValue {
	counts := [15]int{}
	flush := true
	for i, card := range cards {
		counts[card.Rank]++
		if i > 0 && card.Suit != cards[0].Suit {
			flush = false
		}
	}

	ranks := make([]int, 0, 5)
	type rankCount struct {
		rank  int
		count int
	}
	groups := make([]rankCount, 0, 5)
	for rank := 14; rank >= 2; rank-- {
		if counts[rank] > 0 {
			ranks = append(ranks, rank)
			groups = append(groups, rankCount{rank: rank, count: counts[rank]})
		}
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].count != groups[j].count {
			return groups[i].count > groups[j].count
		}
		return groups[i].rank > groups[j].rank
	})

	straightHigh := 0
	if len(ranks) == 5 {
		if ranks[0]-ranks[4] == 4 {
			straightHigh = ranks[0]
		} else if ranks[0] == 14 && ranks[1] == 5 && ranks[4] == 2 {
			straightHigh = 5
		}
	}

	switch {
	case flush && straightHigh > 0:
		return HandValue{Category: 8, Kickers: [5]int{straightHigh}}
	case groups[0].count == 4:
		return HandValue{Category: 7, Kickers: [5]int{groups[0].rank, groups[1].rank}}
	case groups[0].count == 3 && groups[1].count == 2:
		return HandValue{Category: 6, Kickers: [5]int{groups[0].rank, groups[1].rank}}
	case flush:
		return HandValue{Category: 5, Kickers: ranksToKickers(ranks)}
	case straightHigh > 0:
		return HandValue{Category: 4, Kickers: [5]int{straightHigh}}
	case groups[0].count == 3:
		kickers := [5]int{groups[0].rank}
		index := 1
		for _, group := range groups[1:] {
			kickers[index] = group.rank
			index++
		}
		return HandValue{Category: 3, Kickers: kickers}
	case groups[0].count == 2 && groups[1].count == 2:
		return HandValue{Category: 2, Kickers: [5]int{groups[0].rank, groups[1].rank, groups[2].rank}}
	case groups[0].count == 2:
		kickers := [5]int{groups[0].rank}
		index := 1
		for _, group := range groups[1:] {
			kickers[index] = group.rank
			index++
		}
		return HandValue{Category: 1, Kickers: kickers}
	default:
		return HandValue{Category: 0, Kickers: ranksToKickers(ranks)}
	}
}

func ranksToKickers(ranks []int) [5]int {
	var kickers [5]int
	copy(kickers[:], ranks)
	return kickers
}

type PokerStreet int

const (
	StreetPreflop PokerStreet = iota
	StreetFlop
	StreetTurn
	StreetRiver
	StreetShowdown
)

var pokerStreetNames = [...]string{"プリフロップ", "フロップ", "ターン", "リバー", "ショーダウン"}

type PokerAction int

const (
	PokerFold PokerAction = iota
	PokerCheckCall
	PokerRaise
	PokerAllIn
)

type PokerGame struct {
	humanHole      [2]PokerCard
	aiHole         [2]PokerCard
	community      []PokerCard
	deck           []PokerCard
	deckIndex      int
	street         PokerStreet
	turn           Player
	stacks         [2]int
	streetBets     [2]int
	contributions  [2]int
	allIn          [2]bool
	pot            int
	acted          [2]bool
	pendingRunout  bool
	aiLevel        int
	aiWait         float64
	rng            *rand.Rand
	smallBlind     Player
	handNumber     int
	smallBlindSize int
	bigBlindSize   int
	lastFullRaise  int
	betMultiplier  int
	betTo          int
	prizePool      int
	pendingAdvance bool
	actionNotice   string
	actionActor    Player
	actionPause    float64
	handMessage    string
	handPause      float64
	handOver       bool
	finished       bool
	showdown       bool
	winner         Player
	tie            bool
	result         string
	humanHand      HandValue
	aiHand         HandValue
}

func NewPokerGame(rng *rand.Rand, aiLevel int) *PokerGame {
	startingStack := pokerStartingBankrollChips - pokerBuyInChips
	button := Player(rng.Intn(2))
	return newPokerHand(rng, aiLevel, [2]int{startingStack, startingStack}, button, 1, pokerPrizePoolChips)
}

func newPokerHand(rng *rand.Rand, aiLevel int, stacks [2]int, smallBlind Player, handNumber, prizePool int) *PokerGame {
	if aiLevel < 0 {
		aiLevel = 0
	} else if aiLevel > 100 {
		aiLevel = 100
	}
	deck := make([]PokerCard, 0, 52)
	for suit := range pokerSuitNames {
		for rank := 2; rank <= 14; rank++ {
			deck = append(deck, PokerCard{Rank: rank, Suit: suit})
		}
	}
	rng.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
	smallBlindSize, bigBlindSize := blindsForHand(handNumber)
	game := &PokerGame{
		deck:           deck,
		deckIndex:      4,
		street:         StreetPreflop,
		turn:           smallBlind,
		stacks:         stacks,
		aiLevel:        aiLevel,
		aiWait:         0.65,
		rng:            rng,
		smallBlind:     smallBlind,
		handNumber:     handNumber,
		smallBlindSize: smallBlindSize,
		bigBlindSize:   bigBlindSize,
		lastFullRaise:  bigBlindSize,
		betMultiplier:  2,
		prizePool:      prizePool,
	}
	bigBlind := Player(1 - smallBlind)
	if smallBlind == PlayerHuman {
		game.humanHole = [2]PokerCard{deck[1], deck[3]}
		game.aiHole = [2]PokerCard{deck[0], deck[2]}
	} else {
		game.aiHole = [2]PokerCard{deck[1], deck[3]}
		game.humanHole = [2]PokerCard{deck[0], deck[2]}
	}
	game.pay(smallBlind, smallBlindSize)
	game.allIn[smallBlind] = game.stacks[smallBlind] == 0
	game.pay(bigBlind, bigBlindSize)
	game.allIn[bigBlind] = game.stacks[bigBlind] == 0
	switch {
	case game.allIn[PlayerHuman] && game.allIn[PlayerAI]:
		game.pendingRunout = true
	case game.allIn[smallBlind]:
		game.turn = bigBlind
	case game.allIn[bigBlind]:
		game.turn = smallBlind
	}
	return game
}

func (g *PokerGame) beginNextHand() {
	next := newPokerHand(g.rng, g.aiLevel, g.stacks, Player(1-g.smallBlind), g.handNumber+1, g.prizePool)
	*g = *next
}

func (g *PokerGame) toCall(player Player) int {
	amount := g.streetBets[1-player] - g.streetBets[player]
	if amount < 0 {
		return 0
	}
	return amount
}

func (g *PokerGame) highestStreetBet() int {
	if g.streetBets[PlayerAI] > g.streetBets[PlayerHuman] {
		return g.streetBets[PlayerAI]
	}
	return g.streetBets[PlayerHuman]
}

func (g *PokerGame) BetRange(player Player) (minimum, maximum int, ok bool) {
	if g.finished || g.handOver || g.actionPause > 0 || g.handPause > 0 || g.allIn[player] || g.allIn[1-player] {
		return 0, 0, false
	}
	if g.toCall(player) > g.stacks[player] {
		return 0, 0, false
	}
	maximum = g.streetBets[player] + g.stacks[player]
	if g.highestStreetBet() == 0 {
		minimum = g.bigBlindSize
	} else {
		minimum = g.highestStreetBet() + g.lastFullRaise
	}
	return minimum, maximum, maximum >= minimum
}

func (g *PokerGame) CanRaise(player Player) bool {
	_, _, ok := g.BetRange(player)
	return ok
}

func (g *PokerGame) multiplierTarget(player Player, multiplier int) int {
	minimum, maximum, ok := g.BetRange(player)
	if !ok {
		return 0
	}
	base := g.highestStreetBet()
	if base == 0 {
		base = g.bigBlindSize
	}
	target := base * multiplier
	if target < minimum {
		target = minimum
	}
	if target > maximum {
		target = maximum
	}
	return target
}

func (g *PokerGame) betTarget(player Player) int {
	minimum, maximum, ok := g.BetRange(player)
	if !ok {
		return 0
	}
	if player == PlayerHuman && g.betTo >= minimum && g.betTo <= maximum {
		return g.betTo
	}
	multiplier := 2
	if player == PlayerHuman && g.betMultiplier >= 2 && g.betMultiplier <= 4 {
		multiplier = g.betMultiplier
	}
	return g.multiplierTarget(player, multiplier)
}

func (g *PokerGame) setHumanBetTo(target int) bool {
	minimum, maximum, ok := g.BetRange(PlayerHuman)
	if !ok {
		return false
	}
	if target < minimum {
		target = minimum
	} else if target > maximum {
		target = maximum
	}
	g.betTo = target
	g.betMultiplier = 0
	for multiplier := 2; multiplier <= 4; multiplier++ {
		if g.multiplierTarget(PlayerHuman, multiplier) == target {
			g.betMultiplier = multiplier
			break
		}
	}
	return true
}

func (g *PokerGame) setHumanBetMultiplier(multiplier int) bool {
	if multiplier < 2 || multiplier > 4 {
		return false
	}
	minimum, _, ok := g.BetRange(PlayerHuman)
	if !ok {
		return false
	}
	g.betMultiplier = multiplier
	g.betTo = g.multiplierTarget(PlayerHuman, multiplier)
	if g.betTo < minimum {
		g.betTo = minimum
	}
	return true
}

func (g *PokerGame) HumanAct(action PokerAction) bool {
	if g.finished || g.handOver || g.actionPause > 0 || g.handPause > 0 || g.turn != PlayerHuman {
		return false
	}
	return g.act(PlayerHuman, action)
}

func (g *PokerGame) CallAction(player Player) PokerAction {
	if g.stacks[player] > 0 && g.toCall(player) > g.stacks[player] {
		return PokerAllIn
	}
	return PokerCheckCall
}

func (g *PokerGame) act(player Player, action PokerAction) bool {
	if g.finished || g.handOver || g.actionPause > 0 || g.handPause > 0 || g.turn != player || g.allIn[player] {
		return false
	}
	actionText := ""
	callAmount := g.toCall(player)
	switch action {
	case PokerFold:
		if callAmount == 0 || g.stacks[player] == 0 {
			return false
		}
		g.finishByFold(Player(1 - player))
		g.showAction(player, "フォールド")
		return true
	case PokerCheckCall:
		if callAmount > g.stacks[player] {
			return false
		}
		if callAmount > 0 {
			actionText = fmt.Sprintf("コール %d", callAmount)
		} else {
			actionText = "チェック"
		}
		g.pay(player, callAmount)
		g.acted[player] = true
	case PokerRaise:
		if !g.CanRaise(player) {
			return false
		}
		target := g.betTarget(player)
		amount := target - g.streetBets[player]
		highestBefore := g.highestStreetBet()
		raiseSize := target - highestBefore
		if highestBefore == 0 {
			actionText = fmt.Sprintf("ベット %d", target)
		} else {
			actionText = fmt.Sprintf("レイズ先 %d", target)
		}
		g.pay(player, amount)
		g.lastFullRaise = raiseSize
		g.acted[player] = true
		g.acted[1-player] = false
	case PokerAllIn:
		if g.stacks[player] <= 0 || callAmount <= g.stacks[player] {
			return false
		}
		amount := g.stacks[player]
		actionText = fmt.Sprintf("オールイン %d", amount)
		g.pay(player, amount)
		g.allIn[player] = true
		g.acted[player] = true
		g.pendingRunout = true
	default:
		return false
	}

	if g.stacks[player] == 0 {
		g.allIn[player] = true
	}
	if g.allIn[player] && g.streetBets[player] <= g.streetBets[1-player] {
		g.pendingRunout = true
	} else if g.allIn[1-player] && g.streetBets[player] >= g.streetBets[1-player] {
		g.pendingRunout = true
	}
	if !g.pendingRunout && g.acted[PlayerHuman] && g.acted[PlayerAI] &&
		g.streetBets[PlayerHuman] == g.streetBets[PlayerAI] {
		if g.allIn[PlayerHuman] || g.allIn[PlayerAI] {
			g.pendingRunout = true
		} else {
			g.pendingAdvance = true
		}
	} else if !g.pendingRunout && !(action == PokerAllIn && g.turn == Player(1-player)) {
		g.turn = Player(1 - player)
	}
	if g.turn == PlayerAI {
		g.aiWait = 0.35
	}
	g.showAction(player, actionText)
	return true
}

func (g *PokerGame) showAction(player Player, action string) {
	g.actionActor = player
	g.actionNotice = action
	g.actionPause = pokerActionPause
}

func (g *PokerGame) pay(player Player, amount int) {
	if amount <= 0 {
		return
	}
	if amount > g.stacks[player] {
		amount = g.stacks[player]
	}
	g.stacks[player] -= amount
	g.pot += amount
	g.streetBets[player] += amount
	g.contributions[player] += amount
}

func (g *PokerGame) refundUncalledExcess() {
	if g.contributions[PlayerHuman] > g.contributions[PlayerAI] {
		g.refund(PlayerHuman, g.contributions[PlayerHuman]-g.contributions[PlayerAI])
	} else if g.contributions[PlayerAI] > g.contributions[PlayerHuman] {
		g.refund(PlayerAI, g.contributions[PlayerAI]-g.contributions[PlayerHuman])
	}
}

func (g *PokerGame) refund(player Player, amount int) {
	if amount <= 0 {
		return
	}
	g.stacks[player] += amount
	g.pot -= amount
	g.contributions[player] -= amount
}

func (g *PokerGame) advanceStreet() {
	g.streetBets = [2]int{}
	g.acted = [2]bool{}
	g.lastFullRaise = g.bigBlindSize
	g.betTo = 0
	switch g.street {
	case StreetPreflop:
		g.street = StreetFlop
		g.dealCommunity(3)
	case StreetFlop:
		g.street = StreetTurn
		g.dealCommunity(1)
	case StreetTurn:
		g.street = StreetRiver
		g.dealCommunity(1)
	case StreetRiver:
		g.showdownResult()
		return
	}
	g.turn = Player(1 - g.smallBlind)
	if g.turn == PlayerAI {
		g.aiWait = 0.65
	}
}

func (g *PokerGame) runoutToShowdown() {
	g.refundUncalledExcess()
	for g.street != StreetShowdown {
		g.advanceStreet()
	}
}

func (g *PokerGame) dealCommunity(count int) {
	g.deckIndex++
	g.community = append(g.community, g.deck[g.deckIndex:g.deckIndex+count]...)
	g.deckIndex += count
}

func (g *PokerGame) finishByFold(winner Player) {
	g.handOver = true
	g.winner = winner
	g.stacks[winner] += g.pot
	g.pot = 0
	if winner == PlayerHuman {
		g.result = "AIがフォールドしました"
	} else {
		g.result = "あなたがフォールドしました"
	}
	g.finishIfBroke()
}

func (g *PokerGame) finishMatch(winner Player, result string) {
	g.finished = true
	g.winner = winner
	g.stacks[winner] += g.prizePool
	g.result = result
}

func (g *PokerGame) finishIfBroke() {
	if g.stacks[PlayerHuman] == 0 {
		g.finishMatch(PlayerAI, "あなたの所持金が0になりました")
	} else if g.stacks[PlayerAI] == 0 {
		g.finishMatch(PlayerHuman, "AIの所持金が0になりました")
	}
}

func (g *PokerGame) showdownResult() {
	g.street = StreetShowdown
	g.handOver = true
	g.showdown = true
	pot := g.pot
	humanCards := append(append([]PokerCard{}, g.humanHole[:]...), g.community...)
	aiCards := append(append([]PokerCard{}, g.aiHole[:]...), g.community...)
	g.humanHand, _ = EvaluateBest(humanCards)
	g.aiHand, _ = EvaluateBest(aiCards)
	switch g.humanHand.Compare(g.aiHand) {
	case 1:
		g.winner = PlayerHuman
		g.result = "あなたの勝ち"
		g.stacks[PlayerHuman] += pot
	case -1:
		g.winner = PlayerAI
		g.result = "AIの勝ち"
		g.stacks[PlayerAI] += pot
	default:
		g.tie = true
		g.result = "引き分け"
		g.stacks[PlayerHuman] += pot / 2
		g.stacks[PlayerAI] += pot / 2
		if pot%2 != 0 {
			bigBlind := Player(1 - g.smallBlind)
			g.stacks[bigBlind]++
		}
	}
	g.pot = 0
	g.finishIfBroke()
	g.handMessage = g.result
	g.handPause = pokerHandPause
}

func (g *PokerGame) Update(delta float64) {
	if g.actionPause > 0 {
		g.actionPause -= delta
		if g.actionPause > 0 {
			return
		}
		g.actionPause = 0
		g.actionNotice = ""
		if g.handOver {
			g.handMessage = g.result
			g.handPause = pokerHandPause
		} else if g.pendingRunout {
			g.pendingRunout = false
			g.runoutToShowdown()
		} else if g.pendingAdvance {
			g.pendingAdvance = false
			g.advanceStreet()
		}
		return
	}
	if g.handPause > 0 {
		g.handPause -= delta
		if g.handPause > 0 {
			return
		}
		g.handPause = 0
		if g.handOver && !g.finished {
			g.beginNextHand()
		}
		return
	}
	if g.pendingRunout && !g.finished && !g.handOver {
		g.pendingRunout = false
		g.runoutToShowdown()
		return
	}
	if g.finished || g.handOver || g.allIn[g.turn] || g.turn != PlayerAI {
		return
	}
	g.aiWait -= delta
	if g.aiWait > 0 {
		return
	}
	g.act(PlayerAI, g.chooseAIAction())
}

func (g *PokerGame) chooseAIAction() PokerAction {
	callAmount := g.toCall(PlayerAI)
	callAction := g.CallAction(PlayerAI)
	actions := []PokerAction{callAction}
	if callAmount > 0 {
		actions = append(actions, PokerFold)
	}
	if g.CanRaise(PlayerAI) {
		actions = append(actions, PokerRaise)
	}
	if g.rng.Intn(100) >= g.aiLevel {
		return actions[g.rng.Intn(len(actions))]
	}

	strength := g.handStrength()
	if callAmount > 0 {
		if strength < 0.22 && callAmount >= g.bigBlindSize*2 {
			return PokerFold
		}
		if strength >= 0.78 && g.CanRaise(PlayerAI) {
			return PokerRaise
		}
		return callAction
	}
	if strength >= 0.58 && g.CanRaise(PlayerAI) {
		return PokerRaise
	}
	return callAction
}

func (g *PokerGame) handStrength() float64 {
	if len(g.community) < 3 {
		high, low := g.aiHole[0].Rank, g.aiHole[1].Rank
		if high < low {
			high, low = low, high
		}
		strength := 0.12 + float64(high-2)*0.018 + float64(low-2)*0.008
		if high == low {
			strength += 0.28
		}
		if g.aiHole[0].Suit == g.aiHole[1].Suit {
			strength += 0.06
		}
		if high-low <= 2 {
			strength += 0.04
		}
		if strength > 0.85 {
			strength = 0.85
		}
		return strength
	}

	cards := append(append([]PokerCard{}, g.aiHole[:]...), g.community...)
	value, _ := EvaluateBest(cards)
	base := [...]float64{0.10, 0.28, 0.48, 0.61, 0.72, 0.78, 0.90, 0.97, 1.0}
	strength := base[value.Category]
	switch value.Category {
	case 0:
		strength += float64(value.Kickers[0]-8) * 0.012
	case 1:
		strength += float64(value.Kickers[0]-2) * 0.026
	case 2, 3:
		strength += float64(value.Kickers[0]-8) * 0.01
	}
	if strength < 0.05 {
		return 0.05
	}
	if strength > 1 {
		return 1
	}
	return strength
}

func (g *PokerGame) CallLabel() string {
	player := PlayerHuman
	amount := g.toCall(player)
	if g.stacks[player] > 0 && amount > g.stacks[player] {
		return fmt.Sprintf("オールイン %d", g.stacks[player])
	}
	if amount > 0 {
		return fmt.Sprintf("コール %d", amount)
	}
	return "チェック"
}

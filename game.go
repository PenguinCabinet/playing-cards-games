package main

import (
	"image"
	"math"
	"math/rand"
)

const (
	pairsPerGame     = 8
	mismatchShowTime = 0.8
	effectDuration   = 1.5
)

type Card struct {
	face     int
	revealed bool
	matched  bool
}

type FlipResult int

const (
	FlipNoAction FlipResult = iota
	FlipRejected
	FlipOpened
	FlipMatched
	FlipMismatch
)

type Player int

const (
	PlayerHuman Player = iota
	PlayerAI
)

type Board struct {
	cards     []Card
	first     int
	second    int
	lastPair  [2]int
	mismatch  float64
	resolving bool
	moves     int
}

func NewBoard(rng *rand.Rand) Board {
	cards := make([]Card, 0, pairsPerGame*2)
	for face := 0; face < pairsPerGame; face++ {
		cards = append(cards, Card{face: face}, Card{face: face})
	}
	rng.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
	return Board{cards: cards, first: -1, second: -1}
}

func (b *Board) Flip(index int) FlipResult {
	if index < 0 || index >= len(b.cards) || b.resolving {
		return FlipRejected
	}
	card := &b.cards[index]
	if card.revealed || card.matched {
		return FlipRejected
	}
	card.revealed = true

	if b.first < 0 {
		b.first = index
		return FlipOpened
	}

	b.second = index
	b.moves++
	b.lastPair = [2]int{b.first, index}
	if b.cards[b.first].face == card.face {
		b.cards[b.first].matched = true
		card.matched = true
		b.first, b.second = -1, -1
		return FlipMatched
	}

	b.mismatch = mismatchShowTime
	b.resolving = true
	return FlipMismatch
}

func (b *Board) Update(delta float64) bool {
	if !b.resolving {
		return false
	}
	b.mismatch -= delta
	if b.mismatch > 0 {
		return false
	}
	b.cards[b.first].revealed = false
	b.cards[b.second].revealed = false
	b.first, b.second = -1, -1
	b.resolving = false
	return true
}

func (b *Board) Complete() bool {
	if len(b.cards) == 0 {
		return false
	}
	for _, card := range b.cards {
		if !card.matched {
			return false
		}
	}
	return true
}

type MatchGame struct {
	board      Board
	turn       Player
	humanPairs int
	aiPairs    int
	aiLevel    int
	aiMemory   []int
	aiPlan     [2]int
	aiStep     int
	aiWait     float64
	rng        *rand.Rand
}

func NewMatchGame(rng *rand.Rand, aiLevel int) *MatchGame {
	if aiLevel < 0 {
		aiLevel = 0
	}
	if aiLevel > 100 {
		aiLevel = 100
	}
	board := NewBoard(rng)
	memory := make([]int, len(board.cards))
	for i := range memory {
		memory[i] = -1
	}
	return &MatchGame{
		board:    board,
		turn:     PlayerHuman,
		aiLevel:  aiLevel,
		aiMemory: memory,
		aiPlan:   [2]int{-1, -1},
		rng:      rng,
	}
}

func (g *MatchGame) RevealHuman(index int) (FlipResult, [2]int) {
	if g.turn != PlayerHuman {
		return FlipRejected, [2]int{}
	}
	result := g.board.Flip(index)
	if result == FlipRejected {
		return result, [2]int{}
	}
	g.aiMemory[index] = g.board.cards[index].face
	if result == FlipMatched {
		g.humanPairs++
		return result, g.board.lastPair
	}
	return result, [2]int{}
}

func (g *MatchGame) Update(delta float64) (FlipResult, [2]int) {
	if g.board.resolving {
		if g.board.Update(delta) {
			if g.turn == PlayerHuman {
				g.turn = PlayerAI
				g.aiWait = 0.55
			} else {
				g.turn = PlayerHuman
				g.aiPlan = [2]int{-1, -1}
				g.aiStep = 0
			}
		}
		return FlipNoAction, [2]int{}
	}
	if g.turn != PlayerAI || g.board.Complete() {
		return FlipNoAction, [2]int{}
	}

	g.aiWait -= delta
	if g.aiWait > 0 {
		return FlipNoAction, [2]int{}
	}
	if g.aiStep == 0 {
		g.aiPlan = g.chooseAIPair()
		if g.aiPlan[0] < 0 {
			return FlipNoAction, [2]int{}
		}
	}

	index := g.aiPlan[g.aiStep]
	result := g.board.Flip(index)
	if result == FlipRejected {
		g.aiStep = 0
		g.aiWait = 0.25
		return FlipNoAction, [2]int{}
	}
	g.aiMemory[index] = g.board.cards[index].face
	g.aiStep++
	if result == FlipMatched {
		g.aiPairs++
		g.aiStep = 0
		g.aiWait = 0.65
		return result, g.board.lastPair
	}
	if result == FlipMismatch {
		g.aiWait = 0
		return result, g.board.lastPair
	}
	g.aiWait = 0.5
	return result, [2]int{}
}

func (g *MatchGame) chooseAIPair() [2]int {
	available := make([]int, 0, len(g.board.cards))
	known := make(map[int][]int)
	for index, card := range g.board.cards {
		if card.matched || card.revealed {
			continue
		}
		available = append(available, index)
		if face := g.aiMemory[index]; face >= 0 {
			known[face] = append(known[face], index)
		}
	}
	if len(available) < 2 {
		return [2]int{-1, -1}
	}

	pairs := make([][2]int, 0)
	for _, indices := range known {
		for i := 0; i+1 < len(indices); i += 2 {
			pairs = append(pairs, [2]int{indices[i], indices[i+1]})
		}
	}
	if len(pairs) > 0 && g.rng.Intn(100) < g.aiLevel {
		return pairs[g.rng.Intn(len(pairs))]
	}

	first := g.rng.Intn(len(available))
	second := g.rng.Intn(len(available) - 1)
	if second >= first {
		second++
	}
	return [2]int{available[first], available[second]}
}

type Spark struct {
	x, y    float64
	vx, vy  float64
	life    float64
	size    float64
	colorID int
}

type MatchEffect struct {
	sparks []Spark
}

func (e *MatchEffect) Burst(first, second image.Point) {
	for _, center := range []image.Point{first, second} {
		for i := 0; i < 32; i++ {
			angle := 2 * math.Pi * float64(i) / 32
			speed := 90 + float64(i%7)*24
			e.sparks = append(e.sparks, Spark{
				x:       float64(center.X),
				y:       float64(center.Y),
				vx:      math.Cos(angle) * speed,
				vy:      math.Sin(angle)*speed - 30,
				life:    effectDuration * (0.8 + float64(i%5)*0.05),
				size:    float64(7 + (i%4)*2),
				colorID: i % 8,
			})
		}
	}
}

func (e *MatchEffect) Update(delta float64) {
	active := e.sparks[:0]
	for _, spark := range e.sparks {
		spark.life -= delta
		if spark.life <= 0 {
			continue
		}
		spark.x += spark.vx * delta
		spark.y += spark.vy * delta
		spark.vy += 120 * delta
		active = append(active, spark)
	}
	e.sparks = active
}

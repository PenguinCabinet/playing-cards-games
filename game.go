package main

import "math/rand"

const (
	pairsPerGame       = 8
	mismatchShowTime   = 0.8
)

type Card struct {
	face     int
	revealed bool
	matched  bool
}

type Board struct {
	cards       []Card
	first       int
	second      int
	mismatchFor float64
	moves       int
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

func (b *Board) Flip(index int) bool {
	if index < 0 || index >= len(b.cards) || b.second >= 0 {
		return false
	}
	card := &b.cards[index]
	if card.revealed || card.matched {
		return false
	}
	card.revealed = true

	if b.first < 0 {
		b.first = index
		return true
	}

	b.second = index
	b.moves++
	if b.cards[b.first].face == card.face {
		b.cards[b.first].matched = true
		card.matched = true
		b.first, b.second = -1, -1
	} else {
		b.mismatchFor = mismatchShowTime
	}
	return true
}

func (b *Board) Update(delta float64) {
	if b.second < 0 {
		return
	}
	b.mismatchFor -= delta
	if b.mismatchFor <= 0 {
		b.cards[b.first].revealed = false
		b.cards[b.second].revealed = false
		b.first, b.second = -1, -1
	}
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

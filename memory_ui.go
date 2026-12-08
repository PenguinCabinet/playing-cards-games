package main

import (
	"fmt"
	"image"
	"image/color"
	"math/rand"
	"time"

	"github.com/PenguinCabinet/pgfsm"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
)

const (
	cardWidth  = 96
	cardHeight = 132
	cardGap    = 14
	cardsTop   = 100
)

func cardBounds(index int) image.Rectangle {
	gridWidth := 4*cardWidth + 3*cardGap
	left := (screenWidth - gridWidth) / 2
	column, row := index%4, index/4
	x := left + column*(cardWidth+cardGap)
	y := cardsTop + row*(cardHeight+cardGap)
	return image.Rect(x, y, x+cardWidth, y+cardHeight)
}

func (a *App) drawCard(screen *ebiten.Image, card Card, rect image.Rectangle) {
	if !card.revealed && !card.matched {
		a.drawCardBack(screen, rect)
		return
	}

	a.fillRect(screen, image.Rect(rect.Min.X+2, rect.Min.Y+3, rect.Max.X+2, rect.Max.Y+3), color.RGBA{4, 20, 20, 120})
	a.fillRect(screen, rect, color.RGBA{244, 225, 181, 255})
	inner := image.Rect(rect.Min.X+2, rect.Min.Y+2, rect.Max.X-2, rect.Max.Y-2)
	imageOp := &ebiten.DrawImageOptions{}
	imageWidth, imageHeight := a.faces[card.face].Size()
	imageOp.GeoM.Scale(float64(inner.Dx())/float64(imageWidth), float64(inner.Dy())/float64(imageHeight))
	imageOp.GeoM.Translate(float64(inner.Min.X), float64(inner.Min.Y))
	screen.DrawImage(a.faces[card.face], imageOp)
}

func (a *App) drawPlay(screen *ebiten.Image, game *MatchGame, elapsed float64) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 78), color.RGBA{10, 37, 34, 255})
	a.fillRect(screen, image.Rect(0, 76, screenWidth, 79), color.RGBA{213, 173, 95, 255})
	text.Draw(screen, "神経衰弱", a.bodyFont, 24, 43, color.RGBA{255, 245, 220, 255})

	turnText, turnColor := "あなたのターン", color.RGBA{255, 230, 171, 255}
	if game.turn == PlayerAI {
		turnText, turnColor = "AI のターン", color.RGBA{151, 211, 228, 255}
	}
	text.Draw(screen, turnText, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, turnText).Ceil()), 43, turnColor)
	text.Draw(screen, fmt.Sprintf("あなた %d組", game.humanPairs), a.smallFont, 625, 35, color.RGBA{232, 205, 151, 255})
	text.Draw(screen, fmt.Sprintf("AI %d組", game.aiPairs), a.smallFont, 625, 61, color.RGBA{174, 211, 225, 255})
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	text.Draw(screen, fmt.Sprintf("%02d:%02d", minutes, seconds), a.bodyFont, 845, 47, color.RGBA{255, 245, 220, 255})

	for index, card := range game.board.cards {
		a.drawCard(screen, card, cardBounds(index))
	}
	text.Draw(screen, fmt.Sprintf("AI レベル %d%%  •  ESC: タイトル", game.aiLevel), a.smallFont, 24, screenHeight-18, color.RGBA{150, 180, 164, 255})
	text.Draw(screen, fmt.Sprintf("手数 %d", game.board.moves), a.smallFont, 820, screenHeight-18, color.RGBA{150, 180, 164, 255})
}

func (a *App) drawResult(screen *ebiten.Image, game *MatchGame, elapsed float64) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 8), color.RGBA{213, 173, 95, 255})
	a.fillRect(screen, image.Rect(88, 68, screenWidth-88, screenHeight-68), color.RGBA{19, 57, 52, 255})
	a.fillRect(screen, image.Rect(96, 76, screenWidth-96, screenHeight-76), color.RGBA{14, 47, 43, 255})
	label := "対戦結果"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 176, color.RGBA{222, 190, 125, 255})
	if game.humanPairs > game.aiPairs {
		label = "あなたの勝ち！"
	} else if game.humanPairs < game.aiPairs {
		label = "AI の勝ち"
	} else {
		label = "引き分け"
	}
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 263, color.RGBA{255, 245, 220, 255})
	label = fmt.Sprintf("あなた %d組    AI %d組", game.humanPairs, game.aiPairs)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 340, color.RGBA{232, 205, 151, 255})
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	label = fmt.Sprintf("手数 %d回    タイム %02d:%02d", game.board.moves, minutes, seconds)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 388, color.RGBA{232, 205, 151, 255})

	labels := [...]string{"もう一度遊ぶ", "タイトル画面に戻る"}
	buttons := resultButtonBounds()
	for i, button := range buttons {
		fill, border := color.RGBA{37, 86, 70, 255}, color.RGBA{117, 150, 122, 255}
		if i == 0 {
			fill, border = color.RGBA{37, 86, 70, 255}, color.RGBA{221, 179, 99, 255}
		}
		a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
		a.fillRect(screen, button, border)
		a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), fill)
		face := a.smallFont
		if i == 0 {
			face = a.bodyFont
		}
		label = labels[i]
		text.Draw(screen, label, face, button.Min.X+(button.Dx()-font.MeasureString(face, label).Ceil())/2, 504, color.RGBA{255, 244, 215, 255})
	}
	text.Draw(screen, "ENTER: もう一度遊ぶ    ESC: タイトル画面に戻る", a.smallFont, centeredTextX(font.MeasureString(a.smallFont, "ENTER: もう一度遊ぶ    ESC: タイトル画面に戻る").Ceil()), 579, color.RGBA{150, 180, 164, 255})
}

type PlayState struct {
	app         *App
	game        *MatchGame
	elapsed     float64
	finishDelay float64
	effects     MatchEffect
}

func (s *PlayState) Init(int) {}

func (s *PlayState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &PlayState{app: s.app, game: NewMatchGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel)},
		}
	}

	delta := 1 / float64(ebiten.TPS())
	s.elapsed += delta
	if result, pair := s.game.Update(delta); result == FlipMatched {
		s.spawnMatchEffect(pair)
	}
	s.effects.Update(delta)

	if !s.game.board.Complete() && s.game.turn == PlayerHuman && !s.game.board.resolving &&
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		for index := range s.game.board.cards {
			if image.Pt(x, y).In(cardBounds(index)) {
				result, pair := s.game.RevealHuman(index)
				if result == FlipMatched {
					s.spawnMatchEffect(pair)
				}
				break
			}
		}
	}
	if s.game.board.Complete() {
		if s.finishDelay == 0 {
			s.finishDelay = effectDuration
		}
		s.finishDelay -= delta
		if s.finishDelay <= 0 {
			return pgfsm.Result{
				Code:      pgfsm.CodeChange,
				NextState: &ResultState{app: s.app, game: s.game, elapsed: s.elapsed},
			}
		}
	} else {
		s.finishDelay = 0
	}
	return pgfsm.Result{}
}

func (s *PlayState) spawnMatchEffect(pair [2]int) {
	first, second := cardBounds(pair[0]), cardBounds(pair[1])
	s.effects.Burst(
		image.Pt(first.Min.X+first.Dx()/2, first.Min.Y+first.Dy()/2),
		image.Pt(second.Min.X+second.Dx()/2, second.Min.Y+second.Dy()/2),
	)
}

func (s *PlayState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawPlay(screen, s.game, s.elapsed)
	s.app.drawMatchEffect(screen, &s.effects)
}

type ResultState struct {
	app     *App
	game    *MatchGame
	elapsed float64
}

func (s *ResultState) Init(int) {}

func (s *ResultState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyT) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &PlayState{app: s.app, game: NewMatchGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel)},
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		point := image.Pt(x, y)
		buttons := resultButtonBounds()
		if point.In(buttons[0]) {
			return pgfsm.Result{
				Code:      pgfsm.CodeChange,
				NextState: &PlayState{app: s.app, game: NewMatchGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel)},
			}
		}
		if point.In(buttons[1]) {
			return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
		}
	}
	return pgfsm.Result{}
}

func (s *ResultState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawResult(screen, s.game, s.elapsed)
}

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

func pokerActionButtonBounds() [3]image.Rectangle {
	return [3]image.Rectangle{
		image.Rect(120, 610, 340, 668),
		image.Rect(370, 610, 590, 668),
		image.Rect(620, 610, 840, 668),
	}
}

func pokerResultButtonBounds() [2]image.Rectangle {
	return [2]image.Rectangle{
		image.Rect(220, 575, 470, 635),
		image.Rect(490, 575, 740, 635),
	}
}

func (a *App) drawPokerCard(screen *ebiten.Image, card PokerCard, rect image.Rectangle, faceDown bool) {
	if faceDown {
		a.drawCardBack(screen, rect)
		return
	}
	a.fillRect(screen, image.Rect(rect.Min.X+2, rect.Min.Y+3, rect.Max.X+2, rect.Max.Y+3), color.RGBA{4, 20, 20, 130})
	a.fillRect(screen, rect, color.RGBA{244, 225, 181, 255})
	inner := image.Rect(rect.Min.X+2, rect.Min.Y+2, rect.Max.X-2, rect.Max.Y-2)
	cardImage := a.pokerFaces[card.Suit][card.Rank-2]
	width, height := cardImage.Size()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(inner.Dx())/float64(width), float64(inner.Dy())/float64(height))
	op.GeoM.Translate(float64(inner.Min.X), float64(inner.Min.Y))
	screen.DrawImage(cardImage, op)
}

func (a *App) drawTexasHoldem(screen *ebiten.Image, game *PokerGame, elapsed float64) {
	screen.Fill(color.RGBA{12, 53, 42, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 72), color.RGBA{8, 35, 31, 255})
	a.fillRect(screen, image.Rect(0, 70, screenWidth, 73), color.RGBA{213, 173, 95, 255})
	text.Draw(screen, "テキサスホールデム", a.bodyFont, 24, 43, color.RGBA{255, 245, 220, 255})
	potText := fmt.Sprintf("ポット  $%d", game.pot)
	text.Draw(screen, potText, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, potText).Ceil()), 43, color.RGBA{232, 205, 151, 255})
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	text.Draw(screen, fmt.Sprintf("%02d:%02d", minutes, seconds), a.bodyFont, 858, 43, color.RGBA{255, 245, 220, 255})

	table := image.Rect(175, 87, 785, 575)
	a.fillRect(screen, table, color.RGBA{16, 79, 59, 255})
	turnText, turnColor := "あなたのターン", color.RGBA{255, 230, 171, 255}
	if game.turn == PlayerAI && !game.finished {
		turnText, turnColor = "AI のターン", color.RGBA{151, 211, 228, 255}
	}
	text.Draw(screen, turnText, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, turnText).Ceil()), 105, turnColor)

	text.Draw(screen, fmt.Sprintf("AI   チップ $%d", game.stacks[PlayerAI]), a.smallFont, 350, 137, color.RGBA{174, 211, 225, 255})
	for i, card := range game.aiHole {
		rect := image.Rect(409+i*82, 150, 481+i*82, 250)
		a.drawPokerCard(screen, card, rect, !game.showdown)
	}

	stageText := pokerStreetNames[game.street]
	text.Draw(screen, stageText, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, stageText).Ceil()), 277, color.RGBA{193, 210, 197, 255})
	communityWidth, communityHeight, communityGap := 68, 96, 12
	communityX := (screenWidth - (5*communityWidth + 4*communityGap)) / 2
	for i, card := range game.community {
		rect := image.Rect(communityX+i*(communityWidth+communityGap), 290, communityX+i*(communityWidth+communityGap)+communityWidth, 290+communityHeight)
		a.drawPokerCard(screen, card, rect, false)
	}
	if len(game.community) == 0 {
		text.Draw(screen, "コミュニティカード", a.smallFont, centeredTextX(font.MeasureString(a.smallFont, "コミュニティカード").Ceil()), 337, color.RGBA{150, 180, 164, 255})
	}

	text.Draw(screen, fmt.Sprintf("あなた   チップ $%d", game.stacks[PlayerHuman]), a.smallFont, 350, 420, color.RGBA{255, 230, 171, 255})
	for i, card := range game.humanHole {
		rect := image.Rect(409+i*82, 433, 481+i*82, 533)
		a.drawPokerCard(screen, card, rect, false)
	}

	if game.finished {
		a.drawPokerResult(screen, game)
		return
	}
	raiseLabel := "レイズ $40"
	if game.toCall(PlayerHuman) == 0 {
		raiseLabel = "ベット $40"
	}
	labels := [...]string{"フォールド", game.CallLabel(), raiseLabel}
	actions := [...]PokerAction{PokerFold, PokerCheckCall, PokerRaise}
	for i, rect := range pokerActionButtonBounds() {
		enabled := game.turn == PlayerHuman && (actions[i] != PokerRaise || game.CanRaise(PlayerHuman))
		fill := color.RGBA{37, 86, 70, 255}
		border := color.RGBA{117, 150, 122, 255}
		if i == 0 {
			fill, border = color.RGBA{103, 45, 48, 255}, color.RGBA{200, 110, 110, 255}
		} else if i == 2 {
			fill, border = color.RGBA{100, 78, 36, 255}, color.RGBA{221, 179, 99, 255}
		}
		if !enabled {
			fill, border = color.RGBA{48, 61, 54, 255}, color.RGBA{77, 92, 82, 255}
		}
		a.fillRect(screen, image.Rect(rect.Min.X, rect.Min.Y+4, rect.Max.X, rect.Max.Y+4), color.RGBA{4, 22, 20, 170})
		a.fillRect(screen, rect, border)
		a.fillRect(screen, image.Rect(rect.Min.X+2, rect.Min.Y+2, rect.Max.X-2, rect.Max.Y-2), fill)
		label := labels[i]
		text.Draw(screen, label, a.smallFont, rect.Min.X+(rect.Dx()-font.MeasureString(a.smallFont, label).Ceil())/2, rect.Min.Y+36, color.RGBA{255, 244, 215, 255})
	}
	text.Draw(screen, "チェック / コールで続行。各ラウンド最大4回までレイズできます。", a.smallFont, centeredTextX(font.MeasureString(a.smallFont, "チェック / コールで続行。各ラウンド最大4回までレイズできます。").Ceil()), 698, color.RGBA{193, 210, 197, 255})
}

func (a *App) drawPokerResult(screen *ebiten.Image, game *PokerGame) {
	panel := image.Rect(170, 245, 790, 560)
	a.fillRect(screen, panel, color.RGBA{5, 27, 25, 225})
	label := game.result
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 320, color.RGBA{255, 245, 220, 255})
	if game.showdown {
		label = fmt.Sprintf("あなた: %s    AI: %s", pokerHandNames[game.humanHand.Category], pokerHandNames[game.aiHand.Category])
		text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 367, color.RGBA{232, 205, 151, 255})
	}
	label = fmt.Sprintf("ポット $%d", game.pot)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 414, color.RGBA{232, 205, 151, 255})

	labels := [...]string{"もう一度遊ぶ", "タイトルへ戻る"}
	for i, rect := range pokerResultButtonBounds() {
		border := color.RGBA{221, 179, 99, 255}
		if i == 1 {
			border = color.RGBA{151, 211, 228, 255}
		}
		a.fillRect(screen, image.Rect(rect.Min.X, rect.Min.Y+4, rect.Max.X, rect.Max.Y+4), color.RGBA{4, 22, 20, 170})
		a.fillRect(screen, rect, border)
		a.fillRect(screen, image.Rect(rect.Min.X+2, rect.Min.Y+2, rect.Max.X-2, rect.Max.Y-2), color.RGBA{37, 86, 70, 255})
		text.Draw(screen, labels[i], a.smallFont, rect.Min.X+(rect.Dx()-font.MeasureString(a.smallFont, labels[i]).Ceil())/2, rect.Min.Y+37, color.RGBA{255, 244, 215, 255})
	}
}

type TexasState struct {
	app     *App
	game    *PokerGame
	elapsed float64
}

func (s *TexasState) Init(int) {}

func (s *TexasState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyT) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if !s.game.finished && inpututil.IsKeyJustPressed(ebiten.KeyR) {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &TexasState{app: s.app, game: NewPokerGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel)},
		}
	}
	if s.game.finished {
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			return pgfsm.Result{
				Code:      pgfsm.CodeChange,
				NextState: &TexasState{app: s.app, game: NewPokerGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel)},
			}
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			point := image.Pt(x, y)
			buttons := pokerResultButtonBounds()
			if point.In(buttons[0]) {
				return pgfsm.Result{
					Code:      pgfsm.CodeChange,
					NextState: &TexasState{app: s.app, game: NewPokerGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel)},
				}
			}
			if point.In(buttons[1]) {
				return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
			}
		}
		return pgfsm.Result{}
	}

	delta := 1 / float64(ebiten.TPS())
	s.elapsed += delta
	s.game.Update(delta)
	if s.game.turn == PlayerHuman && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		point := image.Pt(x, y)
		for i, rect := range pokerActionButtonBounds() {
			if point.In(rect) {
				s.game.HumanAct(PokerAction(i))
				break
			}
		}
	}
	return pgfsm.Result{}
}

func (s *TexasState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawTexasHoldem(screen, s.game, s.elapsed)
}

package main

import (
	"fmt"
	"image"
	"image/color"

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
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	text.Draw(screen, fmt.Sprintf("%02d:%02d", minutes, seconds), a.bodyFont, 858, 43, color.RGBA{255, 245, 220, 255})
	text.Draw(screen, fmt.Sprintf("ブラインド %d/%d", game.smallBlindSize, game.bigBlindSize), a.smallFont, 335, 44, color.RGBA{232, 205, 151, 255})

	table := image.Rect(175, 87, 785, 575)
	a.fillRect(screen, table, color.RGBA{16, 79, 59, 255})
	turnText, turnColor := "あなたのターン", color.RGBA{255, 230, 171, 255}
	if game.turn == PlayerAI && !game.finished {
		turnText, turnColor = "AI のターン", color.RGBA{151, 211, 228, 255}
	}
	text.Draw(screen, turnText, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, turnText).Ceil()), 105, turnColor)

	text.Draw(screen, fmt.Sprintf("AI 所持金 %s", formatMoney(a.pokerWallets[PlayerAI])), a.smallFont, 245, 132, color.RGBA{174, 211, 225, 255})
	text.Draw(screen, fmt.Sprintf("AI チップ %d", game.stacks[PlayerAI]), a.smallFont, 245, 155, color.RGBA{174, 211, 225, 255})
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
	text.Draw(screen, "ポット", a.smallFont, 690, 318, color.RGBA{232, 205, 151, 255})
	text.Draw(screen, fmt.Sprintf("%d", game.pot), a.bodyFont, 690, 353, color.RGBA{255, 230, 171, 255})
	if len(game.community) == 0 {
		text.Draw(screen, "コミュニティカード", a.smallFont, centeredTextX(font.MeasureString(a.smallFont, "コミュニティカード").Ceil()), 337, color.RGBA{150, 180, 164, 255})
	}

	text.Draw(screen, fmt.Sprintf("あなた 所持金 %s", formatMoney(a.pokerWallets[PlayerHuman])), a.smallFont, 245, 420, color.RGBA{255, 230, 171, 255})
	text.Draw(screen, fmt.Sprintf("あなた チップ %d", game.stacks[PlayerHuman]), a.smallFont, 245, 443, color.RGBA{255, 230, 171, 255})
	for i, card := range game.humanHole {
		rect := image.Rect(409+i*82, 433, 481+i*82, 533)
		a.drawPokerCard(screen, card, rect, false)
	}
	handName := currentHumanHandName(game)
	text.Draw(screen, "役: "+handName, a.smallFont, 584, 485, color.RGBA{255, 230, 171, 255})

	if game.finished && game.actionPause <= 0 && game.handPause <= 0 {
		a.drawPokerResult(screen, game)
		return
	}
	if game.actionPause > 0 {
		a.drawPokerActionNotice(screen, game)
		return
	}
	if game.handPause > 0 {
		a.drawPokerHandSummary(screen, game)
		return
	}
	if game.handOver {
		return
	}
	raiseLabel := fmt.Sprintf("レイズ %d", game.raiseIncrement())
	if game.toCall(PlayerHuman) == 0 {
		raiseLabel = fmt.Sprintf("ベット %d", game.raiseIncrement())
	}
	labels := [...]string{"フォールド", game.CallLabel(), raiseLabel}
	actions := [...]PokerAction{PokerFold, PokerCheckCall, PokerRaise}
	for i, rect := range pokerActionButtonBounds() {
		enabled := game.turn == PlayerHuman
		if actions[i] == PokerFold && game.toCall(PlayerHuman) == 0 {
			enabled = false
		}
		if actions[i] == PokerRaise && !game.CanRaise(PlayerHuman) {
			enabled = false
		}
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
	betHint := fmt.Sprintf("ベット／レイズ額は %dチップ刻み。ブラインドは5ハンドごとに上がります。", game.raiseIncrement())
	text.Draw(screen, betHint, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, betHint).Ceil()), 698, color.RGBA{193, 210, 197, 255})
}

func currentHumanHandName(game *PokerGame) string {
	if len(game.community) < 3 {
		return "ハイカード"
	}
	cards := append(append([]PokerCard{}, game.humanHole[:]...), game.community...)
	value, ok := EvaluateBest(cards)
	if !ok {
		return "ハイカード"
	}
	return pokerHandNames[value.Category]
}

func (a *App) drawPokerActionNotice(screen *ebiten.Image, game *PokerGame) {
	panel := image.Rect(150, 245, 810, 435)
	a.fillRect(screen, panel, color.RGBA{5, 27, 25, 225})
	actor := "あなたの選択"
	if game.actionActor == PlayerAI {
		actor = "AIの選択"
	}
	text.Draw(screen, actor, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, actor).Ceil()), 305, color.RGBA{193, 210, 197, 255})
	text.Draw(screen, game.actionNotice, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, game.actionNotice).Ceil()), 385, color.RGBA{255, 230, 171, 255})
}

func (a *App) drawPokerHandSummary(screen *ebiten.Image, game *PokerGame) {
	panel := image.Rect(150, 245, 810, 435)
	a.fillRect(screen, panel, color.RGBA{5, 27, 25, 225})
	text.Draw(screen, game.handMessage, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, game.handMessage).Ceil()), 325, color.RGBA{255, 245, 220, 255})
	if game.showdown {
		label := fmt.Sprintf("あなた: %s    AI: %s", pokerHandNames[game.humanHand.Category], pokerHandNames[game.aiHand.Category])
		text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 379, color.RGBA{232, 205, 151, 255})
	}
}

func (a *App) drawPokerResult(screen *ebiten.Image, game *PokerGame) {
	panel := image.Rect(170, 245, 790, 560)
	a.fillRect(screen, panel, color.RGBA{5, 27, 25, 225})
	label := "あなたの勝ち！"
	if game.winner == PlayerAI {
		label = "AIの勝ち"
	}
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 320, color.RGBA{255, 245, 220, 255})
	text.Draw(screen, game.result, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, game.result).Ceil()), 356, color.RGBA{193, 210, 197, 255})
	if game.showdown {
		label = fmt.Sprintf("あなた: %s    AI: %s", pokerHandNames[game.humanHand.Category], pokerHandNames[game.aiHand.Category])
		text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 390, color.RGBA{232, 205, 151, 255})
	}
	label = fmt.Sprintf("優勝賞金 %s", formatMoney(pokerPrizePoolCents))
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 423, color.RGBA{232, 205, 151, 255})
	label = fmt.Sprintf("所持金  あなた %s    AI %s", formatMoney(a.pokerWallets[PlayerHuman]), formatMoney(a.pokerWallets[PlayerAI]))
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 458, color.RGBA{193, 210, 197, 255})

	replayLabel := "もう一度遊ぶ"
	if !a.canEnterPokerTournament() {
		replayLabel = "所持金不足"
	}
	labels := [...]string{replayLabel, "タイトルへ戻る"}
	for i, rect := range pokerResultButtonBounds() {
		border := color.RGBA{221, 179, 99, 255}
		fill := color.RGBA{37, 86, 70, 255}
		if i == 1 {
			border = color.RGBA{151, 211, 228, 255}
		} else if !a.canEnterPokerTournament() {
			border = color.RGBA{77, 92, 82, 255}
			fill = color.RGBA{48, 61, 54, 255}
		}
		a.fillRect(screen, image.Rect(rect.Min.X, rect.Min.Y+4, rect.Max.X, rect.Max.Y+4), color.RGBA{4, 22, 20, 170})
		a.fillRect(screen, rect, border)
		a.fillRect(screen, image.Rect(rect.Min.X+2, rect.Min.Y+2, rect.Max.X-2, rect.Max.Y-2), fill)
		text.Draw(screen, labels[i], a.smallFont, rect.Min.X+(rect.Dx()-font.MeasureString(a.smallFont, labels[i]).Ceil())/2, rect.Min.Y+37, color.RGBA{255, 244, 215, 255})
	}
}

type TexasState struct {
	app              *App
	game             *PokerGame
	elapsed          float64
	effects          MatchEffect
	observedHandOver bool
	settled          bool
}

func (s *TexasState) Init(int) {}

func (s *TexasState) replayTournament() pgfsm.Result {
	game := s.app.enterPokerTournament(s.game.aiLevel)
	if game == nil {
		return pgfsm.Result{}
	}
	return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TexasState{app: s.app, game: game}}
}

func (s *TexasState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyT) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if !s.game.finished && inpututil.IsKeyJustPressed(ebiten.KeyR) {
		return s.replayTournament()
	}
	delta := 1 / float64(ebiten.TPS())
	s.elapsed += delta
	s.game.Update(delta)
	if s.game.finished && !s.settled {
		s.app.settlePokerTournament(s.game)
		s.settled = true
	}
	s.effects.Update(delta)
	if !s.game.handOver {
		s.observedHandOver = false
	} else if !s.observedHandOver {
		s.observedHandOver = true
		if s.game.winner == PlayerHuman && !s.game.tie {
			s.effects.Burst(image.Pt(480, 338), image.Pt(480, 483))
		}
	}
	if s.game.finished && s.game.actionPause <= 0 && s.game.handPause <= 0 {
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			return s.replayTournament()
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			point := image.Pt(x, y)
			buttons := pokerResultButtonBounds()
			if point.In(buttons[0]) {
				return s.replayTournament()
			}
			if point.In(buttons[1]) {
				return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
			}
		}
		return pgfsm.Result{}
	}
	if s.game.finished || s.game.handOver || s.game.actionPause > 0 || s.game.handPause > 0 {
		return pgfsm.Result{}
	}
	if s.game.turn == PlayerHuman && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		point := image.Pt(x, y)
		for i, rect := range pokerActionButtonBounds() {
			if point.In(rect) {
				s.game.HumanAct(PokerAction(i))
				if s.game.handOver && !s.observedHandOver {
					s.observedHandOver = true
					if s.game.winner == PlayerHuman && !s.game.tie {
						s.effects.Burst(image.Pt(480, 338), image.Pt(480, 483))
					}
				}
				break
			}
		}
	}
	return pgfsm.Result{}
}

func (s *TexasState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawTexasHoldem(screen, s.game, s.elapsed)
	s.app.drawMatchEffect(screen, &s.effects)
}

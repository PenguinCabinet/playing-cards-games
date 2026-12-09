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
	baccaratCardWidth  = 82
	baccaratCardHeight = 114
	baccaratCardGap    = 8
)

var baccaratBetAmounts = [...]int{10, 50, 100, 500, 0}

func baccaratAmountBounds() [5]image.Rectangle {
	const width, height, gap = 120, 42, 12
	left := (screenWidth - (5*width + 4*gap)) / 2
	bounds := [5]image.Rectangle{}
	for i := range bounds {
		x := left + i*(width+gap)
		bounds[i] = image.Rect(x, 462, x+width, 462+height)
	}
	return bounds
}

func baccaratTargetBounds() [3]image.Rectangle {
	const width, height, gap = 220, 74, 18
	left := (screenWidth - (3*width + 2*gap)) / 2
	bounds := [3]image.Rectangle{}
	for i := range bounds {
		x := left + i*(width+gap)
		bounds[i] = image.Rect(x, 544, x+width, 544+height)
	}
	return bounds
}

func baccaratCardBounds(side, index int) image.Rectangle {
	center := 300
	if side == int(BaccaratBanker) {
		center = 660
	}
	const maxCards = 3
	totalWidth := maxCards*baccaratCardWidth + (maxCards-1)*baccaratCardGap
	left := center - totalWidth/2
	x := left + index*(baccaratCardWidth+baccaratCardGap)
	return image.Rect(x, 210, x+baccaratCardWidth, 210+baccaratCardHeight)
}

type BaccaratState struct {
	app     *App
	game    *BaccaratGame
	elapsed float64
	effects MatchEffect
}

func (s *BaccaratState) Init(int) {}

func (s *BaccaratState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		return s.newGame()
	}
	if s.game.finished {
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			return s.newGame()
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			point := image.Pt(x, y)
			buttons := resultButtonBounds()
			if point.In(buttons[0]) {
				return s.newGame()
			}
			if point.In(buttons[1]) {
				return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
			}
		}
		return pgfsm.Result{}
	}

	delta := 1 / float64(ebiten.TPS())
	s.elapsed += delta
	s.effects.Update(delta)
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return pgfsm.Result{}
	}

	x, y := ebiten.CursorPosition()
	point := image.Pt(x, y)
	for i, bounds := range baccaratAmountBounds() {
		if !point.In(bounds) {
			continue
		}
		amount := baccaratBetAmounts[i]
		if amount == 0 {
			amount = s.game.chips
		}
		if amount <= s.game.chips {
			s.game.SetBetAmount(amount)
		}
		return pgfsm.Result{}
	}
	for i, bounds := range baccaratTargetBounds() {
		if !point.In(bounds) {
			continue
		}
		s.deal(BaccaratBet(i))
		return pgfsm.Result{}
	}
	return pgfsm.Result{}
}

func (s *BaccaratState) deal(bet BaccaratBet) {
	if !s.game.Deal(bet) {
		return
	}
	if s.game.lastNet > 0 {
		center := image.Pt(480, 267)
		if s.game.lastWinner == BaccaratPlayer {
			center = image.Pt(300, 267)
		} else if s.game.lastWinner == BaccaratBanker {
			center = image.Pt(660, 267)
		}
		s.effects.Burst(center, center)
	}
}

func (s *BaccaratState) newGame() pgfsm.Result {
	return pgfsm.Result{
		Code: pgfsm.CodeChange,
		NextState: &BaccaratState{
			app:  s.app,
			game: NewBaccaratGame(rand.New(rand.NewSource(time.Now().UnixNano()))),
		},
	}
}

func (s *BaccaratState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawBaccarat(screen, s.game)
	s.app.drawMatchEffect(screen, &s.effects)
	if s.game.finished {
		s.drawFinished(screen)
	}
}

func (a *App) drawBaccarat(screen *ebiten.Image, game *BaccaratGame) {
	screen.Fill(color.RGBA{12, 43, 38, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 77), color.RGBA{8, 35, 31, 255})
	a.fillRect(screen, image.Rect(0, 75, screenWidth, 78), color.RGBA{213, 173, 95, 255})
	text.Draw(screen, "バカラ", a.bodyFont, 24, 43, color.RGBA{255, 245, 220, 255})

	text.Draw(screen, "戦績", a.smallFont, 286, 49, color.RGBA{150, 180, 164, 255})
	for i, winner := range game.history {
		x := 330 + i*26
		fill := [...]color.RGBA{
			{55, 125, 180, 255},
			{190, 73, 73, 255},
			{214, 178, 91, 255},
		}[winner]
		a.fillRect(screen, image.Rect(x, 34, x+20, 54), fill)
		letter := [...]string{"P", "B", "T"}[winner]
		text.Draw(screen, letter, a.smallFont, x+5, 50, color.RGBA{255, 255, 245, 255})
	}
	text.Draw(screen, fmt.Sprintf("チップ %d", game.chips), a.smallFont, 700, 36, color.RGBA{232, 205, 151, 255})
	text.Draw(screen, fmt.Sprintf("第 %d 戦", game.rounds+1), a.smallFont, 700, 62, color.RGBA{174, 211, 225, 255})

	table := image.Rect(120, 96, 840, 340)
	a.fillRect(screen, table, color.RGBA{16, 79, 59, 255})
	a.fillRect(screen, image.Rect(table.Min.X, table.Min.Y, table.Max.X, table.Min.Y+2), color.RGBA{58, 117, 88, 255})

	playerScore, bankerScore := "-", "-"
	if len(game.playerHand) > 0 {
		playerScore = fmt.Sprintf("%d", game.playerTotal)
	}
	if len(game.bankerHand) > 0 {
		bankerScore = fmt.Sprintf("%d", game.bankerTotal)
	}
	text.Draw(screen, "PLAYER", a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, "PLAYER").Ceil())-180, 192, color.RGBA{151, 211, 228, 255})
	text.Draw(screen, playerScore, a.bodyFont, 378, 192, color.RGBA{255, 245, 220, 255})
	text.Draw(screen, "BANKER", a.bodyFont, 600, 192, color.RGBA{236, 154, 154, 255})
	text.Draw(screen, bankerScore, a.bodyFont, 738, 192, color.RGBA{255, 245, 220, 255})

	a.drawBaccaratHand(screen, game, int(BaccaratPlayer))
	a.drawBaccaratHand(screen, game, int(BaccaratBanker))

	a.drawBaccaratResultPanel(screen, game)

	text.Draw(screen, "賭け金", a.smallFont, 96, 452, color.RGBA{193, 210, 197, 255})
	for i, bounds := range baccaratAmountBounds() {
		amount := baccaratBetAmounts[i]
		label := fmt.Sprintf("%d", amount)
		if amount == 0 {
			label = "全額"
			amount = game.chips
		}
		selected := game.betAmount == amount
		enabled := amount <= game.chips && amount >= baccaratMinBet
		a.drawBaccaratChoice(screen, bounds, label, selected, enabled, color.RGBA{117, 150, 122, 255})
	}

	instruction := "賭け金を選び、PLAYER / BANKER / TIE をクリック"
	if game.roundOver {
		instruction = "結果を確認して、次の賭けを選んでください"
	}
	text.Draw(screen, instruction, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, instruction).Ceil()), 536, color.RGBA{193, 210, 197, 255})

	labels := [...]string{"PLAYER  1:1", "BANKER  0.95:1", "TIE  8:1"}
	colors := [...]color.RGBA{
		{55, 125, 180, 255},
		{190, 73, 73, 255},
		{214, 178, 91, 255},
	}
	for i, bounds := range baccaratTargetBounds() {
		selected := game.roundOver && i == int(game.lastBet)
		a.drawBaccaratTarget(screen, bounds, labels[i], colors[i], selected)
	}

	text.Draw(screen, "R: 最初から  ESC: タイトル", a.smallFont, 24, screenHeight-18, color.RGBA{150, 180, 164, 255})
	text.Draw(screen, "Player 1:1  /  Banker 0.95:1  /  Tie 8:1", a.smallFont, 590, screenHeight-18, color.RGBA{150, 180, 164, 255})
}

func (a *App) drawBaccaratHand(screen *ebiten.Image, game *BaccaratGame, side int) {
	hand := game.playerHand
	winning := game.winningHandIsPlayer()
	if side == int(BaccaratBanker) {
		hand = game.bankerHand
		winning = game.winningHandIsBanker()
	}
	for i, card := range hand {
		rect := baccaratCardBounds(side, i)
		a.drawPokerCard(screen, card, rect, false)
		if winning {
			a.fillRect(screen, image.Rect(rect.Min.X-3, rect.Min.Y-3, rect.Max.X+3, rect.Min.Y), color.RGBA{247, 224, 177, 255})
			a.fillRect(screen, image.Rect(rect.Min.X-3, rect.Max.Y, rect.Max.X+3, rect.Max.Y+3), color.RGBA{247, 224, 177, 255})
			a.fillRect(screen, image.Rect(rect.Min.X-3, rect.Min.Y, rect.Min.X, rect.Max.Y), color.RGBA{247, 224, 177, 255})
			a.fillRect(screen, image.Rect(rect.Max.X, rect.Min.Y, rect.Max.X+3, rect.Max.Y), color.RGBA{247, 224, 177, 255})
		}
	}
}

func (a *App) drawBaccaratResultPanel(screen *ebiten.Image, game *BaccaratGame) {
	panel := image.Rect(150, 354, 810, 422)
	a.fillRect(screen, panel, color.RGBA{19, 57, 52, 255})
	if !game.roundOver {
		label := "PLAYER / BANKER / TIE のどれかに賭けてください"
		text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 395, color.RGBA{193, 210, 197, 255})
		return
	}

	headline := fmt.Sprintf("%s の勝ち", baccaratBetNames[game.lastWinner])
	if game.lastWinner == BaccaratTie {
		headline = "TIE（引き分け）"
	}
	tint := color.RGBA{255, 230, 171, 255}
	if game.lastWinner == BaccaratPlayer {
		tint = color.RGBA{151, 211, 228, 255}
	} else if game.lastWinner == BaccaratBanker {
		tint = color.RGBA{236, 154, 154, 255}
	}
	text.Draw(screen, headline, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, headline).Ceil()), 384, tint)

	detail := ""
	switch {
	case game.lastNet > 0:
		detail = fmt.Sprintf("%s 的中  +%dチップ", baccaratBetNames[game.lastBet], game.lastNet)
	case game.lastWinner == BaccaratTie && game.lastBet != BaccaratTie:
		detail = fmt.Sprintf("%s への賭けは返却（±0）", baccaratBetNames[game.lastBet])
	case game.lastNet < 0:
		detail = fmt.Sprintf("%s 不的中  %dチップ", baccaratBetNames[game.lastBet], game.lastNet)
	default:
		detail = fmt.Sprintf("%s の結果", baccaratBetNames[game.lastBet])
	}
	text.Draw(screen, detail, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, detail).Ceil()), 412, color.RGBA{193, 210, 197, 255})
}

func (a *App) drawBaccaratChoice(screen *ebiten.Image, bounds image.Rectangle, label string, selected, enabled bool, base color.RGBA) {
	fill, border := color.RGBA{37, 70, 60, 255}, base
	if selected {
		fill, border = color.RGBA{100, 78, 36, 255}, color.RGBA{247, 224, 177, 255}
	}
	if !enabled {
		fill, border = color.RGBA{48, 61, 54, 255}, color.RGBA{77, 92, 82, 255}
	}
	a.fillRect(screen, bounds, border)
	a.fillRect(screen, image.Rect(bounds.Min.X+2, bounds.Min.Y+2, bounds.Max.X-2, bounds.Max.Y-2), fill)
	text.Draw(screen, label, a.bodyFont, bounds.Min.X+(bounds.Dx()-font.MeasureString(a.bodyFont, label).Ceil())/2, bounds.Min.Y+29, color.RGBA{255, 244, 215, 255})
}

func (a *App) drawBaccaratTarget(screen *ebiten.Image, bounds image.Rectangle, label string, tint color.RGBA, selected bool) {
	fill := color.RGBA{tint.R / 3, tint.G / 3, tint.B / 3, 255}
	border := tint
	if selected {
		fill = color.RGBA{100, 78, 36, 255}
		border = color.RGBA{247, 224, 177, 255}
	}
	a.fillRect(screen, bounds, border)
	a.fillRect(screen, image.Rect(bounds.Min.X+3, bounds.Min.Y+3, bounds.Max.X-3, bounds.Max.Y-3), fill)
	text.Draw(screen, label, a.bodyFont, bounds.Min.X+(bounds.Dx()-font.MeasureString(a.bodyFont, label).Ceil())/2, bounds.Min.Y+45, color.RGBA{255, 244, 215, 255})
}

func (s *BaccaratState) drawFinished(screen *ebiten.Image) {
	a := s.app
	a.fillRect(screen, image.Rect(0, 0, screenWidth, screenHeight), color.RGBA{4, 16, 15, 210})
	panel := image.Rect(120, 180, screenWidth-120, 550)
	a.fillRect(screen, panel, color.RGBA{19, 57, 52, 255})
	a.fillRect(screen, image.Rect(panel.Min.X+5, panel.Min.Y+5, panel.Max.X-5, panel.Max.Y-5), color.RGBA{14, 47, 43, 255})
	label := "ゲーム終了"
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 290, color.RGBA{255, 230, 171, 255})
	text.Draw(screen, "チップがなくなりました", a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, "チップがなくなりました").Ceil()), 350, color.RGBA{232, 205, 151, 255})
	text.Draw(screen, fmt.Sprintf("最終チップ %d  •  %d ラウンド", s.game.chips, s.game.rounds), a.smallFont, centeredTextX(font.MeasureString(a.smallFont, fmt.Sprintf("最終チップ %d  •  %d ラウンド", s.game.chips, s.game.rounds)).Ceil()), 405, color.RGBA{193, 210, 197, 255})
	for i, button := range resultButtonBounds() {
		fill, border := color.RGBA{37, 86, 70, 255}, color.RGBA{117, 150, 122, 255}
		if i == 0 {
			border = color.RGBA{221, 179, 99, 255}
		}
		a.fillRect(screen, button, border)
		a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), fill)
		buttonLabel := [...]string{"もう一度遊ぶ", "タイトルへ戻る"}[i]
		text.Draw(screen, buttonLabel, a.smallFont, button.Min.X+(button.Dx()-font.MeasureString(a.smallFont, buttonLabel).Ceil())/2, button.Min.Y+36, color.RGBA{255, 244, 215, 255})
	}
}

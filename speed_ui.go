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
	speedCardWidth  = 82
	speedCardHeight = 114
	speedCardGap    = 9
)

func speedHandCardBounds(index int) image.Rectangle {
	totalWidth := speedHandSize*speedCardWidth + (speedHandSize-1)*speedCardGap
	left := (screenWidth - totalWidth) / 2
	x := left + index*(speedCardWidth+speedCardGap)
	return image.Rect(x, 510, x+speedCardWidth, 510+speedCardHeight)
}

func speedCenterCardBounds(lane int) image.Rectangle {
	x := 394 + lane*104
	return image.Rect(x, 247, x+88, 369)
}

func speedAdvanceButtonBounds() image.Rectangle {
	return image.Rect(365, 397, 595, 445)
}

func speedReserveBounds(lane int) image.Rectangle {
	x := 263 + lane*345
	return image.Rect(x, 261, x+66, 354)
}

type SpeedState struct {
	app        *App
	game       *SpeedGame
	elapsed    float64
	effects    MatchEffect
	notice     string
	noticeTime float64
}

func (s *SpeedState) Init(int) {}

func (s *SpeedState) Update(int) pgfsm.Result {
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
	if s.noticeTime > 0 {
		s.noticeTime -= delta
		if s.noticeTime <= 0 {
			s.notice = ""
		}
	}
	s.game.Update(delta)
	s.effects.Update(delta)
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		s.performSpeedAction()
		return pgfsm.Result{}
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return pgfsm.Result{}
	}

	x, y := ebiten.CursorPosition()
	point := image.Pt(x, y)
	if point.In(speedAdvanceButtonBounds()) {
		s.performSpeedAction()
		return pgfsm.Result{}
	}
	for lane := range s.game.center {
		if point.In(speedCenterCardBounds(lane)) {
			if !s.game.CanAnyonePlay() {
				s.performSpeedAction()
			} else {
				s.showNotice("場札は、両者とも出せない時に更新できます")
			}
			return pgfsm.Result{}
		}
	}
	for handIndex := range s.game.hands[PlayerHuman] {
		if !point.In(speedHandCardBounds(handIndex)) {
			continue
		}
		if s.game.CanPlayCard(PlayerHuman, handIndex) {
			s.playHumanCard(handIndex)
		} else {
			s.showNotice("そのカードは今は出せません。赤枠のカードを選んでください")
		}
		return pgfsm.Result{}
	}
	return pgfsm.Result{}
}

func (s *SpeedState) performSpeedAction() {
	for handIndex := range s.game.hands[PlayerHuman] {
		if s.game.CanPlayCard(PlayerHuman, handIndex) {
			s.playHumanCard(handIndex)
			return
		}
	}
	if s.game.AdvanceCenter() {
		s.notice = "場札を更新しました"
		s.noticeTime = 0.8
		return
	}
	if s.game.CanPlay(PlayerAI) {
		s.showNotice("AIが出せるカードを持っています。少し待ってください")
	} else {
		s.showNotice("場札を更新できません")
	}
}

func (s *SpeedState) playHumanCard(handIndex int) {
	cardRect := speedHandCardBounds(handIndex)
	lane, ok := s.bestHumanLane(handIndex)
	if !ok || !s.game.PlayCard(PlayerHuman, handIndex, lane) {
		return
	}
	if s.game.finished {
		s.burstAt(cardRect)
	}
	s.notice = "カードを出しました"
	s.noticeTime = 0.45
}

func (s *SpeedState) bestHumanLane(handIndex int) (int, bool) {
	card := s.game.hands[PlayerHuman][handIndex]
	bestLane, bestFollowups := 0, -1
	for lane := range s.game.center {
		if !speedCardsAdjacent(card, s.game.topCard(lane)) {
			continue
		}
		followups := 0
		for otherIndex, other := range s.game.hands[PlayerHuman] {
			if otherIndex != handIndex && speedCardsAdjacent(other, card) {
				followups++
			}
		}
		if followups > bestFollowups {
			bestLane, bestFollowups = lane, followups
		}
	}
	return bestLane, bestFollowups >= 0
}

func (s *SpeedState) showNotice(message string) {
	s.notice = message
	s.noticeTime = 1.2
}

func (s *SpeedState) newGame() pgfsm.Result {
	return pgfsm.Result{
		Code: pgfsm.CodeChange,
		NextState: &SpeedState{
			app:  s.app,
			game: NewSpeedGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.game.aiLevel),
		},
	}
}

func (s *SpeedState) burstAt(rect image.Rectangle) {
	center := image.Pt(rect.Min.X+rect.Dx()/2, rect.Min.Y+rect.Dy()/2)
	s.effects.Burst(center, center)
}

func (s *SpeedState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawSpeed(screen, s.game, s.elapsed, s.notice)
	s.app.drawMatchEffect(screen, &s.effects)
	if s.game.finished {
		s.drawResult(screen)
	}
}

func (a *App) drawSpeed(screen *ebiten.Image, game *SpeedGame, elapsed float64, notice string) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 77), color.RGBA{10, 37, 34, 255})
	a.fillRect(screen, image.Rect(0, 75, screenWidth, 78), color.RGBA{213, 173, 95, 255})
	text.Draw(screen, "スピード", a.bodyFont, 24, 43, color.RGBA{255, 245, 220, 255})
	text.Draw(screen, fmt.Sprintf("AI 残り %d枚", len(game.hands[PlayerAI])+len(game.stocks[PlayerAI])), a.smallFont, 705, 43, color.RGBA{174, 211, 225, 255})
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	text.Draw(screen, fmt.Sprintf("%02d:%02d", minutes, seconds), a.bodyFont, 858, 43, color.RGBA{255, 245, 220, 255})

	text.Draw(screen, "AI 手札", a.smallFont, 104, 158, color.RGBA{193, 210, 197, 255})
	for i := 0; i < len(game.hands[PlayerAI]); i++ {
		rect := image.Rect(329+i*54, 105, 373+i*54, 167)
		a.drawCardBack(screen, rect)
	}
	text.Draw(screen, fmt.Sprintf("山札 %d", len(game.stocks[PlayerAI])), a.smallFont, 729, 158, color.RGBA{174, 211, 225, 255})

	for lane := range game.center {
		reserve := speedReserveBounds(lane)
		reserveCount := len(game.reserve[lane])
		reserveLabel := fmt.Sprintf("予備 %d", reserveCount)
		if reserveCount > 0 {
			a.drawCardBack(screen, reserve)
		} else {
			reserveLabel = "再利用"
			a.fillRect(screen, reserve, color.RGBA{51, 78, 68, 255})
		}
		text.Draw(screen, reserveLabel, a.smallFont, reserve.Min.X-5, reserve.Max.Y+24, color.RGBA{193, 210, 197, 255})

		center := speedCenterCardBounds(lane)
		a.fillRect(screen, image.Rect(center.Min.X-3, center.Min.Y-3, center.Max.X+3, center.Max.Y+3), color.RGBA{221, 179, 99, 255})
		a.drawPokerCard(screen, game.topCard(lane), center, false)
	}
	status := "赤枠の手札をクリック / Spaceで自動プレイ"
	if !game.CanPlay(PlayerHuman) && game.CanPlay(PlayerAI) {
		status = "AIのプレイを待っています"
	} else if !game.CanAnyonePlay() {
		status = "どちらも出せません。Spaceか中央札クリックで更新"
	}
	if notice != "" {
		status = notice
	}
	text.Draw(screen, status, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, status).Ceil()), 389, color.RGBA{193, 210, 197, 255})
	button := speedAdvanceButtonBounds()
	buttonFill, buttonBorder := color.RGBA{37, 86, 70, 255}, color.RGBA{117, 150, 122, 255}
	buttonLabel := "自動で1枚出す  [Space]"
	if !game.CanPlay(PlayerHuman) && game.CanPlay(PlayerAI) {
		buttonLabel = "AIのプレイ待ち"
		buttonFill, buttonBorder = color.RGBA{48, 61, 54, 255}, color.RGBA{77, 92, 82, 255}
	} else if !game.CanPlay(PlayerHuman) {
		buttonLabel = "場札をめくる  [Space]"
	}
	if !game.CanAnyonePlay() {
		buttonFill, buttonBorder = color.RGBA{100, 78, 36, 255}, color.RGBA{221, 179, 99, 255}
	}
	a.fillRect(screen, button, buttonBorder)
	a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), buttonFill)
	text.Draw(screen, buttonLabel, a.smallFont, button.Min.X+(button.Dx()-font.MeasureString(a.smallFont, buttonLabel).Ceil())/2, button.Min.Y+30, color.RGBA{255, 244, 215, 255})

	text.Draw(screen, "出せる手札をクリック", a.smallFont, 96, 491, color.RGBA{232, 205, 151, 255})
	text.Draw(screen, fmt.Sprintf("山札 %d", len(game.stocks[PlayerHuman])), a.smallFont, 96, 639, color.RGBA{232, 205, 151, 255})
	if len(game.stocks[PlayerHuman]) > 0 {
		a.drawCardBack(screen, image.Rect(104, 524, 168, 614))
	}
	for i, card := range game.hands[PlayerHuman] {
		rect := speedHandCardBounds(i)
		playable := false
		for lane := range game.center {
			if speedCardsAdjacent(card, game.topCard(lane)) {
				playable = true
				break
			}
		}
		border := color.RGBA{99, 128, 112, 255}
		a.fillRect(screen, image.Rect(rect.Min.X-2, rect.Min.Y-2, rect.Max.X+2, rect.Max.Y+2), border)
		a.drawPokerCard(screen, card, rect, false)
		if playable {
			a.drawSpeedPlayableOutline(screen, rect)
		}
	}
	text.Draw(screen, fmt.Sprintf("AI %d%%  •  R: やり直す  ESC: タイトル", game.aiLevel), a.smallFont, 24, screenHeight-18, color.RGBA{150, 180, 164, 255})
	text.Draw(screen, fmt.Sprintf("出した枚数 %d", game.humanPlayed), a.smallFont, 820, screenHeight-18, color.RGBA{150, 180, 164, 255})
}

func (a *App) drawSpeedPlayableOutline(screen *ebiten.Image, rect image.Rectangle) {
	const thickness = 4
	red := color.RGBA{255, 54, 54, 255}
	a.fillRect(screen, image.Rect(rect.Min.X-thickness, rect.Min.Y-thickness, rect.Max.X+thickness, rect.Min.Y), red)
	a.fillRect(screen, image.Rect(rect.Min.X-thickness, rect.Max.Y, rect.Max.X+thickness, rect.Max.Y+thickness), red)
	a.fillRect(screen, image.Rect(rect.Min.X-thickness, rect.Min.Y, rect.Min.X, rect.Max.Y), red)
	a.fillRect(screen, image.Rect(rect.Max.X, rect.Min.Y, rect.Max.X+thickness, rect.Max.Y), red)
}

func (s *SpeedState) drawResult(screen *ebiten.Image) {
	a := s.app
	overlay := color.RGBA{4, 16, 15, 205}
	a.fillRect(screen, image.Rect(0, 0, screenWidth, screenHeight), overlay)
	panel := image.Rect(120, 180, screenWidth-120, 550)
	a.fillRect(screen, panel, color.RGBA{19, 57, 52, 255})
	a.fillRect(screen, image.Rect(panel.Min.X+5, panel.Min.Y+5, panel.Max.X-5, panel.Max.Y-5), color.RGBA{14, 47, 43, 255})
	label, tint := "あなたの勝ち！", color.RGBA{255, 230, 171, 255}
	if s.game.winner == PlayerAI {
		label, tint = "AI の勝ち", color.RGBA{151, 211, 228, 255}
	}
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 300, tint)
	text.Draw(screen, "手札と山札を先に出し切りました", a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, "手札と山札を先に出し切りました").Ceil()), 360, color.RGBA{232, 205, 151, 255})
	for i, button := range resultButtonBounds() {
		fill, border := color.RGBA{37, 86, 70, 255}, color.RGBA{117, 150, 122, 255}
		if i == 0 {
			border = color.RGBA{221, 179, 99, 255}
		}
		a.fillRect(screen, button, border)
		a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), fill)
		label := [...]string{"もう一度遊ぶ", "タイトルへ戻る"}[i]
		text.Draw(screen, label, a.smallFont, button.Min.X+(button.Dx()-font.MeasureString(a.smallFont, label).Ceil())/2, button.Min.Y+36, color.RGBA{255, 244, 215, 255})
	}
}

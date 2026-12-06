package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"math/rand"
	"time"

	"github.com/PenguinCabinet/pgfsm"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

const (
	screenWidth  = 960
	screenHeight = 720
	cardWidth    = 96
	cardHeight   = 132
	cardGap      = 14
	cardsTop     = 100
	cardImageDir = "assets/playing-cards-images/cards/png/"
	cardBackFile = "card_back.png"
)

//go:embed assets/playing-cards-images/cards/png/*.png
var cardAssets embed.FS

type App struct {
	faces        [pairsPerGame]*ebiten.Image
	pokerFaces   [4][13]*ebiten.Image
	back         *ebiten.Image
	pixel        *ebiten.Image
	titleFont    font.Face
	bodyFont     font.Face
	smallFont    font.Face
	pokerWallets [2]int
}

func NewApp() (*App, error) {
	app := &App{
		pixel:        ebiten.NewImage(1, 1),
		pokerWallets: [2]int{pokerStartingWalletCents, pokerStartingWalletCents},
	}
	app.pixel.Fill(color.White)

	for suit := range pokerSuitNames {
		for rank := range pokerRankNames {
			filename := pokerCardFilename(PokerCard{Rank: rank + 2, Suit: suit})
			data, err := cardAssets.ReadFile(cardImageDir + filename)
			if err != nil {
				return nil, fmt.Errorf("read card image %s: %w", filename, err)
			}
			source, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, fmt.Errorf("decode card image %s: %w", filename, err)
			}
			app.pokerFaces[suit][rank] = ebiten.NewImageFromImage(source)
		}
	}
	for i, card := range memoryFaceCards {
		app.faces[i] = app.pokerFaces[card.Suit][card.Rank-2]
	}
	backData, err := cardAssets.ReadFile(cardImageDir + cardBackFile)
	if err != nil {
		return nil, fmt.Errorf("read card back image: %w", err)
	}
	backSource, _, err := image.Decode(bytes.NewReader(backData))
	if err != nil {
		return nil, fmt.Errorf("decode card back image: %w", err)
	}
	app.back = ebiten.NewImageFromImage(backSource)

	parsedFont, err := opentype.Parse(fonts.MPlus1pRegular_ttf)
	if err != nil {
		return nil, fmt.Errorf("parse font: %w", err)
	}
	for i, size := range []float64{58, 24, 17} {
		face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err != nil {
			return nil, fmt.Errorf("create font face: %w", err)
		}
		switch i {
		case 0:
			app.titleFont = face
		case 1:
			app.bodyFont = face
		case 2:
			app.smallFont = face
		}
	}
	return app, nil
}

func (a *App) canEnterPokerTournament() bool {
	return a.pokerWallets[PlayerHuman] >= pokerBuyInCents && a.pokerWallets[PlayerAI] >= pokerBuyInCents
}

func (a *App) enterPokerTournament(aiLevel int) *PokerGame {
	if !a.canEnterPokerTournament() {
		return nil
	}
	a.pokerWallets[PlayerHuman] -= pokerBuyInCents
	a.pokerWallets[PlayerAI] -= pokerBuyInCents
	return NewPokerGame(rand.New(rand.NewSource(time.Now().UnixNano())), aiLevel)
}

func (a *App) settlePokerTournament(game *PokerGame) {
	if !game.finished {
		return
	}
	if game.tie {
		a.pokerWallets[PlayerHuman] += pokerPrizePoolCents / 2
		a.pokerWallets[PlayerAI] += pokerPrizePoolCents - pokerPrizePoolCents/2
		return
	}
	a.pokerWallets[game.winner] += pokerPrizePoolCents
}

func cardBounds(index int) image.Rectangle {
	gridWidth := 4*cardWidth + 3*cardGap
	left := (screenWidth - gridWidth) / 2
	column, row := index%4, index/4
	x := left + column*(cardWidth+cardGap)
	y := cardsTop + row*(cardHeight+cardGap)
	return image.Rect(x, y, x+cardWidth, y+cardHeight)
}

func centeredTextX(textWidth int) int {
	return (screenWidth - textWidth) / 2
}

func difficultySliderBounds() image.Rectangle {
	return image.Rect(252, 352, 708, 398)
}

func difficultySliderTrackBounds() image.Rectangle {
	return image.Rect(270, 373, 690, 381)
}

func aiDifficultyKnobX(level int) int {
	if level < 0 {
		level = 0
	} else if level > 100 {
		level = 100
	}
	track := difficultySliderTrackBounds()
	return track.Min.X + (level*(track.Dx()-1)+50)/100
}

func aiDifficultyAtX(x int) int {
	track := difficultySliderTrackBounds()
	span := track.Dx() - 1
	if x < track.Min.X {
		x = track.Min.X
	} else if x > track.Max.X-1 {
		x = track.Max.X - 1
	}
	return ((x-track.Min.X)*100 + span/2) / span
}

func resultButtonBounds() [2]image.Rectangle {
	return [2]image.Rectangle{
		image.Rect(220, 465, 470, 525),
		image.Rect(490, 465, 740, 525),
	}
}

func titleGameButtonBounds() [2]image.Rectangle {
	return [2]image.Rectangle{
		image.Rect(170, 485, 470, 545),
		image.Rect(490, 485, 790, 545),
	}
}

func (a *App) fillRect(screen *ebiten.Image, rect image.Rectangle, clr color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(rect.Dx()), float64(rect.Dy()))
	op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	op.ColorScale.ScaleWithColor(clr)
	screen.DrawImage(a.pixel, op)
}

func (a *App) drawCardBack(screen *ebiten.Image, rect image.Rectangle) {
	a.fillRect(screen, image.Rect(rect.Min.X+3, rect.Min.Y+5, rect.Max.X+3, rect.Max.Y+5), color.RGBA{4, 20, 20, 130})
	a.fillRect(screen, rect, color.RGBA{232, 190, 100, 255})
	inner := image.Rect(rect.Min.X+2, rect.Min.Y+2, rect.Max.X-2, rect.Max.Y-2)
	op := &ebiten.DrawImageOptions{}
	width, height := a.back.Size()
	op.GeoM.Scale(float64(inner.Dx())/float64(width), float64(inner.Dy())/float64(height))
	op.GeoM.Translate(float64(inner.Min.X), float64(inner.Min.Y))
	screen.DrawImage(a.back, op)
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

func (a *App) drawTitle(screen *ebiten.Image) {
	screen.Fill(color.RGBA{14, 47, 43, 255})

	label := "トランプゲームの詰め合わせ"
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 186, color.RGBA{255, 245, 220, 255})

	for i, face := range []int{0, 3, 6} {
		x := screenWidth/2 - 153 + i*103
		y := 285
		a.fillRect(screen, image.Rect(x+3, y+5, x+87, y+127), color.RGBA{3, 16, 15, 130})
		a.fillRect(screen, image.Rect(x, y, x+84, y+122), color.RGBA{245, 232, 204, 255})
		op := &ebiten.DrawImageOptions{}
		width, height := a.faces[face].Size()
		op.GeoM.Scale(80/float64(width), 118/float64(height))
		op.GeoM.Translate(float64(x+2), float64(y+2))
		screen.DrawImage(a.faces[face], op)
	}

	labels := [...]string{"神経衰弱", "テキサスホールデム"}
	for i, button := range titleGameButtonBounds() {
		border := color.RGBA{221, 179, 99, 255}
		if i == 1 {
			border = color.RGBA{151, 211, 228, 255}
		}
		a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
		a.fillRect(screen, button, border)
		a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), color.RGBA{37, 86, 70, 255})
		label = labels[i]
		text.Draw(screen, label, a.bodyFont, button.Min.X+(button.Dx()-font.MeasureString(a.bodyFont, label).Ceil())/2, 524, color.RGBA{255, 244, 215, 255})
	}
}

func (a *App) drawDifficulty(screen *ebiten.Image, level int, kind GameKind) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 8), color.RGBA{213, 173, 95, 255})
	label := "AI レベル選択"
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 174, color.RGBA{255, 245, 220, 255})
	if kind == GameTexasHoldem {
		label = fmt.Sprintf("テキサスホールデム  参加費 %s（賞金分 %s + 手数料 %s）", formatMoney(pokerBuyInCents), formatMoney(pokerPrizeBuyInCents), formatMoney(pokerEntryFeeCents))
	} else {
		label = "神経衰弱のAIレベル"
	}
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 224, color.RGBA{193, 210, 197, 255})

	label = fmt.Sprintf("AI レベル  %d%%", level)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 316, color.RGBA{232, 205, 151, 255})

	track := difficultySliderTrackBounds()
	trackRect := image.Rect(track.Min.X, track.Min.Y-3, track.Max.X, track.Max.Y+3)
	knobX := aiDifficultyKnobX(level)
	a.fillRect(screen, trackRect, color.RGBA{51, 78, 68, 255})
	a.fillRect(screen, image.Rect(track.Min.X, trackRect.Min.Y, knobX, trackRect.Max.Y), color.RGBA{221, 179, 99, 255})
	for _, tickLevel := range []int{0, 50, 100} {
		x := aiDifficultyKnobX(tickLevel)
		a.fillRect(screen, image.Rect(x-1, track.Min.Y-9, x+2, track.Max.Y+9), color.RGBA{222, 190, 125, 255})
	}
	a.fillRect(screen, image.Rect(knobX-9, track.Min.Y-14, knobX+10, track.Max.Y+14), color.RGBA{247, 224, 177, 255})
	for _, tick := range []struct {
		level int
		label string
	}{{0, "0%"}, {50, "50%"}, {100, "100%"}} {
		x := aiDifficultyKnobX(tick.level)
		text.Draw(screen, tick.label, a.smallFont, x-font.MeasureString(a.smallFont, tick.label).Ceil()/2, 425, color.RGBA{193, 210, 197, 255})
	}

	var explanation, detail string
	if kind == GameTexasHoldem {
		switch level {
		case 0:
			explanation = "AIはランダムにアクションを選びます"
		case 100:
			explanation = "AIは手札と場札の強さを常に考慮します"
		default:
			explanation = fmt.Sprintf("AIは%d%%の確率で手札の強さを考慮します", level)
		}
		detail = fmt.Sprintf("所持金 あなた %s / AI %s   開始 1,500チップ   ブラインド 10/20", formatMoney(a.pokerWallets[PlayerHuman]), formatMoney(a.pokerWallets[PlayerAI]))
	} else {
		switch level {
		case 0:
			explanation = "AIは完全ランダムにカードを選びます"
		case 100:
			explanation = "覚えているペアがあれば必ず選びます"
		default:
			explanation = fmt.Sprintf("覚えているペアを%d%%の確率で選びます", level)
		}
		detail = "未知のカードしかない場合は、どのレベルでもランダムに選びます"
	}
	text.Draw(screen, explanation, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, explanation).Ceil()), 493, color.RGBA{222, 190, 125, 255})
	text.Draw(screen, detail, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, detail).Ceil()), 533, color.RGBA{193, 210, 197, 255})
	text.Draw(screen, "スライダーをドラッグ / ← → で調整", a.smallFont, centeredTextX(font.MeasureString(a.smallFont, "スライダーをドラッグ / ← → で調整").Ceil()), 562, color.RGBA{150, 180, 164, 255})

	canStart := kind != GameTexasHoldem || a.canEnterPokerTournament()
	button := image.Rect(screenWidth/2-138, 584, screenWidth/2+138, 644)
	a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
	buttonColor := color.RGBA{37, 86, 70, 255}
	borderColor := color.RGBA{221, 179, 99, 255}
	label = "このレベルで開始"
	textColor := color.RGBA{255, 244, 215, 255}
	if !canStart {
		buttonColor = color.RGBA{48, 61, 54, 255}
		borderColor = color.RGBA{77, 92, 82, 255}
		label = "所持金不足"
		textColor = color.RGBA{165, 170, 160, 255}
	}
	a.fillRect(screen, button, borderColor)
	a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), buttonColor)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 623, textColor)
	text.Draw(screen, "← → で選択 / ENTER で決定", a.smallFont, centeredTextX(font.MeasureString(a.smallFont, "← → で選択 / ENTER で決定").Ceil()), 685, color.RGBA{150, 180, 164, 255})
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

type DifficultyState struct {
	app      *App
	level    int
	dragging bool
	kind     GameKind
}

func (s *DifficultyState) Init(int) {}

func (s *DifficultyState) startGame() pgfsm.Result {
	if s.kind == GameTexasHoldem {
		game := s.app.enterPokerTournament(s.level)
		if game == nil {
			return pgfsm.Result{}
		}
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &TexasState{app: s.app, game: game},
		}
	}
	return pgfsm.Result{
		Code:      pgfsm.CodeChange,
		NextState: &PlayState{app: s.app, game: NewMatchGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.level)},
	}
}

func (s *DifficultyState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) && s.level > 0 {
		s.level--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) && s.level < 100 {
		s.level++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		return s.startGame()
	}
	if s.dragging {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			x, _ := ebiten.CursorPosition()
			s.level = aiDifficultyAtX(x)
			return pgfsm.Result{}
		}
		s.dragging = false
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		point := image.Pt(x, y)
		if point.In(difficultySliderBounds()) {
			s.dragging = true
			s.level = aiDifficultyAtX(x)
			return pgfsm.Result{}
		}
		if point.In(image.Rect(screenWidth/2-138, 584, screenWidth/2+138, 644)) {
			return s.startGame()
		}
	}
	return pgfsm.Result{}
}

func (s *DifficultyState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawDifficulty(screen, s.level, s.kind)
}

type TitleState struct {
	app *App
}

func (s *TitleState) Init(int) {}

func (s *TitleState) Update(int) pgfsm.Result {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		point := image.Pt(x, y)
		for i, button := range titleGameButtonBounds() {
			if point.In(button) {
				return pgfsm.Result{
					Code: pgfsm.CodeChange,
					NextState: &DifficultyState{
						app:   s.app,
						level: 50,
						kind:  GameKind(i),
					},
				}
			}
		}
	}
	return pgfsm.Result{}
}

func (s *TitleState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawTitle(screen)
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

func (a *App) drawMatchEffect(screen *ebiten.Image, effect *MatchEffect) {
	palette := [...]color.RGBA{
		{255, 57, 92, 255},   // rose
		{255, 157, 40, 255},  // orange
		{255, 228, 55, 255},  // yellow
		{85, 239, 105, 255},  // lime
		{47, 224, 202, 255},  // turquoise
		{55, 168, 255, 255},  // blue
		{170, 105, 255, 255}, // purple
		{255, 92, 210, 255},  // pink
	}
	for _, spark := range effect.sparks {
		fade := spark.life / effectDuration
		alpha := uint8(255 * fade)
		size := int(spark.size * (0.55 + fade*0.45))
		x, y := int(spark.x), int(spark.y)
		clr := palette[spark.colorID%len(palette)]
		clr.A = alpha
		glow := clr
		glow.A = alpha / 3
		a.fillRect(screen, image.Rect(x-size, y-size, x+size+1, y+size+1), glow)
		a.fillRect(screen, image.Rect(x-size/2, y-size/2, x+size/2+1, y+size/2+1), clr)
		shineSize := size / 3
		if shineSize < 2 {
			shineSize = 2
		}
		a.fillRect(screen, image.Rect(x-shineSize/2, y-shineSize/2, x+shineSize/2+1, y+shineSize/2+1), color.RGBA{255, 255, 240, alpha})
	}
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

func main() {
	app, err := NewApp()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("トランプゲームの詰め合わせ")

	machine := &pgfsm.Machine{LayoutWidth: screenWidth, LayoutHeight: screenHeight}
	machine.StateAdd(&TitleState{app: app})
	if err := ebiten.RunGame(machine); err != nil {
		log.Fatal(err)
	}
}

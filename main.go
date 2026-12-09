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
	cardImageDir = "assets/playing-cards-images/cards/png/"
	cardBackFile = "card_back.png"
)

//go:embed assets/playing-cards-images/cards/png/*.png
var cardAssets embed.FS

type App struct {
	faces      [pairsPerGame]*ebiten.Image
	pokerFaces [4][13]*ebiten.Image
	back       *ebiten.Image
	pixel      *ebiten.Image
	titleFont  font.Face
	bodyFont   font.Face
	smallFont  font.Face
}

func NewApp() (*App, error) {
	app := &App{pixel: ebiten.NewImage(1, 1)}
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

func (a *App) enterPokerTournament(aiLevel int) *PokerGame {
	return NewPokerGame(rand.New(rand.NewSource(time.Now().UnixNano())), aiLevel)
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

	labels := [...]string{"神経衰弱", "テキサスホールデム", "スピード", "バカラ"}
	for i, button := range titleGameButtonBounds() {
		border := color.RGBA{221, 179, 99, 255}
		switch i {
		case 1:
			border = color.RGBA{151, 211, 228, 255}
		case 2:
			border = color.RGBA{151, 211, 174, 255}
		case 3:
			border = color.RGBA{232, 151, 190, 255}
		}
		a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
		a.fillRect(screen, button, border)
		a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), color.RGBA{37, 86, 70, 255})
		label = labels[i]
		text.Draw(screen, label, a.bodyFont, button.Min.X+(button.Dx()-font.MeasureString(a.bodyFont, label).Ceil())/2, button.Min.Y+39, color.RGBA{255, 244, 215, 255})
	}
}

func (a *App) drawDifficulty(screen *ebiten.Image, level int, kind GameKind) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 8), color.RGBA{213, 173, 95, 255})
	label := "AI レベル選択"
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 174, color.RGBA{255, 245, 220, 255})
	switch kind {
	case GameTexasHoldem:
		label = "テキサスホールデム"
	case GameSpeed:
		label = "スピード"
	default:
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
	} else if kind == GameSpeed {
		switch level {
		case 0:
			explanation = "AIはゆっくりカードを出します"
		case 100:
			explanation = "AIは素早く、次の手も考えてカードを出します"
		default:
			explanation = fmt.Sprintf("AIの反応速度と先読み：%d%%", level)
		}
		minimumDelay, maximumDelay := speedAIReactionDelayBounds(level)
		detail = fmt.Sprintf("AIの1手ごとの待ち時間：約%.1f〜%.1f秒", minimumDelay, maximumDelay)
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

	button := image.Rect(screenWidth/2-138, 584, screenWidth/2+138, 644)
	a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
	buttonColor := color.RGBA{37, 86, 70, 255}
	borderColor := color.RGBA{221, 179, 99, 255}
	label = "このレベルで開始"
	textColor := color.RGBA{255, 244, 215, 255}
	a.fillRect(screen, button, borderColor)
	a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), buttonColor)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 623, textColor)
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
	if s.kind == GameSpeed {
		return pgfsm.Result{
			Code: pgfsm.CodeChange,
			NextState: &SpeedState{
				app:  s.app,
				game: NewSpeedGame(rand.New(rand.NewSource(time.Now().UnixNano())), s.level),
			},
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
				kind := GameKind(i)
				if kind == GameBaccarat {
					return pgfsm.Result{
						Code: pgfsm.CodeChange,
						NextState: &BaccaratState{
							app:  s.app,
							game: NewBaccaratGame(rand.New(rand.NewSource(time.Now().UnixNano()))),
						},
					}
				}
				return pgfsm.Result{
					Code: pgfsm.CodeChange,
					NextState: &DifficultyState{
						app:   s.app,
						level: 50,
						kind:  kind,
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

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
)

//go:embed assets/cards/*.png
var cardAssets embed.FS

var cardImageFiles = [...]string{
	"ace_of_spades.png",
	"king_of_hearts.png",
	"queen_of_diamonds.png",
	"jack_of_clubs.png",
	"10_of_spades.png",
	"9_of_hearts.png",
	"8_of_diamonds.png",
	"7_of_clubs.png",
}

type App struct {
	faces     [pairsPerGame]*ebiten.Image
	pixel     *ebiten.Image
	titleFont font.Face
	bodyFont  font.Face
	smallFont font.Face
}

func NewApp() (*App, error) {
	app := &App{pixel: ebiten.NewImage(1, 1)}
	app.pixel.Fill(color.White)

	for i, filename := range cardImageFiles {
		data, err := cardAssets.ReadFile("assets/cards/" + filename)
		if err != nil {
			return nil, fmt.Errorf("read card image %s: %w", filename, err)
		}
		source, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("decode card image %s: %w", filename, err)
		}
		app.faces[i] = ebiten.NewImageFromImage(source)
	}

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
	a.fillRect(screen, image.Rect(rect.Min.X+3, rect.Min.Y+3, rect.Max.X-3, rect.Max.Y-3), color.RGBA{21, 51, 76, 255})
	a.fillRect(screen, image.Rect(rect.Min.X+7, rect.Min.Y+7, rect.Max.X-7, rect.Max.Y-7), color.RGBA{29, 73, 101, 255})

	for y := rect.Min.Y + 15; y < rect.Max.Y-12; y += 14 {
		for x := rect.Min.X + 14 + ((y/14)%2)*7; x < rect.Max.X-10; x += 16 {
			a.fillRect(screen, image.Rect(x, y, x+3, y+3), color.RGBA{226, 186, 112, 220})
		}
	}
	a.fillRect(screen, image.Rect(rect.Min.X+10, rect.Min.Y+10, rect.Max.X-10, rect.Min.Y+12), color.RGBA{240, 211, 151, 255})
	a.fillRect(screen, image.Rect(rect.Min.X+10, rect.Max.Y-12, rect.Max.X-10, rect.Max.Y-10), color.RGBA{240, 211, 151, 255})
	a.fillRect(screen, image.Rect(rect.Min.X+10, rect.Min.Y+10, rect.Min.X+12, rect.Max.Y-10), color.RGBA{240, 211, 151, 255})
	a.fillRect(screen, image.Rect(rect.Max.X-12, rect.Min.Y+10, rect.Max.X-10, rect.Max.Y-10), color.RGBA{240, 211, 151, 255})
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
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 8), color.RGBA{213, 173, 95, 255})
	a.fillRect(screen, image.Rect(36, 34, screenWidth-36, screenHeight-34), color.RGBA{19, 57, 52, 255})
	a.fillRect(screen, image.Rect(44, 42, screenWidth-44, screenHeight-42), color.RGBA{14, 47, 43, 255})

	label := "CARD MEMORY"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 105, color.RGBA{222, 190, 125, 255})
	label = "神経衰弱"
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 186, color.RGBA{255, 245, 220, 255})
	label = "記憶をたどって、すべてのペアを見つけよう"
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 228, color.RGBA{193, 210, 197, 255})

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

	button := image.Rect(screenWidth/2-138, 468, screenWidth/2+138, 528)
	a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
	a.fillRect(screen, button, color.RGBA{221, 179, 99, 255})
	a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), color.RGBA{37, 86, 70, 255})
	label = "ゲームスタート"
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 507, color.RGBA{255, 244, 215, 255})

	label = "16枚のカード / 8組"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 580, color.RGBA{222, 190, 125, 255})
	label = "カードをクリックしてめくります"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 615, color.RGBA{193, 210, 197, 255})
	label = "ENTER またはクリックでスタート"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 658, color.RGBA{150, 180, 164, 255})
}

func (a *App) drawPlay(screen *ebiten.Image, board *Board, elapsed float64) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 78), color.RGBA{10, 37, 34, 255})
	a.fillRect(screen, image.Rect(0, 76, screenWidth, 79), color.RGBA{213, 173, 95, 255})
	text.Draw(screen, "神経衰弱", a.bodyFont, 28, 43, color.RGBA{255, 245, 220, 255})

	pairs := 0
	for _, card := range board.cards {
		if card.matched {
			pairs++
		}
	}
	text.Draw(screen, fmt.Sprintf("ペア %02d / %02d", pairs/2, pairsPerGame), a.smallFont, 670, 38, color.RGBA{232, 205, 151, 255})
	text.Draw(screen, fmt.Sprintf("手数 %02d", board.moves), a.smallFont, 670, 62, color.RGBA{232, 205, 151, 255})
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	text.Draw(screen, fmt.Sprintf("%02d:%02d", minutes, seconds), a.bodyFont, 845, 47, color.RGBA{255, 245, 220, 255})

	for index, card := range board.cards {
		a.drawCard(screen, card, cardBounds(index))
	}
	text.Draw(screen, "ESC : タイトルへ戻る", a.smallFont, 28, screenHeight-18, color.RGBA{150, 180, 164, 255})
}

func (a *App) drawResult(screen *ebiten.Image, moves int, elapsed float64) {
	screen.Fill(color.RGBA{14, 47, 43, 255})
	a.fillRect(screen, image.Rect(0, 0, screenWidth, 8), color.RGBA{213, 173, 95, 255})
	a.fillRect(screen, image.Rect(88, 68, screenWidth-88, screenHeight-68), color.RGBA{19, 57, 52, 255})
	a.fillRect(screen, image.Rect(96, 76, screenWidth-96, screenHeight-76), color.RGBA{14, 47, 43, 255})
	label := "ALL PAIRS FOUND"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 185, color.RGBA{222, 190, 125, 255})
	label = "ゲームクリア！"
	text.Draw(screen, label, a.titleFont, centeredTextX(font.MeasureString(a.titleFont, label).Ceil()), 270, color.RGBA{255, 245, 220, 255})
	minutes, seconds := int(elapsed)/60, int(elapsed)%60
	label = fmt.Sprintf("手数  %d 回", moves)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 348, color.RGBA{232, 205, 151, 255})
	label = fmt.Sprintf("タイム  %02d:%02d", minutes, seconds)
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 390, color.RGBA{232, 205, 151, 255})

	button := image.Rect(screenWidth/2-138, 460, screenWidth/2+138, 520)
	a.fillRect(screen, image.Rect(button.Min.X, button.Min.Y+4, button.Max.X, button.Max.Y+4), color.RGBA{4, 22, 20, 170})
	a.fillRect(screen, button, color.RGBA{221, 179, 99, 255})
	a.fillRect(screen, image.Rect(button.Min.X+2, button.Min.Y+2, button.Max.X-2, button.Max.Y-2), color.RGBA{37, 86, 70, 255})
	label = "もう一度遊ぶ"
	text.Draw(screen, label, a.bodyFont, centeredTextX(font.MeasureString(a.bodyFont, label).Ceil()), 499, color.RGBA{255, 244, 215, 255})
	label = "ENTER またはクリックで再スタート"
	text.Draw(screen, label, a.smallFont, centeredTextX(font.MeasureString(a.smallFont, label).Ceil()), 574, color.RGBA{150, 180, 164, 255})
}

type TitleState struct {
	app *App
}

func (s *TitleState) Init(int) {}

func (s *TitleState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &PlayState{app: s.app, board: NewBoard(rand.New(rand.NewSource(time.Now().UnixNano())))},
		}
	}
	return pgfsm.Result{}
}

func (s *TitleState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawTitle(screen)
}

type PlayState struct {
	app     *App
	board   Board
	elapsed float64
}

func (s *PlayState) Init(int) {}

func (s *PlayState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &PlayState{app: s.app, board: NewBoard(rand.New(rand.NewSource(time.Now().UnixNano())))},
		}
	}

	s.elapsed += 1 / float64(ebiten.TPS())
	s.board.Update(1 / float64(ebiten.TPS()))
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		for index := range s.board.cards {
			if image.Pt(x, y).In(cardBounds(index)) {
				s.board.Flip(index)
				break
			}
		}
	}
	if s.board.Complete() {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &ResultState{app: s.app, moves: s.board.moves, elapsed: s.elapsed},
		}
	}
	return pgfsm.Result{}
}

func (s *PlayState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawPlay(screen, &s.board, s.elapsed)
}

type ResultState struct {
	app     *App
	moves   int
	elapsed float64
}

func (s *ResultState) Init(int) {}

func (s *ResultState) Update(int) pgfsm.Result {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return pgfsm.Result{Code: pgfsm.CodeChange, NextState: &TitleState{app: s.app}}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return pgfsm.Result{
			Code:      pgfsm.CodeChange,
			NextState: &PlayState{app: s.app, board: NewBoard(rand.New(rand.NewSource(time.Now().UnixNano())))},
		}
	}
	return pgfsm.Result{}
}

func (s *ResultState) Draw(screen *ebiten.Image, _ int) {
	s.app.drawResult(screen, s.moves, s.elapsed)
}

func main() {
	app, err := NewApp()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("神経衰弱 | Memory Match")

	machine := &pgfsm.Machine{LayoutWidth: screenWidth, LayoutHeight: screenHeight}
	machine.StateAdd(&TitleState{app: app})
	if err := ebiten.RunGame(machine); err != nil {
		log.Fatal(err)
	}
}

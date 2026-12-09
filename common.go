package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth    = 960
	screenHeight   = 720
	effectDuration = 1.5
)

// GameKind identifies which game the title and difficulty screens are for.
type GameKind int

const (
	GameMemory GameKind = iota
	GameTexasHoldem
	GameSpeed
	GameBaccarat
)

// Player identifies either the human or the AI in both games.
type Player int

const (
	PlayerHuman Player = iota
	PlayerAI
)

func centeredTextX(textWidth int) int {
	return (screenWidth - textWidth) / 2
}

func resultButtonBounds() [2]image.Rectangle {
	return [2]image.Rectangle{
		image.Rect(220, 465, 470, 525),
		image.Rect(490, 465, 740, 525),
	}
}

func titleGameButtonBounds() [4]image.Rectangle {
	return [4]image.Rectangle{
		image.Rect(170, 470, 470, 528),
		image.Rect(490, 470, 790, 528),
		image.Rect(170, 545, 470, 603),
		image.Rect(490, 545, 790, 603),
	}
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

func (a *App) fillRect(screen *ebiten.Image, rect image.Rectangle, clr color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(rect.Dx()), float64(rect.Dy()))
	op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	op.ColorScale.ScaleWithColor(clr)
	screen.DrawImage(a.pixel, op)
}

// drawCardBack renders the shared card back used by both games.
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

func (a *App) drawMatchEffect(screen *ebiten.Image, effect *MatchEffect) {
	palette := [...]color.RGBA{
		{255, 57, 92, 255},
		{255, 157, 40, 255},
		{255, 228, 55, 255},
		{85, 239, 105, 255},
		{47, 224, 202, 255},
		{55, 168, 255, 255},
		{170, 105, 255, 255},
		{255, 92, 210, 255},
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

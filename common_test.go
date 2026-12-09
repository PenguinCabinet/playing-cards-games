package main

import (
	"image"
	"testing"
)

func TestCenteredTextX(t *testing.T) {
	for _, test := range []struct {
		width int
		want  int
	}{
		{width: 100, want: 430},
		{width: screenWidth, want: 0},
		{width: 1200, want: -120},
	} {
		if got := centeredTextX(test.width); got != test.want {
			t.Errorf("centeredTextX(%d) = %d, want %d", test.width, got, test.want)
		}
	}
}

func TestResultButtonsAreVisibleAndSeparate(t *testing.T) {
	buttons := resultButtonBounds()
	if buttons[0].Overlaps(buttons[1]) {
		t.Fatal("result buttons should not overlap")
	}
	for _, button := range buttons {
		if button.Min.X < 0 || button.Max.X > screenWidth || button.Min.Y < 0 || button.Max.Y > screenHeight {
			t.Errorf("result button is outside the screen: %v", button)
		}
	}
}

func TestTitleGameButtonsAreSeparateAndClickable(t *testing.T) {
	buttons := titleGameButtonBounds()
	for i, button := range buttons {
		for j := i + 1; j < len(buttons); j++ {
			if button.Overlaps(buttons[j]) {
				t.Fatalf("game selection buttons %d and %d overlap", i, j)
			}
		}
		if button.Min.X < 0 || button.Max.X > screenWidth || button.Min.Y < 0 || button.Max.Y > screenHeight {
			t.Fatalf("game selection button is outside the screen: %v", button)
		}
		if !image.Pt(button.Min.X+button.Dx()/2, button.Min.Y+button.Dy()/2).In(button) {
			t.Fatalf("button center is not clickable: %v", button)
		}
	}
	if GameKind(len(buttons)-1) != GameBaccarat {
		t.Fatalf("last game selection maps to %v, want baccarat", GameKind(len(buttons)-1))
	}
}

func TestAIDifficultySliderMapsAndClampsValues(t *testing.T) {
	for _, level := range []int{0, 1, 25, 50, 75, 99, 100} {
		if got := aiDifficultyAtX(aiDifficultyKnobX(level)); got != level {
			t.Errorf("slider round trip for %d%% = %d%%", level, got)
		}
	}
	track := difficultySliderTrackBounds()
	if got := aiDifficultyAtX(track.Min.X - 20); got != 0 {
		t.Errorf("slider value left of track = %d, want 0", got)
	}
	if got := aiDifficultyAtX(track.Max.X + 20); got != 100 {
		t.Errorf("slider value right of track = %d, want 100", got)
	}
}

func TestMatchEffectBurstsAndExpires(t *testing.T) {
	var effect MatchEffect
	effect.Burst(image.Pt(10, 20), image.Pt(30, 40))
	if len(effect.sparks) != 64 {
		t.Fatalf("successful match created %d particles, want 64", len(effect.sparks))
	}
	colors := make(map[int]bool)
	for _, spark := range effect.sparks {
		colors[spark.colorID] = true
	}
	if len(colors) < 8 {
		t.Fatalf("effect uses %d colors, want a colorful burst", len(colors))
	}
	effect.Update(effectDuration)
	if len(effect.sparks) != 0 {
		t.Fatalf("effect still has %d particles after its lifetime", len(effect.sparks))
	}
}

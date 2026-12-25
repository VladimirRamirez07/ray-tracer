package ppm

import (
	"strings"
	"testing"
)

func TestNewInitializesBlack(t *testing.T) {
	img := New(2, 3)
	if img.Width != 2 || img.Height != 3 {
		t.Fatalf("dimensions = %dx%d, want 2x3", img.Width, img.Height)
	}
	if got := img.At(1, 2); got != (Color{}) {
		t.Errorf("new pixel = %+v, want black", got)
	}
}

func TestSetAndAt(t *testing.T) {
	img := New(4, 4)
	want := Color{R: 10, G: 20, B: 30}
	img.Set(2, 1, want)
	if got := img.At(2, 1); got != want {
		t.Errorf("At(2,1) = %+v, want %+v", got, want)
	}
}

func TestSetOutOfBoundsPanics(t *testing.T) {
	img := New(2, 2)
	defer func() {
		if recover() == nil {
			t.Error("expected panic for out-of-bounds Set, got none")
		}
	}()
	img.Set(5, 5, Color{})
}

func TestWritePPM(t *testing.T) {
	img := New(1, 1)
	img.Set(0, 0, Color{R: 255, G: 128, B: 0})
	var sb strings.Builder
	if err := img.WritePPM(&sb); err != nil {
		t.Fatalf("WritePPM error: %v", err)
	}
	want := "P3\n1 1\n255\n255 128 0\n"
	if sb.String() != want {
		t.Errorf("output = %q, want %q", sb.String(), want)
	}
}

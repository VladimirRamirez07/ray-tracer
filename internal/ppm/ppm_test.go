package ppm

import (
	"bytes"
	"image/png"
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

func TestWritePNG(t *testing.T) {
	img := New(3, 2)
	img.Set(0, 0, Color{R: 255, G: 0, B: 0})
	img.Set(2, 1, Color{R: 0, G: 128, B: 64})

	var buf bytes.Buffer
	if err := img.WritePNG(&buf); err != nil {
		t.Fatalf("WritePNG error: %v", err)
	}

	decoded, err := png.Decode(&buf)
	if err != nil {
		t.Fatalf("decode error: %v", err)
	}
	b := decoded.Bounds()
	if b.Dx() != 3 || b.Dy() != 2 {
		t.Fatalf("decoded size = %dx%d, want 3x2", b.Dx(), b.Dy())
	}
	r, g, bl, _ := decoded.At(0, 0).RGBA()
	if r>>8 != 255 || g>>8 != 0 || bl>>8 != 0 {
		t.Errorf("pixel (0,0) = (%d,%d,%d), want (255,0,0)", r>>8, g>>8, bl>>8)
	}
	r, g, bl, _ = decoded.At(2, 1).RGBA()
	if r>>8 != 0 || g>>8 != 128 || bl>>8 != 64 {
		t.Errorf("pixel (2,1) = (%d,%d,%d), want (0,128,64)", r>>8, g>>8, bl>>8)
	}
}

package captcha

import (
	"bytes"
	"image/gif"
	"strings"
	"testing"
)

func countQuarterInk(g *gif.GIF, frameIdx int) [4]int {
	img := g.Image[frameIdx]
	var counts [4]int
	quarterW := Width / 4
	for q := 0; q < 4; q++ {
		dark := 0
		for y := 8; y < Height-8; y++ {
			for x := q*quarterW + 4; x < (q+1)*quarterW-4; x++ {
				r, gr, b, _ := img.At(x, y).RGBA()
				lum := (0.299*float64(r) + 0.587*float64(gr) + 0.114*float64(b)) / 65535.0
				if lum < 0.55 {
					dark++
				}
			}
		}
		counts[q] = dark
	}
	return counts
}

func omissionOrder(g *gif.GIF) [4]int {
	var order [4]int
	for slot := 0; slot < 4; slot++ {
		counts := countQuarterInk(g, slot*2)
		minQ := 0
		for q := 1; q < 4; q++ {
			if counts[q] < counts[minQ] {
				minQ = q
			}
		}
		order[slot] = minQ
	}
	return order
}

func TestGenerateProducesRandomizedMissingOneGIF(t *testing.T) {
	a1, b1, err := Generate("TEST")
	if err != nil || a1 != "TEST" {
		t.Fatalf("Generate(TEST) failed: %v", err)
	}
	a2, b2, err := Generate("TEST")
	if err != nil || a2 != "TEST" {
		t.Fatalf("second Generate(TEST) failed: %v", err)
	}
	if bytes.Equal(b1, b2) {
		t.Fatal("consecutive captcha renders should be randomized")
	}
	if len(b1) >= 150000 {
		t.Fatalf("GIF exceeds auth limit: %d bytes", len(b1))
	}

	g, err := gif.DecodeAll(bytes.NewReader(b1))
	if err != nil {
		t.Fatalf("invalid GIF: %v", err)
	}
	if len(g.Image) != FrameCount || g.LoopCount != 0 || g.Config.Width != Width || g.Config.Height != Height {
		t.Fatalf("unexpected GIF config: frames=%d loop=%d size=%dx%d", len(g.Image), g.LoopCount, g.Config.Width, g.Config.Height)
	}

	var hiddenCounts [4]int
	for frame := 0; frame < FrameCount; frame++ {
		if g.Delay[frame] != FrameDelay || g.Disposal[frame] != gif.DisposalNone {
			t.Fatalf("frame %d unexpected timing/disposal: delay=%d disposal=%d", frame, g.Delay[frame], g.Disposal[frame])
		}
		counts := countQuarterInk(g, frame)
		minQ := 0
		for q := 1; q < 4; q++ {
			if counts[q] < counts[minQ] {
				minQ = q
			}
		}
		if counts[minQ] > 40 {
			t.Fatalf("frame %d hidden quarter %d still has %d dark pixels (all=%v)", frame, minQ, counts[minQ], counts)
		}
		for q := 0; q < 4; q++ {
			if q != minQ && counts[q] < 120 {
				t.Fatalf("frame %d visible quarter %d missing ink (%d, all=%v)", frame, q, counts[q], counts)
			}
		}
		hiddenCounts[minQ]++
	}
	for q := 0; q < 4; q++ {
		if hiddenCounts[q] != 2 {
			t.Fatalf("quarter %d hidden %d times, want 2 (counts=%v)", q, hiddenCounts[q], hiddenCounts)
		}
	}
}

func TestOmissionOrderIsRandomized(t *testing.T) {
	seen := map[[4]int]bool{}
	for i := 0; i < 15; i++ {
		_, data, err := Generate("A3K8")
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("invalid GIF: %v", err)
		}
		seen[omissionOrder(g)] = true
	}
	if len(seen) < 2 {
		t.Fatalf("expected randomized omission order, got only %v", seen)
	}
}

func TestAllAlphabetGlyphsRender(t *testing.T) {
	for i := 0; i < len(alphabet); i += 4 {
		code := alphabet[i : i+4]
		got, data, err := Generate(code)
		if err != nil || got != code {
			t.Fatalf("Generate(%q) failed: %v", code, err)
		}
		if len(data) >= 150000 {
			t.Fatalf("GIF for %q too large: %d bytes", code, len(data))
		}
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil || len(g.Image) != FrameCount || g.Config.Width != Width || g.Config.Height != Height {
			t.Fatalf("invalid GIF for %q: %v", code, err)
		}
	}
}

func TestRandomLettersAndValidation(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		a, _, err := Generate("")
		if err != nil || len(a) != 4 {
			t.Fatalf("Generate random failed: %v", err)
		}
		for _, c := range a {
			if !strings.ContainsRune(alphabet, c) {
				t.Fatalf("unexpected character %q in %q", c, a)
			}
		}
		seen[a] = true
	}
	if len(seen) < 2 {
		t.Fatal("random generator produced identical codes")
	}
	for _, s := range []string{"01IO", "ABC", "ABCDE", "test", "IOIO", "1234"} {
		if _, _, err := Generate(s); err == nil {
			t.Fatalf("invalid text %q accepted", s)
		}
	}
}

// Package captcha generates local anti-aliased 2x HiDPI animated GIF challenges without external services.
// Each frame cleanly omits one character in randomized order so every character is visible across the loop.
package captcha

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"math"
)

const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

const Width = 240
const Height = 88
const FrameCount = 8
const FrameDelay = 30 // 300ms per frame (600ms per omitted character)

type curve struct {
	x0, y0 float64
	cx, cy float64
	x1, y1 float64
}

type point struct {
	x, y float64
}

type segment struct {
	a, b point
}

func line(x0, y0, x1, y1 float64) curve {
	return curve{
		x0: x0, y0: y0,
		cx: (x0 + x1) * 0.5, cy: (y0 + y1) * 0.5,
		x1: x1, y1: y1,
	}
}

// Clean geometric sans-serif vector strokes in normalized [0, 1] x [0, 1] coordinates.
// Designed to keep lookalike characters clearly distinct (2 vs Z, 5 vs S, 6/9, 8 vs B, G vs C, Q vs G).
var glyphs = map[byte][]curve{
	'A': {
		line(0.08, 0.96, 0.50, 0.04),
		line(0.50, 0.04, 0.92, 0.96),
		line(0.22, 0.64, 0.78, 0.64),
	},
	'B': {
		line(0.14, 0.04, 0.14, 0.96),
		line(0.14, 0.04, 0.54, 0.04),
		{0.54, 0.04, 0.88, 0.04, 0.88, 0.26},
		{0.88, 0.26, 0.88, 0.48, 0.54, 0.48},
		line(0.14, 0.48, 0.58, 0.48),
		{0.58, 0.48, 0.94, 0.48, 0.94, 0.72},
		{0.94, 0.72, 0.94, 0.96, 0.58, 0.96},
		line(0.14, 0.96, 0.58, 0.96),
	},
	'C': {
		{0.90, 0.22, 0.74, 0.00, 0.48, 0.03},
		{0.48, 0.03, 0.08, 0.08, 0.08, 0.50},
		{0.08, 0.50, 0.08, 0.92, 0.48, 0.97},
		{0.48, 0.97, 0.74, 1.00, 0.90, 0.78},
	},
	'D': {
		line(0.14, 0.04, 0.14, 0.96),
		line(0.14, 0.04, 0.46, 0.04),
		{0.46, 0.04, 0.94, 0.06, 0.94, 0.50},
		{0.94, 0.50, 0.94, 0.94, 0.46, 0.96},
		line(0.14, 0.96, 0.46, 0.96),
	},
	'E': {
		line(0.16, 0.04, 0.16, 0.96),
		line(0.16, 0.04, 0.88, 0.04),
		line(0.16, 0.49, 0.76, 0.49),
		line(0.16, 0.96, 0.88, 0.96),
	},
	'F': {
		line(0.16, 0.04, 0.16, 0.96),
		line(0.16, 0.04, 0.88, 0.04),
		line(0.16, 0.49, 0.74, 0.49),
	},
	'G': {
		{0.88, 0.22, 0.74, 0.00, 0.48, 0.03},
		{0.48, 0.03, 0.08, 0.08, 0.08, 0.50},
		{0.08, 0.50, 0.08, 0.92, 0.48, 0.97},
		{0.48, 0.97, 0.86, 0.98, 0.92, 0.62},
		line(0.92, 0.62, 0.92, 0.52),
		line(0.54, 0.52, 0.92, 0.52),
	},
	'H': {
		line(0.14, 0.04, 0.14, 0.96),
		line(0.86, 0.04, 0.86, 0.96),
		line(0.14, 0.49, 0.86, 0.49),
	},
	'J': {
		line(0.42, 0.04, 0.88, 0.04),
		line(0.76, 0.04, 0.76, 0.68),
		{0.76, 0.68, 0.76, 0.98, 0.42, 0.97},
		{0.42, 0.97, 0.14, 0.96, 0.12, 0.72},
	},
	'K': {
		line(0.14, 0.04, 0.14, 0.96),
		line(0.88, 0.04, 0.16, 0.54),
		line(0.38, 0.40, 0.90, 0.96),
	},
	'L': {
		line(0.18, 0.04, 0.18, 0.96),
		line(0.18, 0.96, 0.88, 0.96),
	},
	'M': {
		line(0.08, 0.96, 0.08, 0.04),
		line(0.08, 0.04, 0.50, 0.62),
		line(0.50, 0.62, 0.92, 0.04),
		line(0.92, 0.04, 0.92, 0.96),
	},
	'N': {
		line(0.12, 0.96, 0.12, 0.04),
		line(0.12, 0.04, 0.88, 0.96),
		line(0.88, 0.96, 0.88, 0.04),
	},
	'P': {
		line(0.16, 0.04, 0.16, 0.96),
		line(0.16, 0.04, 0.56, 0.04),
		{0.56, 0.04, 0.92, 0.04, 0.92, 0.30},
		{0.92, 0.30, 0.92, 0.55, 0.56, 0.55},
		line(0.16, 0.55, 0.56, 0.55),
	},
	'Q': {
		{0.50, 0.03, 0.08, 0.05, 0.08, 0.48},
		{0.08, 0.48, 0.08, 0.91, 0.50, 0.93},
		{0.50, 0.93, 0.92, 0.91, 0.92, 0.48},
		{0.92, 0.48, 0.92, 0.05, 0.50, 0.03},
		line(0.56, 0.66, 0.96, 1.00),
	},
	'R': {
		line(0.14, 0.04, 0.14, 0.96),
		line(0.14, 0.04, 0.54, 0.04),
		{0.54, 0.04, 0.90, 0.04, 0.90, 0.29},
		{0.90, 0.29, 0.90, 0.53, 0.54, 0.53},
		line(0.14, 0.53, 0.54, 0.53),
		line(0.48, 0.53, 0.90, 0.96),
	},
	'S': {
		{0.86, 0.20, 0.78, 0.02, 0.48, 0.03},
		{0.48, 0.03, 0.14, 0.04, 0.14, 0.25},
		{0.14, 0.25, 0.14, 0.45, 0.50, 0.49},
		{0.50, 0.49, 0.88, 0.53, 0.88, 0.74},
		{0.88, 0.74, 0.88, 0.97, 0.50, 0.97},
		{0.50, 0.97, 0.16, 0.98, 0.12, 0.78},
	},
	'T': {
		line(0.08, 0.05, 0.92, 0.05),
		line(0.50, 0.05, 0.50, 0.96),
	},
	'U': {
		line(0.14, 0.04, 0.14, 0.62),
		{0.14, 0.62, 0.14, 0.97, 0.50, 0.97},
		{0.50, 0.97, 0.86, 0.97, 0.86, 0.62},
		line(0.86, 0.62, 0.86, 0.04),
	},
	'V': {
		line(0.08, 0.04, 0.50, 0.96),
		line(0.50, 0.96, 0.92, 0.04),
	},
	'W': {
		line(0.04, 0.04, 0.24, 0.96),
		line(0.24, 0.96, 0.50, 0.34),
		line(0.50, 0.34, 0.76, 0.96),
		line(0.76, 0.96, 0.96, 0.04),
	},
	'X': {
		line(0.10, 0.04, 0.90, 0.96),
		line(0.90, 0.04, 0.10, 0.96),
	},
	'Y': {
		line(0.10, 0.04, 0.50, 0.52),
		line(0.90, 0.04, 0.50, 0.52),
		line(0.50, 0.52, 0.50, 0.96),
	},
	'Z': {
		line(0.10, 0.05, 0.90, 0.05),
		line(0.90, 0.05, 0.10, 0.95),
		line(0.10, 0.95, 0.90, 0.95),
	},
	'2': {
		{0.12, 0.28, 0.14, 0.02, 0.50, 0.03},
		{0.50, 0.03, 0.88, 0.04, 0.88, 0.29},
		{0.88, 0.29, 0.88, 0.48, 0.54, 0.66},
		{0.54, 0.66, 0.24, 0.80, 0.10, 0.95},
		line(0.10, 0.95, 0.92, 0.95),
	},
	'3': {
		{0.14, 0.18, 0.22, 0.02, 0.50, 0.03},
		{0.50, 0.03, 0.86, 0.04, 0.86, 0.26},
		{0.86, 0.26, 0.86, 0.47, 0.48, 0.48},
		line(0.36, 0.48, 0.52, 0.48),
		{0.52, 0.48, 0.90, 0.49, 0.90, 0.72},
		{0.90, 0.72, 0.90, 0.97, 0.50, 0.97},
		{0.50, 0.97, 0.20, 0.98, 0.12, 0.82},
	},
	'4': {
		line(0.72, 0.96, 0.72, 0.04),
		line(0.72, 0.04, 0.08, 0.68),
		line(0.08, 0.68, 0.94, 0.68),
	},
	'5': {
		line(0.84, 0.05, 0.22, 0.05),
		line(0.22, 0.05, 0.16, 0.47),
		{0.16, 0.47, 0.34, 0.37, 0.54, 0.38},
		{0.54, 0.38, 0.90, 0.39, 0.90, 0.68},
		{0.90, 0.68, 0.90, 0.97, 0.50, 0.97},
		{0.50, 0.97, 0.20, 0.98, 0.12, 0.80},
	},
	'6': {
		{0.80, 0.14, 0.66, 0.00, 0.44, 0.05},
		{0.44, 0.05, 0.10, 0.14, 0.10, 0.60},
		{0.10, 0.60, 0.10, 0.97, 0.50, 0.97},
		{0.50, 0.97, 0.90, 0.97, 0.90, 0.68},
		{0.90, 0.68, 0.90, 0.40, 0.50, 0.40},
		{0.50, 0.40, 0.22, 0.40, 0.12, 0.60},
	},
	'7': {
		line(0.10, 0.05, 0.90, 0.05),
		{0.90, 0.05, 0.56, 0.46, 0.34, 0.96},
	},
	'8': {
		{0.50, 0.03, 0.16, 0.03, 0.16, 0.25},
		{0.16, 0.25, 0.16, 0.46, 0.50, 0.47},
		{0.50, 0.47, 0.84, 0.46, 0.84, 0.25},
		{0.84, 0.25, 0.84, 0.03, 0.50, 0.03},
		{0.50, 0.47, 0.10, 0.48, 0.10, 0.72},
		{0.10, 0.72, 0.10, 0.97, 0.50, 0.97},
		{0.50, 0.97, 0.90, 0.97, 0.90, 0.72},
		{0.90, 0.72, 0.90, 0.48, 0.50, 0.47},
	},
	'9': {
		{0.88, 0.40, 0.78, 0.60, 0.50, 0.60},
		{0.50, 0.60, 0.10, 0.60, 0.10, 0.32},
		{0.10, 0.32, 0.10, 0.03, 0.50, 0.03},
		{0.50, 0.03, 0.90, 0.03, 0.90, 0.40},
		{0.90, 0.40, 0.90, 0.86, 0.56, 0.95},
		{0.56, 0.95, 0.34, 1.00, 0.20, 0.86},
	},
}

var glyphPalette = []color.NRGBA{
	{R: 0x1D, G: 0x4E, B: 0xD8, A: 255}, // blue-700
	{R: 0x1E, G: 0x29, B: 0x3B, A: 255}, // slate-800
	{R: 0x43, G: 0x38, B: 0xCA, A: 255}, // indigo-700
	{R: 0x0F, G: 0x76, B: 0x6E, A: 255}, // teal-700
	{R: 0x1E, G: 0x40, B: 0xAF, A: 255}, // blue-800
	{R: 0x6D, G: 0x28, B: 0xD9, A: 255}, // violet-700
}

var accentPalette = []color.NRGBA{
	{R: 0x3B, G: 0x82, B: 0xF6, A: 255}, // blue-500
	{R: 0x63, G: 0x66, B: 0xF1, A: 255}, // indigo-500
	{R: 0x64, G: 0x74, B: 0x8B, A: 255}, // slate-500
	{R: 0x0D, G: 0x94, B: 0x88, A: 255}, // teal-600
}

// ValidAnswer reports whether answer is a supported four-character captcha code.
func ValidAnswer(answer string) bool {
	if len(answer) != 4 {
		return false
	}
	for i := 0; i < 4; i++ {
		if _, ok := glyphs[answer[i]]; !ok {
			return false
		}
	}
	return true
}

func randUnit() (float64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, errors.New("captcha random generation failed")
	}
	v := binary.LittleEndian.Uint64(b[:]) >> 11
	return float64(v) / (1 << 53), nil
}

func randRange(minVal, maxVal float64) (float64, error) {
	u, err := randUnit()
	if err != nil {
		return 0, err
	}
	return minVal + u*(maxVal-minVal), nil
}

func randInt(n int) (int, error) {
	if n <= 0 {
		return 0, errors.New("captcha random generation failed")
	}
	u, err := randUnit()
	if err != nil {
		return 0, err
	}
	i := int(u * float64(n))
	if i >= n {
		i = n - 1
	}
	return i, nil
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func clamp01(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func blendPixel(img *image.NRGBA, x, y int, c color.NRGBA, alpha float64) {
	if x < 0 || y < 0 || x >= Width || y >= Height || alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	off := img.PixOffset(x, y)
	dr := float64(img.Pix[off])
	dg := float64(img.Pix[off+1])
	db := float64(img.Pix[off+2])
	inv := 1 - alpha
	img.Pix[off] = clampByte(float64(c.R)*alpha + dr*inv)
	img.Pix[off+1] = clampByte(float64(c.G)*alpha + dg*inv)
	img.Pix[off+2] = clampByte(float64(c.B)*alpha + db*inv)
	img.Pix[off+3] = 255
}

func drawCircle(img *image.NRGBA, cx, cy, radius float64, c color.NRGBA, opacity float64) {
	minX := int(math.Floor(cx - radius - 1.5))
	maxX := int(math.Ceil(cx + radius + 1.5))
	minY := int(math.Floor(cy - radius - 1.5))
	maxY := int(math.Ceil(cy + radius + 1.5))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= Width {
		maxX = Width - 1
	}
	if maxY >= Height {
		maxY = Height - 1
	}
	for py := minY; py <= maxY; py++ {
		dy := float64(py) + 0.5 - cy
		for px := minX; px <= maxX; px++ {
			dx := float64(px) + 0.5 - cx
			d := math.Hypot(dx, dy)
			cov := clamp01(radius + 0.75 - d)
			if cov > 0 {
				blendPixel(img, px, py, c, cov*opacity)
			}
		}
	}
}

func distToSegment(px, py float64, s segment) float64 {
	vx := s.b.x - s.a.x
	vy := s.b.y - s.a.y
	wx := px - s.a.x
	wy := py - s.a.y
	lenSq := vx*vx + vy*vy
	if lenSq <= 1e-9 {
		return math.Hypot(px-s.a.x, py-s.a.y)
	}
	t := (wx*vx + wy*vy) / lenSq
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	projX := s.a.x + t*vx
	projY := s.a.y + t*vy
	return math.Hypot(px-projX, py-projY)
}

func flattenCurve(c curve, steps int, transform func(x, y float64) point) []segment {
	segs := make([]segment, 0, steps)
	prev := transform(c.x0, c.y0)
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		inv := 1 - t
		x := inv*inv*c.x0 + 2*inv*t*c.cx + t*t*c.x1
		y := inv*inv*c.y0 + 2*inv*t*c.cy + t*t*c.y1
		curr := transform(x, y)
		segs = append(segs, segment{a: prev, b: curr})
		prev = curr
	}
	return segs
}

func drawCurveStroke(img *image.NRGBA, c curve, radius float64, col color.NRGBA, opacity float64) {
	segs := flattenCurve(c, 28, func(x, y float64) point { return point{x: x, y: y} })
	minX, minY := float64(Width), float64(Height)
	maxX, maxY := 0.0, 0.0
	for _, s := range segs {
		for _, p := range []point{s.a, s.b} {
			if p.x < minX {
				minX = p.x
			}
			if p.x > maxX {
				maxX = p.x
			}
			if p.y < minY {
				minY = p.y
			}
			if p.y > maxY {
				maxY = p.y
			}
		}
	}
	pad := radius + 2
	x0 := int(math.Floor(minX - pad))
	x1 := int(math.Ceil(maxX + pad))
	y0 := int(math.Floor(minY - pad))
	y1 := int(math.Ceil(maxY + pad))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= Width {
		x1 = Width - 1
	}
	if y1 >= Height {
		y1 = Height - 1
	}
	for py := y0; py <= y1; py++ {
		fpy := float64(py) + 0.5
		for px := x0; px <= x1; px++ {
			fpx := float64(px) + 0.5
			minD := math.MaxFloat64
			for _, s := range segs {
				d := distToSegment(fpx, fpy, s)
				if d < minD {
					minD = d
				}
			}
			cov := clamp01(radius + 0.75 - minD)
			if cov > 0 {
				blendPixel(img, px, py, col, cov*opacity)
			}
		}
	}
}

type glyphPatch struct {
	x0, y0 int
	w, h   int
	col    color.NRGBA
	alpha  []float32
}

type animCurve struct {
	sx, sy, cx, cy, ex, ey float64
	ampCtrl, ampEnd        float64
	phaseCtrl, phaseEnd    float64
	radius, opacity        float64
	col                    color.NRGBA
}

type animDot struct {
	cx, cy, radius, opacity float64
	drift, phase            float64
	col                     color.NRGBA
}

func lerpColor(a, b color.NRGBA, t float64) color.NRGBA {
	inv := 1 - t
	return color.NRGBA{
		R: clampByte(float64(a.R)*inv + float64(b.R)*t),
		G: clampByte(float64(a.G)*inv + float64(b.G)*t),
		B: clampByte(float64(a.B)*inv + float64(b.B)*t),
		A: 255,
	}
}

func buildPalette(bgStart, bgEnd color.NRGBA, glyphCols []color.NRGBA, accentCols []color.NRGBA) color.Palette {
	bgAvg := lerpColor(bgStart, bgEnd, 0.5)
	pal := make(color.Palette, 0, 176)
	// Index 0: average background.
	pal = append(pal, bgAvg)
	// 7 additional gradient steps (total 8 background gradient colors).
	for i := 0; i < 7; i++ {
		t := float64(i) / 6.0
		pal = append(pal, lerpColor(bgStart, bgEnd, t))
	}
	// 8 soft background-circle blend colors (2 accent colors x 4 soft opacity levels).
	softOps := []float64{0.08, 0.12, 0.18, 0.26}
	for _, ac := range accentCols {
		for _, op := range softOps {
			pal = append(pal, lerpColor(bgAvg, ac, op))
		}
	}
	// 4 chosen glyph colors x 16 smooth anti-aliasing ramp steps (64 colors).
	for _, gc := range glyphCols {
		for s := 1; s <= 16; s++ {
			t := float64(s) / 16.0
			pal = append(pal, lerpColor(bgAvg, gc, t))
		}
	}
	// 2 chosen accent curve colors x 16 smooth anti-aliasing ramp steps (32 colors).
	for _, ac := range accentCols {
		for s := 1; s <= 16; s++ {
			t := float64(s) / 16.0
			pal = append(pal, lerpColor(bgAvg, ac, t))
		}
	}
	// Cross-blend colors where animated curves overlap glyphs: 4 x 2 x 8 (64 colors).
	for _, gc := range glyphCols {
		for _, ac := range accentCols {
			for s := 1; s <= 8; s++ {
				t := float64(s) / 9.0
				pal = append(pal, lerpColor(gc, ac, t*0.55))
			}
		}
	}
	return pal
}

func quantizeFrame(src *image.NRGBA, pal color.Palette, palRGB [][3]int, cache map[uint32]uint8) *image.Paletted {
	dst := image.NewPaletted(src.Rect, pal)
	pix := src.Pix
	dpix := dst.Pix
	for y := 0; y < Height; y++ {
		rowSrc := y * src.Stride
		rowDst := y * dst.Stride
		for x := 0; x < Width; x++ {
			off := rowSrc + x*4
			r := int(pix[off])
			g := int(pix[off+1])
			b := int(pix[off+2])
			key := uint32(r)<<16 | uint32(g)<<8 | uint32(b)
			if idx, ok := cache[key]; ok {
				dpix[rowDst+x] = idx
				continue
			}
			bestIdx := 0
			bestDist := math.MaxInt
			for i, pc := range palRGB {
				dr := r - pc[0]
				dg := g - pc[1]
				db := b - pc[2]
				d := dr*dr + dg*dg + db*db
				if d < bestDist {
					bestDist = d
					bestIdx = i
					if d == 0 {
						break
					}
				}
			}
			idx := uint8(bestIdx)
			cache[key] = idx
			dpix[rowDst+x] = idx
		}
	}
	return dst
}

func Generate(answer string) (string, []byte, error) {
	if answer == "" {
		buf := make([]byte, 4)
		for i := 0; i < 4; i++ {
			idx, err := randInt(len(alphabet))
			if err != nil {
				return "", nil, err
			}
			buf[i] = alphabet[idx]
		}
		answer = string(buf)
	}
	if !ValidAnswer(answer) {
		return "", nil, errors.New("captcha requires four supported characters")
	}

	// Pick 4 distinct glyph colors (no adjacent duplicates) and 2 distinct accent colors.
	chosenGlyphCols := make([]color.NRGBA, 4)
	usedGlyph := make([]bool, len(glyphPalette))
	prevColor := -1
	for i := 0; i < 4; i++ {
		colorIdx, err := randInt(len(glyphPalette))
		if err != nil {
			return "", nil, err
		}
		for tries := 0; tries < len(glyphPalette) && (usedGlyph[colorIdx] || colorIdx == prevColor); tries++ {
			colorIdx = (colorIdx + 1) % len(glyphPalette)
		}
		usedGlyph[colorIdx] = true
		prevColor = colorIdx
		chosenGlyphCols[i] = glyphPalette[colorIdx]
	}
	accentIdx0, err := randInt(len(accentPalette))
	if err != nil {
		return "", nil, err
	}
	accentOffset, err := randInt(len(accentPalette) - 1)
	if err != nil {
		return "", nil, err
	}
	accentIdx1 := (accentIdx0 + 1 + accentOffset) % len(accentPalette)
	chosenAccentCols := []color.NRGBA{accentPalette[accentIdx0], accentPalette[accentIdx1]}

	// 1. Precompute static cool slate-blue diagonal gradient background + soft shapes.
	rJitter, err := randRange(-4, 4)
	if err != nil {
		return "", nil, err
	}
	gJitter, err := randRange(-4, 4)
	if err != nil {
		return "", nil, err
	}
	bJitter, err := randRange(-4, 4)
	if err != nil {
		return "", nil, err
	}
	c0r, c0g, c0b := 0xF4+rJitter, 0xF7+gJitter, 0xFC+bJitter
	c1r, c1g, c1b := 0xE8+rJitter, 0xEF+gJitter, 0xFA+bJitter
	bgStart := color.NRGBA{R: clampByte(c0r), G: clampByte(c0g), B: clampByte(c0b), A: 255}
	bgEnd := color.NRGBA{R: clampByte(c1r), G: clampByte(c1g), B: clampByte(c1b), A: 255}

	base := image.NewNRGBA(image.Rect(0, 0, Width, Height))
	for y := 0; y < Height; y++ {
		ty := float64(y) / float64(Height-1)
		for x := 0; x < Width; x++ {
			tx := float64(x) / float64(Width-1)
			t := 0.6*tx + 0.4*ty
			off := base.PixOffset(x, y)
			base.Pix[off] = clampByte(c0r + (c1r-c0r)*t)
			base.Pix[off+1] = clampByte(c0g + (c1g-c0g)*t)
			base.Pix[off+2] = clampByte(c0b + (c1b-c0b)*t)
			base.Pix[off+3] = 255
		}
	}

	for i := 0; i < 4; i++ {
		cx, err := randRange(12, Width-12)
		if err != nil {
			return "", nil, err
		}
		cy, err := randRange(8, Height-8)
		if err != nil {
			return "", nil, err
		}
		rad, err := randRange(14, 34)
		if err != nil {
			return "", nil, err
		}
		op, err := randRange(0.08, 0.14)
		if err != nil {
			return "", nil, err
		}
		ci, err := randInt(len(chosenAccentCols))
		if err != nil {
			return "", nil, err
		}
		drawCircle(base, cx, cy, rad, chosenAccentCols[ci], op)
	}
	for i := 0; i < 24; i++ {
		cx, err := randRange(4, Width-4)
		if err != nil {
			return "", nil, err
		}
		cy, err := randRange(4, Height-4)
		if err != nil {
			return "", nil, err
		}
		rad, err := randRange(0.8, 1.4)
		if err != nil {
			return "", nil, err
		}
		op, err := randRange(0.12, 0.20)
		if err != nil {
			return "", nil, err
		}
		ci, err := randInt(len(chosenAccentCols))
		if err != nil {
			return "", nil, err
		}
		drawCircle(base, cx, cy, rad, chosenAccentCols[ci], op)
	}

	// 2. Pre-rasterize each glyph's SDF alpha coverage once for clean, fast multi-frame composition.
	ampY, err := randRange(1.8, 3.0)
	if err != nil {
		return "", nil, err
	}
	freqY, err := randRange(0.024, 0.042)
	if err != nil {
		return "", nil, err
	}
	phaseY, err := randRange(0, 2*math.Pi)
	if err != nil {
		return "", nil, err
	}
	ampX, err := randRange(1.0, 2.0)
	if err != nil {
		return "", nil, err
	}
	freqX, err := randRange(0.032, 0.055)
	if err != nil {
		return "", nil, err
	}
	phaseX, err := randRange(0, 2*math.Pi)
	if err != nil {
		return "", nil, err
	}

	patches := make([]glyphPatch, 4)
	for i := 0; i < 4; i++ {
		jx, err := randRange(-5, 5)
		if err != nil {
			return "", nil, err
		}
		jy, err := randRange(-6, 6)
		if err != nil {
			return "", nil, err
		}
		cx := 36 + float64(i)*56 + jx
		cy := 44 + jy

		gw, err := randRange(27, 32)
		if err != nil {
			return "", nil, err
		}
		gh, err := randRange(42, 48)
		if err != nil {
			return "", nil, err
		}
		angle, err := randRange(-0.26, 0.26)
		if err != nil {
			return "", nil, err
		}
		shear, err := randRange(-0.10, 0.10)
		if err != nil {
			return "", nil, err
		}
		strokeR, err := randRange(2.6, 3.1)
		if err != nil {
			return "", nil, err
		}

		cosA, sinA := math.Cos(angle), math.Sin(angle)
		transform := func(x, y float64) point {
			lx := (x - 0.5) * gw
			ly := (y - 0.5) * gh
			sx := lx + shear*ly
			sy := ly
			return point{
				x: cx + sx*cosA - sy*sinA,
				y: cy + sx*sinA + sy*cosA,
			}
		}

		var segs []segment
		for _, cv := range glyphs[answer[i]] {
			segs = append(segs, flattenCurve(cv, 16, transform)...)
		}

		minX, minY := float64(Width), float64(Height)
		maxX, maxY := 0.0, 0.0
		for _, s := range segs {
			for _, p := range []point{s.a, s.b} {
				if p.x < minX {
					minX = p.x
				}
				if p.x > maxX {
					maxX = p.x
				}
				if p.y < minY {
					minY = p.y
				}
				if p.y > maxY {
					maxY = p.y
				}
			}
		}

		pad := strokeR + math.Max(ampX, ampY) + 3
		x0 := int(math.Floor(minX - pad))
		x1 := int(math.Ceil(maxX + pad))
		y0 := int(math.Floor(minY - pad))
		y1 := int(math.Ceil(maxY + pad))
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 >= Width {
			x1 = Width - 1
		}
		if y1 >= Height {
			y1 = Height - 1
		}

		w := x1 - x0 + 1
		h := y1 - y0 + 1
		alpha := make([]float32, w*h)
		for py := y0; py <= y1; py++ {
			fpy := float64(py) + 0.5
			row := (py - y0) * w
			for px := x0; px <= x1; px++ {
				fpx := float64(px) + 0.5
				wx := fpx + ampX*math.Sin(fpy*freqX+phaseX)
				wy := fpy + ampY*math.Sin(fpx*freqY+phaseY)
				minD := math.MaxFloat64
				for _, s := range segs {
					d := distToSegment(wx, wy, s)
					if d < minD {
						minD = d
					}
				}
				cov := clamp01(strokeR + 0.75 - minD)
				if cov > 0 {
					alpha[row+(px-x0)] = float32(cov)
				}
			}
		}
		patches[i] = glyphPatch{x0: x0, y0: y0, w: w, h: h, col: chosenGlyphCols[i], alpha: alpha}
	}

	// 3. Shuffle character omission order (Fisher-Yates via crypto/rand).
	order := [4]int{0, 1, 2, 3}
	for i := 3; i > 0; i-- {
		j, err := randInt(i + 1)
		if err != nil {
			return "", nil, err
		}
		order[i], order[j] = order[j], order[i]
	}

	// 4. Pre-generate animated foreground interference curves and drifting micro-dots.
	extraCurve, err := randInt(2)
	if err != nil {
		return "", nil, err
	}
	curveCount := 2 + extraCurve
	curves := make([]animCurve, curveCount)
	for i := 0; i < curveCount; i++ {
		sx, err := randRange(6, 28)
		if err != nil {
			return "", nil, err
		}
		sy, err := randRange(16, Height-16)
		if err != nil {
			return "", nil, err
		}
		cx, err := randRange(70, Width-70)
		if err != nil {
			return "", nil, err
		}
		cy, err := randRange(16, Height-16)
		if err != nil {
			return "", nil, err
		}
		ex, err := randRange(Width-28, Width-6)
		if err != nil {
			return "", nil, err
		}
		ey, err := randRange(16, Height-16)
		if err != nil {
			return "", nil, err
		}
		ampCtrl, err := randRange(7, 11)
		if err != nil {
			return "", nil, err
		}
		ampEnd, err := randRange(4, 8)
		if err != nil {
			return "", nil, err
		}
		phaseCtrl, err := randRange(0, 2*math.Pi)
		if err != nil {
			return "", nil, err
		}
		phaseEnd, err := randRange(0, 2*math.Pi)
		if err != nil {
			return "", nil, err
		}
		rad, err := randRange(0.9, 1.2)
		if err != nil {
			return "", nil, err
		}
		op, err := randRange(0.32, 0.44)
		if err != nil {
			return "", nil, err
		}
		curves[i] = animCurve{
			sx: sx, sy: sy, cx: cx, cy: cy, ex: ex, ey: ey,
			ampCtrl: ampCtrl, ampEnd: ampEnd,
			phaseCtrl: phaseCtrl, phaseEnd: phaseEnd,
			radius: rad, opacity: op,
			col: chosenAccentCols[i%len(chosenAccentCols)],
		}
	}

	dots := make([]animDot, 16)
	for i := range dots {
		cx, err := randRange(8, Width-8)
		if err != nil {
			return "", nil, err
		}
		cy, err := randRange(8, Height-8)
		if err != nil {
			return "", nil, err
		}
		rad, err := randRange(0.7, 1.2)
		if err != nil {
			return "", nil, err
		}
		op, err := randRange(0.20, 0.32)
		if err != nil {
			return "", nil, err
		}
		drift, err := randRange(3, 5)
		if err != nil {
			return "", nil, err
		}
		phase, err := randRange(0, 2*math.Pi)
		if err != nil {
			return "", nil, err
		}
		dots[i] = animDot{
			cx: cx, cy: cy, radius: rad, opacity: op,
			drift: drift, phase: phase,
			col: chosenAccentCols[i%len(chosenAccentCols)],
		}
	}

	// 5. Build tailored palette (176 exact colors, no dithering) and compose 8 seamless frames.
	pal := buildPalette(bgStart, bgEnd, chosenGlyphCols, chosenAccentCols)
	palRGB := make([][3]int, len(pal))
	for i, c := range pal {
		nc := c.(color.NRGBA)
		palRGB[i] = [3]int{int(nc.R), int(nc.G), int(nc.B)}
	}
	cache := make(map[uint32]uint8, 2048)

	anim := &gif.GIF{
		LoopCount:       0,
		BackgroundIndex: 0,
		Config:          image.Config{ColorModel: pal, Width: Width, Height: Height},
	}
	frameBuf := image.NewNRGBA(image.Rect(0, 0, Width, Height))
	for frame := 0; frame < FrameCount; frame++ {
		hiddenIdx := order[frame/2]
		phase := 2 * math.Pi * float64(frame) / float64(FrameCount)

		copy(frameBuf.Pix, base.Pix)

		// Stamp the 3 visible characters (strictly omit hiddenIdx on every frame).
		for i := 0; i < 4; i++ {
			if i == hiddenIdx {
				continue
			}
			p := patches[i]
			for dy := 0; dy < p.h; dy++ {
				row := dy * p.w
				for dx := 0; dx < p.w; dx++ {
					a := float64(p.alpha[row+dx])
					if a > 0 {
						blendPixel(frameBuf, p.x0+dx, p.y0+dy, p.col, a)
					}
				}
			}
		}

		// Draw animated foreground Bezier interference curves.
		for _, cv := range curves {
			cy := cv.cy + cv.ampCtrl*math.Sin(phase+cv.phaseCtrl)
			ey := cv.ey + cv.ampEnd*math.Sin(phase+cv.phaseEnd)
			drawCurveStroke(frameBuf, curve{x0: cv.sx, y0: cv.sy, cx: cv.cx, cy: cy, x1: cv.ex, y1: ey}, cv.radius, cv.col, cv.opacity)
		}

		// Draw gently drifting foreground micro-dots.
		for _, d := range dots {
			dx := d.drift * math.Cos(phase+d.phase)
			dy := d.drift * math.Sin(phase+d.phase)
			drawCircle(frameBuf, d.cx+dx, d.cy+dy, d.radius, d.col, d.opacity)
		}

		palImg := quantizeFrame(frameBuf, pal, palRGB, cache)
		anim.Image = append(anim.Image, palImg)
		anim.Delay = append(anim.Delay, FrameDelay)
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
	}

	var out bytes.Buffer
	if err := gif.EncodeAll(&out, anim); err != nil {
		return "", nil, errors.New("captcha image encoding failed")
	}
	return answer, out.Bytes(), nil
}

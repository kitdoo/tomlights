package catalogpdf

import (
	"strconv"
	"strings"

	"github.com/signintech/gopdf"
)

// Page geometry in millimeters: A4 with the printed site's margins
// (web/app/layouts/print.vue: 16 mm top, 14 mm sides, 18 mm bottom).
const (
	pageW    = 210.0
	pageH    = 297.0
	marginT  = 16.0
	marginX  = 14.0
	marginB  = 18.0
	contentW = pageW - 2*marginX
	bottomY  = pageH - marginB

	// ptMM converts typographic points to millimeters.
	ptMM = 25.4 / 72
)

// rgb is a color; the palette mirrors web/app/assets/css/main.css.
type rgb struct{ r, g, b uint8 }

var (
	colInk     = rgb{43, 43, 43}    // --color-ink
	colInk85   = rgb{75, 75, 75}    // ink at 85 % on white
	colMuted   = rgb{107, 107, 107} // --color-muted
	colLine    = rgb{229, 229, 229} // --color-line
	colSubtle  = rgb{238, 238, 235} // --color-subtle
	colButter3 = rgb{246, 231, 161} // --color-butter-300
	colButter4 = rgb{232, 210, 122} // --color-butter-400
	colWhite   = rgb{255, 255, 255}
	colWhite85 = rgb{223, 223, 223} // white at 85 % on ink
	colWhite60 = rgb{170, 170, 170} // white at 60 % on ink
)

// weight is one embedded Inter face.
type weight string

const (
	regular  weight = "inter-regular"
	medium   weight = "inter-medium"
	semibold weight = "inter-semibold"
	bold     weight = "inter-bold"
)

// style is a text style: face, size in points, line height as a factor of
// the size (CSS line-height), color and letter spacing in em.
type style struct {
	w     weight
	size  float64
	lh    float64
	col   rgb
	track float64
	upper bool
}

// lineH is one line's height in millimeters.
func (s style) lineH() float64 { return s.size * s.lh * ptMM }

// doc is the PDF being laid out: a cursor (y) on the current page and the
// page counter for the footer.
type doc struct {
	g    *gopdf.GoPdf
	y    float64
	page int
	err  error
}

// fail keeps the first error; drawing goes on, Render reports it.
func (d *doc) fail(err error) {
	if err != nil && d.err == nil {
		d.err = err
	}
}

// newPage starts a page. Content pages get the footer ("TOM lights" and the
// page number, as the @page margin boxes of the printed site); the bleed
// covers do not.
func (d *doc) newPage(bleed bool) {
	d.g.AddPage()
	d.page++
	d.y = marginT
	if bleed {
		d.y = 0
		return
	}
	foot := style{w: semibold, size: 7.5, lh: 1, col: colMuted}
	y := pageH - marginB/2 - foot.lineH()/2
	d.text(marginX, y, "TOM lights", foot)
	num := strconv.Itoa(d.page)
	foot.w = regular
	d.text(pageW-marginX-d.width(num, foot), y, num, foot)
}

// ensure starts a new page unless h millimeters still fit above the bottom
// margin (CSS break-inside: avoid).
func (d *doc) ensure(h float64) {
	if d.y+h > bottomY {
		d.newPage(false)
	}
}

func (d *doc) setStyle(s style) {
	d.fail(d.g.SetFont(string(s.w), "", s.size))
	d.fail(d.g.SetCharSpacing(s.track * s.size * ptMM))
	d.g.SetTextColor(s.col.r, s.col.g, s.col.b)
}

func (s style) apply(text string) string {
	if s.upper {
		return strings.ToUpper(text)
	}
	return text
}

// width measures text in millimeters.
func (d *doc) width(text string, s style) float64 {
	d.setStyle(s)
	w, err := d.g.MeasureTextWidth(s.apply(text))
	d.fail(err)
	return w
}

// text draws one line with its line box's top at y.
// anchor names the top of the current page, for goTo links (the contents).
func (d *doc) anchor(name string) {
	d.g.SetXY(0, 0)
	d.g.SetAnchor(name)
}

// goTo makes the box at x, y (w by h) jump to the anchor when clicked.
func (d *doc) goTo(anchor string, x, y, w, h float64) {
	d.g.AddInternalLink(anchor, x, y, w, h)
}

// link makes the box at x, y (w by h) open url when clicked.
func (d *doc) link(url string, x, y, w, h float64) {
	d.g.AddExternalLink(url, x, y, w, h)
}

func (d *doc) text(x, y float64, text string, s style) {
	d.setStyle(s)
	d.g.SetXY(x, y)
	d.fail(d.g.CellWithOption(&gopdf.Rect{W: pageW, H: s.lineH()}, s.apply(text), gopdf.CellOption{Align: gopdf.Left | gopdf.Middle}))
}

// wrap breaks text into lines no wider than w.
func (d *doc) wrap(text string, w float64, s style) []string {
	var lines []string
	for _, para := range strings.Split(text, "\n") {
		words := strings.Fields(para)
		line := ""
		for _, word := range words {
			try := word
			if line != "" {
				try = line + " " + word
			}
			if line != "" && d.width(try, s) > w {
				lines = append(lines, line)
				line = word
				continue
			}
			line = try
		}
		lines = append(lines, line)
	}
	return lines
}

// para lays out wrapped text at (x, y) in width w and returns its height;
// with draw false it only measures.
func (d *doc) para(x, y, w float64, text string, s style, draw bool) float64 {
	lines := d.wrap(text, w, s)
	if draw {
		for i, l := range lines {
			d.text(x, y+float64(i)*s.lineH(), l, s)
		}
	}
	return float64(len(lines)) * s.lineH()
}

// rect fills (and/or strokes) a rectangle; radius > 0 rounds the corners.
func (d *doc) rect(x, y, w, h float64, fill *rgb, stroke *rgb, radius float64) {
	if w <= 0 || h <= 0 {
		return
	}
	mode := ""
	if fill != nil {
		d.g.SetFillColor(fill.r, fill.g, fill.b)
		mode += "F"
	}
	if stroke != nil {
		d.g.SetStrokeColor(stroke.r, stroke.g, stroke.b)
		d.g.SetLineWidth(0.25)
		mode += "D"
	}
	if mode == "FD" {
		mode = "DF"
	}
	if radius > 0 && radius*2 < w && radius*2 < h {
		d.fail(d.g.Rectangle(x, y, x+w, y+h, mode, radius, 6))
		return
	}
	d.g.RectFromUpperLeftWithStyle(x, y, w, h, mode)
}

// hline draws a horizontal rule.
func (d *doc) hline(x, y, w, thick float64, c rgb) {
	d.g.SetStrokeColor(c.r, c.g, c.b)
	d.g.SetLineWidth(thick)
	d.g.Line(x, y, x+w, y)
}

// dot draws a filled circle (list bullets, step numbers).
func (d *doc) dot(cx, cy, r float64, c rgb) {
	d.g.SetFillColor(c.r, c.g, c.b)
	d.g.SetStrokeColor(c.r, c.g, c.b)
	d.g.SetLineWidth(0.01)
	d.fail(d.g.Rectangle(cx-r, cy-r, cx+r, cy+r, "F", r*0.999, 8))
}

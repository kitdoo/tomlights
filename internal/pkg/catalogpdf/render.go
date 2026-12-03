// Package catalogpdf lays out the printed catalog with prices as a PDF, in
// pure Go: the design and texts of the site's former print page (cover,
// system pages, products by category with a price table each, lines on
// request, cases, back cover). Texts come from the site's sr.json; fonts
// (Inter, OFL) and the site's pictures are embedded.
package catalogpdf

import (
	"embed"
	"fmt"
	"image"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/signintech/gopdf"
)

//go:embed assets/fonts/*.ttf
var fontsFS embed.FS

var faces = map[weight]string{
	regular:  "Inter-Regular.ttf",
	medium:   "Inter-Medium.ttf",
	semibold: "Inter-SemiBold.ttf",
	bold:     "Inter-Bold.ttf",
}

// Text styles of the print page (web/app/layouts/print.vue).
var (
	body     = style{w: regular, size: 9.5, lh: 1.45, col: colInk}
	body85   = style{w: regular, size: 9.5, lh: 1.45, col: colInk85}
	small85  = style{w: regular, size: 8.5, lh: 1.45, col: colInk85}
	smallMut = style{w: regular, size: 8.5, lh: 1.45, col: colMuted}
	eyebrow  = style{w: semibold, size: 8, lh: 1.45, col: colMuted, track: 0.08, upper: true}
	h2       = style{w: semibold, size: 20, lh: 1.15, col: colInk}
	h3       = style{w: semibold, size: 12, lh: 1.25, col: colInk}
	caption  = style{w: regular, size: 7.5, lh: 1.45, col: colMuted}
	lead10   = style{w: regular, size: 10, lh: 1.625, col: colInk}
)

// Render writes the catalog PDF to w and returns its page count.
func Render(c Catalog, w io.Writer) (int, error) {
	t, err := loadTexts()
	if err != nil {
		return 0, err
	}
	g := &gopdf.GoPdf{}
	g.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4, Unit: gopdf.UnitMM})
	for wt, file := range faces {
		data, err := fontsFS.ReadFile("assets/fonts/" + file)
		if err != nil {
			return 0, err
		}
		if err := g.AddTTFFontData(string(wt), data); err != nil {
			return 0, fmt.Errorf("load font %s: %w", file, err)
		}
	}
	g.SetInfo(gopdf.PdfInfo{
		Title:        "TOM lights — " + t.Print.Katalog.Title + " — " + editionMonth(c.Now),
		Author:       SiteContacts.Company,
		Creator:      "TOM lights",
		CreationDate: c.Now,
	})

	r := &renderer{d: &doc{g: g}, t: t, c: c, groups: groups(c.Items)}
	r.cover()
	r.intro()
	r.system()
	r.control()
	for _, gr := range r.groups {
		r.category(gr)
	}
	r.onRequest()
	r.cases()
	r.exampleOrder()
	r.backCover()
	if r.d.err != nil {
		return 0, r.d.err
	}
	if _, err := g.WriteTo(w); err != nil {
		return 0, err
	}
	return r.d.page, nil
}

type renderer struct {
	d      *doc
	t      *texts
	c      Catalog
	groups []group
}

// wordmark draws "TOM [lights]" with the butter tag, top-left at (x, y);
// returns its line height.
func (r *renderer) wordmark(x, y, size float64, onDark bool) float64 {
	d := r.d
	s := style{w: bold, size: size, lh: 1.45, col: colInk, track: -0.02}
	if onDark {
		s.col = colWhite
	}
	tom := "TOM "
	d.text(x, y, tom, s)
	x += d.width(tom, s)
	pad := size * 0.1 * ptMM * 2.8
	lw := d.width("lights", s)
	d.rect(x, y+s.lineH()*0.12, lw+2*pad, s.lineH()*0.76, &colButter3, nil, 0.6)
	s.col = colInk
	d.text(x+pad, y, "lights", s)
	return s.lineH()
}

// --- cover ------------------------------------------------------------------

func (r *renderer) cover() {
	d, k := r.d, r.t.Print.Katalog
	d.newPage(true)
	const heroH = 190.0
	if img, err := decode(asset("hero.jpg")); err == nil {
		h, err := cover(img, pageW, heroH, 0.5, 0.6)
		d.fail(err)
		d.image(h, 0, 0, pageW, heroH)
	}

	lh := r.wordmark(16, 9, 18, false)
	d.text(pageW-16-d.width(k.Eyebrow, eyebrow), 9+(lh-eyebrow.lineH())/2, k.Eyebrow, eyebrow)
	title := style{w: bold, size: 52, lh: 0.98, col: colInk, track: -0.02}
	d.para(16, 9+lh+9+2, 158, k.Title, title, true)

	badge := style{w: semibold, size: 10, lh: 1.45, col: colInk}
	month := editionMonth(r.c.Now)
	bw, bh := d.width(month, badge)+8, badge.lineH()+5
	d.rect(pageW-16-bw, heroH-12-bh, bw, bh, &colButter3, nil, 1.5)
	d.text(pageW-16-bw+4, heroH-12-bh+2.5, month, badge)

	d.hline(0, heroH, pageW, 0.25, colLine)
	leadS := style{w: regular, size: 12, lh: 1.625, col: colInk85}
	leadH := d.para(0, 0, 140, k.Lead, leadS, false)
	factV := style{w: bold, size: 13, lh: 1.45, col: colInk}
	factL := style{w: regular, size: 7.5, lh: 1.45, col: colMuted}
	colW := (pageW - 32 - 3*4) / 4
	var factsH float64
	for _, f := range k.Facts {
		factsH = max(factsH, factV.lineH()+0.5+d.para(0, 0, colW, f.Label, factL, false))
	}
	blockH := leadH + 9 + 10 + factsH
	y := heroH + (pageH-heroH-blockH)/2

	d.rect(16, y+2.6, 14, 1, &colButter4, nil, 0)
	d.para(16+14+5, y, 140, k.Lead, leadS, true)
	y += leadH + 9
	d.hline(16, y, pageW-32, 0.25, colLine)
	for i, f := range k.Facts {
		x := 16 + float64(i)*(colW+4)
		// A long value ("3000 / 4000 / 6000 K") gets smaller to stay in its
		// column instead of running into the next one.
		v := factV
		if w := d.width(f.Value, v); w > colW {
			v.size *= colW / w
		}
		d.text(x, y+5+(factV.lineH()-v.lineH())/2, f.Value, v)
		d.para(x, y+5+factV.lineH()+0.5, colW, f.Label, factL, true)
	}
	d.hline(16, y+10+factsH, pageW-32, 0.25, colLine)
}

// --- intro: contents and price terms ----------------------------------------

// Anchors of the sections' first pages, the contents' link targets.
const (
	anchorSystem       = "system"
	anchorControl      = "control"
	anchorOnRequest    = "on-request"
	anchorCases        = "cases"
	anchorExampleOrder = "example-order"
	anchorContact      = "contact"
)

func categoryAnchor(key string) string { return "category-" + key }

func (r *renderer) intro() {
	d, t, k := r.d, r.t, r.t.Print.Katalog
	d.newPage(false)
	d.y += d.para(marginX, d.y, 150, t.Sistem.Heading, h2, true)
	d.y += 4
	d.y += d.para(marginX, d.y, contentW, t.Sistem.Text, style{w: regular, size: 10, lh: 1.625, col: colInk85}, true)

	d.y += 10
	d.text(marginX, d.y, k.TocTitle, eyebrow)
	d.y += eyebrow.lineH() + 3
	row := style{w: medium, size: 10.5, lh: 1.45, col: colInk}
	// title, product count, anchor of the section's first page
	entries := make([][3]string, 0, len(r.groups)+6)
	entries = append(entries, [3]string{k.Toc.System, "", anchorSystem}, [3]string{k.Toc.Control, "", anchorControl})
	for _, g := range r.groups {
		entries = append(entries, [3]string{t.Katalog.Categories[g.key], strconv.Itoa(len(g.families)), categoryAnchor(g.key)})
	}
	entries = append(entries,
		[3]string{k.OnRequest.Title, "", anchorOnRequest}, [3]string{k.Toc.Cases, "", anchorCases},
		[3]string{k.ExampleOrder.Title, "", anchorExampleOrder}, [3]string{k.Toc.Contact, "", anchorContact})
	d.hline(marginX, d.y, contentW, 0.25, colLine)
	for _, e := range entries {
		d.text(marginX, d.y+2.2, e[0], row)
		if e[1] != "" {
			mut := row
			mut.col = colMuted
			d.text(pageW-marginX-d.width(e[1], mut), d.y+2.2, e[1], mut)
		}
		rowH := row.lineH() + 4.4
		d.goTo(e[2], marginX, d.y, contentW, rowH)
		d.y += rowH
		d.hline(marginX, d.y, contentW, 0.25, colLine)
	}

	// Price terms once, up front; the prices are with each product.
	c := t.Print.Cenovnik
	var notesH float64
	for _, n := range c.Notes {
		notesH += d.para(0, 0, contentW-10, n, small85, false) + 1
	}
	semi := style{w: semibold, size: 8.5, lh: 1.45, col: colInk}
	boxH := 5 + eyebrow.lineH() + 2 + semi.lineH() + 2 + notesH + 4
	d.y += 8
	d.ensure(boxH)
	d.rect(marginX, d.y, contentW, boxH, &colSubtle, nil, 2)
	y := d.y + 5
	d.text(marginX+5, y, c.Title, eyebrow)
	valid := fill(c.ValidFrom, map[string]string{"date": editionDay(r.c.Now)})
	d.text(pageW-marginX-5-d.width(valid, smallMut), y, valid, smallMut)
	y += eyebrow.lineH() + 2
	d.text(marginX+5, y, c.Currency, semi)
	y += semi.lineH() + 2
	for _, n := range c.Notes {
		y += d.para(marginX+5, y, contentW-10, n, small85, true) + 1
	}
	d.y += boxH
}

// --- system and mounting ----------------------------------------------------

// figure draws a site picture w mm wide with its caption; returns the height.
func (r *renderer) figure(name, captionText string, x, y, w float64, draw bool) float64 {
	img, err := decode(asset(name))
	if err != nil {
		r.d.fail(err)
		return 0
	}
	b := img.Bounds()
	h := w * float64(b.Dy()) / float64(b.Dx())
	if draw {
		holder, err := contain(img, w, h)
		r.d.fail(err)
		r.d.image(holder, x, y, w, h)
		r.d.rect(x, y, w, h, nil, &colLine, 2)
	}
	return h + 1.5 + r.d.para(x, y+h+1.5, w, captionText, caption, draw)
}

// paragraphs draws a section title and its paragraphs in width w.
func (r *renderer) titled(x, y, w float64, s aboutSection, draw bool) float64 {
	h := r.d.para(x, y, w, s.Title, h3, draw)
	for _, p := range s.Paragraphs {
		h += 2
		h += r.d.para(x, y+h, w, p, body85, draw)
	}
	return h
}

func (r *renderer) system() {
	d, t := r.d, r.t
	d.newPage(false)
	d.anchor(anchorSystem)
	d.text(marginX, d.y, t.Print.Katalog.SystemTitle, eyebrow)
	d.y += eyebrow.lineH() + 2
	d.y += d.para(marginX, d.y, contentW, t.About.Title, h2, true) + 4
	d.y += d.para(marginX, d.y, contentW, t.About.Lead, lead10, true) + 6

	colW := (contentW - 8) / 2
	left := r.titled(marginX, d.y, colW, t.section("princip"), true)
	left += 5
	left += r.titled(marginX, d.y+left, colW, t.section("serije"), true)
	right := r.figure("system-2.jpg", t.Sistem.Images["2"], marginX+colW+8, d.y, colW, true)
	d.y += max(left, right) + 7

	k := t.section("komponente")
	d.ensure(h3.lineH() + 12)
	d.y += d.para(marginX, d.y, contentW, k.Title, h3, true) + 2
	d.hline(marginX, d.y, contentW, 0.25, colLine)
	semi := style{w: semibold, size: 9.5, lh: 1.45, col: colInk}
	for _, it := range k.Items {
		h := max(d.para(0, 0, 34, it.Term, semi, false), d.para(0, 0, contentW-39, it.Text, body85, false)) + 4.4
		d.ensure(h)
		d.para(marginX, d.y+2.2, 34, it.Term, semi, true)
		d.para(marginX+39, d.y+2.2, contentW-39, it.Text, body85, true)
		d.y += h
		d.hline(marginX, d.y, contentW, 0.25, colLine)
	}

	// Mounting, planning and safety.
	d.newPage(false)
	const figW = 78.0
	leftW := contentW - figW - 8
	m := t.section("montaza")
	y := d.y + d.para(marginX, d.y, leftW, m.Title, h3, true) + 2
	d.hline(marginX, y, leftW, 0.25, colLine)
	for _, it := range m.Items {
		y += 2.2
		y += d.para(marginX, y, leftW, it.Term, semi, true) + 0.5
		y += d.para(marginX, y, leftW, it.Text, body85, true) + 2.2
		d.hline(marginX, y, leftW, 0.25, colLine)
	}
	right = r.figure("system-3.jpg", t.Sistem.Images["3"], marginX+leftW+8, d.y, figW, true)
	d.y = max(y, d.y+right) + 8

	colW = (contentW - 8) / 2
	p := t.section("planiranje")
	ly := d.y + d.para(marginX, d.y, colW, p.Title, h3, true) + 3
	num := style{w: semibold, size: 8, lh: 1.45, col: colWhite}
	for i, step := range p.Steps {
		n := strconv.Itoa(i + 1)
		d.dot(marginX+3, ly+3, 3, colInk)
		d.text(marginX+3-d.width(n, num)/2, ly+3-num.lineH()/2, n, num)
		ly += max(6, d.para(marginX+9, ly+0.3, colW-9, step, body85, true)) + 2.5
	}
	b := t.section("bezbednost")
	ry := d.y + r.titled(marginX+colW+8, d.y, colW, b, true) + 5
	noteS := style{w: medium, size: 9.5, lh: 1.45, col: colInk}
	nh := d.para(0, 0, colW-8, p.Note, noteS, false) + 8
	d.rect(marginX+colW+8, ry, colW, nh, &colButter3, nil, 2)
	d.para(marginX+colW+12, ry+4, colW-8, p.Note, noteS, true)
	d.y = max(ly, ry+nh)
}

// --- smart control ----------------------------------------------------------

func (r *renderer) control() {
	d, t, k := r.d, r.t, r.t.Print.Katalog
	d.newPage(false)
	d.anchor(anchorControl)
	d.text(marginX, d.y, k.Toc.Control, eyebrow)
	d.y += eyebrow.lineH() + 2
	d.y += d.para(marginX, d.y, contentW, k.ControlTitle, h2, true) + 5
	const figW = 72.0
	left := d.para(marginX, d.y, contentW-figW-8, k.ControlLead, lead10, true)
	right := r.figure("system-4.jpg", t.Sistem.Images["4"], pageW-marginX-figW, d.y, figW, true)
	d.y += max(left, right) + 6

	termS := style{w: semibold, size: 9.5, lh: 1.45, col: colInk}
	cardW := (contentW - 2*3) / 3
	for i := 0; i < len(k.ControlItems); i += 3 {
		row := k.ControlItems[i:min(i+3, len(k.ControlItems))]
		var h float64
		for _, it := range row {
			h = max(h, d.para(0, 0, cardW-8, it.Term, termS, false)+1+d.para(0, 0, cardW-8, it.Text, small85, false)+8)
		}
		d.ensure(h)
		for j, it := range row {
			x := marginX + float64(j)*(cardW+3)
			d.rect(x, d.y, cardW, h, nil, &colLine, 2)
			th := d.para(x+4, d.y+4, cardW-8, it.Term, termS, true)
			d.para(x+4, d.y+4+th+1, cardW-8, it.Text, small85, true)
		}
		d.y += h + 3
	}
	d.y += 2
	nh := d.para(0, 0, contentW-8, k.ControlNote, body, false) + 8
	d.ensure(nh)
	d.rect(marginX, d.y, contentW, nh, &colSubtle, nil, 2)
	d.para(marginX+4, d.y+4, contentW-8, k.ControlNote, body, true)
	d.y += nh
}

// --- products ---------------------------------------------------------------

func (r *renderer) sectionHeader(eyebrowText, title, lead string, leadW float64) {
	d := r.d
	if eyebrowText != "" {
		d.text(marginX, d.y, eyebrowText, eyebrow)
		d.y += eyebrow.lineH() + 1
	}
	d.y += d.para(marginX, d.y, contentW, title, h2, true) + 2
	d.y += d.para(marginX, d.y, leadW, lead, body85, true) + 4
	d.hline(marginX, d.y, contentW, 0.53, colInk)
}

func (r *renderer) category(g group) {
	d, t := r.d, r.t
	d.newPage(false)
	d.anchor(categoryAnchor(g.key))
	r.sectionHeader(t.Nav.Katalog, t.Katalog.Categories[g.key], t.Print.Katalog.CategoryIntro[g.key], 150)
	for _, f := range g.families {
		h := r.product(f, d.y, false)
		d.ensure(h)
		r.product(f, d.y, true)
		d.y += h
	}
}

var (
	detLabel  = style{w: regular, size: 8.5, lh: 1.45, col: colMuted}
	detValue  = style{w: medium, size: 8.5, lh: 1.45, col: colInk}
	chip      = style{w: medium, size: 8.5, lh: 1.375, col: colInk}
	thS       = style{w: semibold, size: 6.5, lh: 1.45, col: colMuted, track: 0.025, upper: true}
	tdS       = style{w: regular, size: 8, lh: 1.45, col: colInk}
	tdMuted   = style{w: regular, size: 8, lh: 1.45, col: colMuted}
	tdStrong  = style{w: semibold, size: 8, lh: 1.45, col: colInk}
	productH3 = h3
)

// product lays out one family (photo, name, details, price table) at y and
// returns its height; with draw false it only measures.
func (r *renderer) product(f family, y float64, draw bool) float64 {
	d := r.d
	const imgW, gap = 42.0, 6.0
	x := marginX + imgW + gap
	w := contentW - imgW - gap
	top := y + 5

	if draw {
		r.productImage(f.image, marginX, top, imgW)
	}
	cy := top + d.para(x, top, w, f.name, productH3, draw)
	if f.description != "" {
		cy += 1 + d.para(x, cy+1, w, f.description, smallMut, draw)
	}
	cy += 3
	for i, det := range f.details {
		if i > 0 {
			cy += 1.2
		}
		if draw {
			d.para(x, cy, 30, det.label, detLabel, true)
		}
		vx := x + 33
		vw := w - 33
		if det.values == nil {
			cy += max(d.para(vx, cy, vw, det.value, detValue, draw), detLabel.lineH())
			continue
		}
		// Chips, wrapped.
		cx, rowY := vx, cy
		ch := chip.lineH() + 0.4
		for _, v := range det.values {
			cw := d.width(v, chip) + 3
			if cx > vx && cx+cw > vx+vw {
				cx = vx
				rowY += ch + 1
			}
			if draw {
				d.rect(cx, rowY, cw, ch, nil, &colLine, 0.6)
				d.text(cx+1.5, rowY+0.2, v, chip)
			}
			cx += cw + 1
		}
		cy = rowY + ch
	}
	cy += 3 + r.priceTable(f, x, cy+3, w, draw)
	h := max(cy-top, imgW) + 10
	if draw {
		d.hline(marginX, y+h, contentW, 0.25, colLine)
	}
	return h
}

func (r *renderer) productImage(path string, x, y, size float64) {
	d := r.d
	var data []byte
	if path != "" && r.c.Images != nil {
		if b, err := r.c.Images(path); err == nil {
			data = b
		}
	}
	img, err := decode(data)
	if err != nil {
		img, err = decode(asset("placeholder.jpg"))
	}
	// A white rounded frame with the photo inset: the photos' own light
	// edges then read as part of the frame, not as uneven gaps.
	const inset = 3.0
	d.rect(x, y, size, size, &colWhite, &colLine, 1.6)
	if err == nil {
		holder, err := contain(img, size-2*inset, size-2*inset)
		d.fail(err)
		d.image(holder, x+inset, y+inset, size-2*inset, size-2*inset)
	}
}

// priceTable draws the SKU / variant / price rows and returns its height.
func (r *renderer) priceTable(f family, x, y, w float64, draw bool) float64 {
	d, c := r.d, r.t.Print.Cenovnik
	const pad = 2.0
	skuW := d.width(c.SKU, thS)
	gross := d.width(c.PriceVat, thS)
	net := d.width(c.PriceNet, thS)
	for _, row := range f.rows {
		skuW = max(skuW, d.width(row.sku, tdMuted))
		if row.gross > 0 {
			gross = max(gross, d.width(formatAmount(row.gross), tdStrong))
			net = max(net, d.width(formatAmount(netAmount(row.gross)), tdS))
		}
	}
	skuW += pad
	gross += pad
	net += pad
	varX := x + skuW
	grossR := x + w - net - pad // right edge of the gross column
	netR := x + w
	varW := grossR - gross - varX - pad

	hy := y
	if draw {
		d.text(x, hy+1, c.SKU, thS)
		if f.hasVariants {
			d.text(varX, hy+1, c.Variant, thS)
		}
		d.text(grossR-d.width(c.PriceVat, thS), hy+1, c.PriceVat, thS)
		d.text(netR-d.width(c.PriceNet, thS), hy+1, c.PriceNet, thS)
	}
	hy += thS.lineH() + 2
	if draw {
		d.hline(x, hy, w, 0.25, colInk)
	}
	for _, row := range f.rows {
		rh := tdS.lineH()
		if f.hasVariants {
			rh = max(rh, d.para(0, 0, varW, row.variant, tdS, false))
		}
		if draw {
			ty := hy + 0.9
			d.text(x, ty, row.sku, tdMuted)
			if f.hasVariants {
				d.para(varX, ty, varW, row.variant, tdS, true)
			}
			if row.gross > 0 {
				g, n := formatAmount(row.gross), formatAmount(netAmount(row.gross))
				d.text(grossR-d.width(g, tdStrong), ty, g, tdStrong)
				d.text(netR-d.width(n, tdS), ty, n, tdS)
			} else {
				d.text(netR-d.width(c.OnRequest, tdMuted), ty, c.OnRequest, tdMuted)
			}
		}
		hy += rh + 1.8
		if draw {
			d.hline(x, hy, w, 0.25, colLine)
		}
	}
	return hy - y
}

// --- lines on request, cases, back cover -----------------------------------

// bullets draws a dotted list and returns its height.
func (r *renderer) bullets(items []string, x, y, w float64, s style, dotR, dotTop float64, dotCol rgb, gap, space float64, draw bool) float64 {
	var h float64
	for i, it := range items {
		if i > 0 {
			h += space
		}
		if draw {
			r.d.dot(x+dotR, y+h+dotTop+dotR, dotR, dotCol)
		}
		h += r.d.para(x+2*dotR+gap, y+h, w-2*dotR-gap, it, s, draw)
	}
	return h
}

func (r *renderer) onRequest() {
	d, k := r.d, r.t.Print.Katalog.OnRequest
	d.newPage(false)
	d.anchor(anchorOnRequest)
	r.sectionHeader(k.Eyebrow, k.Title, k.Lead, 160)
	d.y += 6
	cardW := (contentW - 4) / 2
	cardH := func(i int, draw bool, x, y float64) float64 {
		l := k.Lines[i]
		h := 5 + d.para(x+5, y+5, cardW-10, l.Title, h3, draw)
		h += 1.5 + d.para(x+5, y+h+1.5, cardW-10, l.Text, smallMut, draw)
		h += 3 + r.bullets(l.Items, x+5, y+h+3, cardW-10, style{w: regular, size: 8.5, lh: 1.45, col: colInk}, 0.8, 1.6, colButter4, 2, 1.2, draw)
		return h + 5
	}
	for i := 0; i < len(k.Lines); i += 2 {
		var h float64
		for j := i; j < min(i+2, len(k.Lines)); j++ {
			h = max(h, cardH(j, false, 0, 0))
		}
		d.ensure(h)
		for j := i; j < min(i+2, len(k.Lines)); j++ {
			x := marginX + float64(j-i)*(cardW+4)
			d.rect(x, d.y, cardW, h, nil, &colLine, 2)
			cardH(j, true, x, d.y)
		}
		d.y += h + 4
	}
	d.y++
	noteS := style{w: medium, size: 9.5, lh: 1.45, col: colInk}
	nh := d.para(0, 0, contentW-8, k.Note, noteS, false) + 8
	d.ensure(nh)
	d.rect(marginX, d.y, contentW, nh, &colButter3, nil, 2)
	d.para(marginX+4, d.y+4, contentW-8, k.Note, noteS, true)
	d.y += nh
}

func (r *renderer) cases() {
	d, k := r.d, r.t.Print.Katalog
	d.newPage(false)
	d.anchor(anchorCases)
	d.text(marginX, d.y, k.CasesTitle, eyebrow)
	d.y += eyebrow.lineH() + 2
	d.y += d.para(marginX, d.y, contentW, k.CasesLead, h2, true)
	const textW, photoH = 62.0, 72.0
	photoW := contentW - textW - 6
	for _, c := range k.Cases {
		text := func(draw bool) float64 {
			x := marginX + photoW + 6
			h := d.para(x, d.y, textW, c.Title, h3, draw)
			if c.Address != "" {
				h += 0.5 + d.para(x, d.y+h+0.5, textW, c.Address, smallMut, draw)
			}
			h += 2 + d.para(x, d.y+h+2, textW, c.Text, body85, draw)
			h += 3 + r.bullets(c.Facts, x, d.y+h+3, textW, style{w: regular, size: 8.5, lh: 1.45, col: colInk}, 0.8, 1.6, colButter4, 2, 1.2, draw)
			return h
		}
		d.y += 8
		d.ensure(max(photoH, text(false)))
		if img := caseImage(c.ID); img != nil {
			h, err := cover(img, photoW, photoH, 0.5, caseFocus[c.ID])
			d.fail(err)
			d.image(h, marginX, d.y, photoW, photoH)
		} else {
			d.rect(marginX, d.y, photoW, photoH, &colSubtle, nil, 2)
			ph := style{w: regular, size: 9.5, lh: 1.45, col: colMuted}
			d.text(marginX+(photoW-d.width(k.Photo, ph))/2, d.y+(photoH-ph.lineH())/2, k.Photo, ph)
		}
		d.y += max(photoH, text(true))
	}
}

// caseFocus is the vertical crop point of each case photo (the lights sit
// in the upper part of the shots).
var caseFocus = map[string]float64{"restoran": 0.08, "showroom": 0.2}

// caseImage is the embedded photo of a case (assets/images/case-<id>.jpg);
// nil prints the placeholder.
func caseImage(id string) image.Image {
	b, err := imagesFS.ReadFile("assets/images/case-" + id + ".jpg")
	if err != nil {
		return nil
	}
	img, err := decode(b)
	if err != nil {
		return nil
	}
	return img
}

// exampleOrder lists a complete order (the restaurant case): what a whole
// system takes besides rails and lights.
func (r *renderer) exampleOrder() {
	d, e := r.d, r.t.Print.Katalog.ExampleOrder
	d.newPage(false)
	d.anchor(anchorExampleOrder)
	r.sectionHeader("", e.Title, e.Lead, 160)
	d.y += 5
	const qtyW, skuW = 22.0, 60.0
	nameW := contentW - qtyW - skuW
	skuX, qtyR := marginX+nameW, pageW-marginX
	d.text(marginX, d.y, e.Columns.Item, thS)
	d.text(skuX, d.y, e.Columns.SKU, thS)
	d.text(qtyR-d.width(e.Columns.Qty, thS), d.y, e.Columns.Qty, thS)
	d.y += thS.lineH() + 1.5
	d.hline(marginX, d.y, contentW, 0.25, colInk)
	group := style{w: semibold, size: 9.5, lh: 1.45, col: colInk}
	sku := style{w: regular, size: 8, lh: 1.45, col: colMuted}
	for _, g := range e.Groups {
		d.ensure(group.lineH() + 4 + body.lineH() + 3)
		d.y += 4
		d.text(marginX, d.y, g.Title, group)
		d.y += group.lineH() + 1
		for _, it := range g.Items {
			h := max(d.para(0, 0, nameW-4, it.Name, body85, false), body.lineH()) + 2.4
			d.ensure(h)
			d.para(marginX, d.y+1.2, nameW-4, it.Name, body85, true)
			if it.SKU != "" {
				d.text(skuX, d.y+1.2+(body.lineH()-sku.lineH())/2, it.SKU, sku)
			}
			qty := it.Qty + " " + e.Unit
			d.text(qtyR-d.width(qty, detValue), d.y+1.2, qty, detValue)
			d.y += h
			d.hline(marginX, d.y, contentW, 0.25, colLine)
		}
	}
	d.y += 6
	nh := d.para(0, 0, contentW-8, e.Note, body, false) + 8
	d.ensure(nh)
	d.rect(marginX, d.y, contentW, nh, &colButter3, nil, 2)
	d.para(marginX+4, d.y+4, contentW-8, e.Note, body, true)
	d.y += nh
}

func (r *renderer) backCover() {
	d, k, cm := r.d, r.t.Print.Katalog, r.t.Print.Common
	d.newPage(true)
	d.anchor(anchorContact)
	d.rect(0, 0, pageW, pageH, &colInk, nil, 0)
	const x, w = 16.0, pageW - 32
	y := 18.0
	y += r.wordmark(x, y, 22, true) + 40
	title := style{w: bold, size: 30, lh: 1.05, col: colWhite, track: -0.01}
	y += d.para(x, y, 160, k.ContactTitle, title, true) + 5
	y += d.para(x, y, 150, k.ContactLead, style{w: regular, size: 12, lh: 1.625, col: colWhite85}, true) + 8
	r.bullets(k.ContactPoints, x, y, w, style{w: regular, size: 10.5, lh: 1.45, col: colWhite}, 1, 1.8, colButter3, 3, 2.5, true)

	label := style{w: regular, size: 10.5, lh: 1.45, col: colWhite60}
	value := style{w: semibold, size: 10.5, lh: 1.45, col: colWhite}
	note := style{w: regular, size: 8.5, lh: 1.45, col: colWhite60}
	ct := SiteContacts
	rows := [][3]string{
		{cm.Phone, ct.Phone, "tel:" + strings.ReplaceAll(ct.Phone, " ", "")},
		{cm.Email, ct.Email, "mailto:" + ct.Email},
		{cm.Website, ct.Website, "https://" + ct.Website},
		{cm.Instagram, "@" + ct.Instagram, "https://www.instagram.com/" + ct.Instagram + "/"},
		{cm.Address, ct.Address, "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(ct.Address+", Srbija")},
	}
	noteH := d.para(0, 0, w, k.ContactNote, note, false)
	blockH := float64(len(rows))*value.lineH() + float64(len(rows)-1)*2 + 8 + noteH + 2 + note.lineH()
	y = pageH - 18 - blockH
	for _, row := range rows {
		d.text(x, y, row[0], label)
		d.text(x+28, y, row[1], value)
		// Clickable in a PDF viewer: call, write, open the site, the profile, the map.
		d.link(row[2], x+28, y, d.width(row[1], value), value.lineH())
		y += value.lineH() + 2
	}
	y += 6
	y += d.para(x, y, w, k.ContactNote, note, true) + 2
	d.text(x, y, ct.Company, note)
}

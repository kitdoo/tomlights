package reports

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"
)

// Layout of the tag sheet: A4 portrait with narrow margins; per category a
// heading, then one tag per product, each a single plain table (no nested
// tables, so Word, Pages and Google Docs lay it out alike):
//
//	┌────────┬──────────────────────────────┐
//	│        │ Name                         │
//	│ photo  ├───────────────┬──────────────┤
//	│        │ Varijanta     │ Cena/kom     │
//	│        ├───────────────┼──────────────┤
//	│        │ 12 W · Ø 48…  │    4.290 RSD │ (price in yellow)
//	│        │                              │
//	│        │             company · date   │
//	└────────┴──────────────────────────────┘
//
// A tag is kept on one page. Lengths in twips (1/20 pt), font sizes in
// half-points.
const (
	pageW      = 11906 // A4 210 mm
	pageH      = 16838 // A4 297 mm
	pageMargin = 567   // 10 mm
	photoW     = 2400  // 42 mm
	labelW     = 5172
	priceW     = 3200
	cellPad    = 100
	photoPad   = 120
	tagGap     = 280 // between tags
	headingGap = 360
	imageEMU   = 1320000 // 36.7 mm
	spanRight  = 2       // the label and price columns

	colorInk    = "1A1A1A"
	colorMuted  = "666666"
	colorLine   = "A6A6A6"
	colorHeader = "F2F2F2"
	// colorPrice: a golden yellow that still reads on white paper.
	colorPrice = "E0A800"
	tagFont    = "Calibri"

	sizeHeading = 32
	sizeName    = 28
	sizeHead    = 18
	sizeLabel   = 22
	sizePrice   = 28
	sizeNote    = 16
	sizeFooter  = 14
	lineSize    = 6

	headLabel = "Varijanta"
	headPrice = "Cena/kom sa PDV-om"
)

const (
	nsWord = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ` +
		`xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" ` +
		`xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
		`xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"`
	relImage  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
	relOffice = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	nsRels    = "http://schemas.openxmlformats.org/package/2006/relationships"
	nsTypes   = "http://schemas.openxmlformats.org/package/2006/content-types"
	typeRels  = "application/vnd.openxmlformats-package.relationships+xml"
	typeMain  = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
)

// PriceTagsDOCX writes the categories' tags as a Word document; footer ends
// every tag ("TOM STUDIO 021 DOO · 02.12.2026"). image returns the photo of
// an ImagePath (prepared with TagImage), nil to leave it out. Photos are
// written to the archive one by one, never held together.
func PriceTagsDOCX(w io.Writer, cats []PriceCategory, company string, date time.Time, image func(path string) []byte) error {
	footer := company + "   ·   " + date.In(belgrade).Format("02.01.2006")
	z := zip.NewWriter(w)

	var rels strings.Builder
	imageRel := map[string]string{}
	for _, c := range cats {
		for _, t := range c.Tags {
			if _, done := imageRel[t.ImagePath]; done || t.ImagePath == "" {
				continue
			}
			imageRel[t.ImagePath] = ""
			data := image(t.ImagePath)
			if len(data) == 0 {
				continue
			}
			n := len(imageRel)
			name := fmt.Sprintf("media/image%d.jpg", n)
			if err := writePart(z, "word/"+name, string(data)); err != nil {
				return err
			}
			imageRel[t.ImagePath] = fmt.Sprintf("rIdImg%d", n)
			fmt.Fprintf(&rels, `<Relationship Id="%s" Type="%s" Target="%s"/>`, imageRel[t.ImagePath], relImage, name)
		}
	}

	var doc strings.Builder
	doc.WriteString(xml.Header + `<w:document ` + nsWord + `><w:body>`)
	id := 0
	for ci, c := range cats {
		before := headingGap
		if ci == 0 {
			before = 0
		}
		para(&doc, pPr{before: before, after: tagGap, keepNext: true}, text(c.Title, sizeHeading, true, colorInk))
		for ti, t := range c.Tags {
			if ti > 0 {
				para(&doc, pPr{exact: tagGap}, nil)
			}
			id++
			writeTag(&doc, t, imageRel[t.ImagePath], id, footer)
		}
	}
	fmt.Fprintf(&doc, `<w:p/><w:sectPr><w:pgSz w:w="%d" w:h="%d"/>`+
		`<w:pgMar w:top="%[3]d" w:right="%[3]d" w:bottom="%[3]d" w:left="%[3]d" w:header="0" w:footer="0" w:gutter="0"/>`+
		`</w:sectPr></w:body></w:document>`, pageW, pageH, pageMargin)

	parts := []struct{ name, body string }{
		{"[Content_Types].xml", xml.Header + `<Types xmlns="` + nsTypes + `">` +
			`<Default Extension="rels" ContentType="` + typeRels + `"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Default Extension="jpg" ContentType="image/jpeg"/>` +
			`<Override PartName="/word/document.xml" ContentType="` + typeMain + `"/></Types>`},
		{"_rels/.rels", xml.Header + `<Relationships xmlns="` + nsRels + `">` +
			`<Relationship Id="rId1" Type="` + relOffice + `" Target="word/document.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", xml.Header + `<Relationships xmlns="` + nsRels + `">` + rels.String() + `</Relationships>`},
		{"word/document.xml", doc.String()},
	}
	for _, p := range parts {
		if err := writePart(z, p.name, p.body); err != nil {
			return err
		}
	}
	return z.Close()
}

func writePart(z *zip.Writer, name, body string) error {
	f, err := z.Create(name)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, body)
	return err
}

// cellOpts: one table cell. span > 1 spans the label and price columns;
// merge is the photo column's vMerge ("restart" in the first row,
// "continue" below).
type cellOpts struct {
	width  int
	span   int
	merge  string
	fill   string
	vAlign string
	pad    int
	// noLine drops the cell's top or bottom line ("top", "bottom").
	noLine string
	// mar overrides pad per side: top, right, bottom, left.
	mar *[4]int
}

// footerMar puts the footer in the tag's bottom right corner.
var footerMar = [4]int{0, 60, 30, 0}

// writeTag writes one tag as a table: the photo cell spans every row on the
// left; on the right the name, the column header, a row per variant and the
// footer. Its paragraphs keep with the next, so the tag stays on one page.
func writeTag(b *strings.Builder, t PriceTag, rel string, id int, footer string) {
	fmt.Fprintf(b, `<w:tbl><w:tblPr><w:tblW w:w="%d" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders>`+
		`<w:top %[2]s/><w:left %[2]s/><w:bottom %[2]s/><w:right %[2]s/><w:insideH %[2]s/><w:insideV %[2]s/>`+
		`</w:tblBorders><w:tblCellMar><w:left w:w="0" w:type="dxa"/><w:right w:w="0" w:type="dxa"/></w:tblCellMar></w:tblPr>`+
		`<w:tblGrid><w:gridCol w:w="%d"/><w:gridCol w:w="%d"/><w:gridCol w:w="%d"/></w:tblGrid>`,
		photoW+labelW+priceW, fmt.Sprintf(`w:val="single" w:sz="%d" w:space="0" w:color="%s"`, lineSize, colorLine),
		photoW, labelW, priceW)
	keep := pPr{keepNext: true}
	photo := func(first bool) {
		if !first {
			cell(b, cellOpts{width: photoW, merge: "continue"}, func() { para(b, keep, nil) })
			return
		}
		cell(b, cellOpts{width: photoW, merge: "restart", vAlign: "center", pad: photoPad}, func() {
			para(b, pPr{align: "center", keepNext: true}, func(b *strings.Builder) {
				if rel != "" {
					drawing(b, rel, id)
				}
			})
		})
	}
	row := func(content func()) {
		b.WriteString(`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
		content()
		b.WriteString(`</w:tr>`)
	}
	both := labelW + priceW

	row(func() {
		photo(true)
		cell(b, cellOpts{width: both, span: spanRight, vAlign: "center", pad: cellPad}, func() {
			para(b, keep, text(t.Name, sizeName, true, colorInk))
		})
	})
	row(func() {
		photo(false)
		cell(b, cellOpts{width: labelW, fill: colorHeader, pad: cellPad}, func() {
			para(b, keep, text(headLabel, sizeHead, true, colorMuted))
		})
		cell(b, cellOpts{width: priceW, fill: colorHeader, pad: cellPad}, func() {
			para(b, pPr{align: "right", keepNext: true}, text(headPrice, sizeHead, true, colorMuted))
		})
	})
	for i, r := range t.Rows {
		// No line under the last variant: the footer sits in the tag's corner.
		var noLine string
		if i == len(t.Rows)-1 {
			noLine = "bottom"
		}
		row(func() {
			photo(false)
			cell(b, cellOpts{width: labelW, vAlign: "center", pad: cellPad, noLine: noLine}, func() {
				para(b, keep, text(r.Label, sizeLabel, false, colorInk))
			})
			cell(b, cellOpts{width: priceW, vAlign: "center", pad: cellPad, noLine: noLine}, func() {
				para(b, pPr{align: "right", keepNext: true}, text(r.Price, sizePrice, true, colorPrice))
				if r.Note != "" {
					para(b, pPr{align: "right", keepNext: true}, text(r.Note, sizeNote, false, colorMuted))
				}
			})
		})
	}
	row(func() {
		photo(false)
		cell(b, cellOpts{width: both, span: spanRight, vAlign: "bottom", noLine: "top", mar: &footerMar}, func() {
			para(b, pPr{align: "right"}, text(footer, sizeFooter, false, colorMuted))
		})
	})
	b.WriteString(`</w:tbl>`)
}

// cell writes a table cell; content writes its paragraphs (a cell needs at
// least one).
func cell(b *strings.Builder, o cellOpts, content func()) {
	fmt.Fprintf(b, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, o.width)
	if o.span > 1 {
		fmt.Fprintf(b, `<w:gridSpan w:val="%d"/>`, o.span)
	}
	if o.merge != "" {
		fmt.Fprintf(b, `<w:vMerge w:val="%s"/>`, o.merge)
	}
	if o.fill != "" {
		fmt.Fprintf(b, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, o.fill)
	}
	if o.noLine != "" {
		fmt.Fprintf(b, `<w:tcBorders><w:%s w:val="nil"/></w:tcBorders>`, o.noLine)
	}
	vAlign := o.vAlign
	if vAlign == "" {
		vAlign = "top"
	}
	mar := [4]int{o.pad, o.pad, o.pad, o.pad}
	if o.mar != nil {
		mar = *o.mar
	}
	fmt.Fprintf(b, `<w:tcMar><w:top w:w="%d" w:type="dxa"/><w:right w:w="%d" w:type="dxa"/>`+
		`<w:bottom w:w="%d" w:type="dxa"/><w:left w:w="%d" w:type="dxa"/></w:tcMar><w:vAlign w:val="%s"/></w:tcPr>`,
		mar[0], mar[1], mar[2], mar[3], vAlign)
	content()
	b.WriteString(`</w:tc>`)
}

// pPr: paragraph settings; exact fixes the line height (an empty spacer).
type pPr struct {
	align         string
	before, after int
	keepNext      bool
	exact         int
}

func para(b *strings.Builder, p pPr, runs func(*strings.Builder)) {
	b.WriteString(`<w:p><w:pPr>`)
	if p.keepNext {
		b.WriteString(`<w:keepNext/><w:keepLines/>`)
	}
	if p.exact > 0 {
		fmt.Fprintf(b, `<w:spacing w:before="0" w:after="0" w:line="%d" w:lineRule="exact"/>`, p.exact)
	} else {
		fmt.Fprintf(b, `<w:spacing w:before="%d" w:after="%d" w:line="240" w:lineRule="auto"/>`, p.before, p.after)
	}
	align := p.align
	if align == "" {
		align = "left"
	}
	fmt.Fprintf(b, `<w:jc w:val="%s"/></w:pPr>`, align)
	if runs != nil {
		runs(b)
	}
	b.WriteString(`</w:p>`)
}

func text(s string, size int, bold bool, color string) func(*strings.Builder) {
	return func(b *strings.Builder) {
		if s == "" {
			return
		}
		fmt.Fprintf(b, `<w:r><w:rPr><w:rFonts w:ascii="%[1]s" w:hAnsi="%[1]s" w:cs="%[1]s"/>`, tagFont)
		if bold {
			b.WriteString(`<w:b/>`)
		}
		fmt.Fprintf(b, `<w:color w:val="%s"/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr><w:t xml:space="preserve">`, color, size, size)
		_ = xml.EscapeText(builderWriter{b}, []byte(s)) //nolint:errcheck // strings.Builder never fails
		b.WriteString(`</w:t></w:r>`)
	}
}

type builderWriter struct{ b *strings.Builder }

func (w builderWriter) Write(p []byte) (int, error) { return w.b.Write(p) }

// drawing places a photo inline, imageEMU square.
func drawing(b *strings.Builder, rel string, id int) {
	fmt.Fprintf(b, `<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0">`+
		`<wp:extent cx="%[1]d" cy="%[1]d"/><wp:docPr id="%[2]d" name="Slika %[2]d"/>`+
		`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>`+
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic>`+
		`<pic:nvPicPr><pic:cNvPr id="%[2]d" name="image%[2]d.jpg"/><pic:cNvPicPr/></pic:nvPicPr>`+
		`<pic:blipFill><a:blip r:embed="%[3]s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`+
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%[1]d" cy="%[1]d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`+
		`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`, imageEMU, id, rel)
}

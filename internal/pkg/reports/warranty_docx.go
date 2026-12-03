package reports

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// WarrantyMonths is the warranty on every product, from the purchase date.
const WarrantyMonths = 24

// Warranty is what a warranty card prints for one order.
type Warranty struct {
	Number    string    // order number, "2026-0012"
	OrderedAt time.Time // purchase date; the warranty runs from it
	Customer  string
	Items     []WarrantyItem
	Seller    WarrantySeller
}

// WarrantyItem is one line: a product snapshot from the order.
type WarrantyItem struct {
	Name     string
	SKU      string // "" when unknown
	Quantity int64
}

// WarrantySeller is the warranty giver printed in the header.
type WarrantySeller struct {
	Company, Address, Phone, Email, Website string
	PIB, MB                                 string // tax and registry numbers
}

// Layout of the card: A4 portrait, 20 mm margins; title, seller, a table
// with the order data, the products, the terms and two signature lines.
// Lengths in twips, font sizes in half-points.
const (
	wMargin    = 1134 // 20 mm
	wBodyW     = pageW - 2*wMargin
	wLabelW    = 3000
	wNoW       = 700
	wSkuW      = 2400
	wQtyW      = 1300
	wSignGap   = 600
	sizeTitle  = 36
	sizeBody   = 20
	sizeSmall  = 17
	sizeSeller = 18
)

// warrantyTerms are the printed conditions, in order.
var warrantyTerms = []string{
	"Garancija važi " + strconv.Itoa(WarrantyMonths) + " meseca od dana kupovine navedenog u ovom garantnom listu.",
	"U garantnom roku davalac garancije o svom trošku otklanja kvar nastao usled greške u materijalu ili izradi, popravkom ili zamenom proizvoda.",
	"Garancija ne važi za kvarove i oštećenja nastala usled nestručne ugradnje ili priključenja suprotno uputstvu, priključenja na neodgovarajući napon, prenapona i udara groma, mehaničkog oštećenja, vlage i prodora vode, kao i popravke ili prepravke od strane neovlašćenih lica.",
	"Za ostvarivanje prava iz garancije potrebno je priložiti ovaj garantni list i račun.",
	"Ova garancija ne isključuje niti utiče na prava potrošača po osnovu nesaobraznosti robe ugovoru, u skladu sa Zakonom o zaštiti potrošača.",
}

// WarrantyDOCX writes the warranty card of one order as a Word document.
func WarrantyDOCX(w io.Writer, wr Warranty) error {
	date := wr.OrderedAt.In(belgrade)
	until := date.AddDate(0, WarrantyMonths, 0)
	line := fmt.Sprintf(`w:val="single" w:sz="%d" w:space="0" w:color="%s"`, lineSize, colorLine)

	var doc strings.Builder
	doc.WriteString(xml.Header + `<w:document ` + nsWord + `><w:body>`)

	para(&doc, pPr{after: 60}, text(wr.Seller.Company, sizeBody, true, colorInk))
	legal := joinNonEmpty("   ·   ", prefixed("PIB: ", wr.Seller.PIB), prefixed("MB: ", wr.Seller.MB))
	for _, s := range []string{wr.Seller.Address, legal, joinNonEmpty("   ·   ", wr.Seller.Phone, wr.Seller.Email, wr.Seller.Website)} {
		if s != "" {
			para(&doc, pPr{after: 0}, text(s, sizeSeller, false, colorMuted))
		}
	}
	para(&doc, pPr{align: "center", before: 480, after: 360}, text("GARANTNI LIST", sizeTitle, true, colorInk))

	// Order data: label | value.
	tableStart(&doc, line, wLabelW, wBodyW-wLabelW)
	for _, r := range [][2]string{
		{"Broj porudžbine", wr.Number},
		{"Datum kupovine", date.Format("02.01.2006.")},
		{"Garancija važi do", until.Format("02.01.2006.")},
		{"Kupac", wr.Customer},
	} {
		doc.WriteString(`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
		cell(&doc, cellOpts{width: wLabelW, fill: colorHeader, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{}, text(r[0], sizeBody, true, colorMuted))
		})
		cell(&doc, cellOpts{width: wBodyW - wLabelW, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{}, text(r[1], sizeBody, false, colorInk))
		})
		doc.WriteString(`</w:tr>`)
	}
	doc.WriteString(`</w:tbl>`)

	// Products.
	para(&doc, pPr{before: 360, after: 120, keepNext: true}, text("Proizvodi", sizeBody, true, colorInk))
	nameW := wBodyW - wNoW - wSkuW - wQtyW
	tableStart(&doc, line, wNoW, nameW, wSkuW, wQtyW)
	doc.WriteString(`<w:tr><w:trPr><w:cantSplit/><w:tblHeader/></w:trPr>`)
	for _, h := range []struct {
		s     string
		w     int
		align string
	}{{"R. br.", wNoW, "center"}, {"Naziv proizvoda", nameW, ""}, {"Šifra", wSkuW, ""}, {"Količina", wQtyW, "right"}} {
		cell(&doc, cellOpts{width: h.w, fill: colorHeader, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{align: h.align}, text(h.s, sizeSmall, true, colorMuted))
		})
	}
	doc.WriteString(`</w:tr>`)
	for i, it := range wr.Items {
		doc.WriteString(`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
		cell(&doc, cellOpts{width: wNoW, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{align: "center"}, text(strconv.Itoa(i+1), sizeBody, false, colorInk))
		})
		cell(&doc, cellOpts{width: nameW, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{}, text(it.Name, sizeBody, false, colorInk))
		})
		cell(&doc, cellOpts{width: wSkuW, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{}, text(it.SKU, sizeSmall, false, colorMuted))
		})
		cell(&doc, cellOpts{width: wQtyW, pad: cellPad, vAlign: "center"}, func() {
			para(&doc, pPr{align: "right"}, text(strconv.FormatInt(it.Quantity, 10)+" kom.", sizeBody, false, colorInk))
		})
		doc.WriteString(`</w:tr>`)
	}
	doc.WriteString(`</w:tbl>`)

	// Terms.
	para(&doc, pPr{before: 360, after: 120, keepNext: true}, text("Uslovi garancije", sizeBody, true, colorInk))
	for i, t := range warrantyTerms {
		para(&doc, pPr{after: 80}, text(strconv.Itoa(i+1)+". "+t, sizeSmall, false, colorInk))
	}

	// Place, date and signatures.
	para(&doc, pPr{before: 360, after: 0, keepNext: true}, text("Mesto i datum: Novi Sad, "+date.Format("02.01.2006."), sizeBody, false, colorInk))
	half := wBodyW / 2
	doc.WriteString(`<w:tbl><w:tblPr>` + fmt.Sprintf(`<w:tblW w:w="%d" w:type="dxa"/>`, wBodyW) +
		`<w:tblLayout w:type="fixed"/><w:tblBorders><w:top w:val="nil"/><w:left w:val="nil"/><w:bottom w:val="nil"/><w:right w:val="nil"/><w:insideH w:val="nil"/><w:insideV w:val="nil"/></w:tblBorders></w:tblPr>` +
		fmt.Sprintf(`<w:tblGrid><w:gridCol w:w="%d"/><w:gridCol w:w="%d"/></w:tblGrid>`, half, wBodyW-half) +
		`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
	for _, s := range []struct {
		label string
		w     int
		align string
	}{{"Prodavac (M.P. i potpis)", half, "left"}, {"Kupac (potpis)", wBodyW - half, "right"}} {
		cell(&doc, cellOpts{width: s.w, pad: 0}, func() {
			para(&doc, pPr{align: s.align, before: wSignGap * 2, after: 60}, text("______________________________", sizeBody, false, colorLine))
			para(&doc, pPr{align: s.align}, text(s.label, sizeSmall, false, colorMuted))
		})
	}
	doc.WriteString(`</w:tr></w:tbl>`)

	fmt.Fprintf(&doc, `<w:p/><w:sectPr><w:pgSz w:w="%d" w:h="%d"/>`+
		`<w:pgMar w:top="%[3]d" w:right="%[3]d" w:bottom="%[3]d" w:left="%[3]d" w:header="0" w:footer="0" w:gutter="0"/>`+
		`</w:sectPr></w:body></w:document>`, pageW, pageH, wMargin)

	z := zip.NewWriter(w)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", xml.Header + `<Types xmlns="` + nsTypes + `">` +
			`<Default Extension="rels" ContentType="` + typeRels + `"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="` + typeMain + `"/></Types>`},
		{"_rels/.rels", xml.Header + `<Relationships xmlns="` + nsRels + `">` +
			`<Relationship Id="rId1" Type="` + relOffice + `" Target="word/document.xml"/></Relationships>`},
		{"word/document.xml", doc.String()},
	}
	for _, p := range parts {
		if err := writePart(z, p.name, p.body); err != nil {
			return err
		}
	}
	return z.Close()
}

// tableStart opens a bordered fixed-layout table with the given columns.
func tableStart(b *strings.Builder, line string, cols ...int) {
	total := 0
	for _, c := range cols {
		total += c
	}
	fmt.Fprintf(b, `<w:tbl><w:tblPr><w:tblW w:w="%d" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders>`+
		`<w:top %[2]s/><w:left %[2]s/><w:bottom %[2]s/><w:right %[2]s/><w:insideH %[2]s/><w:insideV %[2]s/>`+
		`</w:tblBorders><w:tblCellMar><w:left w:w="0" w:type="dxa"/><w:right w:w="0" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`, total, line)
	for _, c := range cols {
		fmt.Fprintf(b, `<w:gridCol w:w="%d"/>`, c)
	}
	b.WriteString(`</w:tblGrid>`)
}

func prefixed(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

package reports

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"strconv"
	"strings"

	"github.com/kitdoo/tomlights/internal/entities"

	_ "golang.org/x/image/webp" // product uploads may be WebP
	_ "image/png"               // product uploads may be PNG

	xdraw "golang.org/x/image/draw"
)

// PriceCategory is one category of the price tag sheet, its products in
// catalog order.
type PriceCategory struct {
	Title string
	Tags  []PriceTag
}

// PriceTag is the showroom tag of one product: a family (all its
// published variants) or a standalone product.
type PriceTag struct {
	// ImagePath is the main photo ("/uploads/<file>"), "" for none.
	ImagePath string
	Name      string
	Rows      []PriceRow
}

// PriceRow is one variant's line of a tag.
type PriceRow struct {
	// Label tells the variant apart: its axis values and its dimensions
	// ("12 W · Ø 48 × L 118 mm", "S · L 95 × W 17 × H 17 mm"); for a
	// product without variants its power or length and dimensions, else
	// "1 kom".
	Label string
	// Price is the gross price with currency ("4.290 RSD"), or "Na upit".
	Price string
	// Note is a second, smaller price line: the regular price during a
	// discount.
	Note string
}

const (
	// tagImagePx is the tag photo's side in pixels (37 mm at ~300 dpi).
	tagImagePx  = 440
	jpegQuality = 85
	pieceLabel  = "1 kom"
	onRequest   = "Na upit"
	dimsLabel   = "Dimenzije"
)

// PriceTagCategories groups the catalog items (families, in catalog order)
// into the categories given in order, titles[c] naming each; empty
// categories are left out.
func PriceTagCategories(items []*entities.CatalogItem, order []entities.ProductCategory, titles map[entities.ProductCategory]string) []PriceCategory {
	var out []PriceCategory
	for _, c := range order {
		cat := PriceCategory{Title: titles[c]}
		for _, it := range items {
			if it.Product.Category == c {
				cat.Tags = append(cat.Tags, priceTag(it))
			}
		}
		if len(cat.Tags) > 0 {
			out = append(out, cat)
		}
	}
	return out
}

func priceTag(it *entities.CatalogItem) PriceTag {
	members := it.Variants
	if len(members) == 0 {
		members = []*entities.CatalogItem{it}
	}
	t := PriceTag{Name: it.Product.Name}
	for _, m := range members {
		if len(m.Product.Images) > 0 {
			t.ImagePath = m.Product.Images[0].Path
			break
		}
	}
	for _, m := range members {
		row := priceRow(m)
		var label []string
		if values := m.Product.VariantValues(); len(values) > 0 {
			label = values
		} else {
			label = []string{firstNonEmpty(detail(m.Product, "Snaga"), detail(m.Product, "Dužina"))}
		}
		label = append(label, detail(m.Product, dimsLabel))
		row.Label = strings.Join(nonEmpty(label), " · ")
		if row.Label == "" {
			row.Label = pieceLabel
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

func priceRow(it *entities.CatalogItem) PriceRow {
	p, q := it.Product, it.Quote
	if p.PriceOnRequest || q == nil || q.PriceAmount <= 0 {
		return PriceRow{Price: onRequest}
	}
	r := PriceRow{Price: rsd(q.PriceAmount) + " RSD"}
	if q.OldPriceAmount != nil && q.DiscountPercentage != nil {
		r.Note = "−" + strconv.Itoa(int(*q.DiscountPercentage)) + "%, bilo " + rsd(*q.OldPriceAmount) + " RSD"
	}
	return r
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func nonEmpty(s []string) []string {
	out := s[:0:0]
	for _, v := range s {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func detail(p *entities.Product, label string) string {
	for _, d := range p.Details {
		if d.Label == label {
			return d.Value
		}
	}
	return ""
}

// TagImage fits a product photo into the tag's square on white (CSS
// object-contain) as a small JPEG.
func TagImage(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	sb := img.Bounds()
	scale := min(float64(tagImagePx)/float64(sb.Dx()), float64(tagImagePx)/float64(sb.Dy()))
	dw, dh := int(float64(sb.Dx())*scale), int(float64(sb.Dy())*scale)
	dst := image.NewRGBA(image.Rect(0, 0, tagImagePx, tagImagePx))
	xdraw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, xdraw.Src)
	off := image.Pt((tagImagePx-dw)/2, (tagImagePx-dh)/2) //nolint:mnd // centered
	xdraw.CatmullRom.Scale(dst, image.Rectangle{Min: off, Max: off.Add(image.Pt(dw, dh))}, img, sb, xdraw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

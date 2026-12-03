package reports

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/kitdoo/tomlights/internal/entities"
)

func TestRSD(t *testing.T) {
	for para, want := range map[int64]string{479000: "4.790", 479050: "4.790,50", 479005: "4.790,05", 9900: "99", 123456700: "1.234.567"} {
		if got := rsd(para); got != want {
			t.Errorf("rsd(%d) = %q, want %q", para, got, want)
		}
	}
}

func sampleItems() []*entities.CatalogItem {
	family := "fam"
	member := func(id, power string, price int64) *entities.CatalogItem {
		return &entities.CatalogItem{
			Product: &entities.Product{
				ID: id, Name: "Magnetni spot 48V", Category: entities.ProductCategoryLights, FamilyID: &family, VariantAxes: []string{"Snaga"},
				Details: []entities.ProductDetail{{Label: "Snaga", Value: power}, {Label: "Dimenzije", Value: "Ø 48 × L 118 mm"}},
				Images:  []entities.ProductImage{{Path: "/uploads/spot.jpg"}},
			},
			Quote: &entities.PriceQuote{PriceAmount: price},
		}
	}
	head := *member("a", "12 W", 429000)
	head.Variants = []*entities.CatalogItem{member("a", "12 W", 429000), member("b", "20 W", 539000)}
	old, pct := int64(500000), int32(20)
	rail := &entities.CatalogItem{
		Product: &entities.Product{ID: "r", Name: "Nadgradna magnetna šina 48V", Category: entities.ProductCategoryTracks, Details: []entities.ProductDetail{{Label: "Dužina", Value: "2 m"}}},
		Quote:   &entities.PriceQuote{PriceAmount: 400000},
	}
	sale := &entities.CatalogItem{
		Product: &entities.Product{ID: "s", Name: "Rotirajuća sklopiva grid svetiljka 48V", Category: entities.ProductCategoryLights, Details: []entities.ProductDetail{{Label: "Snaga", Value: "6 W"}}},
		Quote:   &entities.PriceQuote{PriceAmount: 400000, OldPriceAmount: &old, DiscountPercentage: &pct},
	}
	ask := &entities.CatalogItem{Product: &entities.Product{ID: "q", Name: "Pametni gateway <Zigbee & Co>", Category: entities.ProductCategoryLights, PriceOnRequest: true}}
	return []*entities.CatalogItem{&head, rail, sale, ask}
}

var testTitles = map[entities.ProductCategory]string{
	entities.ProductCategoryLights: "Svetiljke",
	entities.ProductCategoryTracks: "Šine",
}

func sampleCategories() []PriceCategory {
	return PriceTagCategories(sampleItems(),
		[]entities.ProductCategory{entities.ProductCategoryLights, entities.ProductCategoryTracks, entities.ProductCategoryControl},
		testTitles)
}

func TestPriceTagCategories(t *testing.T) {
	cats := sampleCategories()
	if len(cats) != 2 || cats[0].Title != "Svetiljke" || cats[1].Title != "Šine" {
		t.Fatalf("categories = %+v", cats)
	}
	lights := cats[0].Tags
	if len(lights) != 3 {
		t.Fatalf("lights = %d tags, want 3 (the family is one tag)", len(lights))
	}
	spot := lights[0]
	if len(spot.Rows) != 2 || spot.Rows[0] != (PriceRow{Label: "12 W · Ø 48 × L 118 mm", Price: "4.290 RSD"}) || spot.Rows[1].Price != "5.390 RSD" {
		t.Errorf("family tag = %+v", spot)
	}
	if r := lights[1].Rows; len(r) != 1 || r[0].Label != "6 W" || r[0].Note != "−20%, bilo 5.000 RSD" {
		t.Errorf("sale rows = %+v", r)
	}
	if r := lights[2].Rows[0]; r.Price != "Na upit" || r.Note != "" || r.Label != "1 kom" {
		t.Errorf("on request row = %+v", r)
	}
	if r := cats[1].Tags[0].Rows[0]; r.Price != "4.000 RSD" || r.Note != "" || r.Label != "2 m" {
		t.Errorf("rail row = %+v", r)
	}
}

func TestPriceTagsDOCX(t *testing.T) {
	photo, err := os.ReadFile("../catalogpdf/assets/images/placeholder.jpg")
	if err != nil {
		t.Fatal(err)
	}
	img, err := TagImage(photo)
	if err != nil {
		t.Fatal(err)
	}
	cats := sampleCategories()
	for range 3 { // enough tags for a second page
		cats[0].Tags = append(cats[0].Tags, cats[0].Tags[:3]...)
	}
	var buf bytes.Buffer
	date := time.Date(2026, 12, 2, 23, 30, 0, 0, time.UTC) // already the 3rd in Belgrade
	if err := PriceTagsDOCX(&buf, cats, "Tom Studio 021 doo", date, func(string) []byte { return img }); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var doc string
	images := 0
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "word/media/") {
			images++
		}
		if f.Name == "word/document.xml" {
			r, _ := f.Open()
			b, _ := io.ReadAll(r)
			doc = string(b)
		}
	}
	if images != 1 { // the spot's photo, written once
		t.Errorf("images = %d, want 1", images)
	}
	for _, want := range []string{"03.12.2026", "Pametni gateway &lt;Zigbee &amp; Co&gt;", "Svetiljke", "Šine", colorPrice, headPrice} {
		if !strings.Contains(doc, want) {
			t.Errorf("document lacks %q", want)
		}
	}
	if out := os.Getenv("PRICE_TAGS_OUT"); out != "" {
		if err := os.WriteFile(out, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOrdersXLSX(t *testing.T) {
	day := time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC) // Dec 1 in Belgrade
	orders := []*entities.Order{{
		Number: "2026-0001", OrderedAt: day, Status: entities.OrderStatusFinished, Customer: "=HYPERLINK(\"x\")",
		Items:       []entities.OrderItem{{ProductName: "Spot", Quantity: 3}, {ProductName: "Šina", Quantity: 2}},
		TotalAmount: 1234550,
	}}
	var buf bytes.Buffer
	if err := OrdersXLSX(&buf, orders, 1234550); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := f.GetRows("Prodaja")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[1][0] != "01.12.2026" || rows[1][4] != "5" || rows[1][7] != "Spot x3, Šina x2" || rows[2][4] != "Zbir" {
		t.Fatalf("rows = %q", rows)
	}
	if formula, _ := f.GetCellFormula("Prodaja", "D2"); formula != "" {
		t.Errorf("customer became a formula: %q", formula)
	}
	if out := os.Getenv("ORDERS_XLSX_OUT"); out != "" {
		_ = os.WriteFile(out, data, 0o600) //nolint:errcheck
	}
}

func TestPriceTagLabels(t *testing.T) {
	family := func(axis string, values, dims []string) *entities.CatalogItem {
		var members []*entities.CatalogItem
		for i, v := range values {
			members = append(members, &entities.CatalogItem{
				Product: &entities.Product{Name: "X", FamilyID: ptr("f"), VariantAxes: []string{axis}, Details: []entities.ProductDetail{{Label: axis, Value: v}, {Label: "Dimenzije", Value: dims[i]}}},
				Quote:   &entities.PriceQuote{PriceAmount: 39000},
			})
		}
		head := *members[0]
		head.Variants = members
		return &head
	}
	// The axis values, then the dimensions.
	power := priceTag(family("Snaga", []string{"12 W", "20 W"}, []string{"Ø 48 mm", "Ø 60 mm"}))
	if power.Rows[0].Label != "12 W · Ø 48 mm" {
		t.Errorf("power tag = %+v", power)
	}
	size := priceTag(family("Veličina", []string{"S", "M"}, []string{"L 95 mm", "L 200 mm"}))
	if size.Rows[1].Label != "M · L 200 mm" || size.Rows[1].Price != "390 RSD" {
		t.Errorf("size tag = %+v", size)
	}
}

func TestWarrantyDOCX(t *testing.T) {
	var buf bytes.Buffer
	err := WarrantyDOCX(&buf, Warranty{
		Number:    "2026-0012",
		OrderedAt: time.Date(2026, 2, 28, 23, 0, 0, 0, time.UTC), // 1 March in Belgrade
		Customer:  "Petar & Ana <stan 4>",
		Items: []WarrantyItem{
			{Name: "Magnetni spot 48V", SKU: "M48-SP-30", Quantity: 6},
			{Name: "Nadgradna magnetna šina 48V", Quantity: 2},
		},
		Seller: WarrantySeller{Company: "Firma doo", Address: "Ulica 1, Grad", Phone: "+381 00 000 0000", PIB: "100000001", MB: "20000002"},
	})
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var doc string
	for _, f := range z.File {
		if f.Name == "word/document.xml" {
			r, _ := f.Open()
			b, _ := io.ReadAll(r)
			doc = string(b)
		}
	}
	if err := xml.Unmarshal([]byte(doc), new(struct{})); err != nil {
		t.Fatalf("document.xml is not XML: %v", err)
	}
	for _, want := range []string{
		"GARANTNI LIST", "2026-0012", "01.03.2026.", "01.03.2028.", "Petar &amp; Ana &lt;stan 4&gt;",
		"PIB: 100000001", "MB: 20000002", "Magnetni spot 48V", "M48-SP-30", "6 kom.", "Nadgradna magnetna šina 48V", "Firma doo", "Zakonom o zaštiti potrošača",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("document lacks %q", want)
		}
	}
	if out := os.Getenv("WARRANTY_OUT"); out != "" {
		if err := os.WriteFile(out, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

package catalogpdf

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
)

func ptr[T any](v T) *T { return &v }

func sampleItems() []*entities.CatalogItem {
	family := "fam"
	member := func(id, power, dims string, price int64) *entities.CatalogItem {
		return &entities.CatalogItem{
			Product: &entities.Product{
				ID: id, Name: "Magnetni spot 48V", SKU: ptr("TL_MAG48_LIGHT_SPOT_" + strings.ReplaceAll(power, " ", "")),
				ShortDescription: "Usmereni spot sa Bridgelux izvorom.",
				Category:         entities.ProductCategoryLights, FamilyID: &family, VariantAxes: []string{"Snaga"},
				Details: []entities.ProductDetail{{Label: "Boja", Value: "crna"}, {Label: "Snaga", Value: power}, {Label: "Sistem", Value: "Magnetni 48 V"}, {Label: "Dimenzije", Value: dims}},
				Images:  []entities.ProductImage{{Path: "/uploads/spot.jpg"}},
			},
			Quote: &entities.PriceQuote{PriceAmount: price},
		}
	}
	m20, m12 := member("b", "20 W", "Ø 60 × L 145 mm", 539000), member("a", "12 W", "Ø 48 × L 118 mm", 429000)
	head := *m12
	head.Variants = []*entities.CatalogItem{m20, m12}
	rail := &entities.CatalogItem{Product: &entities.Product{
		ID: "r", Name: "Nadgradna magnetna šina 48V", Category: entities.ProductCategoryTracks, PriceOnRequest: true,
		Details: []entities.ProductDetail{{Label: "Dužina", Value: "1 m"}},
	}}
	return []*entities.CatalogItem{rail, &head}
}

func TestRender(t *testing.T) {
	var buf bytes.Buffer
	pages, err := Render(Catalog{
		Items:  sampleItems(),
		Images: func(string) ([]byte, error) { return asset("placeholder.jpg"), nil },
		Now:    time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC),
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-")) {
		t.Fatal("not a PDF")
	}
	// cover, intro, system ×2, control, 2 categories, on request, cases, example order, back cover
	if pages != 11 {
		t.Errorf("pages = %d, want 11", pages)
	}
	if out := os.Getenv("CATALOG_PDF_OUT"); out != "" {
		if err := os.WriteFile(out, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrintFamilyOrdersVariants(t *testing.T) {
	items := sampleItems()
	f := printFamily(items[1])
	// Dimenzije differs per member: printed in the row, not among the details.
	if len(f.rows) != 2 || f.rows[0].variant != "12 W · Ø 48 × L 118 mm" || f.rows[1].variant != "20 W · Ø 60 × L 145 mm" {
		t.Fatalf("rows = %+v", f.rows)
	}
	if slices.ContainsFunc(f.details, func(d printDetail) bool { return d.label == "Dimenzije" }) {
		t.Fatalf("details = %+v", f.details)
	}
	if f.details[0].label != "Sistem" || !slices.Equal(f.details[1].values, []string{"12 W", "20 W"}) || f.details[2].label != "Boja" {
		t.Fatalf("details = %+v", f.details)
	}
}

func TestAmounts(t *testing.T) {
	for bp, want := range map[int64]string{479000: "4.790,00", 15000: "150,00", 123456789: "1.234.567,89"} {
		if got := formatAmount(bp); got != want {
			t.Errorf("formatAmount(%d) = %q, want %q", bp, got, want)
		}
	}
	if got := netAmount(479000); got != 399167 {
		t.Errorf("netAmount = %d", got)
	}
	if got := editionMonth(time.Date(2026, 11, 30, 23, 30, 0, 0, time.UTC)); got != "decembar 2026" {
		t.Errorf("editionMonth in Belgrade = %q", got)
	}
}

// webFile reads a file of the Nuxt site (web/), relative to this package.
func webFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "web", path))
	if err != nil {
		t.Fatalf("read web/%s: %v", path, err)
	}
	return string(b)
}

// TestTextsInSync: assets/sr.json must equal the site's texts (copy it with
// `make catalog-texts` after changing web/i18n/locales/sr.json).
func TestTextsInSync(t *testing.T) {
	if webFile(t, "i18n/locales/sr.json") != string(srJSON) {
		t.Fatal("internal/pkg/catalogpdf/assets/sr.json differs from web/i18n/locales/sr.json; run `make catalog-texts`")
	}
}

func TestWebConstantsInSync(t *testing.T) {
	catalog := webFile(t, "app/config/catalog.js")
	quoted := regexp.MustCompile(`'([^']+)'`)
	list := func(name string) []string {
		m := regexp.MustCompile(`(?s)export const ` + name + ` = \[(.*?)\]`).FindStringSubmatch(catalog)
		if m == nil {
			t.Fatalf("%s not found in web/app/config/catalog.js", name)
		}
		var out []string
		for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
			out = append(out, q[1])
		}
		return out
	}
	if got := list("DETAIL_LABELS"); !slices.Equal(got, detailLabels) {
		t.Errorf("DETAIL_LABELS = %v, Go has %v", got, detailLabels)
	}
	var keys []string
	for _, c := range Categories {
		keys = append(keys, categoryKeys[c])
	}
	if got := list("CATEGORIES"); !slices.Equal(got, keys) {
		t.Errorf("CATEGORIES = %v, Go has %v", got, keys)
	}

	site := webFile(t, "app/config/site.js")
	c := SiteContacts
	for _, v := range []string{c.Company, c.Address, c.Email, c.Website, c.Phone, c.Instagram} {
		if !strings.Contains(site, "'"+v+"'") {
			t.Errorf("contact %q not in web/app/config/site.js", v)
		}
	}
}

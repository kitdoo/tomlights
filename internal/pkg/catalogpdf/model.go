package catalogpdf

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Categories are printed in the site's order (web/app/config/catalog.js
// CATEGORIES); TestWebConstantsInSync checks it.
var Categories = []entities.ProductCategory{
	entities.ProductCategoryLights,
	entities.ProductCategoryTracks,
	entities.ProductCategoryControl,
	entities.ProductCategoryOther,
	entities.ProductCategoryMore,
}

// categoryKeys are the i18n keys of Categories (katalog.categories.*).
var categoryKeys = map[entities.ProductCategory]string{
	entities.ProductCategoryLights:  "PRODUCT_CATEGORY_LIGHTS",
	entities.ProductCategoryTracks:  "PRODUCT_CATEGORY_TRACKS",
	entities.ProductCategoryControl: "PRODUCT_CATEGORY_CONTROL",
	entities.ProductCategoryMore:    "PRODUCT_CATEGORY_MORE",
	entities.ProductCategoryOther:   "PRODUCT_CATEGORY_OTHER",
}

// detailLabels is the order details are listed in (web/app/config/catalog.js
// DETAIL_LABELS); unknown labels go just before the last one, "Kućište".
var detailLabels = []string{
	"Sistem", "Veličina", "Snaga", "Napon", "Temperatura boje", "CRI", "Ugao snopa", "Jačina svetla", "Upravljanje",
	"Nagib", "Rotacija", "Pravac svetla", "Sijalica", "Dimenzije", "Dužina", "Provodnici", "Domet",
	"Boja", "Zaštita", "Kućište",
}

// Contacts are the business contacts on the back cover
// (web/app/config/site.js contacts).
type Contacts struct {
	Company, Address, Email, Website, Phone, Instagram string
}

// SiteContacts are the site's contacts; TestWebConstantsInSync checks them.
var SiteContacts = Contacts{
	Company:   "Tom Studio 021 doo",
	Address:   "Veselina Masleše 56, Novi Sad",
	Email:     "info@tom.archi",
	Website:   "lights.tom.archi",
	Phone:     "+381 65 563 2551",
	Instagram: "tomlights_rs",
}

// CompanyLegal is the company's registry data (APR), printed on documents
// such as the warranty card.
var CompanyLegal = struct{ PIB, MB string }{
	PIB: "115473922",
	MB:  "22163132",
}

// vatPercent is the Serbian VAT; admin prices include it.
const vatPercent = 20

// Catalog is what the PDF prints.
type Catalog struct {
	// Items are the published families (catalog.Service List), any order.
	Items []*entities.CatalogItem
	// Images loads a product image by its public path ("/uploads/x.jpg");
	// nil or an error prints the placeholder.
	Images func(path string) ([]byte, error)
	// Now dates the edition (Belgrade time).
	Now time.Time
}

// family is one printed product family.
type family struct {
	name, description string
	image             string
	details           []printDetail
	rows              []priceRow
	hasVariants       bool
}

type printDetail struct {
	label  string
	value  string
	values []string // several values of a variant axis
}

type priceRow struct {
	sku, variant string
	gross        int64 // basis points, VAT included; 0 = on request
}

func detailValue(p *entities.Product, label string) string {
	for _, d := range p.Details {
		if d.Label == label {
			return d.Value
		}
	}
	return ""
}

var leadingNumber = regexp.MustCompile(`^\d+(?:[.,]\d+)?`)

// sortValues orders "6 W", "12 W" ... by number when every value starts with one.
func sortValues(values []string) []string {
	nums := make(map[string]float64, len(values))
	for _, v := range values {
		m := leadingNumber.FindString(v)
		if m == "" {
			return values
		}
		nums[v], _ = strconv.ParseFloat(strings.Replace(m, ",", ".", 1), 64) //nolint:errcheck // matched a number
	}
	out := slices.Clone(values)
	slices.SortStableFunc(out, func(a, b string) int { return cmp.Compare(nums[a], nums[b]) })
	return out
}

func detailRank(label string) float64 {
	if i := slices.Index(detailLabels, label); i >= 0 {
		return float64(i)
	}
	return float64(len(detailLabels)) - 1.5
}

// printFamily turns a catalog item into a printed family: head details in
// the standard order with each variant axis showing all its values, and the
// members ordered by their axis values (web usePrintCatalog printFamily).
func printFamily(item *entities.CatalogItem) family {
	head := item.Product
	members := item.Variants
	if len(members) == 0 {
		members = []*entities.CatalogItem{item}
	}
	axes := head.VariantAxes
	axisValues := map[string][]string{}
	for _, a := range axes {
		var vals []string
		for _, m := range members {
			if v := detailValue(m.Product, a); v != "" && !slices.Contains(vals, v) {
				vals = append(vals, v)
			}
		}
		axisValues[a] = sortValues(vals)
	}

	details := slices.Clone(head.Details)
	slices.SortStableFunc(details, func(a, b entities.ProductDetail) int { return cmp.Compare(detailRank(a.Label), detailRank(b.Label)) })
	f := family{name: head.Name, description: head.ShortDescription}
	if len(head.Images) > 0 {
		f.image = head.Images[0].Path
	}
	// Characteristics that differ between members but are not an axis
	// (Dimenzije when Snaga changes): printed per row, after the variant.
	var varying []string
	for _, d := range details {
		if slices.Contains(axes, d.Label) {
			continue
		}
		for _, m := range members {
			if detailValue(m.Product, d.Label) != d.Value {
				varying = append(varying, d.Label)
				break
			}
		}
	}
	for _, d := range details {
		if slices.Contains(varying, d.Label) {
			continue
		}
		if vals := axisValues[d.Label]; len(vals) > 1 {
			f.details = append(f.details, printDetail{label: d.Label, values: vals})
		} else {
			f.details = append(f.details, printDetail{label: d.Label, value: d.Value})
		}
	}

	ordered := slices.Clone(members)
	rank := func(m *entities.CatalogItem) []int {
		r := make([]int, len(axes))
		for i, a := range axes {
			r[i] = slices.Index(axisValues[a], detailValue(m.Product, a))
		}
		return r
	}
	slices.SortStableFunc(ordered, func(a, b *entities.CatalogItem) int { return slices.Compare(rank(a), rank(b)) })
	for _, m := range ordered {
		var labels []string
		for _, a := range axes {
			if v := detailValue(m.Product, a); v != "" {
				labels = append(labels, v)
			}
		}
		variant := strings.Join(labels, ", ")
		for _, label := range varying {
			if v := detailValue(m.Product, label); v != "" {
				variant += " · " + v
			}
		}
		row := priceRow{variant: variant}
		if m.Product.SKU != nil {
			row.sku = *m.Product.SKU
		}
		// The catalog prints the regular price, also while a discount runs.
		if !m.Product.PriceOnRequest && m.Quote != nil {
			row.gross = m.Quote.PriceAmount
			if m.Quote.OldPriceAmount != nil {
				row.gross = *m.Quote.OldPriceAmount
			}
		}
		if row.variant != "" {
			f.hasVariants = true
		}
		f.rows = append(f.rows, row)
	}
	return f
}

// group is one printed category.
type group struct {
	key      string
	families []family
}

// groups sorts the items into the printed categories, keeping their order
// (the catalog's: featured first, then by sort position).
func groups(items []*entities.CatalogItem) []group {
	var out []group
	for _, c := range Categories {
		g := group{key: categoryKeys[c]}
		for _, it := range items {
			if it.Product.Category == c {
				g.families = append(g.families, printFamily(it))
			}
		}
		if len(g.families) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// formatAmount prints basis points as "4.790,00" (sr-Latn).
func formatAmount(bp int64) string {
	whole, frac := bp/100, bp%100
	s := strconv.FormatInt(whole, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return fmt.Sprintf("%s,%02d", b.String(), frac)
}

// netAmount is the price without VAT, rounded to whole basis points.
func netAmount(gross int64) int64 {
	return (gross*100 + (100+vatPercent)/2) / (100 + vatPercent)
}

var months = []string{"januar", "februar", "mart", "april", "maj", "jun", "jul", "avgust", "septembar", "oktobar", "novembar", "decembar"}

// belgrade is the shop's time zone; editions and dates follow it.
var belgrade = func() *time.Location {
	if loc, err := time.LoadLocation("Europe/Belgrade"); err == nil {
		return loc
	}
	return time.FixedZone("CET", 3600)
}()

// editionMonth is "novembar 2026".
func editionMonth(t time.Time) string {
	t = t.In(belgrade)
	return fmt.Sprintf("%s %d", months[t.Month()-1], t.Year())
}

// editionDay is "20.11.2026.".
func editionDay(t time.Time) string {
	return t.In(belgrade).Format("02.01.2006.")
}

// EditionStamp is "2026-11", the edition in file names.
func EditionStamp(t time.Time) string {
	return t.In(belgrade).Format("2006-01")
}

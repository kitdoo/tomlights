package entities

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/altessa-s/go-atlas/domain/converter"

	"github.com/kitdoo/tomlights/internal/pkg/sku"
)

// ProductCategory is int32-aligned with tomlights.types.product.ProductCategory.
type ProductCategory int32

const (
	ProductCategoryUnspecified ProductCategory = iota
	ProductCategoryLights
	ProductCategoryTracks
	ProductCategoryControl
	ProductCategoryOther
	ProductCategoryMore
)

// ProductSystem is the track system a product fits; int32-aligned with
// tomlights.types.product.ProductSystem.
type ProductSystem int32

const (
	ProductSystemUnspecified ProductSystem = iota
	// ProductSystemNone: not part of a track system (downlights).
	ProductSystemNone
	// ProductSystemMag48 is the main magnetic 48 V system, 20 mm track.
	ProductSystemMag48
	// ProductSystemMag220 is the smart 95–260 V system, 25 mm track.
	ProductSystemMag220
)

// Code is the system's SKU part; "" for an unknown value.
func (s ProductSystem) Code() string {
	switch s {
	case ProductSystemNone:
		return "NS"
	case ProductSystemMag48:
		return "MAG48"
	case ProductSystemMag220:
		return "MAG220"
	default:
		return ""
	}
}

// ProductType is int32-aligned with tomlights.types.product.ProductType.
type ProductType int32

const (
	ProductTypeUnspecified ProductType = iota
	ProductTypeTrack
	ProductTypeLightSpot
	ProductTypeLightLinear
	ProductTypeLightGrid
	ProductTypeLightPendant
	ProductTypeLightDown
	ProductTypeConnector
	ProductTypePower
	ProductTypeControl
	ProductTypeAccessory
)

var productTypeCodes = map[ProductType]string{
	ProductTypeTrack:        "TRACK",
	ProductTypeLightSpot:    "LIGHT_SPOT",
	ProductTypeLightLinear:  "LIGHT_LINEAR",
	ProductTypeLightGrid:    "LIGHT_GRID",
	ProductTypeLightPendant: "LIGHT_PENDANT",
	ProductTypeLightDown:    "LIGHT_DOWN",
	ProductTypeConnector:    "CONNECTOR",
	ProductTypePower:        "POWER",
	ProductTypeControl:      "CONTROL",
	ProductTypeAccessory:    "ACCESSORY",
}

// Code is the type's SKU part; "" for an unknown value.
func (t ProductType) Code() string { return productTypeCodes[t] }

// ProductImage is one image in display order; the first one is the main image.
type ProductImage struct {
	Path string `normalize:"trim"`
	Alt  string `normalize:"trim"`
}

// ProductDetail is one "label: value" line shown on the product card.
type ProductDetail struct {
	Label string `normalize:"trim"`
	Value string `normalize:"trim"`
}

// Product is a catalog item. It carries no price — see PriceRecord.
type Product struct {
	ID   string
	Slug string
	// SKU is generated on Create from System, Type, Model and the details
	// and never changes; a deleted product's SKU gets the deletion time
	// appended. Unique among active rows; nil only on rows from before SKUs.
	SKU              *string
	Name             string
	ShortDescription string
	Category         ProductCategory
	// System, Type and Model identify the product in its SKU; set on
	// Create (a variant adopts its family's) and fixed afterwards.
	System         ProductSystem
	Type           ProductType
	Model          string // optional upper-case A–Z/0–9 code, e.g. "FOLD"
	Images         []ProductImage
	Details        []ProductDetail
	PriceOnRequest bool
	Published      bool
	SortPosition   int32
	// Featured marks a product already ordered for a realized project: the
	// catalog lists it first. A family field, the same on every member.
	Featured bool
	// FamilyID links variants of one item; nil = standalone product.
	FamilyID *string
	// VariantAxes are the detail labels that vary across the family, the
	// same on every member.
	VariantAxes []string
	// FamilyHead is derived by the product service: the one member the
	// catalog lists for the family. Always true for standalone products.
	FamilyHead bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time // nil = active
	Etag       string     // OCC token; rolled on every write
}

// InFamily reports whether the product is a variant in a family.
func (p *Product) InFamily() bool { return p.FamilyID != nil && *p.FamilyID != "" }

// VariantValues returns the product's detail values for its variant axes,
// in axis order; an axis without a matching detail is skipped.
func (p *Product) VariantValues() []string {
	if !p.InFamily() {
		return nil
	}
	values := make([]string, 0, len(p.VariantAxes))
	for _, axis := range p.VariantAxes {
		for _, d := range p.Details {
			if d.Label == axis && d.Value != "" {
				values = append(values, d.Value)
				break
			}
		}
	}
	return values
}

// SKUBase is the product's SKU before any collision suffix, built from its
// system, type, model, details and variant axes (see package sku).
func (p *Product) SKUBase() string {
	details := make([]sku.Detail, len(p.Details))
	for i, d := range p.Details {
		details[i] = sku.Detail{Label: d.Label, Value: d.Value}
	}
	return sku.Base(sku.Input{
		System:  p.System.Code(),
		Type:    p.Type.Code(),
		Model:   p.Model,
		Details: details,
		Axes:    p.VariantAxes,
	})
}

// DisplayName is the name with variant values, e.g. "Spot S · 20 W · crna".
func (p *Product) DisplayName() string {
	values := p.VariantValues()
	if len(values) == 0 {
		return p.Name
	}
	return p.Name + " · " + strings.Join(values, " · ")
}

// ProductNew creates a Product with a fresh ID, timestamps, and etag.
func ProductNew(init ...func(*Product)) *Product {
	p := &Product{ID: uuid.NewString(), Images: []ProductImage{}, Details: []ProductDetail{}}
	if len(init) > 0 {
		init[0](p)
	}
	p.UpdateTimestamps()
	p.UpdateEtag()
	return p
}

func (p *Product) UpdateTimestamps() {
	now := time.Now().UTC()
	p.UpdatedAt = now
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
}

func (p *Product) UpdateEtag() { p.Etag = uuid.NewString() }

func (p *Product) BeforeUpdate() {
	p.UpdateTimestamps()
	p.UpdateEtag()
}

// ProductCreate is the Create input. An empty Slug is derived from Name by
// the service; the SKU is always generated.
type ProductCreate struct {
	Name             string `normalize:"trim"`
	Slug             string `normalize:"trim,lowercase"`
	ShortDescription string `normalize:"trim"`
	Category         ProductCategory
	System           ProductSystem
	Type             ProductType
	Model            string `normalize:"trim,uppercase"`
	Images           []ProductImage
	Details          []ProductDetail
	PriceOnRequest   bool
	Published        bool
	SortPosition     int32
	Featured         bool
	FamilyID         *string `normalize:"trim,nil_on_empty"`
	VariantAxes      []string
}

func (c *ProductCreate) Merge(dst *Product) *Product {
	if c == nil || dst == nil {
		return dst
	}
	converter.Convert(c, dst, converter.WithIgnoreNilValues())
	return dst
}

// ProductUpdate is the Update input. Nil fields mean "leave unchanged".
// Images/Details/VariantAxes are full replacements applied when non-nil; an
// empty FamilyID takes the product out of its family (and clears its axes).
// SKU, System, Type and Model are fixed at creation.
type ProductUpdate struct {
	ID               string  `normalize:"trim"`
	Name             *string `normalize:"trim,nil_on_empty"`
	Slug             *string `normalize:"trim,lowercase,nil_on_empty"`
	ShortDescription *string `normalize:"trim"`
	Category         *ProductCategory
	Images           []ProductImage
	Details          []ProductDetail
	PriceOnRequest   *bool
	Published        *bool
	SortPosition     *int32
	Featured         *bool
	FamilyID         *string `normalize:"trim"`
	VariantAxes      []string
	Etag             *string `normalize:"trim,nil_on_empty"` // client OCC precondition
}

func (u *ProductUpdate) Merge(dst *Product) *Product {
	if u == nil || dst == nil {
		return dst
	}
	converter.Convert(u, dst, converter.WithIgnoreNilValues())
	if u.FamilyID != nil && *u.FamilyID == "" {
		dst.FamilyID = nil
		dst.VariantAxes = []string{}
	}
	return dst
}

// ProductSoftDelete is the storage input for a product soft delete.
type ProductSoftDelete struct {
	SoftDelete
	// NewSKU replaces the SKU when set (the deletion time appended).
	NewSKU *string
}

// ProductDelete is the Delete input.
type ProductDelete struct {
	ID   string  `normalize:"trim"`
	Etag *string `normalize:"trim,nil_on_empty"`
}

// ProductsListSortField is int32-aligned with ProductsListRequest.Sort.Field.
type ProductsListSortField int32

const (
	// ProductsListSortFieldSortPosition is the catalog order: featured
	// products first, then SortPosition, then creation (oldest first).
	ProductsListSortFieldSortPosition ProductsListSortField = iota
	ProductsListSortFieldCreatedAt
	ProductsListSortFieldName
)

type ProductsListSort struct {
	Field     ProductsListSortField
	Direction SortDirection
}

// ProductsList is the single List input.
type ProductsList struct {
	Categories        []ProductCategory
	Published         *bool
	SearchQuery       *string `normalize:"trim,nil_on_empty"`
	CreatedAt         *PeriodFilter
	FamilyIDs         []string
	SKUs              []string // exact SKUs (inquiry emails)
	FamilyHeadsOnly   bool     // one row per family plus standalone products
	Sort              ProductsListSort
	Pagination        ListPagination
	IncludeTotalCount bool
}

package entities

// CatalogItem is a published product with its price quote; Quote is nil when
// the product has no price or is price-on-request.
type CatalogItem struct {
	Product *Product
	Quote   *PriceQuote
	// Variants lists every published family member (this item included) by
	// sort position, each with its own quote. Empty for standalone products.
	Variants []*CatalogItem
}

// CatalogList is the single List input for the public catalog.
type CatalogList struct {
	Categories        []ProductCategory
	Pagination        ListPagination
	IncludeTotalCount bool
}

package catalog

// Ref is a lookup value (platform, region) as the API exposes it.
type Ref struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// ProductSummary is one card in the store listing.
type ProductSummary struct {
	Slug             string  `json:"slug"`
	Name             string  `json:"name"`
	ImageURL         *string `json:"image_url"`
	Platform         Ref     `json:"platform"`
	Region           Ref     `json:"region"`
	Kind             string  `json:"kind"`
	ReleaseDate      *string `json:"release_date"` // YYYY-MM-DD, null for cards/subscriptions
	RetailPriceCents int64   `json:"retail_price_cents"`
	LowestPriceCents *int64  `json:"lowest_price_cents"` // cheapest in-stock offer; null when out of stock
	DiscountPercent  *int    `json:"discount_percent"`   // vs retail; null when out of stock
	OfferCount       int     `json:"offer_count"`        // offers that have stock
	InStock          bool    `json:"in_stock"`
}

// ProductPage is the paginated listing response.
type ProductPage struct {
	Items      []ProductSummary `json:"items"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalPages int              `json:"total_pages"`
}

// Seller is the public part of a seller shown next to an offer.
type Seller struct {
	Name   string  `json:"name"`
	Rating float64 `json:"rating"`
}

// Offer is one seller's listing on the product page.
type Offer struct {
	ID         int64  `json:"id"`
	Seller     Seller `json:"seller"`
	PriceCents int64  `json:"price_cents"`
	Stock      int    `json:"stock"` // available keys
	InStock    bool   `json:"in_stock"`
}

// ProductDetail is the product page: the summary fields plus description, all offers and the
// other platform/region editions of the same title.
type ProductDetail struct {
	ProductSummary
	Description string    `json:"description"`
	Offers      []Offer   `json:"offers"`   // cheapest in-stock first, out-of-stock last
	Editions    []Edition `json:"editions"` // all editions incl. this one; empty if none known
}

// Edition is one platform/region variant of a title, for the product page's edition switcher.
type Edition struct {
	Slug             string `json:"slug"`
	Platform         Ref    `json:"platform"`
	Region           Ref    `json:"region"`
	LowestPriceCents *int64 `json:"lowest_price_cents"`
	InStock          bool   `json:"in_stock"`
}

// Facet is one option in the filter panel with the number of products that have it.
type Facet struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// PriceRange spans the lowest in-stock prices across the catalog.
type PriceRange struct {
	MinCents *int64 `json:"min_cents"`
	MaxCents *int64 `json:"max_cents"`
}

// Filters feeds the store's filter panel.
type Filters struct {
	Platforms  []Facet    `json:"platforms"`
	Regions    []Facet    `json:"regions"`
	Kinds      []Facet    `json:"kinds"`
	PriceRange PriceRange `json:"price_range"`
}

// Product kinds, in display order. Slugs match the products.kind CHECK constraint.
var kinds = []Ref{
	{"game", "Games"},
	{"dlc", "DLC"},
	{"gift_card", "Gift cards"},
	{"subscription", "Subscriptions"},
}

// discountPercent rounds 100 * (retail - price) / retail half-up using integer math,
// and never goes below 0 (some offers are above retail). The listing SQL uses the
// identical expression, so the card and the product page always show the same number.
func discountPercent(priceCents, retailCents int64) int {
	return int(max(0, (200*(retailCents-priceCents)+retailCents)/(2*retailCents)))
}

// Suggestion is one row of the header search dropdown: just enough to recognise the product.
type Suggestion struct {
	Slug             string  `json:"slug"`
	Name             string  `json:"name"`
	ImageURL         *string `json:"image_url"`
	Platform         Ref     `json:"platform"`
	LowestPriceCents *int64  `json:"lowest_price_cents"` // null when out of stock
}

// Suggestions is GET /api/search/suggest: the best matches plus how many there are in total
// (for "See all N results"). Query is the normalised search text the items were found for.
type Suggestions struct {
	Query string       `json:"query"`
	Items []Suggestion `json:"items"`
	Total int          `json:"total"`
}

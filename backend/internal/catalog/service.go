package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Autornas/Eneba/backend/internal/httpx"
)

const (
	DefaultPageSize = 24
	MaxPageSize     = 48
	MinQueryLen     = 2
	MaxQueryLen     = 100
)

// ListQuery is the listing request after type parsing (strings split, numbers parsed)
// but before validation. Zero values mean "not given".
type ListQuery struct {
	Platforms, Regions, Kinds []string
	MinPrice, MaxPrice        *int64
	Query                     string
	Sort                      string
	Page, PageSize            *int
}

// Service validates requests and applies defaults, then calls the store.
type Service struct{ store *Store }

func NewService(store *Store) *Service { return &Service{store: store} }

// List validates the query and returns one page of products.
func (s *Service) List(ctx context.Context, in ListQuery) (ProductPage, error) {
	p, err := s.validate(ctx, in)
	if err != nil {
		return ProductPage{}, err
	}
	items, total, err := s.store.ListProducts(ctx, p)
	if err != nil {
		return ProductPage{}, err
	}
	return ProductPage{
		Items:      items,
		Total:      total,
		Page:       p.Page,
		PageSize:   p.PageSize,
		TotalPages: (total + p.PageSize - 1) / p.PageSize,
	}, nil
}

func (s *Service) validate(ctx context.Context, in ListQuery) (ListParams, error) {
	p := ListParams{Page: 1, PageSize: DefaultPageSize}

	if in.Page != nil {
		if *in.Page < 1 {
			return p, httpx.BadRequest("page must be >= 1, got %d", *in.Page)
		}
		p.Page = *in.Page
	}
	if in.PageSize != nil {
		if *in.PageSize < 1 || *in.PageSize > MaxPageSize {
			return p, httpx.BadRequest("page_size must be between 1 and %d, got %d", MaxPageSize, *in.PageSize)
		}
		p.PageSize = *in.PageSize
	}

	for _, v := range []struct {
		name string
		val  *int64
	}{{"min_price", in.MinPrice}, {"max_price", in.MaxPrice}} {
		if v.val != nil && *v.val < 0 {
			return p, httpx.BadRequest("%s must be >= 0 (in cents), got %d", v.name, *v.val)
		}
	}
	if in.MinPrice != nil && in.MaxPrice != nil && *in.MinPrice > *in.MaxPrice {
		return p, httpx.BadRequest("min_price (%d) must not be greater than max_price (%d)", *in.MinPrice, *in.MaxPrice)
	}
	p.MinPrice, p.MaxPrice = in.MinPrice, in.MaxPrice

	p.Query = strings.Join(strings.Fields(in.Query), " ") // trim + collapse whitespace
	if p.Query != "" {
		if n := utf8.RuneCountInString(p.Query); n < MinQueryLen || n > MaxQueryLen {
			return p, httpx.BadRequest("q must be %d-%d characters, got %d", MinQueryLen, MaxQueryLen, n)
		}
	}

	switch {
	case in.Sort == "" && p.Query != "":
		p.Sort = "relevance"
	case in.Sort == "" || (in.Sort == "relevance" && p.Query == ""):
		p.Sort = "newest" // relevance needs a search term; fall back instead of failing
	default:
		if _, ok := sortSQL[in.Sort]; !ok {
			return p, httpx.BadRequest("unknown sort %q (allowed: %s)", in.Sort, strings.Join(sortKeys(), ", "))
		}
		p.Sort = in.Sort
	}

	var err error
	if p.Platforms, err = s.checkSlugs(ctx, "platform", "platforms", in.Platforms); err != nil {
		return p, err
	}
	if p.Regions, err = s.checkSlugs(ctx, "region", "regions", in.Regions); err != nil {
		return p, err
	}
	for _, k := range in.Kinds {
		if !slices.ContainsFunc(kinds, func(r Ref) bool { return r.Slug == k }) {
			return p, httpx.BadRequest("unknown kind %q (allowed: %s)", k, strings.Join(kindSlugs(), ", "))
		}
	}
	p.Kinds = in.Kinds
	return p, nil
}

// checkSlugs rejects filter values that don't exist, instead of silently returning nothing.
func (s *Service) checkSlugs(ctx context.Context, param, table string, given []string) ([]string, error) {
	if len(given) == 0 {
		return nil, nil
	}
	valid, err := s.store.Slugs(ctx, table)
	if err != nil {
		return nil, err
	}
	for _, g := range given {
		if !slices.Contains(valid, g) {
			return nil, httpx.BadRequest("unknown %s %q (allowed: %s)", param, g, strings.Join(valid, ", "))
		}
	}
	return given, nil
}

// MaxCards caps one Cards call: homepage rows show a dozen products, not the whole catalog.
const MaxCards = 48

// Cards returns the listing cards of the given products, in the order the slugs were given.
// Unknown slugs are skipped, not an error: homepage blocks store product slugs without a
// foreign key (they live in other modules), so a removed product simply drops out of a row.
//
// This is the catalog's contract with the homepage blocks: they ask the catalog for cards
// instead of reading products/offers/keys themselves. In a split deployment the same call
// becomes an HTTP request to the catalog service.
func (s *Service) Cards(ctx context.Context, slugs []string) ([]ProductSummary, error) {
	slugs = slices.Compact(slices.Clone(slugs)) // only removes adjacent repeats; map below handles the rest
	if len(slugs) == 0 {
		return []ProductSummary{}, nil
	}
	if len(slugs) > MaxCards {
		slugs = slugs[:MaxCards]
	}
	items, _, err := s.store.ListProducts(ctx, ListParams{Slugs: slugs, Sort: "name", Page: 1, PageSize: len(slugs)})
	if err != nil {
		return nil, fmt.Errorf("product cards: %w", err)
	}
	bySlug := make(map[string]ProductSummary, len(items))
	for _, it := range items {
		bySlug[it.Slug] = it
	}
	out := make([]ProductSummary, 0, len(items))
	for _, slug := range slugs {
		if it, ok := bySlug[slug]; ok {
			out = append(out, it)
			delete(bySlug, slug) // a repeated slug appears once
		}
	}
	return out, nil
}

// Filters returns the data for the filter panel.
func (s *Service) Filters(ctx context.Context) (Filters, error) { return s.store.Filters(ctx) }

// Product returns the product page, or a 404 error for an unknown slug.
func (s *Service) Product(ctx context.Context, slug string) (ProductDetail, error) {
	d, err := s.store.Product(ctx, slug)
	if errors.Is(err, ErrProductNotFound) {
		return d, httpx.NotFound("product %q not found", slug)
	}
	return d, err
}

func sortKeys() []string {
	keys := make([]string, 0, len(sortSQL))
	for k := range sortSQL {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func kindSlugs() []string {
	out := make([]string, len(kinds))
	for i, k := range kinds {
		out[i] = k.Slug
	}
	return out
}

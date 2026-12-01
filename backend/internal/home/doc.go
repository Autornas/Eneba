// Package home is the homepage: a layout plus independent blocks.
//
// Every block is its own package with its own Postgres schema, its own endpoint and its own
// seed data. A block never queries another block's tables (or the catalog's / orders' tables):
// product data comes through the catalog's Cards contract, sales through the orders module's
// FulfilmentListener. home_test.go enforces this.
//
//	layout       GET /api/home              which blocks, in which order   schema layout
//	banners      GET /api/home/banners      hero + side banners             schema banners
//	shortcuts    GET /api/home/shortcuts    platform/category icon row      schema shortcuts
//	deals        GET /api/home/deals        curated deals with an end time  schema deals
//	bestsellers  GET /api/home/bestsellers  ranked by units sold            schema bestsellers
//	giftcards    GET /api/home/gift-cards   gift card tiles                 schema giftcards
//
// The packages share one binary and one database today (a modular monolith: the free tier
// runs one service). docs/architecture.md "Homepage blocks" explains how each one becomes its own service.
package home

import "time"

// CacheFor is how long browsers may reuse a homepage response. Every homepage endpoint
// returns the same JSON to every visitor, and stock/prices shown here are re-checked at
// checkout, so a minute-old answer is harmless (docs/architecture.md "Homepage blocks: caching").
const CacheFor = 60 * time.Second

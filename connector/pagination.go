package connector

import "context"

// PageInput uses a positive requested limit and an opaque continuation cursor.
// The first request omits the cursor. Pass NextCursor back unchanged and keep
// the same limit. For zone inventories without native pagination, a connector
// may return one complete page exceeding the requested limit.
type PageInput struct {
	Limit  int
	Cursor string `json:",omitempty"`
}

// Page has no continuation when NextCursor is empty.
type Page[T any] struct {
	Items      []T
	NextCursor string `json:",omitempty"`
}

type PaginationCapabilities struct {
	// Zones indicates support for bounded zone pages with a continuation.
	Zones   bool
	RRsets  bool
	Records bool
}

type PaginatedReadOperations interface {
	ListRRsetsPage(ctx context.Context, zoneID string, input PageInput) (Page[RRset], error)
	ListRecordsPage(ctx context.Context, zoneID string, input PageInput) (Page[IndividualRecord], error)
}

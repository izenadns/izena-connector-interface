package connector

import "context"

// InventoryReader is optional. Its reads are for counting only. They must
// preserve the stored and published values of the ordinary reads, but may
// omit editing capabilities. A catalog may defer signing to the zone read.
// Successful reads must use explicit empty slices for empty catalogs and
// for the zone's stored record collection (RRsets or individual records).
type InventoryReader interface {
	ListInventoryPage(context.Context, PageInput) (InventoryPage, error)
	// GetZoneInventory returns all stored records of an individual-record
	// zone. On failure it may still return the observed signing status.
	GetZoneInventory(context.Context, string) (Zone, []IndividualRecord, error)
}

// InventoryPage identifies the record model even for an empty catalog.
// The model must remain the same for the full traversal.
type InventoryPage struct {
	RecordModel RecordModel
	Page[ZoneMetadata]
}

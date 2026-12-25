package connector

import "context"

// InventoryReader supplies the directory and census without editing rights.
// The catalog must cover the ordinary list and preserve each zone's ID,
// name, kind, available serial and transfer facts. Set DNSSECDeferred if
// signing requires enrichment. GetZoneInventory preserves the stored and
// published values of ordinary reads but may omit editing capabilities.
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

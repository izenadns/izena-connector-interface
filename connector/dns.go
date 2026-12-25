package connector

import "context"

// ZoneReader reads live DNS state from the provider. All zone IDs are opaque.
// ListZonesPage and GetZoneMetadata report signing configuration for zones that
// support DNSSEC inspection. Mark a failed status read as unavailable. Both
// operations return metadata without the zone's record inventory.
type ZoneReader interface {
	ListZonesPage(context.Context, PageInput) (Page[ZoneMetadata], error)
	// GetZoneMetadata returns ErrUnsupported for an existing zone kind outside the connector's inventory.
	GetZoneMetadata(context.Context, string) (ZoneMetadata, error)
	GetZone(context.Context, string) (Zone, error)
	GetRRset(context.Context, string, string, string) (RRset, error)
}

// ZoneMutator supports the DNS workflows Izena currently exposes. A connector
// returns an Error with ErrUnsupported for an operation it cannot perform.
type ZoneMutator interface {
	ZoneReader
	DNSSECOperations
	ZoneActions

	// CreateZone must never replace an existing zone. For a transfer
	// secondary, verify the returned role and the entire normalized source
	// set. A missing or mismatched result after creation is ErrMalformed.
	CreateZone(context.Context, ZoneCreateInput) (Zone, error)
	// UpdateZone reports whether an upstream mutation was attempted, even on failure.
	UpdateZone(context.Context, string, ZoneUpdateInput) (ZoneUpdateResult, error)
	DeleteZone(context.Context, string) error

	ReplaceRRset(context.Context, string, RRsetReplaceInput) error
	DeleteRRset(context.Context, string, string, string) error
}

type ZoneActions interface {
	RectifyZone(context.Context, string) error
	NotifyZone(context.Context, string) error
	AxfrZone(context.Context, string) error
}

// ZoneCacheInvalidator is optional. InvalidateZoneCache must be safe to repeat
// on each member of the writing registration. The absolute apex comes from a
// live result supplied by this connector, never a record owner or opaque ID.
type ZoneCacheInvalidator interface {
	InvalidateZoneCache(ctx context.Context, apex string) error
}

const (
	RolePrimary   = "primary"
	RoleSecondary = "secondary"
)

// Transfer describes the same zone in list, inventory and exact reads. The
// native Kind and operation capabilities are independent. Omit unsupported
// facts. A known secondary remains read-only even with missing sources.
type Transfer struct {
	Role string
	// Sources is the complete, sorted, distinct set of literal IP:port
	// references observed by a receiver. Omit the set if any item is unknown.
	// These are matching data only and must never be dialed.
	Sources []string `json:",omitempty"`
	// Class and View must both be established to correlate a validated Name.
	Class string
	View  string
	// Unique guarantees one zone per canonical name in this inventory,
	// class and view, including zones hidden by authorization.
	Unique bool `json:",omitempty"`
}

type ZoneMetadata struct {
	Transfer *Transfer `json:",omitempty"`
	// CacheApex authorizes a purge after deletion or an attempted kind change.
	CacheApex         string `json:",omitempty"`
	ID                string
	Name              string
	Kind              string
	Serial            *int64
	DNSSEC            *bool
	DNSSECUnavailable bool `json:",omitempty"`
	// DNSSECDeferred is set only by ListInventoryPage when a zone supports
	// inspection but requires a separate status read. An attempted read
	// that failed sets DNSSECUnavailable instead. Only explicit false means
	// the zone is unsigned.
	DNSSECDeferred bool `json:",omitempty"`
	// DeleteZone reports the current deletion capability in GetZoneMetadata.
	DeleteZone bool
	// MutationCapabilitiesUnavailable reports that a capability read failed.
	// A missing permission to mutate cannot be inferred from this result.
	MutationCapabilitiesUnavailable bool `json:",omitempty"`
	// Actions lists the operations supported for this zone without reading its records.
	Actions []ZoneAction
}

type Zone struct {
	Transfer *Transfer `json:",omitempty"`
	// CacheApex authorizes a purge after creation, a kind change or an
	// RRset change validated using this zone. Empty skips maintenance.
	CacheApex string `json:",omitempty"`
	ID        string
	Name      string
	Kind      string
	Serial    *int64
	RRsets    []RRset
	// DNSSEC reports signing configuration. DNSSECUnavailable distinguishes a failed status read from unavailable capability.
	DNSSEC            *bool
	DNSSECUnavailable bool `json:",omitempty"`
	Capabilities      *ZoneCapabilities
	// DNSSECDetails is the status and public key metadata read with the zone.
	DNSSECDetails *DNSSEC `json:",omitempty"`
	// PublishedRRsets contains provider-reported read-only values outside the stored inventory.
	PublishedRRsets []PublishedRRset `json:",omitempty"`
	// RecordInventoryIncomplete indicates that some expected record data could not be read.
	RecordInventoryIncomplete bool `json:",omitempty"`
}

type ZoneCreateInput struct {
	Name     string
	Kind     string
	Settings map[string][]string
}

type ZoneUpdateInput struct {
	Kind string
}

type ZoneUpdateResult struct {
	Attempted bool
	Previous  *ZoneMetadata
}

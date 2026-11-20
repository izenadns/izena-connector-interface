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

type ZoneMetadata struct {
	ID                string
	Name              string
	Kind              string
	Serial            *int64
	DNSSEC            *bool
	DNSSECUnavailable bool `json:",omitempty"`
	// DeleteZone reports the current deletion capability in GetZoneMetadata.
	DeleteZone bool
	// MutationCapabilitiesUnavailable reports that a capability read failed.
	// A missing permission to mutate cannot be inferred from this result.
	MutationCapabilitiesUnavailable bool `json:",omitempty"`
	// Actions lists the operations supported for this zone without reading its records.
	Actions []ZoneAction
}

type Zone struct {
	ID     string
	Name   string
	Kind   string
	Serial *int64
	RRsets []RRset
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

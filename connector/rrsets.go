package connector

import (
	"context"
	"time"
)

// RRsetIDOperations addresses provider-specific RRsets with opaque zone-scoped
// identifiers, including RRsets that share an owner name and type.
type RRsetIDOperations interface {
	GetRRsetByID(ctx context.Context, zoneID, rrsetID string) (RRset, error)
	ReplaceRRsetByID(ctx context.Context, zoneID, rrsetID string, input RRsetReplaceInput) error
	DeleteRRsetByID(ctx context.Context, zoneID, rrsetID string) error
}

// PublishedRRset contains read-only public values supplied by the connector.
// TTL is nil when the provider does not report it.
type PublishedRRset struct {
	Name string
	Type string
	TTL  *int64 `json:",omitempty"`
	// Records uses the same RDATA presentation format as Record.Content.
	Records []string
}

type RRset struct {
	// ZoneName is the optional validated cache apex from an exact RRset
	// read. Exclude it from record content, versions and mutation inputs.
	ZoneName string `json:",omitempty"`
	// ID is opaque and scoped to this zone. It is empty for name-and-type RRsets.
	ID       string `json:",omitempty"`
	Name     string
	Type     string
	TTL      int64
	Records  []Record
	Comments []Comment
	// AutomaticTTL reports a provider-selected TTL. TTL is the effective value
	// when the provider supplies it.
	AutomaticTTL bool                    `json:",omitempty"`
	Options      map[string]SettingValue `json:",omitempty"`
}

type RRsetReplaceInput struct {
	Name     string
	Type     string
	TTL      int64
	Records  []Record
	Comments []Comment
	// AutomaticTTL requests a provider-selected TTL. Leave TTL at zero in this mode.
	AutomaticTTL bool                    `json:",omitempty"`
	Options      map[string]SettingValue `json:",omitempty"`
}

type Record struct {
	// Content is DNS presentation-format RDATA with absolute domain names.
	Content string
	// Disabled reports known serving state. Nil means the connector cannot report it.
	Disabled *bool `json:",omitempty"`
	// Options holds connector-defined values, including settings on replacement.
	Options map[string]SettingValue `json:",omitempty"`
}

type Comment struct {
	Content    string
	Account    string
	ModifiedAt time.Time
}

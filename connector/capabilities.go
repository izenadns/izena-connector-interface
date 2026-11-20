package connector

// ZoneAction identifies an operation handled by the connector.
type ZoneAction string

const (
	ActionRectify ZoneAction = "rectify"
	ActionNotify  ZoneAction = "notify"
	ActionAXFR    ZoneAction = "axfr"
)

type SigningCapability string

const (
	SigningSupported   SigningCapability = "supported"
	SigningUnsupported SigningCapability = "unsupported"
	SigningUnknown     SigningCapability = "unknown"
)

type DNSSECCapabilities struct {
	Inspect     bool
	KeyMetadata bool
	Signing     SigningCapability
}

// RecordModel identifies how a connection addresses and modifies DNS records.
type RecordModel string

const (
	RecordModelRRsets     RecordModel = "rrsets"
	RecordModelIndividual RecordModel = "records"
)

// ServerCapabilities describes behavior available at connection scope.
type ServerCapabilities struct {
	Provider  string
	ZoneKinds []ZoneKindOption

	RecordModel       RecordModel
	RecordTypes       []string
	CustomRecordTypes bool

	Pagination PaginationCapabilities
	DNSSEC     DNSSECCapabilities
	Actions    []ZoneAction
}

// ZoneKindOption describes a provider-defined zone kind and its creation inputs.
type ZoneKindOption struct {
	ID     string
	Label  string
	Fields []ZoneCreationField
}

type ZoneCreationField struct {
	Key         string
	Label       string
	Description string
	Placeholder string
	Required    bool
}

// ZoneCapabilities describes behavior available for an individual zone.
type ZoneCapabilities struct {
	// RecordModel selects how to read and address records in this zone,
	// including read-only zones. RRset zones supply RRsets in GetZone;
	// individual-record zones supply their inventory through ListRecords. Wasm
	// connectors implement ListRecordsPage for individual-record inventory.
	RecordModel RecordModel

	Settings        []SettingField `json:",omitempty"`
	UpdateZoneKinds []string
	DeleteZone      bool

	// ViewSOA makes the apex SOA available in the zone detail's record
	// inventory. A connector can return it as a stored record or a published
	// RRset. Report an incomplete read if expected SOA data cannot be read.
	ViewSOA bool
	// EditSOA allows writes to the apex SOA through the connector.
	EditSOA bool

	RecordTypes        []string
	ManagedRecordTypes []string
	CustomRecordTypes  bool

	WriteRRsets       bool
	WriteRecords      bool
	RecordComments    bool
	MaxRecordComments int                      `json:",omitempty"`
	RRsetIDs          bool                     `json:",omitempty"`
	TTL               *TTLCapabilities         `json:",omitempty"`
	RecordOptions     []RecordOption           `json:",omitempty"`
	RecordBatch       *RecordBatchCapabilities `json:",omitempty"`

	DNSSEC  DNSSECCapabilities
	Actions []ZoneAction
}

// TTLCapabilities describes how a zone accepts TTL changes. A missing bound
// means the connection cannot determine it. Bounds apply to fixed TTLs.
type TTLCapabilities struct {
	Minimum   *int64 `json:",omitempty"`
	Maximum   *int64 `json:",omitempty"`
	Automatic bool
}

package connector

import "context"

// RecordOption describes a setting of one record value, even in an RRset.
// Create determines applicability for new values. For a stored value, the
// connector reports the applicable options and their values in Options.
type RecordOption struct {
	SettingField
	Create *RecordOptionCreation `json:",omitempty"`
	// RequiresAutomaticTTL identifies the boolean setting value that forces
	// automatic TTL for the containing record or RRset.
	RequiresAutomaticTTL *bool `json:",omitempty"`
}

// RecordOptionCreation declares which newly created records offer the option.
// An empty Types list includes all record types. ExcludeTypes narrows that set.
type RecordOptionCreation struct {
	Types        []string `json:",omitempty"`
	ExcludeTypes []string `json:",omitempty"`
	Default      SettingValue
}

// IndividualRecordOperations is implemented by connectors that advertise
// RecordModelIndividual. Unsupported writes return ErrUnsupported.
type IndividualRecordOperations interface {
	ListRecords(ctx context.Context, zoneID string) ([]IndividualRecord, error)
	GetRecord(ctx context.Context, zoneID, recordID string) (IndividualRecord, error)
	CreateRecord(ctx context.Context, zoneID string, input IndividualRecordInput) (IndividualRecord, error)
	UpdateRecord(ctx context.Context, zoneID, recordID string, input IndividualRecordInput) (IndividualRecord, error)
	DeleteRecord(ctx context.Context, zoneID, recordID string) error
}

// IndividualRecord identifies a record independently of its name or type.
// IDs are opaque and scoped to the zone in which the record was read.
type IndividualRecord struct {
	ID       string
	Disabled *bool `json:",omitempty"`
	IndividualRecordInput
}

// IndividualRecordInput describes a complete record to create or update.
type IndividualRecordInput struct {
	Name string
	Type string
	TTL  int64
	// Content uses the same RDATA presentation format as Record.Content.
	Content  string
	Comments []Comment
	// AutomaticTTL requests a provider-selected TTL. Leave TTL at zero on writes in this mode.
	AutomaticTTL bool                    `json:",omitempty"`
	Options      map[string]SettingValue `json:",omitempty"`
}

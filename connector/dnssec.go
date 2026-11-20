package connector

import "context"

type DNSSECReader interface {
	GetDNSSEC(context.Context, string) (DNSSEC, error)
}

type DNSSECOperations interface {
	DNSSECReader
	SetDNSSEC(context.Context, string, bool) error
}

// DNSSEC reports signing configuration, current activity, and public keys.
type DNSSEC struct {
	Enabled bool
	// Active reports whether the zone is currently serving signatures.
	// Nil means the connector did not establish signing activity.
	Active *bool
	// Delegated indicates whether the related delegation DS is present.
	// Nil means the connector did not establish that state.
	Delegated *bool `json:",omitempty"`
	// KeysComplete indicates whether Keys covers the provider's full key inventory.
	KeysComplete bool
	Keys         []DNSSECKey
}

type DNSSECKey struct {
	ID        int64
	KeyType   string
	Active    bool
	Published bool
	DNSKEY    string
	KeyTag    int32
	Algorithm *string
	Bits      *int32
	DS        []string
}

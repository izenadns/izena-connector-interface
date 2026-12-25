# Izena connector interface

The shared Go types and versioned Wasm ABI for Izena DNS connectors. Go types live in
[connector](connector) and the v1 protocol in [abi](abi).

Set `HTTPBinding.DefaultRateLimit` for providers with a known request
budget. The host shares it across replicas per connector and origin.
Administrator overrides take precedence. Omit it to use the host default.

For ordinary `GetZone` reads, `abi.ZoneDetail.BackendFeatures` can return
up to 512 bytes of non-secret JSON flags for the endpoint. Izena may pass
them back in `Request.Input` for three seconds. Always derive zone-specific
capabilities from the current zone and verify mutations live.

## Directory and census reads

Set `Manifest.Inventory` only when both `ListInventoryPage` and
`GetZoneInventory` are available. Other connectors use the ordinary reads.
The catalog supplies the record model and the same zone IDs, names, kinds,
available serials and transfer facts as ordinary reads. Set `DNSSECDeferred`
when signing needs a zone read and `DNSSECUnavailable` when inspection failed.
Only an explicit false means unsigned. Preserve stored records, published
RRsets, incomplete results and connection checks. Omit editing capabilities
where possible.

Return empty collections as `[]`. For individual records, include the first
page and its limit. Izena continues with `ListRecordsPage` at that limit.
If reading the records fails, return the observed zone alongside the error.
An oversized page may cause Izena to restart just the records at 100 per page.

## Storage, transfers and authoritative caches

Opt in to `Description.SharedStorage` only if equivalent writable endpoints
of one verified store expose the same identifiers and read-after-write
semantics. Node actions stay bound to one endpoint. Set `Description.Transfers`
for direct transfer evidence. Return the same optional `Transfer` on lists,
inventory and exact zone reads. Never infer a transfer from a display label,
a partial hosting mode or a management URL. Disable ordinary record and SOA
edits on transfer secondaries and recheck the role before sending a write.
Never replace an existing zone on creation. Check the returned secondary
role and the complete normalized set of transfer sources before reporting
success.

Only set `Manifest.ZoneCache` when `InvalidateZoneCache` accepts a validated
absolute apex in `Request.Name` and is safe to repeat on every member. Supply
`CacheApex` on eligible live zone results and `ZoneName` on exact RRset reads.
Omit these fields for ambiguous namespaces or unsafe scopes. This operation
must never issue a DNS edit.

Run `make ci` to check the module.

[Apache License 2.0](LICENSE)

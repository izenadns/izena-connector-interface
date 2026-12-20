# Izena connector interface

The shared Go types and versioned Wasm ABI for Izena DNS connectors. Go types live in
[connector](connector) and the v1 protocol in [abi](abi).

## Optional census reads

Set `Manifest.Inventory` only when both `ListInventoryPage` and
`GetZoneInventory` are available. Other connectors use the ordinary reads.
The catalog supplies the record model and may defer DNSSEC to the zone
read. Preserve stored records, published RRsets, signing status, incomplete
results and connection checks. Editing capabilities can be omitted.

Return empty collections as `[]`. For individual records, include the first
page and its limit. Izena continues with `ListRecordsPage` at that limit.
If reading the records fails, return the observed zone alongside the error.
An oversized page may cause Izena to restart just the records at 100 per page.

Run `make ci` to check the module.

[Apache License 2.0](LICENSE)

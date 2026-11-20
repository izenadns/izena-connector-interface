// Package connector defines the shared boundary between Izena and DNS connectors.
//
// Capabilities describe what a connector can deliver for the given connection
// or resource, including data reads, supported values, options, and mutations.
//
// The connector owns obtaining and combining upstream data, normalizing it to
// the shared interface, and translating operations and errors. One connector
// operation may use several provider operations within the runtime's limits.
// Callers use the shared interface to get data, select operations, and present
// results.
//
// Determine support from the provider interfaces that can fulfill each capability.
// Report unsupported behavior separately from transient failures or incomplete
// data. Derive values from provider data and preserve unknowns where allowed.
package connector

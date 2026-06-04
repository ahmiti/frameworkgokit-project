// Package id provides ULID (Universally Unique Lexicographically Sortable Identifier) generation.
// 
// ULIDs are preferred over UUIDs because they sort by creation time,
// which makes database indexing and log scanning more efficient.
// 
// Usage:
//   requestID := id.NewRequestID()
//   orderID := id.NewResourceID("ord")
package id

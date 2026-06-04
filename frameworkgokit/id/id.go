package id

import (
    "strings"

    "github.com/oklog/ulid/v2"
)

// New generates a new ULID with the given prefix
// Example: New("req") -> "req_01HX9T72KQM..."
func New(prefix string) string {
    return strings.ToLower(prefix + "_" + ulid.Make().String())
}

// NewRequestID generates a new request ID with "req_" prefix
func NewRequestID() string {
    return New("req")
}

// NewResourceID generates a new resource ID with the given prefix
// Example: NewResourceID("ord") -> "ord_01HX9T72KQM..."
func NewResourceID(prefix string) string {
    return New(prefix)
}

// GenerateULID generates a raw ULID without prefix
func GenerateULID() string {
    return ulid.Make().String()
}

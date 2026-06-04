// Package errors provides a typed error system with HTTP status mapping.
// 
// Eight error kinds cover virtually every application error:
//   - NotFound: Resource does not exist
//   - Validation: Input failed validation rules
//   - Conflict: State conflict (duplicate, version mismatch)
//   - Unauthorized: Authentication required or invalid
//   - Forbidden: Authenticated but not permitted
//   - RateLimited: Quota exceeded
//   - Unavailable: Downstream dependency unreachable
//   - Internal: Unexpected failure
package errors

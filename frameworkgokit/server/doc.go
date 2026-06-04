// Package server provides a pre-configured HTTP server with:
//   - Standard middleware stack (recover, request ID, logger, CORS)
//   - Health endpoints (/health/live, /health/ready)
//   - Metrics endpoint (/metrics)
//   - Graceful shutdown on SIGTERM/SIGINT
//   - Structured error responses
//
// The server is built on Fiber and follows Gokit conventions.
package server

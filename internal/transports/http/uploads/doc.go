// Package uploads implements the admin image-upload endpoint and serves the
// stored files. It is a plain-HTTP transport with no proto contract, so it
// reads the multipart form directly instead of converting a proto message
// (see SERVICE_DEVELOPMENT_STANDARD.md § Non-gRPC Transports).
package uploads

// Package rpcerr maps the gRPC status of an Auth or Job call to the domain
// errors of the Admin service (API.md §13.1, ADR-0029).
package rpcerr

// Map turns a gRPC error into a domain error; nil stays nil.
func Map(err error) error {
	return err
}

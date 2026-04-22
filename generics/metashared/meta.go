package metashared

// MetaInput abstracts “same fields, different package” request shapes.
// Package-local adapters (e.g. ds.metaInput, ephem.metaInput) implement this interface
// so they can be passed as type argument M to FormatMetadata.
type MetaInput interface {
	ResourceTypeName() string
	ProviderAddress() string
}

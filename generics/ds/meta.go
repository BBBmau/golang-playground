package ds

import (
	"context"

	"example/generics/metashared"
)

// MetadataRequest mirrors the ephemeral package shape: same fields, different named type.
type MetadataRequest struct {
	ResourceTypeName string
	ProviderAddress  string
}

// DataSourceResource simulates a datasource metadata entrypoint.
type DataSourceResource struct{}

type metaInput struct{ inner MetadataRequest }

func (m metaInput) ResourceTypeName() string { return m.inner.ResourceTypeName }
func (m metaInput) ProviderAddress() string  { return m.inner.ProviderAddress }

// Metadata wraps the native request and runs shared generic FormatMetadata[M MetaInput].
func (*DataSourceResource) Metadata(ctx context.Context, req MetadataRequest) string {
	return metashared.FormatMetadata(ctx, metaInput{inner: req})
}

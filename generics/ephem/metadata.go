package ephem

import (
	"context"

	"example/generics/metashared"
)

// Metadata wraps the native request and runs shared generic FormatMetadata[M MetaInput].
// Separate file from types/adapters; same package method set.
func (*EphemeralResource) Metadata(ctx context.Context, req MetadataRequest) string {
	return metashared.FormatMetadata(ctx, metaInput{inner: req})
}

package metashared

import (
	"context"
	"fmt"
)

// FormatMetadata is one generic implementation used by both datasource and ephemeral
// Metadata methods. M is each package’s adapter type; all share constraint MetaInput.
func FormatMetadata[M MetaInput](ctx context.Context, m M) string {
	_ = ctx
	return fmt.Sprintf("shared: type=%q addr=%q", m.ResourceTypeName(), m.ProviderAddress())
}

package ephem

// MetadataRequest: identical layout to ds.MetadataRequest, different named type.
type MetadataRequest struct {
	ResourceTypeName string
	ProviderAddress  string
}

// EphemeralResource simulates an ephemeral metadata entrypoint.
type EphemeralResource struct{}

type metaInput struct{ inner MetadataRequest }

func (m metaInput) ResourceTypeName() string { return m.inner.ResourceTypeName }
func (m metaInput) ProviderAddress() string { return m.inner.ProviderAddress }

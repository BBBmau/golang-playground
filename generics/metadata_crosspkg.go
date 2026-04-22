package main

import (
	"context"
	"fmt"

	"example/generics/ds"
	"example/generics/ephem"
)

func runCrossPackageMetadataDemo() {
	ctx := context.Background()

	dsRes := &ds.DataSourceResource{}
	epRes := &ephem.EphemeralResource{}

	dsReq := ds.MetadataRequest{ResourceTypeName: "google_client_config", ProviderAddress: "ds:addr"}
	epReq := ephem.MetadataRequest{ResourceTypeName: "google_client_config", ProviderAddress: "eph:addr"}

	// Shared body: metashared.FormatMetadata[M MetaInput] — different concrete M per call.
	fmt.Println(dsRes.Metadata(ctx, dsReq))
	fmt.Println(epRes.Metadata(ctx, epReq))
}

// Copyright 2026 Chronosphere Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package chronosphere

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"go.uber.org/atomic"

	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/intschema"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/pkg/configv1/models"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/tfschema"
)

func TemporalCloudExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.TemporalCloudExternalConnection, error) {
	return temporalCloudExternalConnectionConverter{}.fromModel(m)
}

func resourceTemporalCloudExternalConnection() *schema.Resource {
	r := newGenericResource(
		"temporal_cloud_external_connection",
		temporalCloudExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&TemporalCloudExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "Temporal Cloud API key that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"temporal_cloud\"` references through `external_connection_slug` to collect " +
			"Temporal Cloud metrics and audit logs.",
		Schema: tfschema.TemporalCloudExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without a key, so a key produced by
			// another resource in the same apply cannot be validated at plan time.
			if !diff.NewValueKnown("api_key") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// TemporalCloudExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var TemporalCloudExternalConnectionDryRunCount atomic.Int64

type temporalCloudExternalConnectionConverter struct{}

func (temporalCloudExternalConnectionConverter) toModel(
	n *intschema.TemporalCloudExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		TemporalCloud: &models.ExternalConnectionTemporalCloudConfig{
			APIKey: n.ApiKey,
		},
	}, nil
}

func (temporalCloudExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.TemporalCloudExternalConnection, error) {
	c := m.TemporalCloud
	if c == nil {
		return &intschema.TemporalCloudExternalConnection{
			Name: m.Name + " (not a temporal cloud external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.TemporalCloudExternalConnection{
		Name:   m.Name,
		Slug:   m.Slug,
		ApiKey: c.APIKey,
	}, nil
}

func (temporalCloudExternalConnectionConverter) normalize(
	config, server *intschema.TemporalCloudExternalConnection,
) {
	server.ApiKey = config.ApiKey
}

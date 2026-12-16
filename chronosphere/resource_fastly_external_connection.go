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

func FastlyExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.FastlyExternalConnection, error) {
	return fastlyExternalConnectionConverter{}.fromModel(m)
}

func resourceFastlyExternalConnection() *schema.Resource {
	r := newGenericResource(
		"fastly_external_connection",
		fastlyExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&FastlyExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description:   "Fastly API token that a `chronosphere_cloud_integration` with `provider_type = \"fastly\"` references through `external_connection_slug` to collect Fastly metrics.",
		Schema:        tfschema.FastlyExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without a token, so a token produced by
			// another resource in the same apply cannot be validated at plan time.
			if !diff.NewValueKnown("api_token") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// FastlyExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var FastlyExternalConnectionDryRunCount atomic.Int64

type fastlyExternalConnectionConverter struct{}

func (fastlyExternalConnectionConverter) toModel(
	n *intschema.FastlyExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Fastly: &models.ExternalConnectionFastlyConfig{
			APIToken: n.ApiToken,
		},
	}, nil
}

func (fastlyExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.FastlyExternalConnection, error) {
	c := m.Fastly
	if c == nil {
		return &intschema.FastlyExternalConnection{
			Name: m.Name + " (not a fastly external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.FastlyExternalConnection{
		Name:     m.Name,
		Slug:     m.Slug,
		ApiToken: c.APIToken,
	}, nil
}

func (fastlyExternalConnectionConverter) normalize(config, server *intschema.FastlyExternalConnection) {
	server.ApiToken = config.ApiToken
}

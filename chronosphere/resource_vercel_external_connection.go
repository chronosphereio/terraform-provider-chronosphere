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

func VercelExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.VercelExternalConnection, error) {
	return vercelExternalConnectionConverter{}.fromModel(m)
}

func resourceVercelExternalConnection() *schema.Resource {
	r := newGenericResource(
		"vercel_external_connection",
		vercelExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&VercelExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "Vercel access token that a `chronosphere_cloud_integration` with `provider_type = \"vercel\"` " +
			"references through `external_connection_slug` to collect Vercel metrics.",
		Schema: tfschema.VercelExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without a token, so a token produced by
			// another resource in the same apply cannot be validated at plan time.
			if !diff.NewValueKnown("access_token") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// VercelExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var VercelExternalConnectionDryRunCount atomic.Int64

type vercelExternalConnectionConverter struct{}

func (vercelExternalConnectionConverter) toModel(
	n *intschema.VercelExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Vercel: &models.ExternalConnectionVercelConfig{
			AccessToken: n.AccessToken,
		},
	}, nil
}

func (vercelExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.VercelExternalConnection, error) {
	c := m.Vercel
	if c == nil {
		return &intschema.VercelExternalConnection{
			Name: m.Name + " (not a vercel external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.VercelExternalConnection{
		Name:        m.Name,
		Slug:        m.Slug,
		AccessToken: c.AccessToken,
	}, nil
}

func (vercelExternalConnectionConverter) normalize(
	config, server *intschema.VercelExternalConnection,
) {
	server.AccessToken = config.AccessToken
}

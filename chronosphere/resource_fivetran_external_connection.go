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

func FivetranExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.FivetranExternalConnection, error) {
	return fivetranExternalConnectionConverter{}.fromModel(m)
}

func resourceFivetranExternalConnection() *schema.Resource {
	r := newGenericResource(
		"fivetran_external_connection",
		fivetranExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&FivetranExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "Fivetran System key that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"fivetran\"` references through `external_connection_slug` to collect " +
			"Fivetran connection metrics.",
		Schema: tfschema.FivetranExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without both halves of the key, so a key
			// produced by another resource in the same apply cannot be validated at
			// plan time.
			if !diff.NewValueKnown("api_key") || !diff.NewValueKnown("api_secret") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// FivetranExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var FivetranExternalConnectionDryRunCount atomic.Int64

type fivetranExternalConnectionConverter struct{}

func (fivetranExternalConnectionConverter) toModel(
	n *intschema.FivetranExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Fivetran: &models.ExternalConnectionFivetranConfig{
			APIKey:    n.ApiKey,
			APISecret: n.ApiSecret,
		},
	}, nil
}

func (fivetranExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.FivetranExternalConnection, error) {
	c := m.Fivetran
	if c == nil {
		return &intschema.FivetranExternalConnection{
			Name: m.Name + " (not a fivetran external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.FivetranExternalConnection{
		Name:      m.Name,
		Slug:      m.Slug,
		ApiKey:    c.APIKey,
		ApiSecret: c.APISecret,
	}, nil
}

func (fivetranExternalConnectionConverter) normalize(
	config, server *intschema.FivetranExternalConnection,
) {
	server.ApiSecret = config.ApiSecret
}

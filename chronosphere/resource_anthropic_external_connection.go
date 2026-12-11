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

func AnthropicExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.AnthropicExternalConnection, error) {
	return anthropicExternalConnectionConverter{}.fromModel(m)
}

func resourceAnthropicExternalConnection() *schema.Resource {
	r := newGenericResource(
		"anthropic_external_connection",
		anthropicExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&AnthropicExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "Anthropic Admin API key that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"anthropic\"` references through `external_connection_slug` to collect " +
			"Anthropic usage and cost metrics.",
		Schema: tfschema.AnthropicExternalConnection,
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

// AnthropicExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var AnthropicExternalConnectionDryRunCount atomic.Int64

type anthropicExternalConnectionConverter struct{}

func (anthropicExternalConnectionConverter) toModel(
	n *intschema.AnthropicExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Anthropic: &models.ExternalConnectionAnthropicConfig{
			APIKey: n.ApiKey,
		},
	}, nil
}

func (anthropicExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.AnthropicExternalConnection, error) {
	c := m.Anthropic
	if c == nil {
		return &intschema.AnthropicExternalConnection{
			Name: m.Name + " (not an anthropic external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.AnthropicExternalConnection{
		Name:   m.Name,
		Slug:   m.Slug,
		ApiKey: c.APIKey,
	}, nil
}

func (anthropicExternalConnectionConverter) normalize(
	config, server *intschema.AnthropicExternalConnection,
) {
	server.ApiKey = config.ApiKey
}

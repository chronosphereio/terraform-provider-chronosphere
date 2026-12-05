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

func BlazemeterExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.BlazemeterExternalConnection, error) {
	return blazemeterExternalConnectionConverter{}.fromModel(m)
}

func resourceBlazemeterExternalConnection() *schema.Resource {
	r := newGenericResource(
		"blazemeter_external_connection",
		blazemeterExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&BlazemeterExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "BlazeMeter API key that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"blazemeter\"` references through `external_connection_slug` to collect " +
			"BlazeMeter Performance Testing metrics.",
		Schema: tfschema.BlazemeterExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without both halves of the key, so a key
			// produced by another resource in the same apply cannot be validated at
			// plan time.
			if !diff.NewValueKnown("api_key_id") || !diff.NewValueKnown("api_key_secret") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// BlazemeterExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var BlazemeterExternalConnectionDryRunCount atomic.Int64

type blazemeterExternalConnectionConverter struct{}

func (blazemeterExternalConnectionConverter) toModel(
	n *intschema.BlazemeterExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Blazemeter: &models.ExternalConnectionBlazemeterConfig{
			APIKeyID:     n.ApiKeyId,
			APIKeySecret: n.ApiKeySecret,
		},
	}, nil
}

func (blazemeterExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.BlazemeterExternalConnection, error) {
	c := m.Blazemeter
	if c == nil {
		return &intschema.BlazemeterExternalConnection{
			Name: m.Name + " (not a blazemeter external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.BlazemeterExternalConnection{
		Name:         m.Name,
		Slug:         m.Slug,
		ApiKeyId:     c.APIKeyID,
		ApiKeySecret: c.APIKeySecret,
	}, nil
}

func (blazemeterExternalConnectionConverter) normalize(
	config, server *intschema.BlazemeterExternalConnection,
) {
	server.ApiKeySecret = config.ApiKeySecret
}

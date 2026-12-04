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

func SendgridExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.SendgridExternalConnection, error) {
	return sendgridExternalConnectionConverter{}.fromModel(m)
}

func resourceSendgridExternalConnection() *schema.Resource {
	r := newGenericResource(
		"sendgrid_external_connection",
		sendgridExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&SendgridExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "SendGrid API key that a `chronosphere_cloud_integration` with `provider_type = \"sendgrid\"` " +
			"references through `external_connection_slug` to collect SendGrid email statistics and cost metrics.",
		Schema: tfschema.SendgridExternalConnection,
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

// SendgridExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var SendgridExternalConnectionDryRunCount atomic.Int64

type sendgridExternalConnectionConverter struct{}

func (sendgridExternalConnectionConverter) toModel(
	n *intschema.SendgridExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Sendgrid: &models.ExternalConnectionSendgridConfig{
			APIKey: n.ApiKey,
		},
	}, nil
}

func (sendgridExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.SendgridExternalConnection, error) {
	c := m.Sendgrid
	if c == nil {
		return &intschema.SendgridExternalConnection{
			Name: m.Name + " (not a sendgrid external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.SendgridExternalConnection{
		Name:   m.Name,
		Slug:   m.Slug,
		ApiKey: c.APIKey,
	}, nil
}

func (sendgridExternalConnectionConverter) normalize(
	config, server *intschema.SendgridExternalConnection,
) {
	server.ApiKey = config.ApiKey
}

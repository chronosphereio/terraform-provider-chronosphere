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

func ConfluentCloudExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.ConfluentCloudExternalConnection, error) {
	return confluentCloudExternalConnectionConverter{}.fromModel(m)
}

func resourceConfluentCloudExternalConnection() *schema.Resource {
	r := newGenericResource(
		"confluent_cloud_external_connection",
		confluentCloudExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&ConfluentCloudExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "Confluent Cloud API key that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"confluent_cloud\"` references through `external_connection_slug` to collect " +
			"Confluent Cloud metrics.",
		Schema: tfschema.ConfluentCloudExternalConnection,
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

// ConfluentCloudExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var ConfluentCloudExternalConnectionDryRunCount atomic.Int64

type confluentCloudExternalConnectionConverter struct{}

func (confluentCloudExternalConnectionConverter) toModel(
	n *intschema.ConfluentCloudExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		ConfluentCloud: &models.ExternalConnectionConfluentCloudConfig{
			APIKeyID:     n.ApiKeyId,
			APIKeySecret: n.ApiKeySecret,
		},
	}, nil
}

func (confluentCloudExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.ConfluentCloudExternalConnection, error) {
	c := m.ConfluentCloud
	if c == nil {
		return &intschema.ConfluentCloudExternalConnection{
			Name: m.Name + " (not a confluent_cloud external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.ConfluentCloudExternalConnection{
		Name:         m.Name,
		Slug:         m.Slug,
		ApiKeyId:     c.APIKeyID,
		ApiKeySecret: c.APIKeySecret,
	}, nil
}

func (confluentCloudExternalConnectionConverter) normalize(
	config, server *intschema.ConfluentCloudExternalConnection,
) {
	server.ApiKeySecret = config.ApiKeySecret
}

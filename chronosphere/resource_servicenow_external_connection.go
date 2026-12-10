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

func ServicenowExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.ServicenowExternalConnection, error) {
	return servicenowExternalConnectionConverter{}.fromModel(m)
}

func resourceServicenowExternalConnection() *schema.Resource {
	r := newGenericResource(
		"servicenow_external_connection",
		servicenowExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&ServicenowExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "ServiceNow OAuth client that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"servicenow\"` references through `external_connection_slug` to collect " +
			"ServiceNow metrics.",
		Schema: tfschema.ServicenowExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without its host, client ID and secret,
			// so a value produced by another resource in the same apply cannot be
			// validated at plan time.
			if !diff.NewValueKnown("instance_host") ||
				!diff.NewValueKnown("client_id") ||
				!diff.NewValueKnown("client_secret") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// ServicenowExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var ServicenowExternalConnectionDryRunCount atomic.Int64

type servicenowExternalConnectionConverter struct{}

func (servicenowExternalConnectionConverter) toModel(
	n *intschema.ServicenowExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Servicenow: &models.ExternalConnectionServiceNowConfig{
			InstanceHost: n.InstanceHost,
			ClientID:     n.ClientId,
			ClientSecret: n.ClientSecret,
		},
	}, nil
}

func (servicenowExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.ServicenowExternalConnection, error) {
	c := m.Servicenow
	if c == nil {
		return &intschema.ServicenowExternalConnection{
			Name: m.Name + " (not a servicenow external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.ServicenowExternalConnection{
		Name:         m.Name,
		Slug:         m.Slug,
		InstanceHost: c.InstanceHost,
		ClientId:     c.ClientID,
		ClientSecret: c.ClientSecret,
	}, nil
}

func (servicenowExternalConnectionConverter) normalize(
	config, server *intschema.ServicenowExternalConnection,
) {
	server.ClientSecret = config.ClientSecret
}

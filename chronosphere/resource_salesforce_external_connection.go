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

func SalesforceExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.SalesforceExternalConnection, error) {
	return salesforceExternalConnectionConverter{}.fromModel(m)
}

func resourceSalesforceExternalConnection() *schema.Resource {
	r := newGenericResource(
		"salesforce_external_connection",
		salesforceExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&SalesforceExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description: "Salesforce External Client App credentials that a `chronosphere_cloud_integration` with " +
			"`provider_type = \"salesforce\"` references through `external_connection_slug` to collect " +
			"from a Salesforce org.",
		Schema: tfschema.SalesforceExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without all three credential fields and
			// checks them against the org on dry run, so a credential produced by
			// another resource in the same apply cannot be validated at plan time.
			if !diff.NewValueKnown("my_domain_host") || !diff.NewValueKnown("consumer_key") ||
				!diff.NewValueKnown("consumer_secret") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// SalesforceExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var SalesforceExternalConnectionDryRunCount atomic.Int64

type salesforceExternalConnectionConverter struct{}

func (salesforceExternalConnectionConverter) toModel(
	n *intschema.SalesforceExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Salesforce: &models.ExternalConnectionSalesforceConfig{
			MyDomainHost:   n.MyDomainHost,
			ConsumerKey:    n.ConsumerKey,
			ConsumerSecret: n.ConsumerSecret,
		},
	}, nil
}

func (salesforceExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.SalesforceExternalConnection, error) {
	c := m.Salesforce
	if c == nil {
		return &intschema.SalesforceExternalConnection{
			Name: m.Name + " (not a salesforce external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.SalesforceExternalConnection{
		Name:           m.Name,
		Slug:           m.Slug,
		MyDomainHost:   c.MyDomainHost,
		ConsumerKey:    c.ConsumerKey,
		ConsumerSecret: c.ConsumerSecret,
	}, nil
}

func (salesforceExternalConnectionConverter) normalize(
	config, server *intschema.SalesforceExternalConnection,
) {
	server.ConsumerSecret = config.ConsumerSecret
}

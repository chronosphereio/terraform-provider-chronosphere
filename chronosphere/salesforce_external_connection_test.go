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
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/intschema"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/pkg/apiclients"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/pkg/configv1"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/pkg/configv1/models"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/pkg/transport"
	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/tfschema"
)

func TestSalesforceExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.SalesforceExternalConnection{
		Name:           "Salesforce",
		Slug:           "salesforce",
		MyDomainHost:   "example.my.salesforce.com",
		ConsumerKey:    "example-consumer-key",
		ConsumerSecret: "example-consumer-secret",
	}

	m, err := salesforceExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Salesforce)
	assert.Equal(t, "example.my.salesforce.com", m.Salesforce.MyDomainHost)
	assert.Equal(t, "example-consumer-key", m.Salesforce.ConsumerKey)
	assert.Equal(t, "example-consumer-secret", m.Salesforce.ConsumerSecret)

	out, err := salesforceExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestSalesforceExternalConnectionFromOtherType(t *testing.T) {
	out, err := salesforceExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:       "Cloudflare",
		Slug:       "cloudflare",
		Cloudflare: &models.ExternalConnectionCloudflareConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Cloudflare (not a salesforce external connection)", out.Name)
	assert.Empty(t, out.MyDomainHost)
	assert.Empty(t, out.ConsumerKey)
	assert.Empty(t, out.ConsumerSecret)
}

// The API returns the host and consumer key as stored, so only the secret comes
// from config.
func TestSalesforceExternalConnectionNormalizeKeepsConfiguredSecret(t *testing.T) {
	config := &intschema.SalesforceExternalConnection{
		MyDomainHost:   "configured.my.salesforce.com",
		ConsumerKey:    "configured-consumer-key",
		ConsumerSecret: "configured-secret",
	}
	server := &intschema.SalesforceExternalConnection{
		MyDomainHost:   "server.my.salesforce.com",
		ConsumerKey:    "server-consumer-key",
		ConsumerSecret: "**REDACTED**",
	}

	salesforceExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "server.my.salesforce.com", server.MyDomainHost)
	assert.Equal(t, "server-consumer-key", server.ConsumerKey)
	assert.Equal(t, "configured-secret", server.ConsumerSecret)
}

func TestSalesforceExternalConnectionDryRunSendsRotatedSecret(t *testing.T) {
	var requests, bodies []string
	originalTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		b, err := io.ReadAll(req.Body)
		assert.NoError(t, err)
		requests = append(requests, req.Method+" "+req.URL.Path)
		bodies = append(bodies, string(b))
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    req,
		}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	client, err := configv1.NewClient(transport.ComponentTerraformProvider, "test", "test", "")
	require.NoError(t, err)
	data := schema.TestResourceDataRaw(t, tfschema.SalesforceExternalConnection, map[string]any{
		"name":            "Salesforce",
		"slug":            "salesforce",
		"my_domain_host":  "example.my.salesforce.com",
		"consumer_key":    "example-consumer-key",
		"consumer_secret": "original-secret",
	})
	data.SetId("salesforce")

	_, err = resourceSalesforceExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":            "Salesforce",
			"slug":            "salesforce",
			"my_domain_host":  "example.my.salesforce.com",
			"consumer_key":    "example-consumer-key",
			"consumer_secret": "rotated-secret",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/salesforce"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0],
		`"salesforce":{"consumer_key":"example-consumer-key","consumer_secret":"rotated-secret",`+
			`"my_domain_host":"example.my.salesforce.com"}`)
}

func TestSalesforceExternalConnectionUnknownCredentialSkipsDryRun(t *testing.T) {
	known := map[string]any{
		"name":            "Salesforce generated",
		"my_domain_host":  "example.my.salesforce.com",
		"consumer_key":    "known-consumer-key",
		"consumer_secret": "known-secret",
	}
	for _, field := range []string{"my_domain_host", "consumer_key", "consumer_secret"} {
		t.Run("unknown "+field, func(t *testing.T) {
			config := maps.Clone(known)
			config[field] = terraformUnknownValue
			before := SalesforceExternalConnectionDryRunCount.Load()

			_, err := resourceSalesforceExternalConnection().Diff(
				context.Background(), nil, terraform.NewResourceConfigRaw(config), nil)

			require.NoError(t, err)
			assert.Equal(t, before, SalesforceExternalConnectionDryRunCount.Load())
		})
	}
}

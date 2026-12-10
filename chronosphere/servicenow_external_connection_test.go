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

func TestServicenowExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.ServicenowExternalConnection{
		Name:         "ServiceNow",
		Slug:         "servicenow",
		InstanceHost: "example.service-now.com",
		ClientId:     "example-client",
		ClientSecret: "example-secret",
	}

	m, err := servicenowExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Servicenow)
	assert.Equal(t, "example.service-now.com", m.Servicenow.InstanceHost)
	assert.Equal(t, "example-client", m.Servicenow.ClientID)
	assert.Equal(t, "example-secret", m.Servicenow.ClientSecret)

	out, err := servicenowExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestServicenowExternalConnectionFromOtherType(t *testing.T) {
	out, err := servicenowExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:       "Cloudflare",
		Slug:       "cloudflare",
		Cloudflare: &models.ExternalConnectionCloudflareConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Cloudflare (not a servicenow external connection)", out.Name)
	assert.Empty(t, out.InstanceHost)
	assert.Empty(t, out.ClientId)
	assert.Empty(t, out.ClientSecret)
}

// The API returns the host and client ID as stored, so only the secret comes from config.
func TestServicenowExternalConnectionNormalizeKeepsConfiguredSecret(t *testing.T) {
	config := &intschema.ServicenowExternalConnection{
		InstanceHost: "configured.service-now.com", ClientId: "configured-client", ClientSecret: "configured-secret",
	}
	server := &intschema.ServicenowExternalConnection{
		InstanceHost: "server.service-now.com", ClientId: "server-client", ClientSecret: "**REDACTED**",
	}

	servicenowExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "server.service-now.com", server.InstanceHost)
	assert.Equal(t, "server-client", server.ClientId)
	assert.Equal(t, "configured-secret", server.ClientSecret)
}

func TestServicenowExternalConnectionDryRunSendsRotatedSecret(t *testing.T) {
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
	data := schema.TestResourceDataRaw(t, tfschema.ServicenowExternalConnection, map[string]any{
		"name":          "ServiceNow",
		"slug":          "servicenow",
		"instance_host": "example.service-now.com",
		"client_id":     "example-client",
		"client_secret": "original-secret",
	})
	data.SetId("servicenow")

	_, err = resourceServicenowExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":          "ServiceNow",
			"slug":          "servicenow",
			"instance_host": "example.service-now.com",
			"client_id":     "example-client",
			"client_secret": "rotated-secret",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/servicenow"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0], `"servicenow":{"client_id":"example-client","client_secret":"rotated-secret","instance_host":"example.service-now.com"}`)
}

func TestServicenowExternalConnectionUnknownValueSkipsDryRun(t *testing.T) {
	known := map[string]any{
		"name":          "ServiceNow generated",
		"instance_host": "example.service-now.com",
		"client_id":     "known-client",
		"client_secret": "known-secret",
	}
	for _, attr := range []string{"instance_host", "client_id", "client_secret"} {
		t.Run("unknown "+attr, func(t *testing.T) {
			config := map[string]any{}
			for k, v := range known {
				config[k] = v
			}
			config[attr] = terraformUnknownValue
			before := ServicenowExternalConnectionDryRunCount.Load()

			_, err := resourceServicenowExternalConnection().Diff(
				context.Background(), nil, terraform.NewResourceConfigRaw(config), nil)

			require.NoError(t, err)
			assert.Equal(t, before, ServicenowExternalConnectionDryRunCount.Load())
		})
	}
}

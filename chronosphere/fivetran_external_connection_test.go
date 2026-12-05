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

func TestFivetranExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.FivetranExternalConnection{
		Name:      "Fivetran",
		Slug:      "fivetran",
		ApiKey:    "example-key",
		ApiSecret: "example-secret",
	}

	m, err := fivetranExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Fivetran)
	assert.Equal(t, "example-key", m.Fivetran.APIKey)
	assert.Equal(t, "example-secret", m.Fivetran.APISecret)

	out, err := fivetranExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestFivetranExternalConnectionFromOtherType(t *testing.T) {
	out, err := fivetranExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:       "Cloudflare",
		Slug:       "cloudflare",
		Cloudflare: &models.ExternalConnectionCloudflareConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Cloudflare (not a fivetran external connection)", out.Name)
	assert.Empty(t, out.ApiKey)
	assert.Empty(t, out.ApiSecret)
}

// The API returns the key as stored, so only the secret comes from config.
func TestFivetranExternalConnectionNormalizeKeepsConfiguredSecret(t *testing.T) {
	config := &intschema.FivetranExternalConnection{ApiKey: "configured-key", ApiSecret: "configured-secret"}
	server := &intschema.FivetranExternalConnection{ApiKey: "server-key", ApiSecret: "**REDACTED**"}

	fivetranExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "server-key", server.ApiKey)
	assert.Equal(t, "configured-secret", server.ApiSecret)
}

func TestFivetranExternalConnectionDryRunSendsRotatedKey(t *testing.T) {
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
	data := schema.TestResourceDataRaw(t, tfschema.FivetranExternalConnection, map[string]any{
		"name":       "Fivetran",
		"slug":       "fivetran",
		"api_key":    "original-key",
		"api_secret": "original-secret",
	})
	data.SetId("fivetran")

	_, err = resourceFivetranExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":       "Fivetran",
			"slug":       "fivetran",
			"api_key":    "rotated-key",
			"api_secret": "rotated-secret",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/fivetran"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0], `"fivetran":{"api_key":"rotated-key","api_secret":"rotated-secret"}`)
}

func TestFivetranExternalConnectionUnknownKeySkipsDryRun(t *testing.T) {
	tests := []struct {
		name   string
		config map[string]any
	}{
		{
			name: "unknown api_key",
			config: map[string]any{
				"name":       "Fivetran generated",
				"api_key":    terraformUnknownValue,
				"api_secret": "known-secret",
			},
		},
		{
			name: "unknown api_secret",
			config: map[string]any{
				"name":       "Fivetran generated",
				"api_key":    "known-key",
				"api_secret": terraformUnknownValue,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := FivetranExternalConnectionDryRunCount.Load()

			_, err := resourceFivetranExternalConnection().Diff(
				context.Background(), nil, terraform.NewResourceConfigRaw(tt.config), nil)

			require.NoError(t, err)
			assert.Equal(t, before, FivetranExternalConnectionDryRunCount.Load())
		})
	}
}

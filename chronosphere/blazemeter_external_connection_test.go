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

func TestBlazemeterExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.BlazemeterExternalConnection{
		Name:         "BlazeMeter",
		Slug:         "blazemeter",
		ApiKeyId:     "example-key-id",
		ApiKeySecret: "example-key-secret",
	}

	m, err := blazemeterExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Blazemeter)
	assert.Equal(t, "example-key-id", m.Blazemeter.APIKeyID)
	assert.Equal(t, "example-key-secret", m.Blazemeter.APIKeySecret)

	out, err := blazemeterExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestBlazemeterExternalConnectionFromOtherType(t *testing.T) {
	out, err := blazemeterExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:       "Cloudflare",
		Slug:       "cloudflare",
		Cloudflare: &models.ExternalConnectionCloudflareConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Cloudflare (not a blazemeter external connection)", out.Name)
	assert.Empty(t, out.ApiKeyId)
	assert.Empty(t, out.ApiKeySecret)
}

// The API returns the key ID as stored, so only the secret comes from config.
func TestBlazemeterExternalConnectionNormalizeKeepsConfiguredSecret(t *testing.T) {
	config := &intschema.BlazemeterExternalConnection{ApiKeyId: "configured-key-id", ApiKeySecret: "configured-secret"}
	server := &intschema.BlazemeterExternalConnection{ApiKeyId: "server-key-id", ApiKeySecret: "**REDACTED**"}

	blazemeterExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "server-key-id", server.ApiKeyId)
	assert.Equal(t, "configured-secret", server.ApiKeySecret)
}

func TestBlazemeterExternalConnectionDryRunSendsRotatedKey(t *testing.T) {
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
	data := schema.TestResourceDataRaw(t, tfschema.BlazemeterExternalConnection, map[string]any{
		"name":           "BlazeMeter",
		"slug":           "blazemeter",
		"api_key_id":     "original-key-id",
		"api_key_secret": "original-secret",
	})
	data.SetId("blazemeter")

	_, err = resourceBlazemeterExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":           "BlazeMeter",
			"slug":           "blazemeter",
			"api_key_id":     "rotated-key-id",
			"api_key_secret": "rotated-secret",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/blazemeter"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0], `"blazemeter":{"api_key_id":"rotated-key-id","api_key_secret":"rotated-secret"}`)
}

func TestBlazemeterExternalConnectionUnknownKeySkipsDryRun(t *testing.T) {
	tests := []struct {
		name   string
		config map[string]any
	}{
		{
			name: "unknown api_key_id",
			config: map[string]any{
				"name":           "BlazeMeter generated",
				"api_key_id":     terraformUnknownValue,
				"api_key_secret": "known-secret",
			},
		},
		{
			name: "unknown api_key_secret",
			config: map[string]any{
				"name":           "BlazeMeter generated",
				"api_key_id":     "known-key-id",
				"api_key_secret": terraformUnknownValue,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := BlazemeterExternalConnectionDryRunCount.Load()

			_, err := resourceBlazemeterExternalConnection().Diff(
				context.Background(), nil, terraform.NewResourceConfigRaw(tt.config), nil)

			require.NoError(t, err)
			assert.Equal(t, before, BlazemeterExternalConnectionDryRunCount.Load())
		})
	}
}

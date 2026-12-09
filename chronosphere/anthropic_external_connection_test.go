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

func TestAnthropicExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.AnthropicExternalConnection{
		Name:   "Anthropic",
		Slug:   "anthropic",
		ApiKey: "example-admin-key",
	}

	m, err := anthropicExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Anthropic)
	assert.Equal(t, "example-admin-key", m.Anthropic.APIKey)

	out, err := anthropicExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestAnthropicExternalConnectionFromOtherType(t *testing.T) {
	out, err := anthropicExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:     "CircleCI",
		Slug:     "circleci",
		Circleci: &models.ExternalConnectionCircleCiConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "CircleCI (not an anthropic external connection)", out.Name)
	assert.Empty(t, out.ApiKey)
}

func TestAnthropicExternalConnectionNormalizeKeepsConfiguredKey(t *testing.T) {
	config := &intschema.AnthropicExternalConnection{ApiKey: "configured-admin-key"}
	server := &intschema.AnthropicExternalConnection{ApiKey: "**REDACTED**"}

	anthropicExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "configured-admin-key", server.ApiKey)
}

func TestAnthropicExternalConnectionDryRunSendsRotatedKey(t *testing.T) {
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
	data := schema.TestResourceDataRaw(t, tfschema.AnthropicExternalConnection, map[string]any{
		"name":    "Anthropic",
		"slug":    "anthropic",
		"api_key": "original-admin-key",
	})
	data.SetId("anthropic")

	_, err = resourceAnthropicExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":    "Anthropic",
			"slug":    "anthropic",
			"api_key": "rotated-admin-key",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/anthropic"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0], `"anthropic":{"api_key":"rotated-admin-key"}`)
}

func TestAnthropicExternalConnectionUnknownKeySkipsDryRun(t *testing.T) {
	config := terraform.NewResourceConfigRaw(map[string]any{
		"name":    "Anthropic generated",
		"api_key": terraformUnknownValue,
	})
	before := AnthropicExternalConnectionDryRunCount.Load()

	_, err := resourceAnthropicExternalConnection().Diff(context.Background(), nil, config, nil)

	require.NoError(t, err)
	assert.Equal(t, before, AnthropicExternalConnectionDryRunCount.Load())
}

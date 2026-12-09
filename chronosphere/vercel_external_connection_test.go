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

func TestVercelExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.VercelExternalConnection{
		Name:        "Vercel",
		Slug:        "vercel",
		AccessToken: "example-token",
	}

	m, err := vercelExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Vercel)
	assert.Equal(t, "example-token", m.Vercel.AccessToken)

	out, err := vercelExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestVercelExternalConnectionFromOtherType(t *testing.T) {
	out, err := vercelExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:       "Cloudflare",
		Slug:       "cloudflare",
		Cloudflare: &models.ExternalConnectionCloudflareConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Cloudflare (not a vercel external connection)", out.Name)
	assert.Empty(t, out.AccessToken)
}

func TestVercelExternalConnectionNormalizeKeepsConfiguredToken(t *testing.T) {
	config := &intschema.VercelExternalConnection{AccessToken: "configured-token"}
	server := &intschema.VercelExternalConnection{AccessToken: "**REDACTED**"}

	vercelExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "configured-token", server.AccessToken)
}

func TestVercelExternalConnectionDryRunSendsRotatedToken(t *testing.T) {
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
	data := schema.TestResourceDataRaw(t, tfschema.VercelExternalConnection, map[string]any{
		"name":         "Vercel",
		"slug":         "vercel",
		"access_token": "original-token",
	})
	data.SetId("vercel")

	_, err = resourceVercelExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":         "Vercel",
			"slug":         "vercel",
			"access_token": "rotated-token",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/vercel"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0], `"vercel":{"access_token":"rotated-token"}`)
}

func TestVercelExternalConnectionUnknownTokenSkipsDryRun(t *testing.T) {
	config := terraform.NewResourceConfigRaw(map[string]any{
		"name":         "Vercel generated",
		"access_token": terraformUnknownValue,
	})
	before := VercelExternalConnectionDryRunCount.Load()

	_, err := resourceVercelExternalConnection().Diff(context.Background(), nil, config, nil)

	require.NoError(t, err)
	assert.Equal(t, before, VercelExternalConnectionDryRunCount.Load())
}

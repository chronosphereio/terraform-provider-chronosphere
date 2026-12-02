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

func TestSendgridExternalConnectionModelRoundTrip(t *testing.T) {
	in := &intschema.SendgridExternalConnection{
		Name:   "SendGrid",
		Slug:   "sendgrid",
		ApiKey: "example-key",
	}

	m, err := sendgridExternalConnectionConverter{}.toModel(in)
	require.NoError(t, err)
	require.NotNil(t, m.Sendgrid)
	assert.Equal(t, "example-key", m.Sendgrid.APIKey)

	out, err := sendgridExternalConnectionConverter{}.fromModel(m)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestSendgridExternalConnectionFromOtherType(t *testing.T) {
	out, err := sendgridExternalConnectionConverter{}.fromModel(&models.Configv1ExternalConnection{
		Name:       "Cloudflare",
		Slug:       "cloudflare",
		Cloudflare: &models.ExternalConnectionCloudflareConfig{APIToken: "**REDACTED**"},
	})

	require.NoError(t, err)
	assert.Equal(t, "Cloudflare (not a sendgrid external connection)", out.Name)
	assert.Empty(t, out.ApiKey)
}

func TestSendgridExternalConnectionNormalizeKeepsConfiguredKey(t *testing.T) {
	config := &intschema.SendgridExternalConnection{ApiKey: "configured-key"}
	server := &intschema.SendgridExternalConnection{ApiKey: "**REDACTED**"}

	sendgridExternalConnectionConverter{}.normalize(config, server)

	assert.Equal(t, "configured-key", server.ApiKey)
}

func TestSendgridExternalConnectionDryRunSendsRotatedKey(t *testing.T) {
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
	data := schema.TestResourceDataRaw(t, tfschema.SendgridExternalConnection, map[string]any{
		"name":    "SendGrid",
		"slug":    "sendgrid",
		"api_key": "original-key",
	})
	data.SetId("sendgrid")

	_, err = resourceSendgridExternalConnection().Diff(
		context.Background(),
		data.State(),
		terraform.NewResourceConfigRaw(map[string]any{
			"name":    "SendGrid",
			"slug":    "sendgrid",
			"api_key": "rotated-key",
		}),
		apiclients.Clients{ConfigV1: client},
	)

	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /api/v1/config/external-connections/sendgrid"}, requests)
	require.Len(t, bodies, 1)
	assert.Contains(t, bodies[0], `"sendgrid":{"api_key":"rotated-key"}`)
}

func TestSendgridExternalConnectionUnknownKeySkipsDryRun(t *testing.T) {
	config := terraform.NewResourceConfigRaw(map[string]any{
		"name":    "SendGrid generated",
		"api_key": terraformUnknownValue,
	})
	before := SendgridExternalConnectionDryRunCount.Load()

	_, err := resourceSendgridExternalConnection().Diff(context.Background(), nil, config, nil)

	require.NoError(t, err)
	assert.Equal(t, before, SendgridExternalConnectionDryRunCount.Load())
}

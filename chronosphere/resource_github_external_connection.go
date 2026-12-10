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

func GithubExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.GithubExternalConnection, error) {
	return githubExternalConnectionConverter{}.fromModel(m)
}

func resourceGithubExternalConnection() *schema.Resource {
	r := newGenericResource(
		"github_external_connection",
		githubExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&GithubExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description:   "GitHub personal access token that a `chronosphere_cloud_integration` with `provider_type = \"github_copilot\"` references through `external_connection_slug` to collect GitHub Copilot metrics.",
		Schema:        tfschema.GithubExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without a token, so a token produced by
			// another resource in the same apply cannot be validated at plan time.
			if !diff.NewValueKnown("personal_access_token") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// GithubExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var GithubExternalConnectionDryRunCount atomic.Int64

type githubExternalConnectionConverter struct{}

func (githubExternalConnectionConverter) toModel(
	n *intschema.GithubExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Github: &models.ExternalConnectionGithubConfig{
			PersonalAccessToken: n.PersonalAccessToken,
		},
	}, nil
}

func (githubExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.GithubExternalConnection, error) {
	c := m.Github
	if c == nil {
		return &intschema.GithubExternalConnection{
			Name: m.Name + " (not a github external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.GithubExternalConnection{
		Name:                m.Name,
		Slug:                m.Slug,
		PersonalAccessToken: c.PersonalAccessToken,
	}, nil
}

func (githubExternalConnectionConverter) normalize(config, server *intschema.GithubExternalConnection) {
	server.PersonalAccessToken = config.PersonalAccessToken
}

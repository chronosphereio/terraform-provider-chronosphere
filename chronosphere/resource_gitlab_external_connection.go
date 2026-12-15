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

func GitlabExternalConnectionFromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.GitlabExternalConnection, error) {
	return gitlabExternalConnectionConverter{}.fromModel(m)
}

func resourceGitlabExternalConnection() *schema.Resource {
	r := newGenericResource(
		"gitlab_external_connection",
		gitlabExternalConnectionConverter{},
		generatedExternalConnection{},
	)
	validateDryRun := r.ValidateDryRun(&GitlabExternalConnectionDryRunCount)

	return &schema.Resource{
		CreateContext: r.CreateContext,
		ReadContext:   r.ReadContext,
		UpdateContext: r.UpdateContext,
		DeleteContext: r.DeleteContext,
		Description:   "GitLab.com access token that a `chronosphere_cloud_integration` with `provider_type = \"gitlab\"` references through `external_connection_slug` to collect GitLab CI/CD and DORA metrics.",
		Schema:        tfschema.GitlabExternalConnection,
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			// The API rejects a connection without a token, so a token produced by
			// another resource in the same apply cannot be validated at plan time.
			if !diff.NewValueKnown("access_token") {
				return nil
			}
			return validateDryRun(ctx, diff, meta)
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// GitlabExternalConnectionDryRunCount tracks how many times dry run is run during validation for testing.
var GitlabExternalConnectionDryRunCount atomic.Int64

type gitlabExternalConnectionConverter struct{}

func (gitlabExternalConnectionConverter) toModel(
	n *intschema.GitlabExternalConnection,
) (*models.Configv1ExternalConnection, error) {
	return &models.Configv1ExternalConnection{
		Name: n.Name,
		Slug: n.Slug,
		Gitlab: &models.ExternalConnectionGitlabConfig{
			AccessToken: n.AccessToken,
		},
	}, nil
}

func (gitlabExternalConnectionConverter) fromModel(
	m *models.Configv1ExternalConnection,
) (*intschema.GitlabExternalConnection, error) {
	c := m.Gitlab
	if c == nil {
		return &intschema.GitlabExternalConnection{
			Name: m.Name + " (not a gitlab external connection)",
			Slug: m.Slug,
		}, nil
	}
	return &intschema.GitlabExternalConnection{
		Name:        m.Name,
		Slug:        m.Slug,
		AccessToken: c.AccessToken,
	}, nil
}

func (gitlabExternalConnectionConverter) normalize(config, server *intschema.GitlabExternalConnection) {
	server.AccessToken = config.AccessToken
}

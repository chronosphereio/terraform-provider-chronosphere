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
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chronosphereio/terraform-provider-chronosphere/chronosphere/intschema"
)

func TestSlackAlertNotifierNormalizeRedactedURL(t *testing.T) {
	const configURL = "https://hooks.slack.com/services/T0/B0/secret"
	config := &intschema.SlackAlertNotifier{ApiUrl: configURL}

	redacted := &intschema.SlackAlertNotifier{ApiUrl: notifierRedactedSecret}
	slackAlertNotifierConverter{}.normalize(config, redacted)
	assert.Equal(t, configURL, redacted.ApiUrl)

	changed := &intschema.SlackAlertNotifier{ApiUrl: "https://hooks.slack.com/services/T0/B0/other"}
	slackAlertNotifierConverter{}.normalize(config, changed)
	assert.Equal(t, "https://hooks.slack.com/services/T0/B0/other", changed.ApiUrl)
}

func TestWebhookAlertNotifierNormalizeRedactedURL(t *testing.T) {
	const configURL = "https://webhook.example.com/hook?token=secret"
	config := &intschema.WebhookAlertNotifier{Url: configURL}

	redacted := &intschema.WebhookAlertNotifier{Url: notifierRedactedSecret}
	webhookAlertNotifierConverter{}.normalize(config, redacted)
	assert.Equal(t, configURL, redacted.Url)

	changed := &intschema.WebhookAlertNotifier{Url: "https://webhook.example.com/other"}
	webhookAlertNotifierConverter{}.normalize(config, changed)
	assert.Equal(t, "https://webhook.example.com/other", changed.Url)
}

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

package tfschema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJSONCloudIntegrationProviderConfigDiffSuppress(t *testing.T) {
	tests := []struct {
		name   string
		state  string
		config string
		want   bool
	}{
		{
			name:   "identical",
			state:  `{"zone_names":["example.com"]}`,
			config: `{"zone_names":["example.com"]}`,
			want:   true,
		},
		{
			name:   "reordered keys and whitespace",
			state:  `{"include_bucket_keys":["a"],"organization_id":"org"}`,
			config: "{\n  \"organization_id\": \"org\",\n  \"include_bucket_keys\": [\"a\"]\n}",
			want:   true,
		},
		{
			name:   "empty list in config, key missing in state",
			state:  `{}`,
			config: `{"zone_names":[]}`,
			want:   true,
		},
		{
			name:   "one of two lists empty in config",
			state:  `{"include_bucket_keys":["a","b"]}`,
			config: `{"exclude_bucket_keys":[],"include_bucket_keys":["a","b"]}`,
			want:   true,
		},
		{
			name:   "null in config, key missing in state",
			state:  `{"organization_id":"org"}`,
			config: `{"organization_id":"org","zone_names":null}`,
			want:   true,
		},
		{
			name:   "empty list inside a nested object",
			state:  `{"logs":{"enabled":true}}`,
			config: `{"logs":{"enabled":true,"event_types":[]}}`,
			want:   true,
		},
		{
			name:   "empty list inside an object in a list",
			state:  `{"projects":[{"project_id":"p1"}]}`,
			config: `{"projects":[{"project_id":"p1","exclude_cluster_names":[]}]}`,
			want:   true,
		},
		{
			name:   "list emptied in config while state still has values",
			state:  `{"zone_names":["example.com"]}`,
			config: `{"zone_names":[]}`,
			want:   false,
		},
		{
			name:   "list values differ",
			state:  `{"zone_names":["example.com"]}`,
			config: `{"zone_names":["example.org"]}`,
			want:   false,
		},
		{
			name:   "list order matters",
			state:  `{"zone_names":["a.com","b.com"]}`,
			config: `{"zone_names":["b.com","a.com"]}`,
			want:   false,
		},
		{
			name:   "empty object is not the same as a missing key",
			state:  `{}`,
			config: `{"logs":{}}`,
			want:   false,
		},
		{
			name:   "false in config, key missing in state",
			state:  `{"project_slugs":["gh/org/repo"]}`,
			config: `{"flaky_tests_enabled":false,"project_slugs":["gh/org/repo"]}`,
			want:   true,
		},
		{
			name:   "empty string in config, key missing in state",
			state:  `{"projects":[{"project_id":"p1"}]}`,
			config: `{"organization_id":"","projects":[{"project_id":"p1"}]}`,
			want:   true,
		},
		{
			name:   "zero in config, key missing in state",
			state:  `{"zone_names":["example.com"]}`,
			config: `{"sample_limit":0,"zone_names":["example.com"]}`,
			want:   true,
		},
		{
			name:   "true turned to false",
			state:  `{"flaky_tests_enabled":true}`,
			config: `{"flaky_tests_enabled":false}`,
			want:   false,
		},
		{
			name:   "string cleared while state still has a value",
			state:  `{"organization_id":"org"}`,
			config: `{"organization_id":""}`,
			want:   false,
		},
		{
			name:   "new resource",
			state:  ``,
			config: `{"zone_names":[]}`,
			want:   false,
		},
		{
			name:   "invalid config JSON",
			state:  `{}`,
			config: `{"zone_names":[]`,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := JSONCloudIntegrationProviderConfigDiffSuppress("provider_config", tt.state, tt.config, nil)
			assert.Equal(t, tt.want, got)
		})
	}
}

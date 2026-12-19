# Releases

## UNRELEASED

Fixed:
* Let a `chronosphere_cloud_integration` plan when its
  `external_connection_slug` references an external connection created in the
  same apply whose `slug` is generated from its `name`. The dry run sent the
  unknown slug as an empty string, so the plan failed with
  `external_connection_slug must be set`.

## v1.43.0

Added:
* Add the `chronosphere_vercel_external_connection` resource, which holds the
  Vercel access token that a `chronosphere_cloud_integration` with
  `provider_type = "vercel"` references through `external_connection_slug`.
* Add the `chronosphere_apollo_external_connection` resource, which holds the
  Apollo GraphOS graph API key that a `chronosphere_cloud_integration` with
  `provider_type = "apollo"` references through `external_connection_slug`.
* Add the `chronosphere_confluent_cloud_external_connection` resource, which
  holds the Confluent Cloud API key that a `chronosphere_cloud_integration`
  with `provider_type = "confluent_cloud"` references through
  `external_connection_slug`.
* Add the `chronosphere_servicenow_external_connection` resource, which holds
  the ServiceNow OAuth client that a `chronosphere_cloud_integration` with
  `provider_type = "servicenow"` references through
  `external_connection_slug`.
* Add the `chronosphere_github_external_connection` resource, which holds the
  GitHub personal access token that a `chronosphere_cloud_integration` with
  `provider_type = "github_copilot"` references through
  `external_connection_slug`.
* Add the `chronosphere_anthropic_external_connection` resource, which holds
  the Anthropic Admin API key that a `chronosphere_cloud_integration` with
  `provider_type = "anthropic"` references through `external_connection_slug`.
* Add the `chronosphere_gitlab_external_connection` resource, which holds the
  GitLab.com access token that a `chronosphere_cloud_integration` with
  `provider_type = "gitlab"` references through `external_connection_slug`.
* Add the `chronosphere_temporal_cloud_external_connection` resource, which
  holds the Temporal Cloud API key that a `chronosphere_cloud_integration` with
  `provider_type = "temporal_cloud"` references through
  `external_connection_slug`.
* Add the `chronosphere_fastly_external_connection` resource, which holds the
  Fastly API token that a `chronosphere_cloud_integration` with
  `provider_type = "fastly"` references through `external_connection_slug`.

Fixed:
* Preserve the configured `api_url` of `chronosphere_slack_alert_notifier`
  and `url` of `chronosphere_webhook_alert_notifier` during refresh when the
  Config API returns the redaction sentinel for them, so redacting those URLs
  does not show drift on every plan.

## v1.42.0

Added:
* Add the `chronosphere_clickhouse_cloud_external_connection` resource, which
  holds the ClickHouse Cloud API key that a `chronosphere_cloud_integration`
  with `provider_type = "clickhouse_cloud"` references through
  `external_connection_slug`.
* Add the `chronosphere_circleci_external_connection` resource, which holds
  the CircleCI API token that a `chronosphere_cloud_integration` with
  `provider_type = "circleci"` references through `external_connection_slug`.
* Add the `chronosphere_sendgrid_external_connection` resource, which holds
  the SendGrid API key that a `chronosphere_cloud_integration` with
  `provider_type = "sendgrid"` references through `external_connection_slug`.
* Add the `chronosphere_blazemeter_external_connection` resource, which holds
  the BlazeMeter API key that a `chronosphere_cloud_integration` with
  `provider_type = "blazemeter"` references through `external_connection_slug`.
* Add the `chronosphere_salesforce_external_connection` resource, which holds
  the Salesforce External Client App credentials that a
  `chronosphere_cloud_integration` with `provider_type = "salesforce"`
  references through `external_connection_slug`.
* Add the `chronosphere_fivetran_external_connection` resource, which holds
  the Fivetran System key that a `chronosphere_cloud_integration` with
  `provider_type = "fivetran"` references through `external_connection_slug`.

Fixed:
* Correct the `chronosphere_slack_external_connection` documentation. It
  described `api_url` as an incoming webhook URL, but a Slack connection posts
  with its bot token through the Slack Web API, and `api_url` only overrides
  that API's base URL. It also did not say that the API requires `token`.
  The example now sets a token and routes a notification policy to it.
* Fix `terraform plan` failing for a `chronosphere_notification_policy` whose
  `route` has a `destination` block. The plan-time dry run read the
  destination back as empty and sent `destinations: [{}]`, which the API
  rejects. The provider now builds against a terraform-plugin-sdk fork that
  reads lists nested in set elements correctly during plan.
* `provider_config` on `chronosphere_cloud_integration` no longer plans a change
  on every run when it holds a value the API does not store, such as the empty
  list in `jsonencode({ zone_names = [] })`. An empty list, `null`, an empty
  string, `false` and `0` all read back as a missing key, and the two are now
  compared as equal.

## v1.41.0

Added:
* Add the `chronosphere_blazemeter_api_monitoring_external_connection`
  resource, which holds the BlazeMeter API Monitoring access token that a
  `chronosphere_cloud_integration` with
  `provider_type = "blazemeter_api_monitoring"` references through
  `external_connection_slug`.

## v1.40.0

Added:
* Add the `chronosphere_cloudflare_external_connection` resource, which holds
  the Cloudflare API token that a `chronosphere_cloud_integration` with
  `provider_type = "cloudflare"` references through `external_connection_slug`.
* Add the `chronosphere_notebook` resource, backed by the v1 config API. A
  notebook gathers panels, resource links, and notes from multiple pages while
  you troubleshoot. It is defined by `notebook_json` and owned by the
  collection named by `collection_id` (a collection's `id`, or `USER:<slug>`
  for a user's personal collection).

Changed:
* `state` on `chronosphere_cloud_integration` now defaults to `ENABLED`, the
  value the API stores when it is omitted, so a configuration without `state`
  no longer plans a change on every run. An integration whose state was changed
  outside Terraform plans a change back to `ENABLED`.

Removed:
* Remove the `chronosphere_synthetic_test` resource. Synthetic tests are no
  longer part of the public API. Before upgrading, run `terraform state rm`
  on any `chronosphere_synthetic_test` resources and then remove them from
  configuration. **This is a breaking change**.

## v1.39.0

Added:
* Add the `chronosphere_metric_name_default_active_series_limit` singleton
  resource, which sets the default cap on active standard and histogram time
  series accepted for each metric name. A
  `chronosphere_metric_name_active_series_limit` overrides it for its metric
  name.
* `chronosphere_dashboard` can now be owned by a user collection: set
  `collection_id` to `USER:<slug>`.

Changed:
* `status` on `chronosphere_synthetic_test` now defaults to `ENABLED`, the value
  the API stores when it is omitted, so a configuration without `status` no
  longer plans a change on every run. Such a configuration now sends `ENABLED`
  on every apply, so it re-enables a test paused outside Terraform.

## v1.38.0

Changed:
* `chronosphere_command_center_group` is now backed by the stable v1 config
  API instead of the unstable config API. Existing state and configuration
  carry over unchanged.

Removed:
* Remove the deprecated `group_slo_reference` block from
  `chronosphere_command_center_group`. Use `primary_slo_reference` instead;
  it takes the same nested `slug`. **This is a breaking change**: rename any
  remaining `group_slo_reference` blocks before upgrading.

## v1.37.0

Added:
* Add `description` field to `chronosphere_monitor`.
* Add the `chronosphere_metric_name_active_series_limit` resource, which caps
  the number of active time series accepted for a single metric name over the
  active series rolling window. Only one limit may exist per metric name.

Removed:
* Remove support for custom DNS server in DNS test block of `chronosphere_synthetic_test`.
  DNS tests now always resolve through Google Public DNS (`8.8.8.8:53`), and the public API
  no longer accepts a custom nameserver.

Added:
* Add `primary_slo_reference` and `related_slo_references` blocks to
  `chronosphere_command_center_group`. `primary_slo_reference` identifies the
  group's primary tracked SLO, and `related_slo_references` lists its
  secondary SLOs.

Deprecated:
* Deprecate the `group_slo_reference` block on `chronosphere_command_center_group`
  in favor of `primary_slo_reference`. Both blocks are written to the API's
  `primary_slo_reference` field, so existing configurations keep working
  unchanged; migrating is a matter of renaming the block. `group_slo_reference`
  will be removed in a future release.

## v1.36.0

Added:
* Add `slo_type` and `latency_threshold_nanos` to the `sli` block of
  `chronosphere_slo`. Together they record whether an SLO measures endpoint
  availability or latency, and for latency SLOs the threshold requests are
  measured against. Both are optional and no query generation depends on
  them, so leaving them unset keeps existing SLOs rendering as they do today.
* Add the `chronosphere_query_resource_pools` resource, a singleton that groups
  automated metric query sources (monitors, recording rules, SLOs, and service
  accounts) into named pools, each with a data read limit that rejects the
  pool's queries once usage is sustained above the limit. This resource is
  backed by the unstable config API.

## v1.35.0

Added:
* Add the `chronosphere_synthetic_test` resource, which probes an endpoint over
  HTTP, DNS, TCP, or TLS from Chronosphere-operated locations and alerts on the
  result. Credentials are configured through write-only (`*_wo`) attributes and
  so require Terraform 1.11 or later. This resource is backed by the stable
  v1 config API.
* Add the `chronosphere_cloud_integration` resource, which ingests metrics
  from a cloud provider through an external connection. The provider-specific
  configuration is an opaque `provider_config` JSON attribute (use
  `jsonencode`) whose structure is defined by `provider_type`, so newly
  supported cloud providers require no provider upgrade. This resource is
  backed by the stable v1 config API.

Removed:
* Remove the `chronosphere_logscale_alert` and `chronosphere_logscale_action`
  resources. The endpoints backing them no longer exist in the public API.
  **This is a breaking change**: remove these resources from your
  configuration and state before upgrading.

## v1.34.0

Added:
* Add provider support for write-only (`*_wo`) attributes, used for secret
  fields whose values should never be persisted in Terraform state.
  Configuring a write-only attribute requires Terraform 1.11 or later.
* Add the `resolve_sustain_for_no_data` block to `chronosphere_monitor`
  series conditions, controlling how a firing condition resolves once its
  series stops returning data.
* Add the `new_series_delay` field to `chronosphere_monitor` series
  conditions, suppressing a newly observed series until the delay has
  elapsed since it was first seen.

## v1.33.0

Added:
* Add the `disable_repeat` field to `chronosphere_notification_policy` routes.
  When true, alerts are notified once and on state changes but are never
  re-sent on the `repeat_interval` timer.
* Add unstable `chronosphere_command_center_group` resource.

## v1.32.0

Added:
* Add the `TRACE_PROCESSED_BYTES`, `TRACE_PERSISTED_BYTES`, and `TRACE_ALL`
  values to the `resource_group` field on `chronosphere_consumption_budget`
  thresholds.
* Add the `ALL` value to the `resource_group` field on
  `chronosphere_consumption_budget` thresholds.

## v1.31.0

Added:
* Add the `LOG_ALL` value to the `resource_group` field on
  `chronosphere_consumption_budget` thresholds.
* Add the `trace_span_filters` field to `chronosphere_consumption_config`
  partition filter conditions, matching incoming trace data at the span
  level.

## v1.30.0

Added:
* Add `PARENT_SERVICE`, `PARENT_OPERATION`, `ROOT_SERVICE`, and
  `ROOT_OPERATION` group-by key types to `chronosphere_trace_metrics_rule`.

Removed:
* Remove the deprecated `sku_group` field from
  `chronosphere_consumption_budget` thresholds. Use `resource_group`
  instead.

## v1.29.0

Added:
* Add `resource_group` field to `chronosphere_consumption_budget` thresholds as
  a replacement for the deprecated `sku_group` field. Both accept the same
  values; `resource_group` is preferred.
* Add field-level descriptions across all resource and data-source schemas, and
  publish generated reference documentation to the Terraform Registry via a new
  `make docs` target that runs `tfplugindocs`. Schema helpers (`Duration`,
  `Enum`, `CaseInsensitiveString`, `Filter`, `typeset.Set`) now accept a
  `Description`. (The implementing code merged after the v1.28.0 tag, so the
  generated registry documentation is first published with this release.)

Deprecated:
* Deprecate the `sku_group` field on `chronosphere_consumption_budget`
  thresholds. Use `resource_group` instead.

## v1.28.0

Added:
* Add `ROLLING_30_MINUTE_VOLUME` threshold type to `chronosphere_consumption_budget` thresholds.
* Add field-level descriptions across all resource and data-source schemas, and add a `make docs` target that runs `tfplugindocs` to generate `docs/` for the Terraform Registry. Schema helpers (`Duration`, `Enum`, `CaseInsensitiveString`, `Filter`, `typeset.Set`) now accept a `Description`. _(Note: the implementing code merged after the v1.28.0 tag and is first released in v1.29.0.)_

Bug fixes:
* Preserve configured secret values during refresh of `chronosphere_webhook_alert_notifier`, `chronosphere_slack_alert_notifier`, `chronosphere_pagerduty_alert_notifier`, `chronosphere_opsgenie_alert_notifier`, and `chronosphere_victorops_alert_notifier` when the Config API returns the redaction sentinel for secret fields. Real server-side changes still surface as drift.

## v1.27.0

Removed:
* Remove `trace_filter` field from `chronosphere_consumption_config` partition filter conditions.

Changed:
* Changed the singular `routing_key` field in the VictorOps destination in `v1/config/NotificationPolicy` to be plural `routing_keys`

Bug fixes:
* Fix `chronosphere_pagerduty_external_connection` to support PagerDuty REST API keys via a new `pagerduty_rest_api_key` field, mutually exclusive with the existing `pagerduty_api_key` and `pagerduty_events_version` fields.

## v1.25.0

Added:
* Add `parse_field` control rule type and `grok_parser` support to `chronosphere_log_control_config` and `chronosphere_log_ingest_config` resources.
* Add `metric_filter` and `trace_filter` fields to `chronosphere_consumption_config` partition filter conditions. These fields allow partitioning by metric labels and trace queries.
* Add `METRIC_PERSISTED_SERIES` and `METRIC_ALL` SKU groups to `chronosphere_consumption_budget` thresholds.
* Add `CREDITS` unit to `chronosphere_consumption_budget` thresholds.
* Add `chronosphere_slack_external_connection`, `chronosphere_pagerduty_external_connection`, `chronosphere_webhook_external_connection`, `chronosphere_victorops_external_connection`, and `chronosphere_opsgenie_external_connection` resources. Manages external connections for notification targets including Slack, PagerDuty, Webhook, VictorOps, and OpsGenie.
* Update `chronosphere_notification_policy` to allow configuration of notification routing to an external connection.

## v1.24.0

Added:
* Add `notification_template` field to `chronosphere_monitor` resource. Allows customizing notification title and description using Go templates.

## v1.23.0

Added:
* Add `resolve_value` field to `chronosphere_monitor` conditions. Allows configuring a different threshold for resolving an alert.

## v1.22.0

Added:
* Add `chronosphere_log_retention_config` resource for configuring log retention rules.
* Add `filters` and `rollup_rules` fields to `chronosphere_gcp_metrics_integration` metric groups.
* Add `scope_filter` field to `chronosphere_trace_metrics_rule` resource.
* Add `SIGNAL_NOT_EXISTS` condition op to `chronosphere_monitor` resource. This condition triggers when the monitored signal no longer exists.

## v1.21.0

Added:
* Add `execution_mode` field to `chronosphere_recording_rule` resource. This field controls how a recording rule is assigned to shards for execution.
* Pass the value of the `CHRONOSPHERE_ACTOR` environment variable in header `Chronosphere-Actor` header on API requests. The value is recorded as change metadata in Version History.
* Add `threshold.sku_group` and `threshold.unit` fields to `chronosphere_consumption_budget` resource. These fields allow consumption budgets to set thresholds across multiple SKUs.

Deprecated:
* Deprecate `resource` field on `chronosphere_consumption_budget` resource; use `threshold.sku_group` and `threshold.unit` instead.

## v1.20.0

Added:
* Add `service` to `chronosphere_log_ingest_config` resource. This field replaces the `primary_key` field, which is deprecated. **This is a breaking change**.

Deprecated:
* Deprecate the `primary_key` field in the `chronosphere_log_ingest_config` resource in favor of the `service` field. This field can no longer be set.

## v1.19.0

Added:
* Add `ROLLING_1_DAY_VOLUME` and `ROLLING_7_DAY_VOLUME` thresholds to `chronosphere_consumption_budget` resource.

## v1.18.0

Added:
* Add `chronosphere_service_attributes` resource for setting up service attributes.
* Add `skip_on_conflict` field to `chronosphere_rollup_rule` resource.

## v1.17.0

Added:
* Add `ROLLING_1_HOUR_VOLUME` and `ROLLING_3_HOUR_VOLUME` thresholds to `chronosphere_consumption_budget` resource.

## v1.16.0

Added:
* Add `emit_metrics` and `replace_fields` control rule types to `chronosphere_log_control_config` resource.
* Add `field_normalization` to `chronosphere_log_ingest_config` resource.

## v1.15.0

Added:
* Add `HOURLY_VOLUME` threshold type to `chronosphere_consumption_budget` resource.
* Add `alert_action_config` field to `chronosphere_consumption_budget` resource
  for customizing consumption budget alerts.

## v1.14.0

Added:
* Add `azure_metrics_integration` resource for configuring the cloudscraper Azure metrics integration.
* Add `mode` field to the `chronosphere_drop_rule` resource. This field replaces the `active` field, which is deprecated. The mode field accepts values of `enabled`, `disabled`, and `preview`. Defaults to `enabled`. The `active` field was `disabled` by default.  **This is a breaking change**.

Deprecated:
* Deprecate the `active` field in the `chronosphere_drop_rule` resource in favor of the `mode` field. This field can't be set to `false`, and is a breaking change that requires switching to the `mode` field.

## v1.13.0

Added:
* Add `chronosphere_log_control_config` resource for configuring log control rules.
* Replace `drop_original` with `keep_original` in LogIngestConfig parser.
* Promote `chronosphere_consumption_config` resource from unstable to `/v1`.
* Promote `chronosphere_consumption_budget` resource from unstable to `/v1`.
* Add `span_tag` field to `chronosphere_derived_label` resource.

## v1.12.0

Added:
* Add unstable `chronosphere_consumption_config` resource for configuring telemetry data partitions.
* Add unstable `chronosphere_consumption_budget` resource for configuring telemetry data partitions.
* Update parsing support in `chronosphere_log_ingest_config` resource.

Deprecated:
* Deprecate `permissive` in `chronosphere_rollup_rule` resource.

## v1.11.0

Added:
* Add timeslice indicator support to `chronosphere_slo` resource with `custom_timeslice_indicator` field.

## v1.10.0

Added:
* Add enable burn rate alerting field to the unstable `chronosphere_slo` resource.
* Add time window to the unstable `chronosphere_slo` resource.
* Moved `chronosphere_slo` resource from stable to v1 API.
* Add `log_allocation_config` from model conversion
* Add `chronosphere_log_ingest_config` resource.

Removed:
* Remove query less SLO fields from unstable `chronosphere_slo` resource.
* Remove `reporting_windows` from unstable `chronosphere_slo` resource.

## 1.9.0

Removed:
* Remove deprecated low value field from unstable `chronosphere_slo` resource.
* Deprecated queryless additional_promql_filters in unstable `chronosphere_slo` resource.

Added:
* Add burn rate configs to the unstable `chronosphere_slo` resource.
* Add SLI level additional_promql_filters to the unstable `chronosphere_slo` resource.

## v1.8.0

Added:
* Add `priority_thresholds` to `chronosphere_resource_pools_config` pools.

## v1.7.0

Added:
* Adds support for logging query in the `chronosphere_monitor` resource.
* Adds support for custom dimension labels in the `chronosphere_slo` resource.
* Add v1 `chronosphere_logging_allocation_config` resource
* Add support for `is_root_span` field in common trace span filter type.
* Allow disabling dry-run via provider configuration `disable_dryrun`.


Fixed:
* Fix dry-run for `chronosphere_recording_rule` with `bucket_slug` and `execution_group`.

## 1.6.2

Added:
* Implemented support for signal grouping in the `chronosphere_slo` resource.

## v1.6.1

Added:
* Add unstable `chronosphere_slo` resource.

Fixed:
* Fix `chronosphere_resource_pools_config` error when default pool is not set.

## v1.6.0

Added:
* Adds support for `labels` in `chronosphere_dashboard`
* Allow `chronosphere_notification_policy` resources without a `team_id`.

Fixed:
* Support dry-run validation of monitor prometheus queries that contain
  dynamic expressions that aren't known at plan time.

## v1.5.1

Fixed:
 * Allow creating `chronosphere_slack_notifier` with actions without `action_confirm_text`.
 * Fix `chronosphere_rollup_rule` and `chronosphere_mapping_rule` diff after applying
   a rule without an interval or storage policy.

## v1.5.0

Added:
* Add `high_priority_filter` and `low_priority_filter` to unstable `chronosphere_log_allocation_config`.
* Add `fixed_value` in v1 `chronosphere_resource_pools_config.pools[].allocation`.

Fixed:
* Remove invalid fields from `chronosphere_dataset`, `chronosphere_trace_tail_sampling_rules`, `chronosphere_trace_metrics_rule` resources.

Deprecated:
* `allocation` in v1 `chronosphere_resource_pools_config.default_pool`, as this can be derived instead.

## v1.4.0

Added:
* Add v1 `chronosphere_logscale_alert` resource.
* Add v1 `chronosphere_logscale_action` resource.
* Add v1 `chronosphere_otel_metrics_ingestion` resource.

## v1.3.0

Added:
* Add unstable `chronosphere_logscale_alert` resource.
* Add unstable `chronosphere_logscale_action` resource.
* Add unstable `chronosphere_log_allocation_config` resource.
* Add support for `LOGS` type `dataset` resource.

## v1.2.0

Added:
 * Add server-side dry-run validation support for `chronosphere_trace_metrics_rule`.
 * Add `group_by` to `notification_routes` in `notification_policy` resource.

Fixed:
 * Reduce plan errors caused by dry-run concurrency.

## v1.1.0

Added:
 * Add unstable `chronosphere_otel_metrics_ingestion` resource.
 * Add server-side validation support for `chronosphere_trace_tail_sampling_rules`

Deprecated:
 * `proxy_url` is deprecated in alert receivers.
 * `chronosphere_mapping_rule.drop_timestamp` is deprecated.

Bug fixes:
* Fixed bug where `chronosphere_resource_pools_config` would not allow certain combinations
  of allocation percents due to float arithmetic not adding to exactly 100%. TF now relies
  on server-side validation of pools.

## v1.0.0

Initial public release for terraform-provider-chronosphere.

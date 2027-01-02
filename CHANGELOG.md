# Changelog

## 2027-01-02

### Added

- `marketplace_offering`: new attribute `plugin_options.dns_enabled`
- `openstack_floating_ip`: new attribute `dns_domain`
- `openstack_floating_ip`: new attribute `dns_name`

## 2026-12-31

### Added

- `structure_customer`: new attribute `membership_review_emails`
- `structure_customer`: new attribute `membership_review_enabled`
- `structure_customer`: new attribute `membership_review_popup`
- `structure_project`: new attribute `customer_membership_review_enabled`
- `structure_project`: new attribute `membership_review_enabled`

## 2026-12-30

### Added

- `marketplace_offering`: new attribute `plugin_options.bill_flavor_gpus`
- `openstack_flavor`: new attribute `pci_aliases`

## 2026-12-28

### Added

- `structure_project`: new attribute `team`

## 2026-12-25

### Added

- `marketplace_order`: new attribute `award.requested_offering_uuid`
- `marketplace_resource`: new attribute `award`
- `marketplace_resource`: new attribute `order_in_progress.award.requested_offering_uuid`

## 2026-12-24

### Added

- `openstack_instance`: new attribute `stored_user_data`

## 2026-12-21

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `total_cost_estimated`
- `marketplace_offering`: removed attribute `total_cost`
- `marketplace_offering`: removed attribute `total_customers`

## 2026-12-19

### Added

- `marketplace_resource`: new attribute `delivery_problems`

## 2026-12-17

### Added

- `marketplace_offering`: new attribute `plugin_options.software_requests_enabled`
- `marketplace_offering`: new attribute `software_catalogs.tracks_installation`

## 2026-12-17

### Added

- `marketplace_offering`: new attribute `organization_groups.backend_id`
- `marketplace_offering`: new attribute `plans.organization_groups.backend_id`
- `structure_customer`: new attribute `organization_groups.backend_id`

## 2026-12-15

### Added

- `marketplace_offering`: new attribute `user_uses_offering`

## 2026-12-11

### Added

- `structure_customer`: new attribute `project_billing_visibility`
- `structure_project`: new attribute `customer_project_billing_visibility`

## 2026-12-09

### Added

- `structure_customer`: new attribute `allow_project_invitations_before_start`

## 2026-12-08

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `plugin_options.release_label`
- `marketplace_offering`: removed attribute `plugin_options.release_required`

## 2026-12-07

### Added

- `marketplace_offering`: new attribute `plugin_options.release_allow_downgrade`
- `marketplace_offering`: new attribute `plugin_options.release_label`
- `marketplace_offering`: new attribute `plugin_options.release_minimum_stability`
- `marketplace_offering`: new attribute `plugin_options.release_required`
- `marketplace_offering`: new attribute `plugin_options.release_upgrade_policy`
- `marketplace_offering`: new attribute `plugin_options.releases_enabled`
- `marketplace_resource`: new attribute `offering_release_settings`

## 2026-12-03

### Added

- `marketplace_offering`: new attribute `aggregated_offering_count`

## 2026-12-02

### Added

- `openstack_tenant`: new attribute `default_external_network_id`
- `openstack_tenant`: new attribute `default_external_network_source`

## 2026-12-02

### Added

- `marketplace_offering`: new attribute `plugin_options.ticket_description_format`
- `marketplace_order`: new attribute `auto_approved_by_rule_scope`
- `marketplace_resource`: new attribute `order_in_progress.auto_approved_by_rule_scope`
- `openstack_instance`: new attribute `floating_ips.external_network`

## 2026-12-01

### Added

- `marketplace_offering`: new attribute `plugin_options.is_order_start_date_required`

## 2026-11-30

### Added

- `marketplace_offering`: new attribute `supplier_details`

## 2026-11-30

### Added

- `marketplace_offering`: new attribute `plugin_options.limit_decrease_policy`

## 2026-11-30

### Added

- `marketplace_offering`: new attribute `plugin_options.include_purchase_orders_in_operator_report`

## 2026-11-27

### Added

- `marketplace_offering`: new attribute `plugin_options.bill_inactive_instances`
- `marketplace_offering`: new attribute `plugin_options.grace_period_days`
- `marketplace_resource`: new attribute `grace_period_end_date`
- `marketplace_resource`: new attribute `is_in_grace_period`

## 2026-11-26

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `template_name`
- `marketplace_offering`: removed attribute `template_uuid`
- `marketplace_offering`: removed attribute `template_version`

## 2026-11-26

### Added

- `marketplace_offering`: new attribute `plugin_options.renewal_limit_decrease_policy`

## 2026-11-26

### Added

- `marketplace_order`: new attribute `option_secrets`
- `marketplace_resource`: new attribute `option_secrets`
- `marketplace_resource`: new attribute `order_in_progress.option_secrets`

## 2026-11-25

### Added

- `marketplace_offering`: new attribute `template_name`
- `marketplace_offering`: new attribute `template_uuid`
- `marketplace_offering`: new attribute `template_version`

## 2026-11-24

### Added

- `openstack_port`: new attribute `floating_ip_addresses`

## 2026-11-21

### Added

- `marketplace_offering`: new attribute `components.limit_increase_only`
- `marketplace_resource`: new attribute `offering_components.limit_increase_only`

## 2026-11-20

### Added

- `marketplace_offering`: new attribute `plugin_options.scim_login_port`

## 2026-11-19

### Added

- New data source `marketplace_resource_api_key`
- New data source `marketplace_resource_api_keys`
- New ephemeral resource `ephemeral.marketplace_resource_api_key`
- `marketplace_offering`: new attribute `plugin_options.pre_flight_check_enabled`

## 2026-11-18

### Added

- `marketplace_offering`: new attribute `plugin_options.enable_s3_browser`
- `marketplace_offering`: new attribute `plugin_options.s3_browser_flavor`

## 2026-11-13

### Added

- `marketplace_offering`: new attribute `plugin_options.resource_expiration_reminders`

## 2026-11-11

### Added

- `marketplace_resource`: new attribute `api_key_counts`

## 2026-11-10

### Added

- `marketplace_offering`: new attribute `plugin_options.show_order_period_totals`

## 2026-11-06

### Added

- `marketplace_order`: new attribute `award`
- `marketplace_resource`: new attribute `order_in_progress.award`
- `structure_project`: new attribute `awarded_proposal`

## 2026-11-06

### Added

- `openstack_volume_type`: new attribute `is_public`

## v8.1.4

### ⚠️ Breaking changes

- `marketplace_order`: attribute `callback_url` no longer has a server-side default
- `marketplace_resource`: removed attribute `order_in_progress.callback_url`

## 2026-11-03

### Added

- `marketplace_offering`: new attribute `plugin_options.firecrest_api_url`
- `marketplace_offering`: new attribute `plugin_options.firecrest_system_name`
- `marketplace_offering`: new attribute `plugin_options.slurm_maintenance_sync_enabled`
- `marketplace_offering`: new attribute `plugin_options.slurm_monitor_api_url`
- `marketplace_offering`: new attribute `plugin_options.slurm_monitor_cluster_name`

## 2026-11-01

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `google_calendar_is_public`
- `marketplace_offering`: removed attribute `google_calendar_link`
- `openstack_port`: attribute `allowed_address_pairs` is now computed (read-only)

### Added

- `marketplace_offering`: new attribute `components.spending_limit_periods`
- `marketplace_offering`: new attribute `plugin_options.api_key_daily_usage`
- `marketplace_offering`: new attribute `plugin_options.api_key_limits`
- `marketplace_offering`: new attribute `plugin_options.display_prepaid_limits_as_total`
- `marketplace_offering`: new attribute `plugin_options.instance_metrics_enabled`
- `marketplace_offering`: new attribute `plugin_options.instance_metrics_poll_interval_minutes`
- `marketplace_offering`: new attribute `plugin_options.instance_metrics`
- `marketplace_offering`: new attribute `qos_profiles.max_tres_mins_per_job`
- `marketplace_order`: new attribute `spending_limits`
- `marketplace_resource`: new attribute `display_limits`
- `marketplace_resource`: new attribute `offering_components.spending_limit_periods`
- `marketplace_resource`: new attribute `prepaid_total_component_types`
- `marketplace_resource`: new attribute `spending_limit_status`
- `marketplace_resource`: new attribute `spending_limits`
- `marketplace_resource`: new attribute `terminated_at`
- `marketplace_resource`: new attribute `usage_limit_resumes_at`
- `structure_customer`: new attribute `invoice_emails`
- `structure_customer`: new attribute `is_private_person`
- `structure_customer`: new attribute `user_assurance_levels`
- `structure_customer`: new attribute `user_nationalities`
- `structure_customer`: new attribute `user_organization_types`
- `structure_customer`: new attribute `vat_code_verified`
- `structure_customer`: new attribute `vat_percent`
- `structure_customer`: new attribute `vat_rule`
- `structure_project`: new attribute `project_metadata.likert_high_label`
- `structure_project`: new attribute `project_metadata.likert_low_label`
- `structure_project`: new attribute `project_metadata.likert_scale_length`
- `structure_project`: new attribute `project_metadata.max_value`
- `structure_project`: new attribute `project_metadata.min_value`
- `structure_project`: new attribute `user_assurance_levels`
- `structure_project`: new attribute `user_nationalities`
- `structure_project`: new attribute `user_organization_types`

## 2026-11-01

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `components.spending_limit_periods`
- `marketplace_offering`: removed attribute `plugin_options.api_key_daily_usage`
- `marketplace_offering`: removed attribute `plugin_options.api_key_limits`
- `marketplace_offering`: removed attribute `plugin_options.display_prepaid_limits_as_total`
- `marketplace_offering`: removed attribute `plugin_options.instance_metrics_enabled`
- `marketplace_offering`: removed attribute `plugin_options.instance_metrics_poll_interval_minutes`
- `marketplace_offering`: removed attribute `plugin_options.instance_metrics`
- `marketplace_offering`: removed attribute `qos_profiles.max_tres_mins_per_job`
- `marketplace_order`: removed attribute `spending_limits`
- `marketplace_resource`: removed attribute `display_limits`
- `marketplace_resource`: removed attribute `offering_components.spending_limit_periods`
- `marketplace_resource`: removed attribute `prepaid_total_component_types`
- `marketplace_resource`: removed attribute `spending_limit_status`
- `marketplace_resource`: removed attribute `spending_limits`
- `marketplace_resource`: removed attribute `usage_limit_resumes_at`
- `structure_customer`: removed attribute `invoice_emails`
- `structure_customer`: removed attribute `is_private_person`
- `structure_customer`: removed attribute `vat_code_verified`
- `structure_customer`: removed attribute `vat_percent`
- `structure_customer`: removed attribute `vat_rule`
- `structure_project`: removed attribute `project_metadata.likert_high_label`
- `structure_project`: removed attribute `project_metadata.likert_low_label`
- `structure_project`: removed attribute `project_metadata.likert_scale_length`
- `structure_project`: removed attribute `project_metadata.max_value`
- `structure_project`: removed attribute `project_metadata.min_value`

### Added

- `marketplace_offering`: new attribute `google_calendar_is_public`
- `marketplace_offering`: new attribute `google_calendar_link`

## 2026-10-29

### Added

- `marketplace_offering`: new attribute `qos_profiles.max_tres_mins_per_job`

## 2026-10-27

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `google_calendar_is_public`
- `marketplace_offering`: removed attribute `google_calendar_link`

### Added

- `marketplace_offering`: new attribute `components.spending_limit_periods`
- `marketplace_offering`: new attribute `plugin_options.api_key_daily_usage`
- `marketplace_offering`: new attribute `plugin_options.api_key_limits`
- `marketplace_offering`: new attribute `plugin_options.display_prepaid_limits_as_total`
- `marketplace_offering`: new attribute `plugin_options.instance_metrics_enabled`
- `marketplace_offering`: new attribute `plugin_options.instance_metrics_poll_interval_minutes`
- `marketplace_offering`: new attribute `plugin_options.instance_metrics`
- `marketplace_order`: new attribute `spending_limits`
- `marketplace_resource`: new attribute `display_limits`
- `marketplace_resource`: new attribute `offering_components.spending_limit_periods`
- `marketplace_resource`: new attribute `prepaid_total_component_types`
- `marketplace_resource`: new attribute `spending_limit_status`
- `marketplace_resource`: new attribute `spending_limits`
- `marketplace_resource`: new attribute `usage_limit_resumes_at`
- `structure_customer`: new attribute `invoice_emails`
- `structure_customer`: new attribute `is_private_person`
- `structure_customer`: new attribute `vat_code_verified`
- `structure_customer`: new attribute `vat_percent`
- `structure_customer`: new attribute `vat_rule`
- `structure_project`: new attribute `project_metadata.likert_high_label`
- `structure_project`: new attribute `project_metadata.likert_low_label`
- `structure_project`: new attribute `project_metadata.likert_scale_length`
- `structure_project`: new attribute `project_metadata.max_value`
- `structure_project`: new attribute `project_metadata.min_value`

## 2026-10-27

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `components.spending_limit_periods`
- `marketplace_offering`: removed attribute `plugin_options.api_key_daily_usage`
- `marketplace_offering`: removed attribute `plugin_options.api_key_limits`
- `marketplace_offering`: removed attribute `plugin_options.display_prepaid_limits_as_total`
- `marketplace_order`: removed attribute `spending_limits`
- `marketplace_resource`: removed attribute `display_limits`
- `marketplace_resource`: removed attribute `offering_components.spending_limit_periods`
- `marketplace_resource`: removed attribute `prepaid_total_component_types`
- `marketplace_resource`: removed attribute `spending_limit_status`
- `marketplace_resource`: removed attribute `spending_limits`
- `marketplace_resource`: removed attribute `usage_limit_resumes_at`
- `structure_customer`: removed attribute `invoice_emails`
- `structure_customer`: removed attribute `is_private_person`
- `structure_customer`: removed attribute `vat_code_verified`
- `structure_customer`: removed attribute `vat_percent`
- `structure_customer`: removed attribute `vat_rule`

### Added

- `marketplace_offering`: new attribute `google_calendar_is_public`
- `marketplace_offering`: new attribute `google_calendar_link`

## 2026-10-24

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `google_calendar_is_public`
- `marketplace_offering`: removed attribute `google_calendar_link`

## 2026-10-23

### Added

- `marketplace_offering`: new attribute `plugin_options.display_prepaid_limits_as_total`
- `marketplace_resource`: new attribute `prepaid_total_component_types`

## 2026-10-23

### Added

- `marketplace_offering`: new attribute `components.spending_limit_periods`
- `marketplace_offering`: new attribute `plugin_options.api_key_daily_usage`
- `marketplace_offering`: new attribute `plugin_options.api_key_limits`
- `marketplace_order`: new attribute `spending_limits`
- `marketplace_resource`: new attribute `offering_components.spending_limit_periods`
- `marketplace_resource`: new attribute `spending_limit_status`
- `marketplace_resource`: new attribute `spending_limits`
- `marketplace_resource`: new attribute `usage_limit_resumes_at`

## 2026-10-16

### Added

- `structure_customer`: new attribute `invoice_emails`

## 2026-10-15

### Added

- `marketplace_resource`: new attribute `display_limits`

## 2026-10-14

### Added

- `structure_customer`: new attribute `is_private_person`
- `structure_customer`: new attribute `vat_code_verified`
- `structure_customer`: new attribute `vat_percent`
- `structure_customer`: new attribute `vat_rule`

## v8.1.3

### Added

- `marketplace_offering`: new attribute `plugin_options.scim_login_nodes`

## 2026-10-06

### Added

- `openstack_subnet`: new attribute `tenant_is_managed`

## 2026-10-06

### Added

- `openstack_network`: new attribute `tenant_is_managed`
- `openstack_tenant`: new attribute `is_managed`

## 2026-10-04

### Added

- `structure_project`: new attribute `has_metrics`

## 2026-10-03

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Int64` to `types.Float64`
- `openstack_port`: attribute `security_groups.name` is now computed (read-only)
- `openstack_port`: attribute `security_groups.url` is now required

### Added

- `marketplace_offering`: new attribute `account_settings`
- `marketplace_offering`: new attribute `billing_mode_components`
- `marketplace_offering`: new attribute `billing_period_applies`
- `marketplace_offering`: new attribute `can_update_integration`
- `marketplace_offering`: new attribute `can_update_options`
- `marketplace_offering`: new attribute `compliance_checklist_details`
- `marketplace_offering`: new attribute `components.limit_decimal_places`
- `marketplace_offering`: new attribute `plans.billing_mode`
- `marketplace_offering`: new attribute `plans.components.billing_type`
- `marketplace_offering`: new attribute `plans.components.is_prepaid`
- `marketplace_offering`: new attribute `plans.components.limit_period`
- `marketplace_offering`: new attribute `plugin_options.account_scope`
- `marketplace_offering`: new attribute `plugin_options.enable_api_key_provisioning`
- `marketplace_offering`: new attribute `plugin_options.enable_resource_limit_change_requests`
- `marketplace_offering`: new attribute `plugin_options.enable_scim_entitlements`
- `marketplace_offering`: new attribute `plugin_options.heappe_identifier`
- `marketplace_offering`: new attribute `plugin_options.hide_api_keys_tab`
- `marketplace_offering`: new attribute `plugin_options.uses_robot_accounts`
- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `marketplace_offering`: new attribute `software_catalogs.catalog.supports_cpu_target_restrictions`
- `marketplace_offering`: new attribute `user_has_offering_user`
- `marketplace_order`: new attribute `new_plan_billing_mode`
- `marketplace_order`: new attribute `old_plan_billing_mode`
- `marketplace_order`: new attribute `resource_end_date`
- `marketplace_resource`: new attribute `offering_account_settings`
- `marketplace_resource`: new attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: new attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.resource_end_date`
- `marketplace_resource`: new attribute `project_start_date`
- `openstack_instance`: new attribute `ports.security_groups.instance_count`
- `openstack_network`: new attribute `subnets.ipv6_address_mode`
- `openstack_network`: new attribute `subnets.ipv6_ra_mode`
- `openstack_security_group`: new attribute `instance_count`
- `openstack_subnet`: new attribute `ipv6_address_mode`
- `openstack_subnet`: new attribute `ipv6_ra_mode`
- `openstack_subnet`: new attribute `router_name`
- `openstack_subnet`: new attribute `router_uuid`
- `openstack_subnet`: new attribute `router`
- `openstack_subnet`: new attribute `skip_router_connection`
- `structure_customer`: new attribute `is_service_provider_manager_only`

## 2026-10-02

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: removed attribute `account_settings`
- `marketplace_offering`: removed attribute `billing_mode_components`
- `marketplace_offering`: removed attribute `billing_period_applies`
- `marketplace_offering`: removed attribute `can_update_integration`
- `marketplace_offering`: removed attribute `can_update_options`
- `marketplace_offering`: removed attribute `compliance_checklist_details`
- `marketplace_offering`: removed attribute `components.limit_decimal_places`
- `marketplace_offering`: removed attribute `plans.billing_mode`
- `marketplace_offering`: removed attribute `plans.components.billing_type`
- `marketplace_offering`: removed attribute `plans.components.is_prepaid`
- `marketplace_offering`: removed attribute `plans.components.limit_period`
- `marketplace_offering`: removed attribute `plugin_options.account_scope`
- `marketplace_offering`: removed attribute `plugin_options.enable_api_key_provisioning`
- `marketplace_offering`: removed attribute `plugin_options.enable_resource_limit_change_requests`
- `marketplace_offering`: removed attribute `plugin_options.enable_scim_entitlements`
- `marketplace_offering`: removed attribute `plugin_options.heappe_identifier`
- `marketplace_offering`: removed attribute `plugin_options.hide_api_keys_tab`
- `marketplace_offering`: removed attribute `plugin_options.uses_robot_accounts`
- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `marketplace_offering`: removed attribute `software_catalogs.catalog.supports_cpu_target_restrictions`
- `marketplace_offering`: removed attribute `user_has_offering_user`
- `marketplace_order`: removed attribute `new_plan_billing_mode`
- `marketplace_order`: removed attribute `old_plan_billing_mode`
- `marketplace_order`: removed attribute `resource_end_date`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: removed attribute `offering_account_settings`
- `marketplace_resource`: removed attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: removed attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.resource_end_date`
- `marketplace_resource`: removed attribute `project_start_date`
- `openstack_instance`: removed attribute `ports.security_groups.instance_count`
- `openstack_network`: removed attribute `subnets.ipv6_address_mode`
- `openstack_network`: removed attribute `subnets.ipv6_ra_mode`
- `openstack_port`: attribute `security_groups.name` is now required
- `openstack_port`: attribute `security_groups.url` is now computed (read-only)
- `openstack_security_group`: removed attribute `instance_count`
- `openstack_subnet`: removed attribute `ipv6_address_mode`
- `openstack_subnet`: removed attribute `ipv6_ra_mode`
- `openstack_subnet`: removed attribute `router_name`
- `openstack_subnet`: removed attribute `router_uuid`
- `openstack_subnet`: removed attribute `router`
- `openstack_subnet`: removed attribute `skip_router_connection`
- `structure_customer`: removed attribute `is_service_provider_manager_only`

## 2026-10-02

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Int64` to `types.Float64`
- `openstack_port`: attribute `security_groups.name` is now computed (read-only)
- `openstack_port`: attribute `security_groups.url` is now required

### Added

- `marketplace_offering`: new attribute `account_settings`
- `marketplace_offering`: new attribute `billing_mode_components`
- `marketplace_offering`: new attribute `billing_period_applies`
- `marketplace_offering`: new attribute `can_update_integration`
- `marketplace_offering`: new attribute `can_update_options`
- `marketplace_offering`: new attribute `compliance_checklist_details`
- `marketplace_offering`: new attribute `components.limit_decimal_places`
- `marketplace_offering`: new attribute `plans.billing_mode`
- `marketplace_offering`: new attribute `plans.components.billing_type`
- `marketplace_offering`: new attribute `plans.components.is_prepaid`
- `marketplace_offering`: new attribute `plans.components.limit_period`
- `marketplace_offering`: new attribute `plugin_options.account_scope`
- `marketplace_offering`: new attribute `plugin_options.enable_api_key_provisioning`
- `marketplace_offering`: new attribute `plugin_options.enable_resource_limit_change_requests`
- `marketplace_offering`: new attribute `plugin_options.enable_scim_entitlements`
- `marketplace_offering`: new attribute `plugin_options.heappe_identifier`
- `marketplace_offering`: new attribute `plugin_options.hide_api_keys_tab`
- `marketplace_offering`: new attribute `plugin_options.uses_robot_accounts`
- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `marketplace_offering`: new attribute `software_catalogs.catalog.supports_cpu_target_restrictions`
- `marketplace_offering`: new attribute `user_has_offering_user`
- `marketplace_order`: new attribute `new_plan_billing_mode`
- `marketplace_order`: new attribute `old_plan_billing_mode`
- `marketplace_order`: new attribute `resource_end_date`
- `marketplace_resource`: new attribute `offering_account_settings`
- `marketplace_resource`: new attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: new attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.resource_end_date`
- `marketplace_resource`: new attribute `project_start_date`
- `openstack_instance`: new attribute `ports.security_groups.instance_count`
- `openstack_network`: new attribute `subnets.ipv6_address_mode`
- `openstack_network`: new attribute `subnets.ipv6_ra_mode`
- `openstack_security_group`: new attribute `instance_count`
- `openstack_subnet`: new attribute `ipv6_address_mode`
- `openstack_subnet`: new attribute `ipv6_ra_mode`
- `openstack_subnet`: new attribute `router_name`
- `openstack_subnet`: new attribute `router_uuid`
- `openstack_subnet`: new attribute `router`
- `openstack_subnet`: new attribute `skip_router_connection`
- `structure_customer`: new attribute `is_service_provider_manager_only`

## 2026-10-02

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: removed attribute `account_settings`
- `marketplace_offering`: removed attribute `billing_mode_components`
- `marketplace_offering`: removed attribute `billing_period_applies`
- `marketplace_offering`: removed attribute `can_update_integration`
- `marketplace_offering`: removed attribute `can_update_options`
- `marketplace_offering`: removed attribute `compliance_checklist_details`
- `marketplace_offering`: removed attribute `components.limit_decimal_places`
- `marketplace_offering`: removed attribute `plans.billing_mode`
- `marketplace_offering`: removed attribute `plans.components.billing_type`
- `marketplace_offering`: removed attribute `plans.components.is_prepaid`
- `marketplace_offering`: removed attribute `plans.components.limit_period`
- `marketplace_offering`: removed attribute `plugin_options.account_scope`
- `marketplace_offering`: removed attribute `plugin_options.enable_api_key_provisioning`
- `marketplace_offering`: removed attribute `plugin_options.enable_resource_limit_change_requests`
- `marketplace_offering`: removed attribute `plugin_options.enable_scim_entitlements`
- `marketplace_offering`: removed attribute `plugin_options.heappe_identifier`
- `marketplace_offering`: removed attribute `plugin_options.hide_api_keys_tab`
- `marketplace_offering`: removed attribute `plugin_options.uses_robot_accounts`
- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `marketplace_offering`: removed attribute `software_catalogs.catalog.supports_cpu_target_restrictions`
- `marketplace_offering`: removed attribute `user_has_offering_user`
- `marketplace_order`: removed attribute `new_plan_billing_mode`
- `marketplace_order`: removed attribute `old_plan_billing_mode`
- `marketplace_order`: removed attribute `resource_end_date`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: removed attribute `offering_account_settings`
- `marketplace_resource`: removed attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: removed attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.resource_end_date`
- `marketplace_resource`: removed attribute `project_start_date`
- `openstack_instance`: removed attribute `ports.security_groups.instance_count`
- `openstack_network`: removed attribute `subnets.ipv6_address_mode`
- `openstack_network`: removed attribute `subnets.ipv6_ra_mode`
- `openstack_security_group`: removed attribute `instance_count`
- `openstack_subnet`: removed attribute `ipv6_address_mode`
- `openstack_subnet`: removed attribute `ipv6_ra_mode`
- `openstack_subnet`: removed attribute `router_name`
- `openstack_subnet`: removed attribute `router_uuid`
- `openstack_subnet`: removed attribute `router`
- `openstack_subnet`: removed attribute `skip_router_connection`
- `structure_customer`: removed attribute `is_service_provider_manager_only`

## 2026-10-02

### Added

- `marketplace_offering`: new attribute `plugin_options.enable_api_key_provisioning`
- `marketplace_offering`: new attribute `plugin_options.hide_api_keys_tab`

## 2026-10-02

### Added

- `marketplace_offering`: new attribute `software_catalogs.catalog.supports_cpu_target_restrictions`

## 2026-09-27

### Added

- `marketplace_offering`: new attribute `compliance_checklist_details`

## 2026-09-25

### Added

- `marketplace_offering`: new attribute `plugin_options.uses_robot_accounts`

## 2026-09-18

### Added

- `marketplace_offering`: new attribute `plugin_options.enable_scim_entitlements`

## 2026-09-17

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Int64` to `types.Float64`

### Added

- `marketplace_offering`: new attribute `account_settings`
- `marketplace_offering`: new attribute `billing_mode_components`
- `marketplace_offering`: new attribute `billing_period_applies`
- `marketplace_offering`: new attribute `can_update_integration`
- `marketplace_offering`: new attribute `can_update_options`
- `marketplace_offering`: new attribute `components.limit_decimal_places`
- `marketplace_offering`: new attribute `plans.billing_mode`
- `marketplace_offering`: new attribute `plans.components.billing_type`
- `marketplace_offering`: new attribute `plans.components.is_prepaid`
- `marketplace_offering`: new attribute `plans.components.limit_period`
- `marketplace_offering`: new attribute `plugin_options.account_scope`
- `marketplace_offering`: new attribute `plugin_options.enable_resource_limit_change_requests`
- `marketplace_offering`: new attribute `plugin_options.heappe_identifier`
- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `marketplace_offering`: new attribute `user_has_offering_user`
- `marketplace_order`: new attribute `new_plan_billing_mode`
- `marketplace_order`: new attribute `old_plan_billing_mode`
- `marketplace_order`: new attribute `resource_end_date`
- `marketplace_resource`: new attribute `offering_account_settings`
- `marketplace_resource`: new attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: new attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.resource_end_date`
- `marketplace_resource`: new attribute `project_start_date`
- `openstack_instance`: new attribute `ports.security_groups.instance_count`
- `openstack_network`: new attribute `subnets.ipv6_address_mode`
- `openstack_network`: new attribute `subnets.ipv6_ra_mode`
- `openstack_security_group`: new attribute `instance_count`
- `openstack_subnet`: new attribute `ipv6_address_mode`
- `openstack_subnet`: new attribute `ipv6_ra_mode`
- `openstack_subnet`: new attribute `router_name`
- `openstack_subnet`: new attribute `router_uuid`
- `openstack_subnet`: new attribute `router`
- `openstack_subnet`: new attribute `skip_router_connection`
- `structure_customer`: new attribute `is_service_provider_manager_only`

## 2026-09-17

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: removed attribute `account_settings`
- `marketplace_offering`: removed attribute `billing_mode_components`
- `marketplace_offering`: removed attribute `billing_period_applies`
- `marketplace_offering`: removed attribute `can_update_integration`
- `marketplace_offering`: removed attribute `can_update_options`
- `marketplace_offering`: removed attribute `components.limit_decimal_places`
- `marketplace_offering`: removed attribute `plans.billing_mode`
- `marketplace_offering`: removed attribute `plans.components.billing_type`
- `marketplace_offering`: removed attribute `plans.components.is_prepaid`
- `marketplace_offering`: removed attribute `plans.components.limit_period`
- `marketplace_offering`: removed attribute `plugin_options.account_scope`
- `marketplace_offering`: removed attribute `plugin_options.enable_resource_limit_change_requests`
- `marketplace_offering`: removed attribute `plugin_options.heappe_identifier`
- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `marketplace_offering`: removed attribute `user_has_offering_user`
- `marketplace_order`: removed attribute `new_plan_billing_mode`
- `marketplace_order`: removed attribute `old_plan_billing_mode`
- `marketplace_order`: removed attribute `resource_end_date`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: removed attribute `offering_account_settings`
- `marketplace_resource`: removed attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: removed attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.resource_end_date`
- `marketplace_resource`: removed attribute `project_start_date`
- `openstack_instance`: removed attribute `ports.security_groups.instance_count`
- `openstack_network`: removed attribute `subnets.ipv6_address_mode`
- `openstack_network`: removed attribute `subnets.ipv6_ra_mode`
- `openstack_security_group`: removed attribute `instance_count`
- `openstack_subnet`: removed attribute `ipv6_address_mode`
- `openstack_subnet`: removed attribute `ipv6_ra_mode`
- `openstack_subnet`: removed attribute `router_name`
- `openstack_subnet`: removed attribute `router_uuid`
- `openstack_subnet`: removed attribute `router`
- `openstack_subnet`: removed attribute `skip_router_connection`
- `structure_customer`: removed attribute `is_service_provider_manager_only`

### Added

- `structure_customer`: new attribute `latitude`
- `structure_customer`: new attribute `longitude`
- `structure_customer`: new attribute `user_affiliations`
- `structure_customer`: new attribute `user_email_patterns`
- `structure_customer`: new attribute `user_identity_sources`
- `structure_project`: new attribute `user_affiliations`
- `structure_project`: new attribute `user_email_patterns`
- `structure_project`: new attribute `user_identity_sources`

## 2026-09-15

### Added

- `marketplace_offering`: new attribute `account_settings`
- `marketplace_order`: new attribute `resource_end_date`
- `marketplace_resource`: new attribute `offering_account_settings`
- `marketplace_resource`: new attribute `order_in_progress.resource_end_date`
- `openstack_network`: new attribute `subnets.ipv6_address_mode`
- `openstack_network`: new attribute `subnets.ipv6_ra_mode`
- `openstack_subnet`: new attribute `ipv6_address_mode`
- `openstack_subnet`: new attribute `ipv6_ra_mode`

## 2026-09-15

### Added

- `marketplace_offering`: new attribute `plugin_options.heappe_identifier`

## 2026-09-14

### Added

- `marketplace_offering`: new attribute `plugin_options.enable_resource_limit_change_requests`
- `structure_customer`: new attribute `is_service_provider_manager_only`

## 2026-09-12

### Added

- `marketplace_offering`: new attribute `billing_mode_components`

## 2026-09-10

### Added

- `marketplace_offering`: new attribute `plugin_options.account_scope`

## 2026-09-09

### Added

- `openstack_subnet`: new attribute `skip_router_connection`

## 2026-09-08

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Int64` to `types.Float64`

### Added

- `marketplace_offering`: new attribute `billing_period_applies`
- `marketplace_offering`: new attribute `can_update_integration`
- `marketplace_offering`: new attribute `can_update_options`
- `marketplace_offering`: new attribute `components.limit_decimal_places`
- `marketplace_offering`: new attribute `plans.billing_mode`
- `marketplace_offering`: new attribute `plans.components.billing_type`
- `marketplace_offering`: new attribute `plans.components.is_prepaid`
- `marketplace_offering`: new attribute `plans.components.limit_period`
- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `marketplace_offering`: new attribute `user_has_offering_user`
- `marketplace_order`: new attribute `new_plan_billing_mode`
- `marketplace_order`: new attribute `old_plan_billing_mode`
- `marketplace_resource`: new attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: new attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: new attribute `project_start_date`
- `openstack_instance`: new attribute `ports.security_groups.instance_count`
- `openstack_security_group`: new attribute `instance_count`
- `openstack_subnet`: new attribute `router_name`
- `openstack_subnet`: new attribute `router_uuid`
- `openstack_subnet`: new attribute `router`

## 2026-09-08

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_offering`: removed attribute `billing_period_applies`
- `marketplace_offering`: removed attribute `can_update_integration`
- `marketplace_offering`: removed attribute `can_update_options`
- `marketplace_offering`: removed attribute `components.limit_decimal_places`
- `marketplace_offering`: removed attribute `plans.billing_mode`
- `marketplace_offering`: removed attribute `plans.components.billing_type`
- `marketplace_offering`: removed attribute `plans.components.is_prepaid`
- `marketplace_offering`: removed attribute `plans.components.limit_period`
- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `marketplace_offering`: removed attribute `user_has_offering_user`
- `marketplace_order`: removed attribute `new_plan_billing_mode`
- `marketplace_order`: removed attribute `old_plan_billing_mode`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Float64` to `types.Int64`
- `marketplace_resource`: removed attribute `offering_components.limit_decimal_places`
- `marketplace_resource`: removed attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: removed attribute `order_in_progress.old_plan_billing_mode`
- `marketplace_resource`: removed attribute `project_start_date`
- `openstack_instance`: removed attribute `ports.security_groups.instance_count`
- `openstack_security_group`: removed attribute `instance_count`
- `openstack_subnet`: removed attribute `router_name`
- `openstack_subnet`: removed attribute `router_uuid`
- `openstack_subnet`: removed attribute `router`

## 2026-09-08

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_offering`: attribute `components.min_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.default_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.limit_amount` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_available_limit` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.max_value` type changed from `types.Int64` to `types.Float64`
- `marketplace_resource`: attribute `offering_components.min_value` type changed from `types.Int64` to `types.Float64`

### Added

- `marketplace_offering`: new attribute `components.limit_decimal_places`
- `marketplace_resource`: new attribute `offering_components.limit_decimal_places`
- `openstack_subnet`: new attribute `router_name`
- `openstack_subnet`: new attribute `router_uuid`
- `openstack_subnet`: new attribute `router`

## 2026-09-07

### Added

- `marketplace_offering`: new attribute `billing_period_applies`

## 2026-09-04

### Added

- `marketplace_offering`: new attribute `plans.billing_mode`
- `marketplace_offering`: new attribute `plans.components.billing_type`
- `marketplace_offering`: new attribute `plans.components.is_prepaid`
- `marketplace_offering`: new attribute `plans.components.limit_period`
- `marketplace_order`: new attribute `new_plan_billing_mode`
- `marketplace_order`: new attribute `old_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.new_plan_billing_mode`
- `marketplace_resource`: new attribute `order_in_progress.old_plan_billing_mode`

## 2026-09-01

### Added

- `marketplace_resource`: new attribute `project_start_date`

## 2026-08-29

### Added

- `openstack_instance`: new attribute `ports.security_groups.instance_count`
- `openstack_security_group`: new attribute `instance_count`

## 2026-08-27

### Added

- `marketplace_offering`: new attribute `can_update_integration`
- `marketplace_offering`: new attribute `can_update_options`

## 2026-08-25

### Added

- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `marketplace_offering`: new attribute `user_has_offering_user`

## 2026-08-25

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `marketplace_offering`: removed attribute `user_has_offering_user`
- `structure_project`: removed attribute `display_credit_reports`

## 2026-08-24

### Added

- `marketplace_offering`: new attribute `user_has_offering_user`

## 2026-08-23

### Added

- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `structure_project`: new attribute `display_credit_reports`

## 2026-08-23

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `structure_project`: removed attribute `display_credit_reports`

## 2026-08-23

### Added

- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `structure_project`: new attribute `display_credit_reports`

## 2026-08-23

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `structure_project`: removed attribute `display_credit_reports`

## 2026-08-22

### Added

- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`
- `structure_project`: new attribute `display_credit_reports`

## 2026-08-22

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `scope_resource_name`
- `marketplace_offering`: removed attribute `scope_resource_uuid`
- `marketplace_offering`: removed attribute `scope_resource`
- `structure_project`: removed attribute `display_credit_reports`

## 2026-08-19

### Added

- `marketplace_offering`: new attribute `scope_resource_name`
- `marketplace_offering`: new attribute `scope_resource_uuid`
- `marketplace_offering`: new attribute `scope_resource`

## 2026-08-19

### Added

- `structure_project`: new attribute `display_credit_reports`

## 2026-08-12

### Added

- `marketplace_offering`: new attribute `plugin_options.show_ssh_key_loss_warning`

## 2026-08-11

### ⚠️ Breaking changes

- `marketplace_offering`: attribute `software_catalogs.enabled_cpu_family` type changed from `types.Map` to `types.List<string>`
- `marketplace_offering`: attribute `software_catalogs.enabled_cpu_microarchitectures` type changed from `types.Map` to `types.List<string>`

## 2026-08-10

### Added

- `marketplace_offering`: new attribute `plugin_options.enable_resource_end_date_change_requests`

## 2026-08-07

### Added

- `marketplace_order`: new attribute `consumer_message_updated_at`
- `marketplace_order`: new attribute `provider_message_updated_at`
- `marketplace_resource`: new attribute `order_in_progress.consumer_message_updated_at`
- `marketplace_resource`: new attribute `order_in_progress.provider_message_updated_at`

## 2026-08-06

### Added

- `marketplace_offering`: new attribute `open_for_proposals`

## 2026-08-03

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `plans.components.discount_rate`
- `marketplace_offering`: removed attribute `plans.components.discount_threshold`
- `marketplace_offering`: removed attribute `plans.components.discounted_price`
- `marketplace_offering`: removed attribute `plugin_options.initial_primarygroup_number`
- `marketplace_offering`: removed attribute `plugin_options.initial_rolegroup_number`
- `marketplace_offering`: removed attribute `plugin_options.initial_uidnumber`
- `marketplace_offering`: removed attribute `plugin_options.initial_usergroup_number`
- `openstack_port`: attribute `allowed_address_pairs.ip_address` is now computed (read-only)
- `structure_customer`: attribute `customer_credit` type changed from `types.Float64` to `types.String`
- `structure_customer`: attribute `customer_unallocated_credit` type changed from `types.Float64` to `types.String`
- `structure_customer`: attribute `payment_profiles.attributes.contract_sum` type changed from `types.Int64` to `types.String`
- `structure_project`: removed attribute `project_metadata.answer`

### Added

- `marketplace_offering`: new attribute `default_access_subnets`
- `marketplace_offering`: new attribute `partitions.qos_options`
- `marketplace_offering`: new attribute `plans.components.discount_aggregation`
- `marketplace_offering`: new attribute `plans.components.discount_formula`
- `marketplace_offering`: new attribute `plugin_options.action_on_usage_limit`
- `marketplace_offering`: new attribute `plugin_options.auto_approve_for_roles`
- `marketplace_offering`: new attribute `plugin_options.billing_source`
- `marketplace_offering`: new attribute `plugin_options.conceal_subnet_restricted_resources`
- `marketplace_offering`: new attribute `plugin_options.disable_grace_period`
- `marketplace_offering`: new attribute `plugin_options.emit_display_name`
- `marketplace_offering`: new attribute `plugin_options.emit_waldur_username`
- `marketplace_offering`: new attribute `plugin_options.enable_membership_sync_status`
- `marketplace_offering`: new attribute `plugin_options.enable_posix_account`
- `marketplace_offering`: new attribute `plugin_options.enable_resource_access_subnets`
- `marketplace_offering`: new attribute `plugin_options.enforce_qos`
- `marketplace_offering`: new attribute `plugin_options.gid_source`
- `marketplace_offering`: new attribute `plugin_options.login_shell`
- `marketplace_offering`: new attribute `plugin_options.resource_projects_limit_policy`
- `marketplace_offering`: new attribute `plugin_options.restricted_to_roles`
- `marketplace_offering`: new attribute `plugin_options.uid_source`
- `marketplace_offering`: new attribute `qos_profiles`
- `marketplace_order`: new attribute `created_by_organization_address`
- `marketplace_order`: new attribute `created_by_organization_country`
- `marketplace_order`: new attribute `created_by_organization_vat_code`
- `marketplace_resource`: new attribute `has_api_keys`
- `marketplace_resource`: new attribute `order_in_progress.created_by_organization_address`
- `marketplace_resource`: new attribute `order_in_progress.created_by_organization_country`
- `marketplace_resource`: new attribute `order_in_progress.created_by_organization_vat_code`
- `marketplace_resource`: new attribute `resource_effective_end_date`
- `marketplace_resource`: new attribute `usage_limit_restriction`
- `openstack_instance`: new attribute `ports.allowed_address_pairs.ip_address`
- `structure_customer`: new attribute `has_active_helpdesk`
- `structure_customer`: new attribute `has_affiliate_links`

## 2026-08-03

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `default_access_subnets`
- `marketplace_offering`: removed attribute `partitions.qos_options`
- `marketplace_offering`: removed attribute `plans.components.discount_aggregation`
- `marketplace_offering`: removed attribute `plans.components.discount_formula`
- `marketplace_offering`: removed attribute `plugin_options.action_on_usage_limit`
- `marketplace_offering`: removed attribute `plugin_options.auto_approve_for_roles`
- `marketplace_offering`: removed attribute `plugin_options.billing_source`
- `marketplace_offering`: removed attribute `plugin_options.conceal_subnet_restricted_resources`
- `marketplace_offering`: removed attribute `plugin_options.disable_grace_period`
- `marketplace_offering`: removed attribute `plugin_options.emit_display_name`
- `marketplace_offering`: removed attribute `plugin_options.emit_waldur_username`
- `marketplace_offering`: removed attribute `plugin_options.enable_membership_sync_status`
- `marketplace_offering`: removed attribute `plugin_options.enable_posix_account`
- `marketplace_offering`: removed attribute `plugin_options.enable_resource_access_subnets`
- `marketplace_offering`: removed attribute `plugin_options.enforce_qos`
- `marketplace_offering`: removed attribute `plugin_options.gid_source`
- `marketplace_offering`: removed attribute `plugin_options.login_shell`
- `marketplace_offering`: removed attribute `plugin_options.resource_projects_limit_policy`
- `marketplace_offering`: removed attribute `plugin_options.restricted_to_roles`
- `marketplace_offering`: removed attribute `plugin_options.uid_source`
- `marketplace_offering`: removed attribute `qos_profiles`
- `marketplace_order`: removed attribute `created_by_organization_address`
- `marketplace_order`: removed attribute `created_by_organization_country`
- `marketplace_order`: removed attribute `created_by_organization_vat_code`
- `marketplace_resource`: removed attribute `has_api_keys`
- `marketplace_resource`: removed attribute `order_in_progress.created_by_organization_address`
- `marketplace_resource`: removed attribute `order_in_progress.created_by_organization_country`
- `marketplace_resource`: removed attribute `order_in_progress.created_by_organization_vat_code`
- `marketplace_resource`: removed attribute `resource_effective_end_date`
- `marketplace_resource`: removed attribute `usage_limit_restriction`
- `openstack_instance`: removed attribute `ports.allowed_address_pairs.ip_address`
- `structure_customer`: attribute `customer_credit` type changed from `types.String` to `types.Float64`
- `structure_customer`: attribute `customer_unallocated_credit` type changed from `types.String` to `types.Float64`
- `structure_customer`: attribute `payment_profiles.attributes.contract_sum` type changed from `types.String` to `types.Int64`
- `structure_customer`: removed attribute `has_active_helpdesk`
- `structure_customer`: removed attribute `has_affiliate_links`

### Added

- `marketplace_offering`: new attribute `plans.components.discount_rate`
- `marketplace_offering`: new attribute `plans.components.discount_threshold`
- `marketplace_offering`: new attribute `plans.components.discounted_price`
- `marketplace_offering`: new attribute `plugin_options.initial_primarygroup_number`
- `marketplace_offering`: new attribute `plugin_options.initial_rolegroup_number`
- `marketplace_offering`: new attribute `plugin_options.initial_uidnumber`
- `marketplace_offering`: new attribute `plugin_options.initial_usergroup_number`
- `structure_project`: new attribute `project_metadata.answer`

## 2026-07-28

### Added

- `marketplace_offering`: new attribute `partitions.qos_options`
- `marketplace_offering`: new attribute `plugin_options.enforce_qos`
- `marketplace_offering`: new attribute `qos_profiles`

## 2026-07-27

### Added

- `marketplace_offering`: new attribute `plugin_options.enable_membership_sync_status`

## 2026-07-26

### Added

- `marketplace_resource`: new attribute `has_api_keys`

## 2026-07-23

### Added

- `marketplace_offering`: new attribute `plugin_options.conceal_subnet_restricted_resources`
- `marketplace_offering`: new attribute `plugin_options.enable_resource_access_subnets`
- `marketplace_offering`: new attribute `plugin_options.resource_projects_limit_policy`

## 2026-07-23

### Added

- `structure_customer`: new attribute `has_active_helpdesk`

## 2026-07-21

### ⚠️ Breaking changes

- `structure_project`: removed attribute `project_metadata.answer`

## 2026-07-21

### ⚠️ Breaking changes

- `structure_customer`: attribute `customer_credit` type changed from `types.Float64` to `types.String`
- `structure_customer`: attribute `customer_unallocated_credit` type changed from `types.Float64` to `types.String`
- `structure_customer`: attribute `payment_profiles.attributes.contract_sum` type changed from `types.Int64` to `types.String`

## 2026-07-20

### ⚠️ Breaking changes

- `marketplace_offering`: removed attribute `plans.components.discount_rate`
- `marketplace_offering`: removed attribute `plans.components.discount_threshold`
- `marketplace_offering`: removed attribute `plans.components.discounted_price`
- `marketplace_offering`: removed attribute `plugin_options.initial_primarygroup_number`
- `marketplace_offering`: removed attribute `plugin_options.initial_rolegroup_number`
- `marketplace_offering`: removed attribute `plugin_options.initial_uidnumber`
- `marketplace_offering`: removed attribute `plugin_options.initial_usergroup_number`
- `openstack_port`: attribute `allowed_address_pairs.ip_address` is now computed (read-only)

### Added

- `marketplace_offering`: new attribute `default_access_subnets`
- `marketplace_offering`: new attribute `plans.components.discount_aggregation`
- `marketplace_offering`: new attribute `plans.components.discount_formula`
- `marketplace_offering`: new attribute `plugin_options.action_on_usage_limit`
- `marketplace_offering`: new attribute `plugin_options.auto_approve_for_roles`
- `marketplace_offering`: new attribute `plugin_options.billing_source`
- `marketplace_offering`: new attribute `plugin_options.disable_grace_period`
- `marketplace_offering`: new attribute `plugin_options.emit_display_name`
- `marketplace_offering`: new attribute `plugin_options.emit_waldur_username`
- `marketplace_offering`: new attribute `plugin_options.enable_posix_account`
- `marketplace_offering`: new attribute `plugin_options.gid_source`
- `marketplace_offering`: new attribute `plugin_options.login_shell`
- `marketplace_offering`: new attribute `plugin_options.restricted_to_roles`
- `marketplace_offering`: new attribute `plugin_options.uid_source`
- `marketplace_order`: new attribute `created_by_organization_address`
- `marketplace_order`: new attribute `created_by_organization_country`
- `marketplace_order`: new attribute `created_by_organization_vat_code`
- `marketplace_resource`: new attribute `order_in_progress.created_by_organization_address`
- `marketplace_resource`: new attribute `order_in_progress.created_by_organization_country`
- `marketplace_resource`: new attribute `order_in_progress.created_by_organization_vat_code`
- `marketplace_resource`: new attribute `resource_effective_end_date`
- `marketplace_resource`: new attribute `usage_limit_restriction`
- `openstack_instance`: new attribute `ports.allowed_address_pairs.ip_address`
- `structure_customer`: new attribute `has_affiliate_links`

## 2026-07-14

### Added

- New data source `marketplace_offering`
- New data source `openstack_flavor`
- New data source `openstack_image`
- New data source `openstack_volume_type`
- New resource `core_ssh_public_key`
- New resource `customer_permission`
- New resource `identity_bridge_link`
- New resource `marketplace_order`
- New resource `marketplace_resource`
- New resource `openstack_floating_ip`
- New resource `openstack_instance`
- New resource `openstack_network_rbac_policy`
- New resource `openstack_network`
- New resource `openstack_port`
- New resource `openstack_security_group`
- New resource `openstack_server_group`
- New resource `openstack_subnet`
- New resource `openstack_tenant`
- New resource `openstack_volume_attachment`
- New resource `openstack_volume`
- New resource `project_permission`
- New resource `structure_customer`
- New resource `structure_project`

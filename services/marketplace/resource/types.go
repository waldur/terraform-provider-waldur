package resource

import (
	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

type MarketplaceResourceCreateRequest struct {
}

type MarketplaceResourceUpdateRequest struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`

	Name *string `json:"name,omitempty" tfsdk:"name"`
}

type MarketplaceResourceUpdateLimitsActionRequest struct {
	Limits map[string]interface{} `json:"limits"`
}

type MarketplaceResourceCreateLimitsRequest struct {
}

type MarketplaceResourceUpdateOptionsActionRequest struct {
	Options map[string]interface{} `json:"options"`
}

type MarketplaceResourceCreateOptionsRequest struct {
}

type MarketplaceResourceResponse struct {
	UUID *string `json:"uuid"`

	ApiKeyCounts map[string]int64 `json:"api_key_counts,omitempty" tfsdk:"api_key_counts"`

	Attributes common.JSONStringMap `json:"attributes,omitempty" tfsdk:"attributes"`

	Award *MarketplaceResourceAwardResponse `json:"award,omitempty" tfsdk:"award"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	CanTerminate *bool `json:"can_terminate,omitempty" tfsdk:"can_terminate"`

	CategoryIcon *string `json:"category_icon,omitempty" tfsdk:"category_icon"`

	CategoryUuid *string `json:"category_uuid,omitempty" tfsdk:"category_uuid"`

	CustomerSlug *string `json:"customer_slug,omitempty" tfsdk:"customer_slug"`

	DeliveryProblems *[]common.DeliveryProblem `json:"delivery_problems,omitempty" tfsdk:"delivery_problems"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	DisplayLimits map[string]float64 `json:"display_limits,omitempty" tfsdk:"display_limits"`

	Downscaled *bool `json:"downscaled,omitempty" tfsdk:"downscaled"`

	EffectiveId *string `json:"effective_id,omitempty" tfsdk:"effective_id"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`

	EndDateRequestedBy *string `json:"end_date_requested_by,omitempty" tfsdk:"end_date_requested_by"`

	EndDateUpdatedAt *string `json:"end_date_updated_at,omitempty" tfsdk:"end_date_updated_at"`

	Endpoints *[]common.NestedEndpoint `json:"endpoints,omitempty" tfsdk:"endpoints"`

	ErrorMessage *string `json:"error_message,omitempty" tfsdk:"error_message"`

	GracePeriodEndDate *string `json:"grace_period_end_date,omitempty" tfsdk:"grace_period_end_date"`

	HasApiKeys *bool `json:"has_api_keys,omitempty" tfsdk:"has_api_keys"`

	IsInGracePeriod *bool `json:"is_in_grace_period,omitempty" tfsdk:"is_in_grace_period"`

	LastSync *string `json:"last_sync,omitempty" tfsdk:"last_sync"`

	LimitUsage map[string]float64 `json:"limit_usage,omitempty" tfsdk:"limit_usage"`

	Limits map[string]float64 `json:"limits,omitempty" tfsdk:"limits"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Offering *string `json:"offering,omitempty" tfsdk:"offering"`

	OfferingAccountSettings *MarketplaceResourceOfferingAccountSettingsResponse `json:"offering_account_settings,omitempty" tfsdk:"offering_account_settings"`

	OfferingBackendId *string `json:"offering_backend_id,omitempty" tfsdk:"offering_backend_id"`

	OfferingBillable *bool `json:"offering_billable,omitempty" tfsdk:"offering_billable"`

	OfferingComponents *[]common.OfferingComponent `json:"offering_components,omitempty" tfsdk:"offering_components"`

	OfferingDescription *string `json:"offering_description,omitempty" tfsdk:"offering_description"`

	OfferingImage *string `json:"offering_image,omitempty" tfsdk:"offering_image"`

	OfferingPluginOptions common.JSONStringMap `json:"offering_plugin_options,omitempty" tfsdk:"offering_plugin_options"`

	OfferingReleaseSettings *MarketplaceResourceOfferingReleaseSettingsResponse `json:"offering_release_settings,omitempty" tfsdk:"offering_release_settings"`

	OfferingShared *bool `json:"offering_shared,omitempty" tfsdk:"offering_shared"`

	OfferingSlug *string `json:"offering_slug,omitempty" tfsdk:"offering_slug"`

	OfferingState *string `json:"offering_state,omitempty" tfsdk:"offering_state"`

	OfferingThumbnail *string `json:"offering_thumbnail,omitempty" tfsdk:"offering_thumbnail"`

	OfferingType *string `json:"offering_type,omitempty" tfsdk:"offering_type"`

	OfferingUuid *string `json:"offering_uuid,omitempty" tfsdk:"offering_uuid"`

	OptionSecrets common.JSONStringMap `json:"option_secrets,omitempty" tfsdk:"option_secrets"`

	Options common.JSONStringMap `json:"options,omitempty" tfsdk:"options"`

	OrderInProgress *MarketplaceResourceOrderInProgressResponse `json:"order_in_progress,omitempty" tfsdk:"order_in_progress"`

	ParentName *string `json:"parent_name,omitempty" tfsdk:"parent_name"`

	ParentOfferingName *string `json:"parent_offering_name,omitempty" tfsdk:"parent_offering_name"`

	ParentOfferingSlug *string `json:"parent_offering_slug,omitempty" tfsdk:"parent_offering_slug"`

	ParentOfferingUuid *string `json:"parent_offering_uuid,omitempty" tfsdk:"parent_offering_uuid"`

	ParentUuid *string `json:"parent_uuid,omitempty" tfsdk:"parent_uuid"`

	Paused *bool `json:"paused,omitempty" tfsdk:"paused"`

	Plan *string `json:"plan,omitempty" tfsdk:"plan"`

	PlanDescription *string `json:"plan_description,omitempty" tfsdk:"plan_description"`

	PlanName *string `json:"plan_name,omitempty" tfsdk:"plan_name"`

	PlanUnit *string `json:"plan_unit,omitempty" tfsdk:"plan_unit"`

	PlanUuid *string `json:"plan_uuid,omitempty" tfsdk:"plan_uuid"`

	PrepaidTotalComponentTypes *[]string `json:"prepaid_total_component_types,omitempty" tfsdk:"prepaid_total_component_types"`

	Project *string `json:"project,omitempty" tfsdk:"project"`

	ProjectDescription *string `json:"project_description,omitempty" tfsdk:"project_description"`

	ProjectEffectiveEndDate *string `json:"project_effective_end_date,omitempty" tfsdk:"project_effective_end_date"`

	ProjectEndDate *string `json:"project_end_date,omitempty" tfsdk:"project_end_date"`

	ProjectEndDateRequestedBy *string `json:"project_end_date_requested_by,omitempty" tfsdk:"project_end_date_requested_by"`

	ProjectIsInGracePeriod *bool `json:"project_is_in_grace_period,omitempty" tfsdk:"project_is_in_grace_period"`

	ProjectSlug *string `json:"project_slug,omitempty" tfsdk:"project_slug"`

	ProjectStartDate *string `json:"project_start_date,omitempty" tfsdk:"project_start_date"`

	ProviderDescription *string `json:"provider_description,omitempty" tfsdk:"provider_description"`

	ProviderName *string `json:"provider_name,omitempty" tfsdk:"provider_name"`

	ProviderSlug *string `json:"provider_slug,omitempty" tfsdk:"provider_slug"`

	ProviderUuid *string `json:"provider_uuid,omitempty" tfsdk:"provider_uuid"`

	RenewalDate map[string]string `json:"renewal_date,omitempty" tfsdk:"renewal_date"`

	Report *[]common.ReportSection `json:"report,omitempty" tfsdk:"report"`

	ResourceEffectiveEndDate *string `json:"resource_effective_end_date,omitempty" tfsdk:"resource_effective_end_date"`

	ResourceType *string `json:"resource_type,omitempty" tfsdk:"resource_type"`

	ResourceUuid *string `json:"resource_uuid,omitempty" tfsdk:"resource_uuid"`

	RestrictMemberAccess *bool `json:"restrict_member_access,omitempty" tfsdk:"restrict_member_access"`

	Scope *string `json:"scope,omitempty" tfsdk:"scope"`

	Slug *string `json:"slug,omitempty" tfsdk:"slug"`

	SpendingLimitStatus *[]common.SpendingLimitStatus `json:"spending_limit_status,omitempty" tfsdk:"spending_limit_status"`

	SpendingLimits common.JSONStringMap `json:"spending_limits,omitempty" tfsdk:"spending_limits"`

	State *string `json:"state,omitempty" tfsdk:"state"`

	TerminatedAt *string `json:"terminated_at,omitempty" tfsdk:"terminated_at"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	UsageLimitRestriction *string `json:"usage_limit_restriction,omitempty" tfsdk:"usage_limit_restriction"`

	UsageLimitResumesAt *string `json:"usage_limit_resumes_at,omitempty" tfsdk:"usage_limit_resumes_at"`

	UserRequiresReconsent *bool `json:"user_requires_reconsent,omitempty" tfsdk:"user_requires_reconsent"`

	Username *string `json:"username,omitempty" tfsdk:"username"`
}

type MarketplaceResourceApiKeyCountsResponse struct {
}

type MarketplaceResourceAttributesResponse struct {
}

type MarketplaceResourceAwardResponse struct {
	AwardedLimits common.JSONStringMap `json:"awarded_limits,omitempty" tfsdk:"awarded_limits"`

	CallName *string `json:"call_name,omitempty" tfsdk:"call_name"`

	CallUuid *string `json:"call_uuid,omitempty" tfsdk:"call_uuid"`

	CanRead *bool `json:"can_read,omitempty" tfsdk:"can_read"`

	OpenRunPhase *string `json:"open_run_phase,omitempty" tfsdk:"open_run_phase"`

	ProposalName *string `json:"proposal_name,omitempty" tfsdk:"proposal_name"`

	ProposalUuid *string `json:"proposal_uuid,omitempty" tfsdk:"proposal_uuid"`

	RequestedLimits common.JSONStringMap `json:"requested_limits,omitempty" tfsdk:"requested_limits"`

	RequestedOfferingUuid *string `json:"requested_offering_uuid,omitempty" tfsdk:"requested_offering_uuid"`

	RoundName *string `json:"round_name,omitempty" tfsdk:"round_name"`
}

type MarketplaceResourceAwardAwardedLimitsResponse struct {
}

type MarketplaceResourceAwardRequestedLimitsResponse struct {
}

type MarketplaceResourceDeliveryProblemsResponse struct {
	Problem *string `json:"problem,omitempty" tfsdk:"problem"`

	Reason *string `json:"reason,omitempty" tfsdk:"reason"`
}

type MarketplaceResourceDisplayLimitsResponse struct {
}

type MarketplaceResourceEndpointsResponse struct {
	Name *string `json:"name,omitempty" tfsdk:"name"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type MarketplaceResourceLimitUsageResponse struct {
}

type MarketplaceResourceLimitsResponse struct {
}

type MarketplaceResourceOfferingAccountSettingsResponse struct {
	AccountScope *common.AccountSetting `json:"account_scope,omitempty" tfsdk:"account_scope"`

	HomedirPrefix *common.AccountSetting `json:"homedir_prefix,omitempty" tfsdk:"homedir_prefix"`

	LoginShell *common.AccountSetting `json:"login_shell,omitempty" tfsdk:"login_shell"`

	UsernameAnonymizedPrefix *common.AccountSetting `json:"username_anonymized_prefix,omitempty" tfsdk:"username_anonymized_prefix"`

	UsernameGenerationPolicy *common.AccountSetting `json:"username_generation_policy,omitempty" tfsdk:"username_generation_policy"`
}

type MarketplaceResourceOfferingAccountSettingsAccountScopeResponse struct {
	Inherited *MarketplaceResourceOfferingAccountSettingsAccountScopeInheritedResponse `json:"inherited,omitempty" tfsdk:"inherited"`

	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsAccountScopeInheritedResponse struct {
	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsHomedirPrefixResponse struct {
	Inherited *MarketplaceResourceOfferingAccountSettingsHomedirPrefixInheritedResponse `json:"inherited,omitempty" tfsdk:"inherited"`

	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsHomedirPrefixInheritedResponse struct {
	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsLoginShellResponse struct {
	Inherited *MarketplaceResourceOfferingAccountSettingsLoginShellInheritedResponse `json:"inherited,omitempty" tfsdk:"inherited"`

	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsLoginShellInheritedResponse struct {
	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsUsernameAnonymizedPrefixResponse struct {
	Inherited *MarketplaceResourceOfferingAccountSettingsUsernameAnonymizedPrefixInheritedResponse `json:"inherited,omitempty" tfsdk:"inherited"`

	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsUsernameAnonymizedPrefixInheritedResponse struct {
	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsUsernameGenerationPolicyResponse struct {
	Inherited *MarketplaceResourceOfferingAccountSettingsUsernameGenerationPolicyInheritedResponse `json:"inherited,omitempty" tfsdk:"inherited"`

	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingAccountSettingsUsernameGenerationPolicyInheritedResponse struct {
	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type MarketplaceResourceOfferingComponentsResponse struct {
	ArticleCode *string `json:"article_code,omitempty" tfsdk:"article_code"`

	BillingType *string `json:"billing_type,omitempty" tfsdk:"billing_type"`

	DefaultLimit common.FlexibleNumber `json:"default_limit,omitempty" tfsdk:"default_limit"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Factor *int64 `json:"factor,omitempty" tfsdk:"factor"`

	IsBoolean *bool `json:"is_boolean,omitempty" tfsdk:"is_boolean"`

	IsBuiltin *bool `json:"is_builtin,omitempty" tfsdk:"is_builtin"`

	IsPrepaid *bool `json:"is_prepaid,omitempty" tfsdk:"is_prepaid"`

	LimitAmount common.FlexibleNumber `json:"limit_amount,omitempty" tfsdk:"limit_amount"`

	LimitDecimalPlaces *int64 `json:"limit_decimal_places,omitempty" tfsdk:"limit_decimal_places"`

	LimitIncreaseOnly *bool `json:"limit_increase_only,omitempty" tfsdk:"limit_increase_only"`

	LimitPeriod *string `json:"limit_period,omitempty" tfsdk:"limit_period"`

	MaxAvailableLimit common.FlexibleNumber `json:"max_available_limit,omitempty" tfsdk:"max_available_limit"`

	MaxPrepaidDuration *int64 `json:"max_prepaid_duration,omitempty" tfsdk:"max_prepaid_duration"`

	MaxRenewalDuration *int64 `json:"max_renewal_duration,omitempty" tfsdk:"max_renewal_duration"`

	MaxValue common.FlexibleNumber `json:"max_value,omitempty" tfsdk:"max_value"`

	MeasuredUnit *string `json:"measured_unit,omitempty" tfsdk:"measured_unit"`

	MinPrepaidDuration *int64 `json:"min_prepaid_duration,omitempty" tfsdk:"min_prepaid_duration"`

	MinRenewalDuration *int64 `json:"min_renewal_duration,omitempty" tfsdk:"min_renewal_duration"`

	MinValue common.FlexibleNumber `json:"min_value,omitempty" tfsdk:"min_value"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	OfferingUuid *string `json:"offering_uuid,omitempty" tfsdk:"offering_uuid"`

	OverageComponent *string `json:"overage_component,omitempty" tfsdk:"overage_component"`

	PrepaidDurationStep *int64 `json:"prepaid_duration_step,omitempty" tfsdk:"prepaid_duration_step"`

	RenewalDurationStep *int64 `json:"renewal_duration_step,omitempty" tfsdk:"renewal_duration_step"`

	SpendingLimitPeriods common.JSONStringMap `json:"spending_limit_periods,omitempty" tfsdk:"spending_limit_periods"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	UnitFactor *int64 `json:"unit_factor,omitempty" tfsdk:"unit_factor"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type MarketplaceResourceOfferingComponentsSpendingLimitPeriodsResponse struct {
}

type MarketplaceResourceOfferingPluginOptionsResponse struct {
}

type MarketplaceResourceOfferingReleaseSettingsResponse struct {
	Enabled *bool `json:"enabled,omitempty" tfsdk:"enabled"`

	Label *string `json:"label,omitempty" tfsdk:"label"`

	UpgradePolicy *string `json:"upgrade_policy,omitempty" tfsdk:"upgrade_policy"`
}

type MarketplaceResourceOptionSecretsResponse struct {
}

type MarketplaceResourceOptionsResponse struct {
}

type MarketplaceResourceOrderInProgressResponse struct {
	ActivationPrice common.FlexibleNumber `json:"activation_price,omitempty" tfsdk:"activation_price"`

	Attachment *string `json:"attachment,omitempty" tfsdk:"attachment"`

	Attributes common.JSONStringMap `json:"attributes,omitempty" tfsdk:"attributes"`

	AutoApproved *bool `json:"auto_approved,omitempty" tfsdk:"auto_approved"`

	AutoApprovedByRuleScope *string `json:"auto_approved_by_rule_scope,omitempty" tfsdk:"auto_approved_by_rule_scope"`

	AutoApprovedByRuleUuid *string `json:"auto_approved_by_rule_uuid,omitempty" tfsdk:"auto_approved_by_rule_uuid"`

	AutoApprovedCostLimitSnapshot *string `json:"auto_approved_cost_limit_snapshot,omitempty" tfsdk:"auto_approved_cost_limit_snapshot"`

	Award *MarketplaceResourceOrderInProgressAwardResponse `json:"award,omitempty" tfsdk:"award"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	CanTerminate *bool `json:"can_terminate,omitempty" tfsdk:"can_terminate"`

	CategoryIcon *string `json:"category_icon,omitempty" tfsdk:"category_icon"`

	CategoryUuid *string `json:"category_uuid,omitempty" tfsdk:"category_uuid"`

	CompletedAt *string `json:"completed_at,omitempty" tfsdk:"completed_at"`

	ConsumerMessage *string `json:"consumer_message,omitempty" tfsdk:"consumer_message"`

	ConsumerMessageAttachment *string `json:"consumer_message_attachment,omitempty" tfsdk:"consumer_message_attachment"`

	ConsumerMessageUpdatedAt *string `json:"consumer_message_updated_at,omitempty" tfsdk:"consumer_message_updated_at"`

	ConsumerRejectionComment *string `json:"consumer_rejection_comment,omitempty" tfsdk:"consumer_rejection_comment"`

	ConsumerReviewedAt *string `json:"consumer_reviewed_at,omitempty" tfsdk:"consumer_reviewed_at"`

	ConsumerReviewedBy *string `json:"consumer_reviewed_by,omitempty" tfsdk:"consumer_reviewed_by"`

	ConsumerReviewedByFullName *string `json:"consumer_reviewed_by_full_name,omitempty" tfsdk:"consumer_reviewed_by_full_name"`

	ConsumerReviewedByUsername *string `json:"consumer_reviewed_by_username,omitempty" tfsdk:"consumer_reviewed_by_username"`

	Cost *string `json:"cost,omitempty" tfsdk:"cost"`

	CreatedByCivilNumber *string `json:"created_by_civil_number,omitempty" tfsdk:"created_by_civil_number"`

	CreatedByEmail *string `json:"created_by_email,omitempty" tfsdk:"created_by_email"`

	CreatedByFullName *string `json:"created_by_full_name,omitempty" tfsdk:"created_by_full_name"`

	CreatedByOrganization *string `json:"created_by_organization,omitempty" tfsdk:"created_by_organization"`

	CreatedByOrganizationAddress *string `json:"created_by_organization_address,omitempty" tfsdk:"created_by_organization_address"`

	CreatedByOrganizationCountry *string `json:"created_by_organization_country,omitempty" tfsdk:"created_by_organization_country"`

	CreatedByOrganizationRegistryCode *string `json:"created_by_organization_registry_code,omitempty" tfsdk:"created_by_organization_registry_code"`

	CreatedByOrganizationVatCode *string `json:"created_by_organization_vat_code,omitempty" tfsdk:"created_by_organization_vat_code"`

	CreatedByUsername *string `json:"created_by_username,omitempty" tfsdk:"created_by_username"`

	CustomerSlug *string `json:"customer_slug,omitempty" tfsdk:"customer_slug"`

	ErrorMessage *string `json:"error_message,omitempty" tfsdk:"error_message"`

	ErrorUpdatedAt *string `json:"error_updated_at,omitempty" tfsdk:"error_updated_at"`

	FixedPrice common.FlexibleNumber `json:"fixed_price,omitempty" tfsdk:"fixed_price"`

	Issue *MarketplaceResourceOrderInProgressIssueResponse `json:"issue,omitempty" tfsdk:"issue"`

	Limits map[string]float64 `json:"limits,omitempty" tfsdk:"limits"`

	MarketplaceResourceUuid *string `json:"marketplace_resource_uuid,omitempty" tfsdk:"marketplace_resource_uuid"`

	NewCostEstimate *string `json:"new_cost_estimate,omitempty" tfsdk:"new_cost_estimate"`

	NewPlanBillingMode *string `json:"new_plan_billing_mode,omitempty" tfsdk:"new_plan_billing_mode"`

	NewPlanName *string `json:"new_plan_name,omitempty" tfsdk:"new_plan_name"`

	NewPlanUuid *string `json:"new_plan_uuid,omitempty" tfsdk:"new_plan_uuid"`

	Offering *string `json:"offering,omitempty" tfsdk:"offering"`

	OfferingBillable *bool `json:"offering_billable,omitempty" tfsdk:"offering_billable"`

	OfferingDescription *string `json:"offering_description,omitempty" tfsdk:"offering_description"`

	OfferingImage *string `json:"offering_image,omitempty" tfsdk:"offering_image"`

	OfferingPluginOptions common.JSONStringMap `json:"offering_plugin_options,omitempty" tfsdk:"offering_plugin_options"`

	OfferingShared *bool `json:"offering_shared,omitempty" tfsdk:"offering_shared"`

	OfferingThumbnail *string `json:"offering_thumbnail,omitempty" tfsdk:"offering_thumbnail"`

	OfferingType *string `json:"offering_type,omitempty" tfsdk:"offering_type"`

	OfferingUuid *string `json:"offering_uuid,omitempty" tfsdk:"offering_uuid"`

	OldCostEstimate common.FlexibleNumber `json:"old_cost_estimate,omitempty" tfsdk:"old_cost_estimate"`

	OldPlanBillingMode *string `json:"old_plan_billing_mode,omitempty" tfsdk:"old_plan_billing_mode"`

	OldPlanName *string `json:"old_plan_name,omitempty" tfsdk:"old_plan_name"`

	OldPlanUuid *string `json:"old_plan_uuid,omitempty" tfsdk:"old_plan_uuid"`

	OptionSecrets common.JSONStringMap `json:"option_secrets,omitempty" tfsdk:"option_secrets"`

	OrderSubtype *string `json:"order_subtype,omitempty" tfsdk:"order_subtype"`

	Output *string `json:"output,omitempty" tfsdk:"output"`

	OutputUpdatedAt *string `json:"output_updated_at,omitempty" tfsdk:"output_updated_at"`

	Plan *string `json:"plan,omitempty" tfsdk:"plan"`

	PlanDescription *string `json:"plan_description,omitempty" tfsdk:"plan_description"`

	PlanName *string `json:"plan_name,omitempty" tfsdk:"plan_name"`

	PlanUnit *string `json:"plan_unit,omitempty" tfsdk:"plan_unit"`

	PlanUuid *string `json:"plan_uuid,omitempty" tfsdk:"plan_uuid"`

	ProjectDescription *string `json:"project_description,omitempty" tfsdk:"project_description"`

	ProjectSlug *string `json:"project_slug,omitempty" tfsdk:"project_slug"`

	ProviderDescription *string `json:"provider_description,omitempty" tfsdk:"provider_description"`

	ProviderMessage *string `json:"provider_message,omitempty" tfsdk:"provider_message"`

	ProviderMessageAttachment *string `json:"provider_message_attachment,omitempty" tfsdk:"provider_message_attachment"`

	ProviderMessageUpdatedAt *string `json:"provider_message_updated_at,omitempty" tfsdk:"provider_message_updated_at"`

	ProviderMessageUrl *string `json:"provider_message_url,omitempty" tfsdk:"provider_message_url"`

	ProviderName *string `json:"provider_name,omitempty" tfsdk:"provider_name"`

	ProviderRejectionComment *string `json:"provider_rejection_comment,omitempty" tfsdk:"provider_rejection_comment"`

	ProviderReviewedAt *string `json:"provider_reviewed_at,omitempty" tfsdk:"provider_reviewed_at"`

	ProviderReviewedBy *string `json:"provider_reviewed_by,omitempty" tfsdk:"provider_reviewed_by"`

	ProviderReviewedByFullName *string `json:"provider_reviewed_by_full_name,omitempty" tfsdk:"provider_reviewed_by_full_name"`

	ProviderReviewedByUsername *string `json:"provider_reviewed_by_username,omitempty" tfsdk:"provider_reviewed_by_username"`

	ProviderSlug *string `json:"provider_slug,omitempty" tfsdk:"provider_slug"`

	ProviderUuid *string `json:"provider_uuid,omitempty" tfsdk:"provider_uuid"`

	RequestComment *string `json:"request_comment,omitempty" tfsdk:"request_comment"`

	ResourceEndDate *string `json:"resource_end_date,omitempty" tfsdk:"resource_end_date"`

	ResourceName *string `json:"resource_name,omitempty" tfsdk:"resource_name"`

	ResourceType *string `json:"resource_type,omitempty" tfsdk:"resource_type"`

	ResourceUuid *string `json:"resource_uuid,omitempty" tfsdk:"resource_uuid"`

	Slug *string `json:"slug,omitempty" tfsdk:"slug"`

	StartDate *string `json:"start_date,omitempty" tfsdk:"start_date"`

	State *string `json:"state,omitempty" tfsdk:"state"`

	TerminationComment *string `json:"termination_comment,omitempty" tfsdk:"termination_comment"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type MarketplaceResourceOrderInProgressAttributesResponse struct {
}

type MarketplaceResourceOrderInProgressAwardResponse struct {
	AwardedLimits common.JSONStringMap `json:"awarded_limits,omitempty" tfsdk:"awarded_limits"`

	CallName *string `json:"call_name,omitempty" tfsdk:"call_name"`

	CallUuid *string `json:"call_uuid,omitempty" tfsdk:"call_uuid"`

	CanRead *bool `json:"can_read,omitempty" tfsdk:"can_read"`

	ProposalName *string `json:"proposal_name,omitempty" tfsdk:"proposal_name"`

	ProposalUuid *string `json:"proposal_uuid,omitempty" tfsdk:"proposal_uuid"`

	RequestedLimits common.JSONStringMap `json:"requested_limits,omitempty" tfsdk:"requested_limits"`

	RequestedOfferingUuid *string `json:"requested_offering_uuid,omitempty" tfsdk:"requested_offering_uuid"`

	RoundName *string `json:"round_name,omitempty" tfsdk:"round_name"`
}

type MarketplaceResourceOrderInProgressAwardAwardedLimitsResponse struct {
}

type MarketplaceResourceOrderInProgressAwardRequestedLimitsResponse struct {
}

type MarketplaceResourceOrderInProgressIssueResponse struct {
	Key *string `json:"key,omitempty" tfsdk:"key"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type MarketplaceResourceOrderInProgressLimitsResponse struct {
}

type MarketplaceResourceOrderInProgressOfferingPluginOptionsResponse struct {
}

type MarketplaceResourceOrderInProgressOptionSecretsResponse struct {
}

type MarketplaceResourceRenewalDateResponse struct {
}

type MarketplaceResourceReportResponse struct {
	Body *string `json:"body,omitempty" tfsdk:"body"`

	Header *string `json:"header,omitempty" tfsdk:"header"`
}

type MarketplaceResourceSpendingLimitStatusResponse struct {
	ComponentType *string `json:"component_type,omitempty" tfsdk:"component_type"`

	LastReportedAt *string `json:"last_reported_at,omitempty" tfsdk:"last_reported_at"`

	Limit common.FlexibleNumber `json:"limit,omitempty" tfsdk:"limit"`

	Period *string `json:"period,omitempty" tfsdk:"period"`

	Reached *bool `json:"reached,omitempty" tfsdk:"reached"`

	ResetsAt *string `json:"resets_at,omitempty" tfsdk:"resets_at"`

	Used common.FlexibleNumber `json:"used,omitempty" tfsdk:"used"`
}

type MarketplaceResourceSpendingLimitsResponse struct {
}

func (r *MarketplaceResourceResponse) GetState() string {
	if r.State != nil {
		return *r.State
	}
	return "OK"
}

func (r *MarketplaceResourceResponse) GetErrorMessage() string {
	if r.ErrorMessage != nil {
		return *r.ErrorMessage
	}
	return ""
}

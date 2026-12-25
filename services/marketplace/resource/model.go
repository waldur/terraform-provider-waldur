package resource

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

func AccountSettingType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"inherited": OfferingAccountSettingsAccountScopeInheritedType(),
		"source":    types.StringType,
		"value":     types.StringType,
	}}
}
func AwardType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"awarded_limits":          types.MapType{ElemType: types.StringType},
		"call_name":               types.StringType,
		"call_uuid":               types.StringType,
		"can_read":                types.BoolType,
		"open_run_phase":          types.StringType,
		"proposal_name":           types.StringType,
		"proposal_uuid":           types.StringType,
		"requested_limits":        types.MapType{ElemType: types.StringType},
		"requested_offering_uuid": types.StringType,
		"round_name":              types.StringType,
	}}
}
func DeliveryProblemType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"problem": types.StringType,
		"reason":  types.StringType,
	}}
}
func NestedEndpointType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"name": types.StringType,
		"url":  types.StringType,
		"uuid": types.StringType,
	}}
}
func OfferingAccountSettingsType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"account_scope":              AccountSettingType(),
		"homedir_prefix":             AccountSettingType(),
		"login_shell":                AccountSettingType(),
		"username_anonymized_prefix": AccountSettingType(),
		"username_generation_policy": AccountSettingType(),
	}}
}
func OfferingAccountSettingsAccountScopeInheritedType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"source": types.StringType,
		"value":  types.StringType,
	}}
}
func OfferingComponentType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"article_code":           types.StringType,
		"billing_type":           types.StringType,
		"default_limit":          types.Float64Type,
		"description":            types.StringType,
		"factor":                 types.Int64Type,
		"is_boolean":             types.BoolType,
		"is_builtin":             types.BoolType,
		"is_prepaid":             types.BoolType,
		"limit_amount":           types.Float64Type,
		"limit_decimal_places":   types.Int64Type,
		"limit_increase_only":    types.BoolType,
		"limit_period":           types.StringType,
		"max_available_limit":    types.Float64Type,
		"max_prepaid_duration":   types.Int64Type,
		"max_renewal_duration":   types.Int64Type,
		"max_value":              types.Float64Type,
		"measured_unit":          types.StringType,
		"min_prepaid_duration":   types.Int64Type,
		"min_renewal_duration":   types.Int64Type,
		"min_value":              types.Float64Type,
		"name":                   types.StringType,
		"offering_uuid":          types.StringType,
		"overage_component":      types.StringType,
		"prepaid_duration_step":  types.Int64Type,
		"renewal_duration_step":  types.Int64Type,
		"spending_limit_periods": types.MapType{ElemType: types.StringType},
		"type":                   types.StringType,
		"unit_factor":            types.Int64Type,
		"uuid":                   types.StringType,
	}}
}
func OfferingReleaseSettingsType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"enabled":        types.BoolType,
		"label":          types.StringType,
		"upgrade_policy": types.StringType,
	}}
}
func OrderInProgressType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"activation_price":                      types.Float64Type,
		"attachment":                            types.StringType,
		"attributes":                            types.MapType{ElemType: types.StringType},
		"auto_approved":                         types.BoolType,
		"auto_approved_by_rule_scope":           types.StringType,
		"auto_approved_by_rule_uuid":            types.StringType,
		"auto_approved_cost_limit_snapshot":     types.StringType,
		"award":                                 OrderInProgressAwardType(),
		"backend_id":                            types.StringType,
		"can_terminate":                         types.BoolType,
		"category_icon":                         types.StringType,
		"category_uuid":                         types.StringType,
		"completed_at":                          types.StringType,
		"consumer_message":                      types.StringType,
		"consumer_message_attachment":           types.StringType,
		"consumer_message_updated_at":           types.StringType,
		"consumer_rejection_comment":            types.StringType,
		"consumer_reviewed_at":                  types.StringType,
		"consumer_reviewed_by":                  types.StringType,
		"consumer_reviewed_by_full_name":        types.StringType,
		"consumer_reviewed_by_username":         types.StringType,
		"cost":                                  types.StringType,
		"created_by_civil_number":               types.StringType,
		"created_by_email":                      types.StringType,
		"created_by_full_name":                  types.StringType,
		"created_by_organization":               types.StringType,
		"created_by_organization_address":       types.StringType,
		"created_by_organization_country":       types.StringType,
		"created_by_organization_registry_code": types.StringType,
		"created_by_organization_vat_code":      types.StringType,
		"created_by_username":                   types.StringType,
		"customer_slug":                         types.StringType,
		"error_message":                         types.StringType,
		"error_updated_at":                      types.StringType,
		"fixed_price":                           types.Float64Type,
		"issue":                                 OrderInProgressIssueType(),
		"limits":                                types.MapType{ElemType: types.Float64Type},
		"marketplace_resource_uuid":             types.StringType,
		"new_cost_estimate":                     types.StringType,
		"new_plan_billing_mode":                 types.StringType,
		"new_plan_name":                         types.StringType,
		"new_plan_uuid":                         types.StringType,
		"offering":                              types.StringType,
		"offering_billable":                     types.BoolType,
		"offering_description":                  types.StringType,
		"offering_image":                        types.StringType,
		"offering_plugin_options":               types.MapType{ElemType: types.StringType},
		"offering_shared":                       types.BoolType,
		"offering_thumbnail":                    types.StringType,
		"offering_type":                         types.StringType,
		"offering_uuid":                         types.StringType,
		"old_cost_estimate":                     types.Float64Type,
		"old_plan_billing_mode":                 types.StringType,
		"old_plan_name":                         types.StringType,
		"old_plan_uuid":                         types.StringType,
		"option_secrets":                        types.MapType{ElemType: types.StringType},
		"order_subtype":                         types.StringType,
		"output":                                types.StringType,
		"output_updated_at":                     types.StringType,
		"plan":                                  types.StringType,
		"plan_description":                      types.StringType,
		"plan_name":                             types.StringType,
		"plan_unit":                             types.StringType,
		"plan_uuid":                             types.StringType,
		"project_description":                   types.StringType,
		"project_slug":                          types.StringType,
		"provider_description":                  types.StringType,
		"provider_message":                      types.StringType,
		"provider_message_attachment":           types.StringType,
		"provider_message_updated_at":           types.StringType,
		"provider_message_url":                  types.StringType,
		"provider_name":                         types.StringType,
		"provider_rejection_comment":            types.StringType,
		"provider_reviewed_at":                  types.StringType,
		"provider_reviewed_by":                  types.StringType,
		"provider_reviewed_by_full_name":        types.StringType,
		"provider_reviewed_by_username":         types.StringType,
		"provider_slug":                         types.StringType,
		"provider_uuid":                         types.StringType,
		"request_comment":                       types.StringType,
		"resource_end_date":                     types.StringType,
		"resource_name":                         types.StringType,
		"resource_type":                         types.StringType,
		"resource_uuid":                         types.StringType,
		"slug":                                  types.StringType,
		"start_date":                            types.StringType,
		"state":                                 types.StringType,
		"termination_comment":                   types.StringType,
		"type":                                  types.StringType,
		"url":                                   types.StringType,
		"uuid":                                  types.StringType,
	}}
}
func OrderInProgressAwardType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"awarded_limits":          types.MapType{ElemType: types.StringType},
		"call_name":               types.StringType,
		"call_uuid":               types.StringType,
		"can_read":                types.BoolType,
		"proposal_name":           types.StringType,
		"proposal_uuid":           types.StringType,
		"requested_limits":        types.MapType{ElemType: types.StringType},
		"requested_offering_uuid": types.StringType,
		"round_name":              types.StringType,
	}}
}
func OrderInProgressIssueType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":  types.StringType,
		"uuid": types.StringType,
	}}
}
func ReportSectionType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"body":   types.StringType,
		"header": types.StringType,
	}}
}
func SpendingLimitStatusType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"component_type":   types.StringType,
		"last_reported_at": types.StringType,
		"limit":            types.Float64Type,
		"period":           types.StringType,
		"reached":          types.BoolType,
		"resets_at":        types.StringType,
		"used":             types.Float64Type,
	}}
}

type MarketplaceResourceFiltersModel struct {
	AwardCallUuid          types.String  `tfsdk:"award_call_uuid"`
	BackendId              types.String  `tfsdk:"backend_id"`
	CategoryUuid           types.String  `tfsdk:"category_uuid"`
	ComponentCount         types.Float64 `tfsdk:"component_count"`
	Created                types.String  `tfsdk:"created"`
	CreatedBefore          types.String  `tfsdk:"created_before"`
	Customer               types.String  `tfsdk:"customer"`
	CustomerUuid           types.String  `tfsdk:"customer_uuid"`
	Downscaled             types.Bool    `tfsdk:"downscaled"`
	EffectiveEndDateBefore types.String  `tfsdk:"effective_end_date_before"`
	FlavorName             types.String  `tfsdk:"flavor_name"`
	FromAward              types.Bool    `tfsdk:"from_award"`
	HasTerminateDate       types.Bool    `tfsdk:"has_terminate_date"`
	ImageName              types.String  `tfsdk:"image_name"`
	IsAttached             types.Bool    `tfsdk:"is_attached"`
	IsInGracePeriod        types.Bool    `tfsdk:"is_in_grace_period"`
	LexisLinksSupported    types.Bool    `tfsdk:"lexis_links_supported"`
	LimitBased             types.Bool    `tfsdk:"limit_based"`
	LimitComponentCount    types.Float64 `tfsdk:"limit_component_count"`
	Modified               types.String  `tfsdk:"modified"`
	ModifiedBefore         types.String  `tfsdk:"modified_before"`
	Name                   types.String  `tfsdk:"name"`
	NameExact              types.String  `tfsdk:"name_exact"`
	Offering               types.String  `tfsdk:"offering"`
	OfferingBillable       types.Bool    `tfsdk:"offering_billable"`
	OfferingShared         types.Bool    `tfsdk:"offering_shared"`
	OfferingSlug           types.String  `tfsdk:"offering_slug"`
	OfferingType           types.String  `tfsdk:"offering_type"`
	OfferingUuid           types.String  `tfsdk:"offering_uuid"`
	OnlyLimitBased         types.Bool    `tfsdk:"only_limit_based"`
	OnlyUsageBased         types.Bool    `tfsdk:"only_usage_based"`
	OrderState             types.String  `tfsdk:"order_state"`
	ParentOfferingUuid     types.String  `tfsdk:"parent_offering_uuid"`
	Paused                 types.Bool    `tfsdk:"paused"`
	PlanUuid               types.String  `tfsdk:"plan_uuid"`
	ProjectName            types.String  `tfsdk:"project_name"`
	ProjectUuid            types.String  `tfsdk:"project_uuid"`
	ProviderUuid           types.String  `tfsdk:"provider_uuid"`
	Query                  types.String  `tfsdk:"query"`
	ResourceAttributes     types.String  `tfsdk:"resource_attributes"`
	RestrictMemberAccess   types.Bool    `tfsdk:"restrict_member_access"`
	RuntimeState           types.String  `tfsdk:"runtime_state"`
	Scope                  types.String  `tfsdk:"scope"`
	ServiceManagerUuid     types.String  `tfsdk:"service_manager_uuid"`
	Slug                   types.String  `tfsdk:"slug"`
	State                  types.String  `tfsdk:"state"`
	UsageBased             types.Bool    `tfsdk:"usage_based"`
	VisibleToProviders     types.Bool    `tfsdk:"visible_to_providers"`
	VisibleToUsername      types.String  `tfsdk:"visible_to_username"`
}

func (m *MarketplaceResourceFiltersModel) GetSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Filter parameters for querying Marketplace Resource",
		Attributes: map[string]schema.Attribute{
			"award_call_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Matches only what the caller sees as its provider.",
			},
			"backend_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Backend ID",
			},
			"category_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Category UUID",
			},
			"component_count": schema.Float64Attribute{
				Optional:            true,
				MarkdownDescription: "Filter by exact number of components",
			},
			"created": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Created after",
			},
			"created_before": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Created before",
			},
			"customer": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Customer URL",
			},
			"customer_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Customer UUID",
			},
			"downscaled": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Downscaled",
			},
			"effective_end_date_before": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resources whose resource_effective_end_date is on or before this date. A resource without an end date never matches.",
			},
			"flavor_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Flavor name",
			},
			"from_award": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Resources an awarded proposal is given, once their order is approved: those waiting for approval and those refused are left out. Matches only what the caller sees as its provider.",
			},
			"has_terminate_date": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Has termination date",
			},
			"image_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Image name",
			},
			"is_attached": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Filter by attached state",
			},
			"is_in_grace_period": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "In the offering-resolved grace period",
			},
			"lexis_links_supported": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "LEXIS links supported",
			},
			"limit_based": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Filter by limit-based offerings",
			},
			"limit_component_count": schema.Float64Attribute{
				Optional:            true,
				MarkdownDescription: "Filter by exact number of limit-based components",
			},
			"modified": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Modified after",
			},
			"modified_before": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Modified before",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Name",
			},
			"name_exact": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Name (exact)",
			},
			"offering": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering",
			},
			"offering_billable": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Offering billable",
			},
			"offering_shared": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Offering shared",
			},
			"offering_slug": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Multiple values may be separated by commas.",
			},
			"offering_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering type",
			},
			"offering_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Multiple values may be separated by commas.",
			},
			"only_limit_based": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Filter resources with only limit-based components",
			},
			"only_usage_based": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Filter resources with only usage-based components",
			},
			"order_state": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Order state",

				Validators: []validator.String{
					stringvalidator.OneOf("pending-consumer", "pending-provider", "pending-project", "pending-start-date", "executing", "done", "erred", "canceled", "rejected"),
				},
			},
			"parent_offering_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "UUID of the parent offering",
			},
			"paused": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Paused",
			},
			"plan_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Plan UUID",
			},
			"project_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Project name",
			},
			"project_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Project UUID",
			},
			"provider_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Provider UUID",
			},
			"query": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Search by resource UUID, name, slug, backend ID, effective ID, IPs or hypervisor",
			},
			"resource_attributes": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource attributes (JSON)",
			},
			"restrict_member_access": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Restrict member access",
			},
			"runtime_state": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Runtime state",
			},
			"scope": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Filter by scope URL.",
			},
			"service_manager_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Service manager UUID",
			},
			"slug": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Slug",
			},
			"state": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource state",

				Validators: []validator.String{
					stringvalidator.OneOf("Creating", "OK", "Erred", "Updating", "Terminating", "Terminated"),
				},
			},
			"usage_based": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Filter by usage-based offerings",
			},
			"visible_to_providers": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Include only resources visible to service providers",
			},
			"visible_to_username": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Visible to username",
			},
		},
	}
}

type MarketplaceResourceModel struct {
	UUID                       types.String      `tfsdk:"id"`
	ApiKeyCounts               types.Map         `tfsdk:"api_key_counts"`
	Attributes                 types.Map         `tfsdk:"attributes"`
	Award                      types.Object      `tfsdk:"award"`
	BackendId                  types.String      `tfsdk:"backend_id"`
	CanTerminate               types.Bool        `tfsdk:"can_terminate"`
	CategoryIcon               types.String      `tfsdk:"category_icon"`
	CategoryUuid               types.String      `tfsdk:"category_uuid"`
	CustomerSlug               types.String      `tfsdk:"customer_slug"`
	DeliveryProblems           types.List        `tfsdk:"delivery_problems"`
	Description                types.String      `tfsdk:"description"`
	DisplayLimits              types.Map         `tfsdk:"display_limits"`
	Downscaled                 types.Bool        `tfsdk:"downscaled"`
	EffectiveId                types.String      `tfsdk:"effective_id"`
	EndDate                    types.String      `tfsdk:"end_date"`
	EndDateRequestedBy         types.String      `tfsdk:"end_date_requested_by"`
	EndDateUpdatedAt           timetypes.RFC3339 `tfsdk:"end_date_updated_at"`
	Endpoints                  types.List        `tfsdk:"endpoints"`
	ErrorMessage               types.String      `tfsdk:"error_message"`
	GracePeriodEndDate         types.String      `tfsdk:"grace_period_end_date"`
	HasApiKeys                 types.Bool        `tfsdk:"has_api_keys"`
	IsInGracePeriod            types.Bool        `tfsdk:"is_in_grace_period"`
	LastSync                   timetypes.RFC3339 `tfsdk:"last_sync"`
	LimitUsage                 types.Map         `tfsdk:"limit_usage"`
	Limits                     types.Map         `tfsdk:"limits"`
	Name                       types.String      `tfsdk:"name"`
	Offering                   types.String      `tfsdk:"offering"`
	OfferingAccountSettings    types.Object      `tfsdk:"offering_account_settings"`
	OfferingBackendId          types.String      `tfsdk:"offering_backend_id"`
	OfferingBillable           types.Bool        `tfsdk:"offering_billable"`
	OfferingComponents         types.List        `tfsdk:"offering_components"`
	OfferingDescription        types.String      `tfsdk:"offering_description"`
	OfferingImage              types.String      `tfsdk:"offering_image"`
	OfferingPluginOptions      types.Map         `tfsdk:"offering_plugin_options"`
	OfferingReleaseSettings    types.Object      `tfsdk:"offering_release_settings"`
	OfferingShared             types.Bool        `tfsdk:"offering_shared"`
	OfferingSlug               types.String      `tfsdk:"offering_slug"`
	OfferingState              types.String      `tfsdk:"offering_state"`
	OfferingThumbnail          types.String      `tfsdk:"offering_thumbnail"`
	OfferingType               types.String      `tfsdk:"offering_type"`
	OfferingUuid               types.String      `tfsdk:"offering_uuid"`
	OptionSecrets              types.Map         `tfsdk:"option_secrets"`
	Options                    types.Map         `tfsdk:"options"`
	OrderInProgress            types.Object      `tfsdk:"order_in_progress"`
	ParentName                 types.String      `tfsdk:"parent_name"`
	ParentOfferingName         types.String      `tfsdk:"parent_offering_name"`
	ParentOfferingSlug         types.String      `tfsdk:"parent_offering_slug"`
	ParentOfferingUuid         types.String      `tfsdk:"parent_offering_uuid"`
	ParentUuid                 types.String      `tfsdk:"parent_uuid"`
	Paused                     types.Bool        `tfsdk:"paused"`
	Plan                       types.String      `tfsdk:"plan"`
	PlanDescription            types.String      `tfsdk:"plan_description"`
	PlanName                   types.String      `tfsdk:"plan_name"`
	PlanUnit                   types.String      `tfsdk:"plan_unit"`
	PlanUuid                   types.String      `tfsdk:"plan_uuid"`
	PrepaidTotalComponentTypes types.List        `tfsdk:"prepaid_total_component_types"`
	Project                    types.String      `tfsdk:"project"`
	ProjectDescription         types.String      `tfsdk:"project_description"`
	ProjectEffectiveEndDate    types.String      `tfsdk:"project_effective_end_date"`
	ProjectEndDate             types.String      `tfsdk:"project_end_date"`
	ProjectEndDateRequestedBy  types.String      `tfsdk:"project_end_date_requested_by"`
	ProjectIsInGracePeriod     types.Bool        `tfsdk:"project_is_in_grace_period"`
	ProjectSlug                types.String      `tfsdk:"project_slug"`
	ProjectStartDate           types.String      `tfsdk:"project_start_date"`
	ProviderDescription        types.String      `tfsdk:"provider_description"`
	ProviderName               types.String      `tfsdk:"provider_name"`
	ProviderSlug               types.String      `tfsdk:"provider_slug"`
	ProviderUuid               types.String      `tfsdk:"provider_uuid"`
	RenewalDate                types.Map         `tfsdk:"renewal_date"`
	Report                     types.List        `tfsdk:"report"`
	ResourceEffectiveEndDate   types.String      `tfsdk:"resource_effective_end_date"`
	ResourceType               types.String      `tfsdk:"resource_type"`
	ResourceUuid               types.String      `tfsdk:"resource_uuid"`
	RestrictMemberAccess       types.Bool        `tfsdk:"restrict_member_access"`
	Scope                      types.String      `tfsdk:"scope"`
	Slug                       types.String      `tfsdk:"slug"`
	SpendingLimitStatus        types.List        `tfsdk:"spending_limit_status"`
	SpendingLimits             types.Map         `tfsdk:"spending_limits"`
	State                      types.String      `tfsdk:"state"`
	TerminatedAt               timetypes.RFC3339 `tfsdk:"terminated_at"`
	Url                        types.String      `tfsdk:"url"`
	UsageLimitRestriction      types.String      `tfsdk:"usage_limit_restriction"`
	UsageLimitResumesAt        timetypes.RFC3339 `tfsdk:"usage_limit_resumes_at"`
	UserRequiresReconsent      types.Bool        `tfsdk:"user_requires_reconsent"`
	Username                   types.String      `tfsdk:"username"`
}

// CopyFrom maps the API response to the model fields.
func (model *MarketplaceResourceModel) CopyFrom(ctx context.Context, apiResp MarketplaceResourceResponse) diag.Diagnostics {
	var diags diag.Diagnostics

	model.UUID = types.StringPointerValue(apiResp.UUID)

	if apiResp.ApiKeyCounts != nil {
		valApiKeyCounts, diagsApiKeyCounts := types.MapValueFrom(ctx, types.Int64Type, apiResp.ApiKeyCounts)
		diags.Append(diagsApiKeyCounts...)
		model.ApiKeyCounts = valApiKeyCounts
	} else {
		model.ApiKeyCounts = types.MapNull(types.Int64Type)
	}

	if apiResp.Attributes != nil {
		valAttributes, diagsAttributes := types.MapValueFrom(ctx, types.StringType, apiResp.Attributes)
		diags.Append(diagsAttributes...)
		model.Attributes = valAttributes
	} else {
		model.Attributes = types.MapNull(types.StringType)
	}

	if apiResp.Award != nil {
		valAward, diagsAward := types.ObjectValueFrom(ctx, AwardType().AttrTypes, *apiResp.Award)
		diags.Append(diagsAward...)
		model.Award = valAward
	} else {
		model.Award = types.ObjectNull(AwardType().AttrTypes)
	}

	model.BackendId = common.StringPointerValue(apiResp.BackendId)

	model.CanTerminate = types.BoolPointerValue(apiResp.CanTerminate)

	model.CategoryIcon = common.StringPointerValue(apiResp.CategoryIcon)

	model.CategoryUuid = common.StringPointerValue(apiResp.CategoryUuid)

	model.CustomerSlug = common.StringPointerValue(apiResp.CustomerSlug)

	if apiResp.DeliveryProblems != nil {
		valDeliveryProblems, diagsDeliveryProblems := types.ListValueFrom(ctx, DeliveryProblemType(), apiResp.DeliveryProblems)
		diags.Append(diagsDeliveryProblems...)
		model.DeliveryProblems = valDeliveryProblems
	} else {
		model.DeliveryProblems = types.ListNull(DeliveryProblemType())
	}

	model.Description = common.StringPointerValue(apiResp.Description)

	if apiResp.DisplayLimits != nil {
		valDisplayLimits, diagsDisplayLimits := types.MapValueFrom(ctx, types.Float64Type, apiResp.DisplayLimits)
		diags.Append(diagsDisplayLimits...)
		model.DisplayLimits = valDisplayLimits
	} else {
		model.DisplayLimits = types.MapNull(types.Float64Type)
	}

	model.Downscaled = types.BoolPointerValue(apiResp.Downscaled)

	model.EffectiveId = common.StringPointerValue(apiResp.EffectiveId)

	model.EndDate = common.StringPointerValue(apiResp.EndDate)

	model.EndDateRequestedBy = common.StringPointerValue(apiResp.EndDateRequestedBy)

	valEndDateUpdatedAt, diagsEndDateUpdatedAt := timetypes.NewRFC3339PointerValue(apiResp.EndDateUpdatedAt)
	diags.Append(diagsEndDateUpdatedAt...)
	model.EndDateUpdatedAt = valEndDateUpdatedAt

	if apiResp.Endpoints != nil {
		valEndpoints, diagsEndpoints := types.ListValueFrom(ctx, NestedEndpointType(), apiResp.Endpoints)
		diags.Append(diagsEndpoints...)
		model.Endpoints = valEndpoints
	} else {
		model.Endpoints = types.ListNull(NestedEndpointType())
	}

	model.ErrorMessage = common.StringPointerValue(apiResp.ErrorMessage)

	model.GracePeriodEndDate = common.StringPointerValue(apiResp.GracePeriodEndDate)

	model.HasApiKeys = types.BoolPointerValue(apiResp.HasApiKeys)

	model.IsInGracePeriod = types.BoolPointerValue(apiResp.IsInGracePeriod)

	valLastSync, diagsLastSync := timetypes.NewRFC3339PointerValue(apiResp.LastSync)
	diags.Append(diagsLastSync...)
	model.LastSync = valLastSync

	if apiResp.LimitUsage != nil {
		valLimitUsage, diagsLimitUsage := types.MapValueFrom(ctx, types.Float64Type, apiResp.LimitUsage)
		diags.Append(diagsLimitUsage...)
		model.LimitUsage = valLimitUsage
	} else {
		model.LimitUsage = types.MapNull(types.Float64Type)
	}

	if apiResp.Limits != nil {
		valLimits, diagsLimits := types.MapValueFrom(ctx, types.Float64Type, apiResp.Limits)
		diags.Append(diagsLimits...)
		model.Limits = valLimits
	} else {
		model.Limits = types.MapNull(types.Float64Type)
	}

	model.Name = common.StringPointerValue(apiResp.Name)

	model.Offering = common.StringPointerValue(apiResp.Offering)

	if apiResp.OfferingAccountSettings != nil {
		valOfferingAccountSettings, diagsOfferingAccountSettings := types.ObjectValueFrom(ctx, OfferingAccountSettingsType().AttrTypes, *apiResp.OfferingAccountSettings)
		diags.Append(diagsOfferingAccountSettings...)
		model.OfferingAccountSettings = valOfferingAccountSettings
	} else {
		model.OfferingAccountSettings = types.ObjectNull(OfferingAccountSettingsType().AttrTypes)
	}

	model.OfferingBackendId = common.StringPointerValue(apiResp.OfferingBackendId)

	model.OfferingBillable = types.BoolPointerValue(apiResp.OfferingBillable)

	if apiResp.OfferingComponents != nil {
		valOfferingComponents, diagsOfferingComponents := types.ListValueFrom(ctx, OfferingComponentType(), apiResp.OfferingComponents)
		diags.Append(diagsOfferingComponents...)
		model.OfferingComponents = valOfferingComponents
	} else {
		model.OfferingComponents = types.ListNull(OfferingComponentType())
	}

	model.OfferingDescription = common.StringPointerValue(apiResp.OfferingDescription)

	model.OfferingImage = common.StringPointerValue(apiResp.OfferingImage)

	if apiResp.OfferingPluginOptions != nil {
		valOfferingPluginOptions, diagsOfferingPluginOptions := types.MapValueFrom(ctx, types.StringType, apiResp.OfferingPluginOptions)
		diags.Append(diagsOfferingPluginOptions...)
		model.OfferingPluginOptions = valOfferingPluginOptions
	} else {
		model.OfferingPluginOptions = types.MapNull(types.StringType)
	}

	if apiResp.OfferingReleaseSettings != nil {
		valOfferingReleaseSettings, diagsOfferingReleaseSettings := types.ObjectValueFrom(ctx, OfferingReleaseSettingsType().AttrTypes, *apiResp.OfferingReleaseSettings)
		diags.Append(diagsOfferingReleaseSettings...)
		model.OfferingReleaseSettings = valOfferingReleaseSettings
	} else {
		model.OfferingReleaseSettings = types.ObjectNull(OfferingReleaseSettingsType().AttrTypes)
	}

	model.OfferingShared = types.BoolPointerValue(apiResp.OfferingShared)

	model.OfferingSlug = common.StringPointerValue(apiResp.OfferingSlug)

	model.OfferingState = common.StringPointerValue(apiResp.OfferingState)

	model.OfferingThumbnail = common.StringPointerValue(apiResp.OfferingThumbnail)

	model.OfferingType = common.StringPointerValue(apiResp.OfferingType)

	model.OfferingUuid = common.StringPointerValue(apiResp.OfferingUuid)

	if apiResp.OptionSecrets != nil {
		valOptionSecrets, diagsOptionSecrets := types.MapValueFrom(ctx, types.StringType, apiResp.OptionSecrets)
		diags.Append(diagsOptionSecrets...)
		model.OptionSecrets = valOptionSecrets
	} else {
		model.OptionSecrets = types.MapNull(types.StringType)
	}

	if apiResp.Options != nil {
		valOptions, diagsOptions := types.MapValueFrom(ctx, types.StringType, apiResp.Options)
		diags.Append(diagsOptions...)
		model.Options = valOptions
	} else {
		model.Options = types.MapNull(types.StringType)
	}

	if apiResp.OrderInProgress != nil {
		valOrderInProgress, diagsOrderInProgress := types.ObjectValueFrom(ctx, OrderInProgressType().AttrTypes, *apiResp.OrderInProgress)
		diags.Append(diagsOrderInProgress...)
		model.OrderInProgress = valOrderInProgress
	} else {
		model.OrderInProgress = types.ObjectNull(OrderInProgressType().AttrTypes)
	}

	model.ParentName = common.StringPointerValue(apiResp.ParentName)

	model.ParentOfferingName = common.StringPointerValue(apiResp.ParentOfferingName)

	model.ParentOfferingSlug = common.StringPointerValue(apiResp.ParentOfferingSlug)

	model.ParentOfferingUuid = common.StringPointerValue(apiResp.ParentOfferingUuid)

	model.ParentUuid = common.StringPointerValue(apiResp.ParentUuid)

	model.Paused = types.BoolPointerValue(apiResp.Paused)

	model.Plan = common.StringPointerValue(apiResp.Plan)

	model.PlanDescription = common.StringPointerValue(apiResp.PlanDescription)

	model.PlanName = common.StringPointerValue(apiResp.PlanName)

	model.PlanUnit = common.StringPointerValue(apiResp.PlanUnit)

	model.PlanUuid = common.StringPointerValue(apiResp.PlanUuid)

	if apiResp.PrepaidTotalComponentTypes != nil {
		valPrepaidTotalComponentTypes, diagsPrepaidTotalComponentTypes := types.ListValueFrom(ctx, types.StringType, apiResp.PrepaidTotalComponentTypes)
		diags.Append(diagsPrepaidTotalComponentTypes...)
		model.PrepaidTotalComponentTypes = valPrepaidTotalComponentTypes
	} else {
		model.PrepaidTotalComponentTypes = types.ListNull(types.StringType)
	}

	model.Project = common.StringPointerValue(apiResp.Project)

	model.ProjectDescription = common.StringPointerValue(apiResp.ProjectDescription)

	model.ProjectEffectiveEndDate = common.StringPointerValue(apiResp.ProjectEffectiveEndDate)

	model.ProjectEndDate = common.StringPointerValue(apiResp.ProjectEndDate)

	model.ProjectEndDateRequestedBy = common.StringPointerValue(apiResp.ProjectEndDateRequestedBy)

	model.ProjectIsInGracePeriod = types.BoolPointerValue(apiResp.ProjectIsInGracePeriod)

	model.ProjectSlug = common.StringPointerValue(apiResp.ProjectSlug)

	model.ProjectStartDate = common.StringPointerValue(apiResp.ProjectStartDate)

	model.ProviderDescription = common.StringPointerValue(apiResp.ProviderDescription)

	model.ProviderName = common.StringPointerValue(apiResp.ProviderName)

	model.ProviderSlug = common.StringPointerValue(apiResp.ProviderSlug)

	model.ProviderUuid = common.StringPointerValue(apiResp.ProviderUuid)

	if apiResp.RenewalDate != nil {
		valRenewalDate, diagsRenewalDate := types.MapValueFrom(ctx, types.StringType, apiResp.RenewalDate)
		diags.Append(diagsRenewalDate...)
		model.RenewalDate = valRenewalDate
	} else {
		model.RenewalDate = types.MapNull(types.StringType)
	}

	if apiResp.Report != nil {
		valReport, diagsReport := types.ListValueFrom(ctx, ReportSectionType(), apiResp.Report)
		diags.Append(diagsReport...)
		model.Report = valReport
	} else {
		model.Report = types.ListNull(ReportSectionType())
	}

	model.ResourceEffectiveEndDate = common.StringPointerValue(apiResp.ResourceEffectiveEndDate)

	model.ResourceType = common.StringPointerValue(apiResp.ResourceType)

	model.ResourceUuid = common.StringPointerValue(apiResp.ResourceUuid)

	model.RestrictMemberAccess = types.BoolPointerValue(apiResp.RestrictMemberAccess)

	model.Scope = common.StringPointerValue(apiResp.Scope)

	model.Slug = common.StringPointerValue(apiResp.Slug)

	if apiResp.SpendingLimitStatus != nil {
		valSpendingLimitStatus, diagsSpendingLimitStatus := types.ListValueFrom(ctx, SpendingLimitStatusType(), apiResp.SpendingLimitStatus)
		diags.Append(diagsSpendingLimitStatus...)
		model.SpendingLimitStatus = valSpendingLimitStatus
	} else {
		model.SpendingLimitStatus = types.ListNull(SpendingLimitStatusType())
	}

	if apiResp.SpendingLimits != nil {
		valSpendingLimits, diagsSpendingLimits := types.MapValueFrom(ctx, types.StringType, apiResp.SpendingLimits)
		diags.Append(diagsSpendingLimits...)
		model.SpendingLimits = valSpendingLimits
	} else {
		model.SpendingLimits = types.MapNull(types.StringType)
	}

	model.State = common.StringPointerValue(apiResp.State)

	valTerminatedAt, diagsTerminatedAt := timetypes.NewRFC3339PointerValue(apiResp.TerminatedAt)
	diags.Append(diagsTerminatedAt...)
	model.TerminatedAt = valTerminatedAt

	model.Url = common.StringPointerValue(apiResp.Url)

	model.UsageLimitRestriction = common.StringPointerValue(apiResp.UsageLimitRestriction)

	valUsageLimitResumesAt, diagsUsageLimitResumesAt := timetypes.NewRFC3339PointerValue(apiResp.UsageLimitResumesAt)
	diags.Append(diagsUsageLimitResumesAt...)
	model.UsageLimitResumesAt = valUsageLimitResumesAt

	model.UserRequiresReconsent = types.BoolPointerValue(apiResp.UserRequiresReconsent)

	model.Username = common.StringPointerValue(apiResp.Username)

	return diags
}

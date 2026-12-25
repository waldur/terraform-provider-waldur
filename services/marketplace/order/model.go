package order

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

func AwardType() types.ObjectType {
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
func IssueType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"key":  types.StringType,
		"uuid": types.StringType,
	}}
}

type MarketplaceOrderFiltersModel struct {
	CanApproveAsConsumer types.Bool   `tfsdk:"can_approve_as_consumer"`
	CanApproveAsProvider types.Bool   `tfsdk:"can_approve_as_provider"`
	CategoryUuid         types.String `tfsdk:"category_uuid"`
	Created              types.String `tfsdk:"created"`
	CreatedBefore        types.String `tfsdk:"created_before"`
	CustomerUuid         types.String `tfsdk:"customer_uuid"`
	FromAward            types.Bool   `tfsdk:"from_award"`
	Modified             types.String `tfsdk:"modified"`
	ModifiedBefore       types.String `tfsdk:"modified_before"`
	Offering             types.String `tfsdk:"offering"`
	OfferingSlug         types.String `tfsdk:"offering_slug"`
	OfferingType         types.String `tfsdk:"offering_type"`
	OfferingUuid         types.String `tfsdk:"offering_uuid"`
	ParentOfferingUuid   types.String `tfsdk:"parent_offering_uuid"`
	ProjectUuid          types.String `tfsdk:"project_uuid"`
	ProviderUuid         types.String `tfsdk:"provider_uuid"`
	Query                types.String `tfsdk:"query"`
	Resource             types.String `tfsdk:"resource"`
	ResourceName         types.String `tfsdk:"resource_name"`
	ResourceUuid         types.String `tfsdk:"resource_uuid"`
	ServiceManagerUuid   types.String `tfsdk:"service_manager_uuid"`
	Slug                 types.String `tfsdk:"slug"`
	State                types.String `tfsdk:"state"`
	Type                 types.String `tfsdk:"type"`
	WasAutoApproved      types.Bool   `tfsdk:"was_auto_approved"`
}

func (m *MarketplaceOrderFiltersModel) GetSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Filter parameters for querying Marketplace Order",
		Attributes: map[string]schema.Attribute{
			"can_approve_as_consumer": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Can approve as consumer",
			},
			"can_approve_as_provider": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Can approve as provider",
			},
			"category_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Category UUID",
			},
			"created": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Created after",
			},
			"created_before": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Created before",
			},
			"customer_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Customer UUID",
			},
			"from_award": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Placed by a proposal's award",
			},
			"modified": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Modified after",
			},
			"modified_before": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Modified before",
			},
			"offering": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering",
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
				MarkdownDescription: "Offering UUID",
			},
			"parent_offering_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "UUID of the parent offering",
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
				MarkdownDescription: "Search by order UUID, slug, project name or resource name",
			},
			"resource": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource URL",
			},
			"resource_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource name",
			},
			"resource_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource UUID",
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
				MarkdownDescription: "Order state",

				Validators: []validator.String{
					stringvalidator.OneOf("pending-consumer", "pending-provider", "pending-project", "pending-start-date", "executing", "done", "erred", "canceled", "rejected"),
				},
			},
			"type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Order type",

				Validators: []validator.String{
					stringvalidator.OneOf("Create", "Update", "Terminate", "Restore"),
				},
			},
			"was_auto_approved": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Auto-approved",
			},
		},
	}
}

type MarketplaceOrderModel struct {
	UUID                              types.String      `tfsdk:"id"`
	ActivationPrice                   types.Float64     `tfsdk:"activation_price"`
	Attachment                        types.String      `tfsdk:"attachment"`
	Attributes                        types.Map         `tfsdk:"attributes"`
	AutoApproved                      types.Bool        `tfsdk:"auto_approved"`
	AutoApprovedByRuleScope           types.String      `tfsdk:"auto_approved_by_rule_scope"`
	AutoApprovedByRuleUuid            types.String      `tfsdk:"auto_approved_by_rule_uuid"`
	AutoApprovedCostLimitSnapshot     types.String      `tfsdk:"auto_approved_cost_limit_snapshot"`
	Award                             types.Object      `tfsdk:"award"`
	BackendId                         types.String      `tfsdk:"backend_id"`
	CanTerminate                      types.Bool        `tfsdk:"can_terminate"`
	CategoryIcon                      types.String      `tfsdk:"category_icon"`
	CategoryUuid                      types.String      `tfsdk:"category_uuid"`
	CompletedAt                       timetypes.RFC3339 `tfsdk:"completed_at"`
	ConsumerMessage                   types.String      `tfsdk:"consumer_message"`
	ConsumerMessageAttachment         types.String      `tfsdk:"consumer_message_attachment"`
	ConsumerMessageUpdatedAt          timetypes.RFC3339 `tfsdk:"consumer_message_updated_at"`
	ConsumerRejectionComment          types.String      `tfsdk:"consumer_rejection_comment"`
	ConsumerReviewedAt                timetypes.RFC3339 `tfsdk:"consumer_reviewed_at"`
	ConsumerReviewedBy                types.String      `tfsdk:"consumer_reviewed_by"`
	ConsumerReviewedByFullName        types.String      `tfsdk:"consumer_reviewed_by_full_name"`
	ConsumerReviewedByUsername        types.String      `tfsdk:"consumer_reviewed_by_username"`
	Cost                              types.String      `tfsdk:"cost"`
	CreatedByCivilNumber              types.String      `tfsdk:"created_by_civil_number"`
	CreatedByEmail                    types.String      `tfsdk:"created_by_email"`
	CreatedByFullName                 types.String      `tfsdk:"created_by_full_name"`
	CreatedByOrganization             types.String      `tfsdk:"created_by_organization"`
	CreatedByOrganizationAddress      types.String      `tfsdk:"created_by_organization_address"`
	CreatedByOrganizationCountry      types.String      `tfsdk:"created_by_organization_country"`
	CreatedByOrganizationRegistryCode types.String      `tfsdk:"created_by_organization_registry_code"`
	CreatedByOrganizationVatCode      types.String      `tfsdk:"created_by_organization_vat_code"`
	CreatedByUsername                 types.String      `tfsdk:"created_by_username"`
	CustomerSlug                      types.String      `tfsdk:"customer_slug"`
	ErrorMessage                      types.String      `tfsdk:"error_message"`
	ErrorUpdatedAt                    timetypes.RFC3339 `tfsdk:"error_updated_at"`
	FixedPrice                        types.Float64     `tfsdk:"fixed_price"`
	Issue                             types.Object      `tfsdk:"issue"`
	Limits                            types.Map         `tfsdk:"limits"`
	MarketplaceResourceUuid           types.String      `tfsdk:"marketplace_resource_uuid"`
	NewCostEstimate                   types.String      `tfsdk:"new_cost_estimate"`
	NewPlanBillingMode                types.String      `tfsdk:"new_plan_billing_mode"`
	NewPlanName                       types.String      `tfsdk:"new_plan_name"`
	NewPlanUuid                       types.String      `tfsdk:"new_plan_uuid"`
	Offering                          types.String      `tfsdk:"offering"`
	OfferingBillable                  types.Bool        `tfsdk:"offering_billable"`
	OfferingDescription               types.String      `tfsdk:"offering_description"`
	OfferingImage                     types.String      `tfsdk:"offering_image"`
	OfferingPluginOptions             types.Map         `tfsdk:"offering_plugin_options"`
	OfferingShared                    types.Bool        `tfsdk:"offering_shared"`
	OfferingThumbnail                 types.String      `tfsdk:"offering_thumbnail"`
	OfferingType                      types.String      `tfsdk:"offering_type"`
	OfferingUuid                      types.String      `tfsdk:"offering_uuid"`
	OldCostEstimate                   types.Float64     `tfsdk:"old_cost_estimate"`
	OldPlanBillingMode                types.String      `tfsdk:"old_plan_billing_mode"`
	OldPlanName                       types.String      `tfsdk:"old_plan_name"`
	OldPlanUuid                       types.String      `tfsdk:"old_plan_uuid"`
	OptionSecrets                     types.Map         `tfsdk:"option_secrets"`
	OrderSubtype                      types.String      `tfsdk:"order_subtype"`
	Output                            types.String      `tfsdk:"output"`
	OutputUpdatedAt                   timetypes.RFC3339 `tfsdk:"output_updated_at"`
	Plan                              types.String      `tfsdk:"plan"`
	PlanDescription                   types.String      `tfsdk:"plan_description"`
	PlanName                          types.String      `tfsdk:"plan_name"`
	PlanUnit                          types.String      `tfsdk:"plan_unit"`
	PlanUuid                          types.String      `tfsdk:"plan_uuid"`
	ProjectDescription                types.String      `tfsdk:"project_description"`
	ProjectSlug                       types.String      `tfsdk:"project_slug"`
	ProviderDescription               types.String      `tfsdk:"provider_description"`
	ProviderMessage                   types.String      `tfsdk:"provider_message"`
	ProviderMessageAttachment         types.String      `tfsdk:"provider_message_attachment"`
	ProviderMessageUpdatedAt          timetypes.RFC3339 `tfsdk:"provider_message_updated_at"`
	ProviderMessageUrl                types.String      `tfsdk:"provider_message_url"`
	ProviderName                      types.String      `tfsdk:"provider_name"`
	ProviderRejectionComment          types.String      `tfsdk:"provider_rejection_comment"`
	ProviderReviewedAt                timetypes.RFC3339 `tfsdk:"provider_reviewed_at"`
	ProviderReviewedBy                types.String      `tfsdk:"provider_reviewed_by"`
	ProviderReviewedByFullName        types.String      `tfsdk:"provider_reviewed_by_full_name"`
	ProviderReviewedByUsername        types.String      `tfsdk:"provider_reviewed_by_username"`
	ProviderSlug                      types.String      `tfsdk:"provider_slug"`
	ProviderUuid                      types.String      `tfsdk:"provider_uuid"`
	RequestComment                    types.String      `tfsdk:"request_comment"`
	ResourceEndDate                   types.String      `tfsdk:"resource_end_date"`
	ResourceName                      types.String      `tfsdk:"resource_name"`
	ResourceType                      types.String      `tfsdk:"resource_type"`
	ResourceUuid                      types.String      `tfsdk:"resource_uuid"`
	Slug                              types.String      `tfsdk:"slug"`
	StartDate                         types.String      `tfsdk:"start_date"`
	State                             types.String      `tfsdk:"state"`
	TerminationComment                types.String      `tfsdk:"termination_comment"`
	Type                              types.String      `tfsdk:"type"`
	Url                               types.String      `tfsdk:"url"`
}

// CopyFrom maps the API response to the model fields.
func (model *MarketplaceOrderModel) CopyFrom(ctx context.Context, apiResp MarketplaceOrderResponse) diag.Diagnostics {
	var diags diag.Diagnostics

	model.UUID = types.StringPointerValue(apiResp.UUID)

	model.ActivationPrice = types.Float64PointerValue(apiResp.ActivationPrice.Float64Ptr())

	model.Attachment = common.StringPointerValue(apiResp.Attachment)

	if apiResp.Attributes != nil {
		valAttributes, diagsAttributes := types.MapValueFrom(ctx, types.StringType, apiResp.Attributes)
		diags.Append(diagsAttributes...)
		model.Attributes = valAttributes
	} else {
		model.Attributes = types.MapNull(types.StringType)
	}

	model.AutoApproved = types.BoolPointerValue(apiResp.AutoApproved)

	model.AutoApprovedByRuleScope = common.StringPointerValue(apiResp.AutoApprovedByRuleScope)

	model.AutoApprovedByRuleUuid = common.StringPointerValue(apiResp.AutoApprovedByRuleUuid)

	model.AutoApprovedCostLimitSnapshot = common.StringPointerValue(apiResp.AutoApprovedCostLimitSnapshot)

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

	valCompletedAt, diagsCompletedAt := timetypes.NewRFC3339PointerValue(apiResp.CompletedAt)
	diags.Append(diagsCompletedAt...)
	model.CompletedAt = valCompletedAt

	model.ConsumerMessage = common.StringPointerValue(apiResp.ConsumerMessage)

	model.ConsumerMessageAttachment = common.StringPointerValue(apiResp.ConsumerMessageAttachment)

	valConsumerMessageUpdatedAt, diagsConsumerMessageUpdatedAt := timetypes.NewRFC3339PointerValue(apiResp.ConsumerMessageUpdatedAt)
	diags.Append(diagsConsumerMessageUpdatedAt...)
	model.ConsumerMessageUpdatedAt = valConsumerMessageUpdatedAt

	model.ConsumerRejectionComment = common.StringPointerValue(apiResp.ConsumerRejectionComment)

	valConsumerReviewedAt, diagsConsumerReviewedAt := timetypes.NewRFC3339PointerValue(apiResp.ConsumerReviewedAt)
	diags.Append(diagsConsumerReviewedAt...)
	model.ConsumerReviewedAt = valConsumerReviewedAt

	model.ConsumerReviewedBy = common.StringPointerValue(apiResp.ConsumerReviewedBy)

	model.ConsumerReviewedByFullName = common.StringPointerValue(apiResp.ConsumerReviewedByFullName)

	model.ConsumerReviewedByUsername = common.StringPointerValue(apiResp.ConsumerReviewedByUsername)

	model.Cost = common.StringPointerValue(apiResp.Cost)

	model.CreatedByCivilNumber = common.StringPointerValue(apiResp.CreatedByCivilNumber)

	model.CreatedByEmail = common.StringPointerValue(apiResp.CreatedByEmail)

	model.CreatedByFullName = common.StringPointerValue(apiResp.CreatedByFullName)

	model.CreatedByOrganization = common.StringPointerValue(apiResp.CreatedByOrganization)

	model.CreatedByOrganizationAddress = common.StringPointerValue(apiResp.CreatedByOrganizationAddress)

	model.CreatedByOrganizationCountry = common.StringPointerValue(apiResp.CreatedByOrganizationCountry)

	model.CreatedByOrganizationRegistryCode = common.StringPointerValue(apiResp.CreatedByOrganizationRegistryCode)

	model.CreatedByOrganizationVatCode = common.StringPointerValue(apiResp.CreatedByOrganizationVatCode)

	model.CreatedByUsername = common.StringPointerValue(apiResp.CreatedByUsername)

	model.CustomerSlug = common.StringPointerValue(apiResp.CustomerSlug)

	model.ErrorMessage = common.StringPointerValue(apiResp.ErrorMessage)

	valErrorUpdatedAt, diagsErrorUpdatedAt := timetypes.NewRFC3339PointerValue(apiResp.ErrorUpdatedAt)
	diags.Append(diagsErrorUpdatedAt...)
	model.ErrorUpdatedAt = valErrorUpdatedAt

	model.FixedPrice = types.Float64PointerValue(apiResp.FixedPrice.Float64Ptr())

	if apiResp.Issue != nil {
		valIssue, diagsIssue := types.ObjectValueFrom(ctx, IssueType().AttrTypes, *apiResp.Issue)
		diags.Append(diagsIssue...)
		model.Issue = valIssue
	} else {
		model.Issue = types.ObjectNull(IssueType().AttrTypes)
	}

	if apiResp.Limits != nil {
		valLimits, diagsLimits := types.MapValueFrom(ctx, types.Float64Type, apiResp.Limits)
		diags.Append(diagsLimits...)
		model.Limits = valLimits
	} else {
		model.Limits = types.MapNull(types.Float64Type)
	}

	model.MarketplaceResourceUuid = common.StringPointerValue(apiResp.MarketplaceResourceUuid)

	model.NewCostEstimate = common.StringPointerValue(apiResp.NewCostEstimate)

	model.NewPlanBillingMode = common.StringPointerValue(apiResp.NewPlanBillingMode)

	model.NewPlanName = common.StringPointerValue(apiResp.NewPlanName)

	model.NewPlanUuid = common.StringPointerValue(apiResp.NewPlanUuid)

	model.Offering = common.StringPointerValue(apiResp.Offering)

	model.OfferingBillable = types.BoolPointerValue(apiResp.OfferingBillable)

	model.OfferingDescription = common.StringPointerValue(apiResp.OfferingDescription)

	model.OfferingImage = common.StringPointerValue(apiResp.OfferingImage)

	if apiResp.OfferingPluginOptions != nil {
		valOfferingPluginOptions, diagsOfferingPluginOptions := types.MapValueFrom(ctx, types.StringType, apiResp.OfferingPluginOptions)
		diags.Append(diagsOfferingPluginOptions...)
		model.OfferingPluginOptions = valOfferingPluginOptions
	} else {
		model.OfferingPluginOptions = types.MapNull(types.StringType)
	}

	model.OfferingShared = types.BoolPointerValue(apiResp.OfferingShared)

	model.OfferingThumbnail = common.StringPointerValue(apiResp.OfferingThumbnail)

	model.OfferingType = common.StringPointerValue(apiResp.OfferingType)

	model.OfferingUuid = common.StringPointerValue(apiResp.OfferingUuid)

	model.OldCostEstimate = types.Float64PointerValue(apiResp.OldCostEstimate.Float64Ptr())

	model.OldPlanBillingMode = common.StringPointerValue(apiResp.OldPlanBillingMode)

	model.OldPlanName = common.StringPointerValue(apiResp.OldPlanName)

	model.OldPlanUuid = common.StringPointerValue(apiResp.OldPlanUuid)

	if apiResp.OptionSecrets != nil {
		valOptionSecrets, diagsOptionSecrets := types.MapValueFrom(ctx, types.StringType, apiResp.OptionSecrets)
		diags.Append(diagsOptionSecrets...)
		model.OptionSecrets = valOptionSecrets
	} else {
		model.OptionSecrets = types.MapNull(types.StringType)
	}

	model.OrderSubtype = common.StringPointerValue(apiResp.OrderSubtype)

	model.Output = common.StringPointerValue(apiResp.Output)

	valOutputUpdatedAt, diagsOutputUpdatedAt := timetypes.NewRFC3339PointerValue(apiResp.OutputUpdatedAt)
	diags.Append(diagsOutputUpdatedAt...)
	model.OutputUpdatedAt = valOutputUpdatedAt

	model.Plan = common.StringPointerValue(apiResp.Plan)

	model.PlanDescription = common.StringPointerValue(apiResp.PlanDescription)

	model.PlanName = common.StringPointerValue(apiResp.PlanName)

	model.PlanUnit = common.StringPointerValue(apiResp.PlanUnit)

	model.PlanUuid = common.StringPointerValue(apiResp.PlanUuid)

	model.ProjectDescription = common.StringPointerValue(apiResp.ProjectDescription)

	model.ProjectSlug = common.StringPointerValue(apiResp.ProjectSlug)

	model.ProviderDescription = common.StringPointerValue(apiResp.ProviderDescription)

	model.ProviderMessage = common.StringPointerValue(apiResp.ProviderMessage)

	model.ProviderMessageAttachment = common.StringPointerValue(apiResp.ProviderMessageAttachment)

	valProviderMessageUpdatedAt, diagsProviderMessageUpdatedAt := timetypes.NewRFC3339PointerValue(apiResp.ProviderMessageUpdatedAt)
	diags.Append(diagsProviderMessageUpdatedAt...)
	model.ProviderMessageUpdatedAt = valProviderMessageUpdatedAt

	model.ProviderMessageUrl = common.StringPointerValue(apiResp.ProviderMessageUrl)

	model.ProviderName = common.StringPointerValue(apiResp.ProviderName)

	model.ProviderRejectionComment = common.StringPointerValue(apiResp.ProviderRejectionComment)

	valProviderReviewedAt, diagsProviderReviewedAt := timetypes.NewRFC3339PointerValue(apiResp.ProviderReviewedAt)
	diags.Append(diagsProviderReviewedAt...)
	model.ProviderReviewedAt = valProviderReviewedAt

	model.ProviderReviewedBy = common.StringPointerValue(apiResp.ProviderReviewedBy)

	model.ProviderReviewedByFullName = common.StringPointerValue(apiResp.ProviderReviewedByFullName)

	model.ProviderReviewedByUsername = common.StringPointerValue(apiResp.ProviderReviewedByUsername)

	model.ProviderSlug = common.StringPointerValue(apiResp.ProviderSlug)

	model.ProviderUuid = common.StringPointerValue(apiResp.ProviderUuid)

	model.RequestComment = common.StringPointerValue(apiResp.RequestComment)

	model.ResourceEndDate = common.StringPointerValue(apiResp.ResourceEndDate)

	model.ResourceName = common.StringPointerValue(apiResp.ResourceName)

	model.ResourceType = common.StringPointerValue(apiResp.ResourceType)

	model.ResourceUuid = common.StringPointerValue(apiResp.ResourceUuid)

	model.Slug = common.StringPointerValue(apiResp.Slug)

	model.StartDate = common.StringPointerValue(apiResp.StartDate)

	model.State = common.StringPointerValue(apiResp.State)

	model.TerminationComment = common.StringPointerValue(apiResp.TerminationComment)

	model.Type = common.StringPointerValue(apiResp.Type)

	model.Url = common.StringPointerValue(apiResp.Url)

	return diags
}

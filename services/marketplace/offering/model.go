package offering

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

type MarketplaceOfferingFiltersModel struct {
	Accessible              types.Bool   `tfsdk:"accessible"`
	AccessibleViaCalls      types.Bool   `tfsdk:"accessible_via_calls"`
	AllowedCustomerUuid     types.String `tfsdk:"allowed_customer_uuid"`
	Attributes              types.String `tfsdk:"attributes"`
	Billable                types.Bool   `tfsdk:"billable"`
	CanCreateOfferingUser   types.Bool   `tfsdk:"can_create_offering_user"`
	CategoryGroupUuid       types.String `tfsdk:"category_group_uuid"`
	CategoryUuid            types.String `tfsdk:"category_uuid"`
	CollapseChildOfferings  types.Bool   `tfsdk:"collapse_child_offerings"`
	ConsumerCustomerUuid    types.String `tfsdk:"consumer_customer_uuid"`
	Created                 types.String `tfsdk:"created"`
	CreatedBefore           types.String `tfsdk:"created_before"`
	Customer                types.String `tfsdk:"customer"`
	CustomerUuid            types.String `tfsdk:"customer_uuid"`
	Description             types.String `tfsdk:"description"`
	HasActiveTermsOfService types.Bool   `tfsdk:"has_active_terms_of_service"`
	HasTermsOfService       types.Bool   `tfsdk:"has_terms_of_service"`
	Keyword                 types.String `tfsdk:"keyword"`
	Modified                types.String `tfsdk:"modified"`
	ModifiedBefore          types.String `tfsdk:"modified_before"`
	Name                    types.String `tfsdk:"name"`
	NameExact               types.String `tfsdk:"name_exact"`
	OfferingGroupUuid       types.String `tfsdk:"offering_group_uuid"`
	OpenForProposals        types.Bool   `tfsdk:"open_for_proposals"`
	OrganizationGroupUuid   types.String `tfsdk:"organization_group_uuid"`
	ParentUuid              types.String `tfsdk:"parent_uuid"`
	ProjectUuid             types.String `tfsdk:"project_uuid"`
	Query                   types.String `tfsdk:"query"`
	ResourceCustomerUuid    types.String `tfsdk:"resource_customer_uuid"`
	ResourceProjectUuid     types.String `tfsdk:"resource_project_uuid"`
	ScopeUuid               types.String `tfsdk:"scope_uuid"`
	ServiceManagerUuid      types.String `tfsdk:"service_manager_uuid"`
	Shared                  types.Bool   `tfsdk:"shared"`
	Slug                    types.String `tfsdk:"slug"`
	State                   types.String `tfsdk:"state"`
	Tag                     types.String `tfsdk:"tag"`
	TagName                 types.String `tfsdk:"tag_name"`
	TagNamesAnd             types.String `tfsdk:"tag_names_and"`
	TagsAnd                 types.String `tfsdk:"tags_and"`
	Type                    types.String `tfsdk:"type"`
	UserHasConsent          types.Bool   `tfsdk:"user_has_consent"`
	UserHasOfferingUser     types.Bool   `tfsdk:"user_has_offering_user"`
	UserUsesOffering        types.Bool   `tfsdk:"user_uses_offering"`
	UuidList                types.String `tfsdk:"uuid_list"`
}

func (m *MarketplaceOfferingFiltersModel) GetSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Filter parameters for querying Marketplace Offering",
		Attributes: map[string]schema.Attribute{
			"accessible": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Only offerings the current user can order",
			},
			"accessible_via_calls": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Deprecated: offerings accepted on an active call, regardless of whether a proposal can actually be submitted for them. Use open_for_proposals instead.",
			},
			"allowed_customer_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Allowed customer UUID",
			},
			"attributes": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering attributes (JSON)",
			},
			"billable": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Billable",
			},
			"can_create_offering_user": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Can create offering user",
			},
			"category_group_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Category group UUID",
			},
			"category_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Category UUID",
			},
			"collapse_child_offerings": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "An aggregate is a scopeless child offering that stands for its siblings of the same type in the catalog, for example one VM entry for every tenant of an OpenStack cloud. When true, a list shows the aggregate instead of the child offerings it stands for. Otherwise a list leaves the aggregates out and shows the child offerings, as before aggregates existed. Retrieving an offering by UUID is not affected.",
			},
			"consumer_customer_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Consumer customer UUID",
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
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Description contains",
			},
			"has_active_terms_of_service": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Has Active Terms of Service",
			},
			"has_terms_of_service": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Has Terms of Service",
			},
			"keyword": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Keyword",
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
			"offering_group_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering group UUID",
			},
			"open_for_proposals": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Offerings that can be requested through a call right now: accepted on an active call with a round that is open, and covered by a resource template when the call defines any.",
			},
			"organization_group_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Organization group UUID",
			},
			"parent_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Parent offering UUID",
			},
			"project_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Project UUID",
			},
			"query": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Search by offering name, slug or description",
			},
			"resource_customer_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource customer UUID",
			},
			"resource_project_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Resource project UUID",
			},
			"scope_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Scope UUID",
			},
			"service_manager_uuid": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Service manager UUID",
			},
			"shared": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Shared",
			},
			"slug": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Slug",
			},
			"state": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering state",

				Validators: []validator.String{
					stringvalidator.OneOf("Draft", "Active", "Paused", "Archived", "Unavailable"),
				},
			},
			"tag": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Tag UUID (OR logic)",
			},
			"tag_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Tag name (OR logic)",
			},
			"tag_names_and": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Tag names with AND logic (comma-separated)",
			},
			"tags_and": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Tag UUIDs with AND logic (comma-separated)",
			},
			"type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Offering type",
			},
			"user_has_consent": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "User Has Consent",
			},
			"user_has_offering_user": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "User Has Offering User. Deprecated, use user_uses_offering.",
			},
			"user_uses_offering": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "User uses offering",
			},
			"uuid_list": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Comma-separated offering UUIDs",
			},
		},
	}
}

type MarketplaceOfferingModel struct {
	UUID                       types.String `tfsdk:"id"`
	AccountSettings            types.Object `tfsdk:"account_settings"`
	AggregatedOfferingCount    types.Int64  `tfsdk:"aggregated_offering_count"`
	Attributes                 types.Map    `tfsdk:"attributes"`
	BackendId                  types.String `tfsdk:"backend_id"`
	Billable                   types.Bool   `tfsdk:"billable"`
	BillingModeComponents      types.Map    `tfsdk:"billing_mode_components"`
	BillingPeriodApplies       types.Map    `tfsdk:"billing_period_applies"`
	BillingTypeClassification  types.String `tfsdk:"billing_type_classification"`
	CanUpdateIntegration       types.Bool   `tfsdk:"can_update_integration"`
	CanUpdateOptions           types.Bool   `tfsdk:"can_update_options"`
	Category                   types.String `tfsdk:"category"`
	CategoryUuid               types.String `tfsdk:"category_uuid"`
	CitationCount              types.Int64  `tfsdk:"citation_count"`
	ComplianceChecklist        types.String `tfsdk:"compliance_checklist"`
	ComplianceChecklistDetails types.Object `tfsdk:"compliance_checklist_details"`
	Components                 types.List   `tfsdk:"components"`
	ConfigDriveDefault         types.Bool   `tfsdk:"config_drive_default"`
	Country                    types.String `tfsdk:"country"`
	Customer                   types.String `tfsdk:"customer"`
	DataciteDoi                types.String `tfsdk:"datacite_doi"`
	DefaultAccessSubnets       types.List   `tfsdk:"default_access_subnets"`
	Description                types.String `tfsdk:"description"`
	DocumentationUrl           types.String `tfsdk:"documentation_url"`
	EffectiveAvailableLimits   types.List   `tfsdk:"effective_available_limits"`
	Endpoints                  types.List   `tfsdk:"endpoints"`
	Files                      types.List   `tfsdk:"files"`
	FullDescription            types.String `tfsdk:"full_description"`
	GettingStarted             types.String `tfsdk:"getting_started"`
	HasComplianceRequirements  types.Bool   `tfsdk:"has_compliance_requirements"`
	HelpdeskUrl                types.String `tfsdk:"helpdesk_url"`
	Image                      types.String `tfsdk:"image"`
	IntegrationGuide           types.String `tfsdk:"integration_guide"`
	IsAccessible               types.Bool   `tfsdk:"is_accessible"`
	Name                       types.String `tfsdk:"name"`
	OfferingGroup              types.String `tfsdk:"offering_group"`
	OfferingGroupTitle         types.String `tfsdk:"offering_group_title"`
	OfferingGroupUuid          types.String `tfsdk:"offering_group_uuid"`
	OpenForProposals           types.Bool   `tfsdk:"open_for_proposals"`
	Options                    types.Object `tfsdk:"options"`
	OrderCount                 types.Int64  `tfsdk:"order_count"`
	OrganizationGroups         types.List   `tfsdk:"organization_groups"`
	ParentDescription          types.String `tfsdk:"parent_description"`
	ParentName                 types.String `tfsdk:"parent_name"`
	ParentUuid                 types.String `tfsdk:"parent_uuid"`
	Partitions                 types.List   `tfsdk:"partitions"`
	PausedReason               types.String `tfsdk:"paused_reason"`
	Plans                      types.List   `tfsdk:"plans"`
	PluginOptions              types.Object `tfsdk:"plugin_options"`
	PrivacyPolicyLink          types.String `tfsdk:"privacy_policy_link"`
	ProfileName                types.String `tfsdk:"profile_name"`
	ProfileUuid                types.String `tfsdk:"profile_uuid"`
	Project                    types.String `tfsdk:"project"`
	PromotionCampaigns         types.List   `tfsdk:"promotion_campaigns"`
	QosProfiles                types.List   `tfsdk:"qos_profiles"`
	Quotas                     types.List   `tfsdk:"quotas"`
	ResourceOptions            types.Object `tfsdk:"resource_options"`
	Scope                      types.String `tfsdk:"scope"`
	ScopeErrorMessage          types.String `tfsdk:"scope_error_message"`
	ScopeName                  types.String `tfsdk:"scope_name"`
	ScopeResource              types.String `tfsdk:"scope_resource"`
	ScopeResourceName          types.String `tfsdk:"scope_resource_name"`
	ScopeResourceUuid          types.String `tfsdk:"scope_resource_uuid"`
	ScopeState                 types.String `tfsdk:"scope_state"`
	ScopeUuid                  types.String `tfsdk:"scope_uuid"`
	Screenshots                types.List   `tfsdk:"screenshots"`
	Shared                     types.Bool   `tfsdk:"shared"`
	Slug                       types.String `tfsdk:"slug"`
	SoftwareCatalogs           types.List   `tfsdk:"software_catalogs"`
	State                      types.String `tfsdk:"state"`
	SupplierDetails            types.Object `tfsdk:"supplier_details"`
	Tags                       types.Set    `tfsdk:"tags"`
	Thumbnail                  types.String `tfsdk:"thumbnail"`
	TotalCost                  types.Int64  `tfsdk:"total_cost"`
	TotalCostEstimated         types.Int64  `tfsdk:"total_cost_estimated"`
	TotalCustomers             types.Int64  `tfsdk:"total_customers"`
	Type                       types.String `tfsdk:"type"`
	Url                        types.String `tfsdk:"url"`
	UserHasConsent             types.Bool   `tfsdk:"user_has_consent"`
	UserHasOfferingUser        types.Bool   `tfsdk:"user_has_offering_user"`
	UserUsesOffering           types.Bool   `tfsdk:"user_uses_offering"`
	VendorDetails              types.String `tfsdk:"vendor_details"`
}

// CopyFrom maps the API response to the model fields.
func (model *MarketplaceOfferingModel) CopyFrom(ctx context.Context, apiResp MarketplaceOfferingResponse) diag.Diagnostics {
	var diags diag.Diagnostics

	model.UUID = types.StringPointerValue(apiResp.UUID)

	if apiResp.AccountSettings != nil {
		valAccountSettings, diagsAccountSettings := types.ObjectValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"account_scope": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"homedir_prefix": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"login_shell": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"username_anonymized_prefix": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"username_generation_policy": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
		}}.AttrTypes, *apiResp.AccountSettings)
		diags.Append(diagsAccountSettings...)
		model.AccountSettings = valAccountSettings
	} else {
		model.AccountSettings = types.ObjectNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"account_scope": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"homedir_prefix": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"login_shell": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"username_anonymized_prefix": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
			"username_generation_policy": types.ObjectType{AttrTypes: map[string]attr.Type{
				"inherited": types.ObjectType{AttrTypes: map[string]attr.Type{
					"source": types.StringType,
					"value":  types.StringType,
				}},
				"source": types.StringType,
				"value":  types.StringType,
			}},
		}}.AttrTypes)
	}

	model.AggregatedOfferingCount = types.Int64PointerValue(apiResp.AggregatedOfferingCount)

	if apiResp.Attributes != nil {
		valAttributes, diagsAttributes := types.MapValueFrom(ctx, types.StringType, apiResp.Attributes)
		diags.Append(diagsAttributes...)
		model.Attributes = valAttributes
	} else {
		model.Attributes = types.MapNull(types.StringType)
	}

	model.BackendId = common.StringPointerValue(apiResp.BackendId)

	model.Billable = types.BoolPointerValue(apiResp.Billable)

	if apiResp.BillingModeComponents != nil {
		valBillingModeComponents, diagsBillingModeComponents := types.MapValueFrom(ctx, types.StringType, apiResp.BillingModeComponents)
		diags.Append(diagsBillingModeComponents...)
		model.BillingModeComponents = valBillingModeComponents
	} else {
		model.BillingModeComponents = types.MapNull(types.StringType)
	}

	if apiResp.BillingPeriodApplies != nil {
		valBillingPeriodApplies, diagsBillingPeriodApplies := types.MapValueFrom(ctx, types.BoolType, apiResp.BillingPeriodApplies)
		diags.Append(diagsBillingPeriodApplies...)
		model.BillingPeriodApplies = valBillingPeriodApplies
	} else {
		model.BillingPeriodApplies = types.MapNull(types.BoolType)
	}

	model.BillingTypeClassification = common.StringPointerValue(apiResp.BillingTypeClassification)

	model.CanUpdateIntegration = types.BoolPointerValue(apiResp.CanUpdateIntegration)

	model.CanUpdateOptions = types.BoolPointerValue(apiResp.CanUpdateOptions)

	model.Category = common.StringPointerValue(apiResp.Category)

	model.CategoryUuid = common.StringPointerValue(apiResp.CategoryUuid)

	model.CitationCount = types.Int64PointerValue(apiResp.CitationCount)

	model.ComplianceChecklist = common.StringPointerValue(apiResp.ComplianceChecklist)

	if apiResp.ComplianceChecklistDetails != nil {
		valComplianceChecklistDetails, diagsComplianceChecklistDetails := types.ObjectValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"description":     types.StringType,
			"name":            types.StringType,
			"questions_count": types.Int64Type,
			"uuid":            types.StringType,
		}}.AttrTypes, *apiResp.ComplianceChecklistDetails)
		diags.Append(diagsComplianceChecklistDetails...)
		model.ComplianceChecklistDetails = valComplianceChecklistDetails
	} else {
		model.ComplianceChecklistDetails = types.ObjectNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"description":     types.StringType,
			"name":            types.StringType,
			"questions_count": types.Int64Type,
			"uuid":            types.StringType,
		}}.AttrTypes)
	}

	if apiResp.Components != nil {
		valComponents, diagsComponents := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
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
		}}, apiResp.Components)
		diags.Append(diagsComponents...)
		model.Components = valComponents
	} else {
		model.Components = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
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
		}})
	}

	model.ConfigDriveDefault = types.BoolPointerValue(apiResp.ConfigDriveDefault)

	model.Country = common.StringPointerValue(apiResp.Country)

	model.Customer = common.StringPointerValue(apiResp.Customer)

	model.DataciteDoi = common.StringPointerValue(apiResp.DataciteDoi)

	if apiResp.DefaultAccessSubnets != nil {
		valDefaultAccessSubnets, diagsDefaultAccessSubnets := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"description": types.StringType,
			"inet":        types.StringType,
			"uuid":        types.StringType,
		}}, apiResp.DefaultAccessSubnets)
		diags.Append(diagsDefaultAccessSubnets...)
		model.DefaultAccessSubnets = valDefaultAccessSubnets
	} else {
		model.DefaultAccessSubnets = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"description": types.StringType,
			"inet":        types.StringType,
			"uuid":        types.StringType,
		}})
	}

	model.Description = common.StringPointerValue(apiResp.Description)

	model.DocumentationUrl = common.StringPointerValue(apiResp.DocumentationUrl)

	if apiResp.EffectiveAvailableLimits != nil {
		valEffectiveAvailableLimits, diagsEffectiveAvailableLimits := types.ListValueFrom(ctx, types.StringType, apiResp.EffectiveAvailableLimits)
		diags.Append(diagsEffectiveAvailableLimits...)
		model.EffectiveAvailableLimits = valEffectiveAvailableLimits
	} else {
		model.EffectiveAvailableLimits = types.ListNull(types.StringType)
	}

	if apiResp.Endpoints != nil {
		valEndpoints, diagsEndpoints := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"url":  types.StringType,
			"uuid": types.StringType,
		}}, apiResp.Endpoints)
		diags.Append(diagsEndpoints...)
		model.Endpoints = valEndpoints
	} else {
		model.Endpoints = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"url":  types.StringType,
			"uuid": types.StringType,
		}})
	}

	if apiResp.Files != nil {
		valFiles, diagsFiles := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"file": types.StringType,
			"name": types.StringType,
		}}, apiResp.Files)
		diags.Append(diagsFiles...)
		model.Files = valFiles
	} else {
		model.Files = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"file": types.StringType,
			"name": types.StringType,
		}})
	}

	model.FullDescription = common.StringPointerValue(apiResp.FullDescription)

	model.GettingStarted = common.StringPointerValue(apiResp.GettingStarted)

	model.HasComplianceRequirements = types.BoolPointerValue(apiResp.HasComplianceRequirements)

	model.HelpdeskUrl = common.StringPointerValue(apiResp.HelpdeskUrl)

	model.Image = common.StringPointerValue(apiResp.Image)

	model.IntegrationGuide = common.StringPointerValue(apiResp.IntegrationGuide)

	model.IsAccessible = types.BoolPointerValue(apiResp.IsAccessible)

	model.Name = common.StringPointerValue(apiResp.Name)

	model.OfferingGroup = common.StringPointerValue(apiResp.OfferingGroup)

	model.OfferingGroupTitle = common.StringPointerValue(apiResp.OfferingGroupTitle)

	model.OfferingGroupUuid = common.StringPointerValue(apiResp.OfferingGroupUuid)

	model.OpenForProposals = types.BoolPointerValue(apiResp.OpenForProposals)

	if apiResp.Options != nil {
		valOptions, diagsOptions := types.ObjectValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"options": types.MapType{ElemType: types.StringType},
			"order":   types.ListType{ElemType: types.StringType},
		}}.AttrTypes, *apiResp.Options)
		diags.Append(diagsOptions...)
		model.Options = valOptions
	} else {
		model.Options = types.ObjectNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"options": types.MapType{ElemType: types.StringType},
			"order":   types.ListType{ElemType: types.StringType},
		}}.AttrTypes)
	}

	model.OrderCount = types.Int64PointerValue(apiResp.OrderCount)

	if apiResp.OrganizationGroups != nil {
		valOrganizationGroups, diagsOrganizationGroups := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"backend_id":      types.StringType,
			"customers_count": types.Int64Type,
			"name":            types.StringType,
			"parent":          types.StringType,
			"parent_name":     types.StringType,
			"parent_uuid":     types.StringType,
			"url":             types.StringType,
			"uuid":            types.StringType,
		}}, apiResp.OrganizationGroups)
		diags.Append(diagsOrganizationGroups...)
		model.OrganizationGroups = valOrganizationGroups
	} else {
		model.OrganizationGroups = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"backend_id":      types.StringType,
			"customers_count": types.Int64Type,
			"name":            types.StringType,
			"parent":          types.StringType,
			"parent_name":     types.StringType,
			"parent_uuid":     types.StringType,
			"url":             types.StringType,
			"uuid":            types.StringType,
		}})
	}

	model.ParentDescription = common.StringPointerValue(apiResp.ParentDescription)

	model.ParentName = common.StringPointerValue(apiResp.ParentName)

	model.ParentUuid = common.StringPointerValue(apiResp.ParentUuid)

	if apiResp.Partitions != nil {
		valPartitions, diagsPartitions := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"cpu_arch":            types.StringType,
			"cpu_bind":            types.Int64Type,
			"def_cpu_per_gpu":     types.Int64Type,
			"def_mem_per_cpu":     types.Int64Type,
			"def_mem_per_gpu":     types.Int64Type,
			"def_mem_per_node":    types.Int64Type,
			"default_time":        types.Int64Type,
			"exclusive_topo":      types.BoolType,
			"exclusive_user":      types.BoolType,
			"gpu_arch":            types.StringType,
			"grace_time":          types.Int64Type,
			"max_cpus_per_node":   types.Int64Type,
			"max_cpus_per_socket": types.Int64Type,
			"max_mem_per_cpu":     types.Int64Type,
			"max_mem_per_node":    types.Int64Type,
			"max_nodes":           types.Int64Type,
			"max_time":            types.Int64Type,
			"min_nodes":           types.Int64Type,
			"partition_name":      types.StringType,
			"priority_tier":       types.Int64Type,
			"qos":                 types.StringType,
			"qos_options": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"is_default": types.BoolType,
				"qos":        types.StringType,
				"qos_name":   types.StringType,
				"uuid":       types.StringType,
			}}},
			"req_resv": types.BoolType,
			"uuid":     types.StringType,
		}}, apiResp.Partitions)
		diags.Append(diagsPartitions...)
		model.Partitions = valPartitions
	} else {
		model.Partitions = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"cpu_arch":            types.StringType,
			"cpu_bind":            types.Int64Type,
			"def_cpu_per_gpu":     types.Int64Type,
			"def_mem_per_cpu":     types.Int64Type,
			"def_mem_per_gpu":     types.Int64Type,
			"def_mem_per_node":    types.Int64Type,
			"default_time":        types.Int64Type,
			"exclusive_topo":      types.BoolType,
			"exclusive_user":      types.BoolType,
			"gpu_arch":            types.StringType,
			"grace_time":          types.Int64Type,
			"max_cpus_per_node":   types.Int64Type,
			"max_cpus_per_socket": types.Int64Type,
			"max_mem_per_cpu":     types.Int64Type,
			"max_mem_per_node":    types.Int64Type,
			"max_nodes":           types.Int64Type,
			"max_time":            types.Int64Type,
			"min_nodes":           types.Int64Type,
			"partition_name":      types.StringType,
			"priority_tier":       types.Int64Type,
			"qos":                 types.StringType,
			"qos_options": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"is_default": types.BoolType,
				"qos":        types.StringType,
				"qos_name":   types.StringType,
				"uuid":       types.StringType,
			}}},
			"req_resv": types.BoolType,
			"uuid":     types.StringType,
		}})
	}

	model.PausedReason = common.StringPointerValue(apiResp.PausedReason)

	if apiResp.Plans != nil {
		valPlans, diagsPlans := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"archived":     types.BoolType,
			"article_code": types.StringType,
			"backend_id":   types.StringType,
			"billing_mode": types.StringType,
			"components": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"amount":               types.Int64Type,
				"billing_type":         types.StringType,
				"discount_aggregation": types.StringType,
				"discount_description": types.StringType,
				"discount_formula":     types.StringType,
				"future_price":         types.StringType,
				"is_prepaid":           types.BoolType,
				"limit_period":         types.StringType,
				"measured_unit":        types.StringType,
				"name":                 types.StringType,
				"price":                types.StringType,
				"type":                 types.StringType,
			}}},
			"description":   types.StringType,
			"future_prices": types.MapType{ElemType: types.StringType},
			"init_price":    types.Float64Type,
			"is_active":     types.BoolType,
			"max_amount":    types.Int64Type,
			"name":          types.StringType,
			"organization_groups": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"backend_id":      types.StringType,
				"customers_count": types.Int64Type,
				"name":            types.StringType,
				"parent":          types.StringType,
				"parent_name":     types.StringType,
				"parent_uuid":     types.StringType,
				"url":             types.StringType,
				"uuid":            types.StringType,
			}}},
			"plan_type":       types.StringType,
			"prices":          types.MapType{ElemType: types.StringType},
			"quotas":          types.MapType{ElemType: types.Int64Type},
			"resources_count": types.Int64Type,
			"switch_price":    types.Float64Type,
			"unit":            types.StringType,
			"unit_price":      types.StringType,
			"url":             types.StringType,
			"uuid":            types.StringType,
		}}, apiResp.Plans)
		diags.Append(diagsPlans...)
		model.Plans = valPlans
	} else {
		model.Plans = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"archived":     types.BoolType,
			"article_code": types.StringType,
			"backend_id":   types.StringType,
			"billing_mode": types.StringType,
			"components": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"amount":               types.Int64Type,
				"billing_type":         types.StringType,
				"discount_aggregation": types.StringType,
				"discount_description": types.StringType,
				"discount_formula":     types.StringType,
				"future_price":         types.StringType,
				"is_prepaid":           types.BoolType,
				"limit_period":         types.StringType,
				"measured_unit":        types.StringType,
				"name":                 types.StringType,
				"price":                types.StringType,
				"type":                 types.StringType,
			}}},
			"description":   types.StringType,
			"future_prices": types.MapType{ElemType: types.StringType},
			"init_price":    types.Float64Type,
			"is_active":     types.BoolType,
			"max_amount":    types.Int64Type,
			"name":          types.StringType,
			"organization_groups": types.ListType{ElemType: types.ObjectType{AttrTypes: map[string]attr.Type{
				"backend_id":      types.StringType,
				"customers_count": types.Int64Type,
				"name":            types.StringType,
				"parent":          types.StringType,
				"parent_name":     types.StringType,
				"parent_uuid":     types.StringType,
				"url":             types.StringType,
				"uuid":            types.StringType,
			}}},
			"plan_type":       types.StringType,
			"prices":          types.MapType{ElemType: types.StringType},
			"quotas":          types.MapType{ElemType: types.Int64Type},
			"resources_count": types.Int64Type,
			"switch_price":    types.Float64Type,
			"unit":            types.StringType,
			"unit_price":      types.StringType,
			"url":             types.StringType,
			"uuid":            types.StringType,
		}})
	}

	if apiResp.PluginOptions != nil {
		valPluginOptions, diagsPluginOptions := types.ObjectValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"account_scope":                                         types.StringType,
			"action_on_usage_limit":                                 types.StringType,
			"api_key_daily_usage":                                   types.BoolType,
			"api_key_limits":                                        types.BoolType,
			"auto_approve_for_roles":                                types.ListType{ElemType: types.StringType},
			"auto_approve_in_service_provider_projects":             types.BoolType,
			"auto_approve_marketplace_script":                       types.BoolType,
			"auto_approve_remote_orders":                            types.BoolType,
			"auto_ok_resource_projects":                             types.BoolType,
			"backend_id_display_label":                              types.StringType,
			"bill_inactive_instances":                               types.BoolType,
			"billing_source":                                        types.StringType,
			"can_restore_resource":                                  types.BoolType,
			"conceal_billing_data":                                  types.BoolType,
			"conceal_subnet_restricted_resources":                   types.BoolType,
			"create_orders_on_resource_option_change":               types.BoolType,
			"create_orders_on_resource_project_change":              types.BoolType,
			"default_internal_network_mtu":                          types.Int64Type,
			"default_resource_termination_offset_in_days":           types.Int64Type,
			"deployment_mode":                                       types.StringType,
			"disable_autoapprove":                                   types.BoolType,
			"disable_grace_period":                                  types.BoolType,
			"disabled_resource_actions":                             types.ListType{ElemType: types.StringType},
			"display_prepaid_limits_as_total":                       types.BoolType,
			"emit_display_name":                                     types.BoolType,
			"emit_waldur_username":                                  types.BoolType,
			"enable_api_key_provisioning":                           types.BoolType,
			"enable_display_of_order_actions_for_service_provider":  types.BoolType,
			"enable_issues_for_membership_changes":                  types.BoolType,
			"enable_membership_sync_status":                         types.BoolType,
			"enable_posix_account":                                  types.BoolType,
			"enable_provider_consumer_messaging":                    types.BoolType,
			"enable_purchase_order_upload":                          types.BoolType,
			"enable_resource_access_subnets":                        types.BoolType,
			"enable_resource_end_date_change_requests":              types.BoolType,
			"enable_resource_limit_change_requests":                 types.BoolType,
			"enable_resource_projects":                              types.BoolType,
			"enable_s3_browser":                                     types.BoolType,
			"enable_scim_entitlements":                              types.BoolType,
			"enforce_qos":                                           types.BoolType,
			"expose_inference_playground":                           types.BoolType,
			"firecrest_api_url":                                     types.StringType,
			"firecrest_system_name":                                 types.StringType,
			"flavors_regex":                                         types.StringType,
			"gid_source":                                            types.StringType,
			"grace_period_days":                                     types.Int64Type,
			"heappe_cluster_id":                                     types.StringType,
			"heappe_identifier":                                     types.StringType,
			"heappe_local_base_path":                                types.StringType,
			"heappe_url":                                            types.StringType,
			"heappe_username":                                       types.StringType,
			"hide_api_keys_tab":                                     types.BoolType,
			"highlight_backend_id_display":                          types.BoolType,
			"homedir_prefix":                                        types.StringType,
			"include_purchase_orders_in_operator_report":            types.BoolType,
			"instance_metrics":                                      types.ListType{ElemType: types.StringType},
			"instance_metrics_enabled":                              types.BoolType,
			"instance_metrics_poll_interval_minutes":                types.Int64Type,
			"is_order_start_date_required":                          types.BoolType,
			"is_resource_termination_date_required":                 types.BoolType,
			"latest_date_for_resource_termination":                  types.StringType,
			"lbaas_enabled":                                         types.BoolType,
			"limit_decrease_policy":                                 types.StringType,
			"login_shell":                                           types.StringType,
			"managed_rancher_load_balancer_data_volume_size_gb":     types.Int64Type,
			"managed_rancher_load_balancer_data_volume_type_name":   types.StringType,
			"managed_rancher_load_balancer_flavor_name":             types.StringType,
			"managed_rancher_load_balancer_system_volume_size_gb":   types.Int64Type,
			"managed_rancher_load_balancer_system_volume_type_name": types.StringType,
			"managed_rancher_server_data_volume_size_gb":            types.Int64Type,
			"managed_rancher_server_data_volume_type_name":          types.StringType,
			"managed_rancher_server_flavor_name":                    types.StringType,
			"managed_rancher_server_system_volume_size_gb":          types.Int64Type,
			"managed_rancher_server_system_volume_type_name":        types.StringType,
			"managed_rancher_tenant_max_cpu":                        types.Int64Type,
			"managed_rancher_tenant_max_disk":                       types.Int64Type,
			"managed_rancher_tenant_max_ram":                        types.Int64Type,
			"managed_rancher_worker_system_volume_size_gb":          types.Int64Type,
			"managed_rancher_worker_system_volume_type_name":        types.StringType,
			"max_instances":                                         types.Int64Type,
			"max_resource_termination_offset_in_days":               types.Int64Type,
			"max_security_groups":                                   types.Int64Type,
			"max_volumes":                                           types.Int64Type,
			"maximal_resource_count_per_project":                    types.Int64Type,
			"minimal_team_count_for_provisioning":                   types.Int64Type,
			"notify_about_provider_consumer_messages":               types.BoolType,
			"offering_user_auto_deletion":                           types.BoolType,
			"openstack_offering_uuid_list":                          types.ListType{ElemType: types.StringType},
			"pre_flight_check_enabled":                              types.BoolType,
			"project_permanent_directory":                           types.StringType,
			"release_allow_downgrade":                               types.BoolType,
			"release_minimum_stability":                             types.StringType,
			"release_upgrade_policy":                                types.StringType,
			"releases_enabled":                                      types.BoolType,
			"renewal_limit_decrease_policy":                         types.StringType,
			"require_effective_id_for_highlighted_display":          types.BoolType,
			"require_purchase_order_upload":                         types.BoolType,
			"required_team_role_for_provisioning":                   types.StringType,
			"resource_expiration_reminders":                         types.ListType{ElemType: types.Int64Type},
			"resource_expiration_threshold":                         types.Int64Type,
			"resource_name_pattern":                                 types.StringType,
			"resource_project_role_group_template":                  types.StringType,
			"resource_project_role_map":                             types.MapType{ElemType: types.StringType},
			"resource_projects_limit_policy":                        types.StringType,
			"resource_projects_limits_required":                     types.BoolType,
			"resource_role_group_template":                          types.StringType,
			"resource_role_map":                                     types.MapType{ElemType: types.StringType},
			"resource_slug_max_length":                              types.Int64Type,
			"resource_slug_template":                                types.StringType,
			"restrict_deletion_with_active_resources":               types.BoolType,
			"restricted_to_roles":                                   types.ListType{ElemType: types.StringType},
			"s3_browser_flavor":                                     types.StringType,
			"scim_login_nodes":                                      types.ListType{ElemType: types.StringType},
			"scim_login_port":                                       types.Int64Type,
			"scratch_project_directory":                             types.StringType,
			"service_provider_can_create_offering_user":             types.BoolType,
			"show_order_period_totals":                              types.BoolType,
			"show_ssh_key_loss_warning":                             types.BoolType,
			"slurm_maintenance_sync_enabled":                        types.BoolType,
			"slurm_monitor_api_url":                                 types.StringType,
			"slurm_monitor_cluster_name":                            types.StringType,
			"slurm_periodic_policy_enabled":                         types.BoolType,
			"snapshot_size_limit_gb":                                types.Int64Type,
			"software_requests_enabled":                             types.BoolType,
			"storage_mode":                                          types.StringType,
			"supports_downscaling":                                  types.BoolType,
			"supports_pausing":                                      types.BoolType,
			"ticket_description_format":                             types.StringType,
			"uid_source":                                            types.StringType,
			"unique_resource_per_attribute":                         types.StringType,
			"usage_poll_interval_minutes":                           types.Int64Type,
			"username_anonymized_prefix":                            types.StringType,
			"username_generation_policy":                            types.StringType,
			"uses_robot_accounts":                                   types.BoolType,
		}}.AttrTypes, *apiResp.PluginOptions)
		diags.Append(diagsPluginOptions...)
		model.PluginOptions = valPluginOptions
	} else {
		model.PluginOptions = types.ObjectNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"account_scope":                                         types.StringType,
			"action_on_usage_limit":                                 types.StringType,
			"api_key_daily_usage":                                   types.BoolType,
			"api_key_limits":                                        types.BoolType,
			"auto_approve_for_roles":                                types.ListType{ElemType: types.StringType},
			"auto_approve_in_service_provider_projects":             types.BoolType,
			"auto_approve_marketplace_script":                       types.BoolType,
			"auto_approve_remote_orders":                            types.BoolType,
			"auto_ok_resource_projects":                             types.BoolType,
			"backend_id_display_label":                              types.StringType,
			"bill_inactive_instances":                               types.BoolType,
			"billing_source":                                        types.StringType,
			"can_restore_resource":                                  types.BoolType,
			"conceal_billing_data":                                  types.BoolType,
			"conceal_subnet_restricted_resources":                   types.BoolType,
			"create_orders_on_resource_option_change":               types.BoolType,
			"create_orders_on_resource_project_change":              types.BoolType,
			"default_internal_network_mtu":                          types.Int64Type,
			"default_resource_termination_offset_in_days":           types.Int64Type,
			"deployment_mode":                                       types.StringType,
			"disable_autoapprove":                                   types.BoolType,
			"disable_grace_period":                                  types.BoolType,
			"disabled_resource_actions":                             types.ListType{ElemType: types.StringType},
			"display_prepaid_limits_as_total":                       types.BoolType,
			"emit_display_name":                                     types.BoolType,
			"emit_waldur_username":                                  types.BoolType,
			"enable_api_key_provisioning":                           types.BoolType,
			"enable_display_of_order_actions_for_service_provider":  types.BoolType,
			"enable_issues_for_membership_changes":                  types.BoolType,
			"enable_membership_sync_status":                         types.BoolType,
			"enable_posix_account":                                  types.BoolType,
			"enable_provider_consumer_messaging":                    types.BoolType,
			"enable_purchase_order_upload":                          types.BoolType,
			"enable_resource_access_subnets":                        types.BoolType,
			"enable_resource_end_date_change_requests":              types.BoolType,
			"enable_resource_limit_change_requests":                 types.BoolType,
			"enable_resource_projects":                              types.BoolType,
			"enable_s3_browser":                                     types.BoolType,
			"enable_scim_entitlements":                              types.BoolType,
			"enforce_qos":                                           types.BoolType,
			"expose_inference_playground":                           types.BoolType,
			"firecrest_api_url":                                     types.StringType,
			"firecrest_system_name":                                 types.StringType,
			"flavors_regex":                                         types.StringType,
			"gid_source":                                            types.StringType,
			"grace_period_days":                                     types.Int64Type,
			"heappe_cluster_id":                                     types.StringType,
			"heappe_identifier":                                     types.StringType,
			"heappe_local_base_path":                                types.StringType,
			"heappe_url":                                            types.StringType,
			"heappe_username":                                       types.StringType,
			"hide_api_keys_tab":                                     types.BoolType,
			"highlight_backend_id_display":                          types.BoolType,
			"homedir_prefix":                                        types.StringType,
			"include_purchase_orders_in_operator_report":            types.BoolType,
			"instance_metrics":                                      types.ListType{ElemType: types.StringType},
			"instance_metrics_enabled":                              types.BoolType,
			"instance_metrics_poll_interval_minutes":                types.Int64Type,
			"is_order_start_date_required":                          types.BoolType,
			"is_resource_termination_date_required":                 types.BoolType,
			"latest_date_for_resource_termination":                  types.StringType,
			"lbaas_enabled":                                         types.BoolType,
			"limit_decrease_policy":                                 types.StringType,
			"login_shell":                                           types.StringType,
			"managed_rancher_load_balancer_data_volume_size_gb":     types.Int64Type,
			"managed_rancher_load_balancer_data_volume_type_name":   types.StringType,
			"managed_rancher_load_balancer_flavor_name":             types.StringType,
			"managed_rancher_load_balancer_system_volume_size_gb":   types.Int64Type,
			"managed_rancher_load_balancer_system_volume_type_name": types.StringType,
			"managed_rancher_server_data_volume_size_gb":            types.Int64Type,
			"managed_rancher_server_data_volume_type_name":          types.StringType,
			"managed_rancher_server_flavor_name":                    types.StringType,
			"managed_rancher_server_system_volume_size_gb":          types.Int64Type,
			"managed_rancher_server_system_volume_type_name":        types.StringType,
			"managed_rancher_tenant_max_cpu":                        types.Int64Type,
			"managed_rancher_tenant_max_disk":                       types.Int64Type,
			"managed_rancher_tenant_max_ram":                        types.Int64Type,
			"managed_rancher_worker_system_volume_size_gb":          types.Int64Type,
			"managed_rancher_worker_system_volume_type_name":        types.StringType,
			"max_instances":                                         types.Int64Type,
			"max_resource_termination_offset_in_days":               types.Int64Type,
			"max_security_groups":                                   types.Int64Type,
			"max_volumes":                                           types.Int64Type,
			"maximal_resource_count_per_project":                    types.Int64Type,
			"minimal_team_count_for_provisioning":                   types.Int64Type,
			"notify_about_provider_consumer_messages":               types.BoolType,
			"offering_user_auto_deletion":                           types.BoolType,
			"openstack_offering_uuid_list":                          types.ListType{ElemType: types.StringType},
			"pre_flight_check_enabled":                              types.BoolType,
			"project_permanent_directory":                           types.StringType,
			"release_allow_downgrade":                               types.BoolType,
			"release_minimum_stability":                             types.StringType,
			"release_upgrade_policy":                                types.StringType,
			"releases_enabled":                                      types.BoolType,
			"renewal_limit_decrease_policy":                         types.StringType,
			"require_effective_id_for_highlighted_display":          types.BoolType,
			"require_purchase_order_upload":                         types.BoolType,
			"required_team_role_for_provisioning":                   types.StringType,
			"resource_expiration_reminders":                         types.ListType{ElemType: types.Int64Type},
			"resource_expiration_threshold":                         types.Int64Type,
			"resource_name_pattern":                                 types.StringType,
			"resource_project_role_group_template":                  types.StringType,
			"resource_project_role_map":                             types.MapType{ElemType: types.StringType},
			"resource_projects_limit_policy":                        types.StringType,
			"resource_projects_limits_required":                     types.BoolType,
			"resource_role_group_template":                          types.StringType,
			"resource_role_map":                                     types.MapType{ElemType: types.StringType},
			"resource_slug_max_length":                              types.Int64Type,
			"resource_slug_template":                                types.StringType,
			"restrict_deletion_with_active_resources":               types.BoolType,
			"restricted_to_roles":                                   types.ListType{ElemType: types.StringType},
			"s3_browser_flavor":                                     types.StringType,
			"scim_login_nodes":                                      types.ListType{ElemType: types.StringType},
			"scim_login_port":                                       types.Int64Type,
			"scratch_project_directory":                             types.StringType,
			"service_provider_can_create_offering_user":             types.BoolType,
			"show_order_period_totals":                              types.BoolType,
			"show_ssh_key_loss_warning":                             types.BoolType,
			"slurm_maintenance_sync_enabled":                        types.BoolType,
			"slurm_monitor_api_url":                                 types.StringType,
			"slurm_monitor_cluster_name":                            types.StringType,
			"slurm_periodic_policy_enabled":                         types.BoolType,
			"snapshot_size_limit_gb":                                types.Int64Type,
			"software_requests_enabled":                             types.BoolType,
			"storage_mode":                                          types.StringType,
			"supports_downscaling":                                  types.BoolType,
			"supports_pausing":                                      types.BoolType,
			"ticket_description_format":                             types.StringType,
			"uid_source":                                            types.StringType,
			"unique_resource_per_attribute":                         types.StringType,
			"usage_poll_interval_minutes":                           types.Int64Type,
			"username_anonymized_prefix":                            types.StringType,
			"username_generation_policy":                            types.StringType,
			"uses_robot_accounts":                                   types.BoolType,
		}}.AttrTypes)
	}

	model.PrivacyPolicyLink = common.StringPointerValue(apiResp.PrivacyPolicyLink)

	model.ProfileName = common.StringPointerValue(apiResp.ProfileName)

	model.ProfileUuid = common.StringPointerValue(apiResp.ProfileUuid)

	model.Project = common.StringPointerValue(apiResp.Project)

	if apiResp.PromotionCampaigns != nil {
		valPromotionCampaigns, diagsPromotionCampaigns := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"description":      types.StringType,
			"discount":         types.Int64Type,
			"discount_type":    types.StringType,
			"end_date":         types.StringType,
			"months":           types.Int64Type,
			"name":             types.StringType,
			"service_provider": types.StringType,
			"start_date":       types.StringType,
			"stock":            types.Int64Type,
			"uuid":             types.StringType,
		}}, apiResp.PromotionCampaigns)
		diags.Append(diagsPromotionCampaigns...)
		model.PromotionCampaigns = valPromotionCampaigns
	} else {
		model.PromotionCampaigns = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"description":      types.StringType,
			"discount":         types.Int64Type,
			"discount_type":    types.StringType,
			"end_date":         types.StringType,
			"months":           types.Int64Type,
			"name":             types.StringType,
			"service_provider": types.StringType,
			"start_date":       types.StringType,
			"stock":            types.Int64Type,
			"uuid":             types.StringType,
		}})
	}

	if apiResp.QosProfiles != nil {
		valQosProfiles, diagsQosProfiles := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"default_time":          types.Int64Type,
			"description":           types.StringType,
			"flags":                 types.StringType,
			"grace_time":            types.Int64Type,
			"grp_tres":              types.StringType,
			"max_nodes":             types.Int64Type,
			"max_time":              types.Int64Type,
			"max_tres_mins_per_job": types.StringType,
			"max_tres_per_job":      types.StringType,
			"max_tres_per_node":     types.StringType,
			"max_tres_per_user":     types.StringType,
			"min_nodes":             types.Int64Type,
			"min_tres_per_job":      types.StringType,
			"name":                  types.StringType,
			"priority":              types.Int64Type,
			"uuid":                  types.StringType,
		}}, apiResp.QosProfiles)
		diags.Append(diagsQosProfiles...)
		model.QosProfiles = valQosProfiles
	} else {
		model.QosProfiles = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"default_time":          types.Int64Type,
			"description":           types.StringType,
			"flags":                 types.StringType,
			"grace_time":            types.Int64Type,
			"grp_tres":              types.StringType,
			"max_nodes":             types.Int64Type,
			"max_time":              types.Int64Type,
			"max_tres_mins_per_job": types.StringType,
			"max_tres_per_job":      types.StringType,
			"max_tres_per_node":     types.StringType,
			"max_tres_per_user":     types.StringType,
			"min_nodes":             types.Int64Type,
			"min_tres_per_job":      types.StringType,
			"name":                  types.StringType,
			"priority":              types.Int64Type,
			"uuid":                  types.StringType,
		}})
	}

	if apiResp.Quotas != nil {
		valQuotas, diagsQuotas := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"limit": types.Int64Type,
			"name":  types.StringType,
			"usage": types.Int64Type,
		}}, apiResp.Quotas)
		diags.Append(diagsQuotas...)
		model.Quotas = valQuotas
	} else {
		model.Quotas = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"limit": types.Int64Type,
			"name":  types.StringType,
			"usage": types.Int64Type,
		}})
	}

	if apiResp.ResourceOptions != nil {
		valResourceOptions, diagsResourceOptions := types.ObjectValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"options": types.MapType{ElemType: types.StringType},
			"order":   types.ListType{ElemType: types.StringType},
		}}.AttrTypes, *apiResp.ResourceOptions)
		diags.Append(diagsResourceOptions...)
		model.ResourceOptions = valResourceOptions
	} else {
		model.ResourceOptions = types.ObjectNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"options": types.MapType{ElemType: types.StringType},
			"order":   types.ListType{ElemType: types.StringType},
		}}.AttrTypes)
	}

	model.Scope = common.StringPointerValue(apiResp.Scope)

	model.ScopeErrorMessage = common.StringPointerValue(apiResp.ScopeErrorMessage)

	model.ScopeName = common.StringPointerValue(apiResp.ScopeName)

	model.ScopeResource = common.StringPointerValue(apiResp.ScopeResource)

	model.ScopeResourceName = common.StringPointerValue(apiResp.ScopeResourceName)

	model.ScopeResourceUuid = common.StringPointerValue(apiResp.ScopeResourceUuid)

	model.ScopeState = common.StringPointerValue(apiResp.ScopeState)

	model.ScopeUuid = common.StringPointerValue(apiResp.ScopeUuid)

	if apiResp.Screenshots != nil {
		valScreenshots, diagsScreenshots := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"description": types.StringType,
			"image":       types.StringType,
			"name":        types.StringType,
			"thumbnail":   types.StringType,
			"uuid":        types.StringType,
		}}, apiResp.Screenshots)
		diags.Append(diagsScreenshots...)
		model.Screenshots = valScreenshots
	} else {
		model.Screenshots = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"description": types.StringType,
			"image":       types.StringType,
			"name":        types.StringType,
			"thumbnail":   types.StringType,
			"uuid":        types.StringType,
		}})
	}

	model.Shared = types.BoolPointerValue(apiResp.Shared)

	model.Slug = common.StringPointerValue(apiResp.Slug)

	if apiResp.SoftwareCatalogs != nil {
		valSoftwareCatalogs, diagsSoftwareCatalogs := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"catalog": types.ObjectType{AttrTypes: map[string]attr.Type{
				"description":                      types.StringType,
				"name":                             types.StringType,
				"supports_cpu_target_restrictions": types.BoolType,
				"uuid":                             types.StringType,
				"version":                          types.StringType,
			}},
			"enabled_cpu_family":             types.ListType{ElemType: types.StringType},
			"enabled_cpu_microarchitectures": types.ListType{ElemType: types.StringType},
			"package_count":                  types.Int64Type,
			"partition": types.ObjectType{AttrTypes: map[string]attr.Type{
				"cpu_arch":       types.StringType,
				"gpu_arch":       types.StringType,
				"partition_name": types.StringType,
				"priority_tier":  types.Int64Type,
				"qos":            types.StringType,
				"uuid":           types.StringType,
			}},
			"tracks_installation": types.BoolType,
			"uuid":                types.StringType,
		}}, apiResp.SoftwareCatalogs)
		diags.Append(diagsSoftwareCatalogs...)
		model.SoftwareCatalogs = valSoftwareCatalogs
	} else {
		model.SoftwareCatalogs = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"catalog": types.ObjectType{AttrTypes: map[string]attr.Type{
				"description":                      types.StringType,
				"name":                             types.StringType,
				"supports_cpu_target_restrictions": types.BoolType,
				"uuid":                             types.StringType,
				"version":                          types.StringType,
			}},
			"enabled_cpu_family":             types.ListType{ElemType: types.StringType},
			"enabled_cpu_microarchitectures": types.ListType{ElemType: types.StringType},
			"package_count":                  types.Int64Type,
			"partition": types.ObjectType{AttrTypes: map[string]attr.Type{
				"cpu_arch":       types.StringType,
				"gpu_arch":       types.StringType,
				"partition_name": types.StringType,
				"priority_tier":  types.Int64Type,
				"qos":            types.StringType,
				"uuid":           types.StringType,
			}},
			"tracks_installation": types.BoolType,
			"uuid":                types.StringType,
		}})
	}

	model.State = common.StringPointerValue(apiResp.State)

	if apiResp.SupplierDetails != nil {
		valSupplierDetails, diagsSupplierDetails := types.ObjectValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"address":           types.StringType,
			"city":              types.StringType,
			"contact_details":   types.StringType,
			"country":           types.StringType,
			"email":             types.StringType,
			"house_nr":          types.StringType,
			"name":              types.StringType,
			"phone_number":      types.StringType,
			"postal":            types.StringType,
			"registration_code": types.StringType,
			"street":            types.StringType,
			"vat_code":          types.StringType,
		}}.AttrTypes, *apiResp.SupplierDetails)
		diags.Append(diagsSupplierDetails...)
		model.SupplierDetails = valSupplierDetails
	} else {
		model.SupplierDetails = types.ObjectNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"address":           types.StringType,
			"city":              types.StringType,
			"contact_details":   types.StringType,
			"country":           types.StringType,
			"email":             types.StringType,
			"house_nr":          types.StringType,
			"name":              types.StringType,
			"phone_number":      types.StringType,
			"postal":            types.StringType,
			"registration_code": types.StringType,
			"street":            types.StringType,
			"vat_code":          types.StringType,
		}}.AttrTypes)
	}

	if apiResp.Tags != nil {
		valTags, diagsTags := types.SetValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"uuid": types.StringType,
		}}, apiResp.Tags)
		diags.Append(diagsTags...)
		model.Tags = valTags
	} else {
		model.Tags = types.SetNull(types.ObjectType{AttrTypes: map[string]attr.Type{
			"name": types.StringType,
			"uuid": types.StringType,
		}})
	}

	model.Thumbnail = common.StringPointerValue(apiResp.Thumbnail)

	model.TotalCost = types.Int64PointerValue(apiResp.TotalCost)

	model.TotalCostEstimated = types.Int64PointerValue(apiResp.TotalCostEstimated)

	model.TotalCustomers = types.Int64PointerValue(apiResp.TotalCustomers)

	model.Type = common.StringPointerValue(apiResp.Type)

	model.Url = common.StringPointerValue(apiResp.Url)

	model.UserHasConsent = types.BoolPointerValue(apiResp.UserHasConsent)

	model.UserHasOfferingUser = types.BoolPointerValue(apiResp.UserHasOfferingUser)

	model.UserUsesOffering = types.BoolPointerValue(apiResp.UserUsesOffering)

	model.VendorDetails = common.StringPointerValue(apiResp.VendorDetails)

	return diags
}

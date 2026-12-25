package order

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &MarketplaceOrderDataSource{}

func NewMarketplaceOrderDataSource() datasource.DataSource {
	return &MarketplaceOrderDataSource{}
}

type MarketplaceOrderDataSource struct {
	client *MarketplaceOrderClient
}

type MarketplaceOrderDataSourceModel struct {
	MarketplaceOrderModel
	Filters *MarketplaceOrderFiltersModel `tfsdk:"filters"`
}

func (d *MarketplaceOrderDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_marketplace_order"
}

func (d *MarketplaceOrderDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Marketplace Order data source - lookup by name or UUID",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Marketplace Order UUID",
			},
			"filters": (&MarketplaceOrderFiltersModel{}).GetSchema(),
			"activation_price": schema.Float64Attribute{
				Computed: true, MarkdownDescription: "Activation Price"},
			"attachment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Attachment"},
			"attributes": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Attributes structure depends on the offering type specified in the parent object. Can also be a generic object for offerings without a specific attributes schema."},
			"auto_approved": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Auto Approved"},
			"auto_approved_by_rule_scope": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Whose auto-approval rule approved the order: 'project' or 'customer'; null when no rule did."},
			"auto_approved_by_rule_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "The auto-approval rule that approved the order: the project's or the organization's, as auto_approved_by_rule_scope says."},
			"auto_approved_cost_limit_snapshot": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Auto Approved Cost Limit Snapshot",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
				}},
			"award": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"awarded_limits": schema.MapAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "What the award grants on the order's offering."},
					"call_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Call Name"},
					"call_uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Call Uuid"},
					"can_read": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Whether the viewer may open the proposal."},
					"proposal_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Proposal Name"},
					"proposal_uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Proposal Uuid"},
					"requested_limits": schema.MapAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "What the applicant asked for on the awarded offering; null for an item the call manager added or moved from another offering."},
					"requested_offering_uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "The call's offering the resource is awarded on."},
					"round_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Round Name"},
				},
				Computed: true, MarkdownDescription: "Award",
			},
			"backend_id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Backend Id"},
			"can_terminate": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Can Terminate"},
			"category_icon": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Category Icon"},
			"category_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Category Uuid"},
			"completed_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Completed At"},
			"consumer_message": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Consumer Message"},
			"consumer_message_attachment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Consumer Message Attachment"},
			"consumer_message_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Consumer Message Updated At"},
			"consumer_rejection_comment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Consumer Rejection Comment"},
			"consumer_reviewed_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Consumer Reviewed At"},
			"consumer_reviewed_by": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"consumer_reviewed_by_full_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Consumer Reviewed By Full Name"},
			"consumer_reviewed_by_username": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"cost": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Cost",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
				}},
			"created_by_civil_number": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Created By Civil Number"},
			"created_by_email": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Created By Email"},
			"created_by_full_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Created By Full Name"},
			"created_by_organization": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Created By Organization"},
			"created_by_organization_address": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Postal address of the user's organization"},
			"created_by_organization_country": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Created By Organization Country"},
			"created_by_organization_registry_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Company registration code of the user's organization, if known"},
			"created_by_organization_vat_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "VAT code of the user's organization"},
			"created_by_username": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"customer_slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Customer Slug"},
			"error_message": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Error Message"},
			"error_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Error Updated At"},
			"fixed_price": schema.Float64Attribute{
				Computed: true, MarkdownDescription: "Fixed Price"},
			"issue": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"key": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Key"},
					"uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Uuid"},
				},
				Computed: true, MarkdownDescription: "Issue",
			},
			"limits": schema.MapAttribute{
				ElementType: types.Float64Type,
				Computed:    true, MarkdownDescription: "Limits"},
			"marketplace_resource_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Marketplace Resource Uuid"},
			"new_cost_estimate": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Cost estimate for the new limits. For a renewal it is what the order charges. For a limit change of prepaid components quoted on the order (attributes.cost_lines) it is the one-off prepaid charge plus the estimated change of the recurring cost of the other components; old_cost_estimate is then 0.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
				}},
			"new_plan_billing_mode": schema.StringAttribute{
				Computed: true, MarkdownDescription: "New Plan Billing Mode"},
			"new_plan_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "New Plan Name"},
			"new_plan_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "New Plan Uuid"},
			"offering": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering"},
			"offering_billable": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Purchase and usage is invoiced."},
			"offering_description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Description"},
			"offering_image": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Image"},
			"offering_plugin_options": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Public data used by specific plugin, such as storage mode for OpenStack."},
			"offering_shared": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Accessible to all customers."},
			"offering_thumbnail": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Thumbnail"},
			"offering_type": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Type"},
			"offering_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Uuid"},
			"old_cost_estimate": schema.Float64Attribute{
				Computed: true, MarkdownDescription: "Cost estimate for the old limits, snapshotted when the order was created. 0 for a limit change of prepaid components quoted on the order, whose new_cost_estimate is what it charges."},
			"old_plan_billing_mode": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Old Plan Billing Mode"},
			"old_plan_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Old Plan Name"},
			"old_plan_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Old Plan Uuid"},
			"option_secrets": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Of the order's resource: whether each secret option of the offering is set, by option name. Never the value."},
			"order_subtype": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Order Subtype"},
			"output": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Output"},
			"output_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Output Updated At"},
			"plan": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Plan"},
			"plan_description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Plan Description"},
			"plan_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Plan Name"},
			"plan_unit": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Plan Unit"},
			"plan_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Plan Uuid"},
			"project_description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project Description"},
			"project_slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project Slug"},
			"provider_description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Description"},
			"provider_message": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Message"},
			"provider_message_attachment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Message Attachment"},
			"provider_message_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Provider Message Updated At"},
			"provider_message_url": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Message Url"},
			"provider_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Name"},
			"provider_rejection_comment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Rejection Comment"},
			"provider_reviewed_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Provider Reviewed At"},
			"provider_reviewed_by": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"provider_reviewed_by_full_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Reviewed By Full Name"},
			"provider_reviewed_by_username": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"provider_slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Slug"},
			"provider_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Provider Uuid"},
			"request_comment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Request Comment"},
			"resource_end_date": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Resource End Date"},
			"resource_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Resource Name"},
			"resource_type": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Resource Type"},
			"resource_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Resource Uuid"},
			"slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Slug of the new resource. Used when the caller is staff or holds RESOURCE.SET_SLUG on the project, the offering or their organizations; otherwise ignored.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
				}},
			"start_date": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Enables delayed processing of resource provisioning order."},
			"state": schema.StringAttribute{
				Computed: true, MarkdownDescription: "State"},
			"termination_comment": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Termination Comment"},
			"type": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Type"},
			"url": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Url"},
		},
	}
}

func (d *MarketplaceOrderDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	d.client = &MarketplaceOrderClient{}
	if err := d.client.Configure(ctx, req.ProviderData); err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			err.Error(),
		)
		return
	}
}

func (d *MarketplaceOrderDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data MarketplaceOrderDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Check if UUID is provided for direct lookup
	if !data.UUID.IsNull() && data.UUID.ValueString() != "" {
		apiResp, err := d.client.Get(ctx, data.UUID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to Read Marketplace Order",
				"An error occurred while reading the Marketplace Order by UUID: "+err.Error(),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)

	} else {
		filters := common.BuildQueryFilters(data.Filters)

		if len(filters) == 0 {
			resp.Diagnostics.AddError(
				"Missing Filter Parameters",
				"At least one filter parameter (or 'id') must be provided to lookup marketplace_order.",
			)
			return
		}

		results, err := d.client.List(ctx, filters)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to List Marketplace Order",
				"An error occurred while filtering Marketplace Order: "+err.Error(),
			)
			return
		}

		// Check results
		if len(results) == 0 {
			resp.Diagnostics.AddError(
				"Marketplace Order Not Found",
				"No Marketplace Order found with provided filters.",
			)
			return
		}

		if len(results) > 1 {
			resp.Diagnostics.AddError(
				"Multiple Marketplace Orders Found",
				fmt.Sprintf("Found %d Marketplace Orders with provided filters. Please use more specific filters or lookup by UUID.", len(results)),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, results[0])...)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

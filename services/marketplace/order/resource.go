package order

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &MarketplaceOrderResource{}
var _ resource.ResourceWithImportState = &MarketplaceOrderResource{}

func NewMarketplaceOrderResource() resource.Resource {
	return &MarketplaceOrderResource{}
}

// MarketplaceOrderResource defines the resource implementation.
type MarketplaceOrderResource struct {
	client *MarketplaceOrderClient
}

// MarketplaceOrderResourceModel describes the resource data model.
type MarketplaceOrderResourceModel struct {
	MarketplaceOrderModel
	AcceptingTermsOfService types.Bool     `tfsdk:"accepting_terms_of_service"`
	CallbackUrl             types.String   `tfsdk:"callback_url"`
	Project                 types.String   `tfsdk:"project"`
	SpendingLimits          types.Map      `tfsdk:"spending_limits"`
	Timeouts                timeouts.Value `tfsdk:"timeouts"`
}

func (r *MarketplaceOrderResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_marketplace_order"
}

func (r *MarketplaceOrderResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Marketplace Order resource",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Marketplace Order UUID (used as Terraform ID)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"accepting_terms_of_service": schema.BoolAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.RequiresReplace(),
				}, MarkdownDescription: "Records the orderer's consent to the offering's active Terms of Service. Send true only when the user has seen and accepted them, never as a default of a client or integration: the order does not need it, and the consent decides whether the provider sees the user's account and whether a remote offering pushes them to the remote project."},
			"activation_price": schema.Float64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Float64{

					float64planmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Activation Price"},
			"attachment": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Attachment"},
			"attributes": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Attributes structure depends on the offering type specified in the parent object. Can also be a generic object for offerings without a specific attributes schema."},
			"auto_approved": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Auto Approved"},
			"auto_approved_by_rule_scope": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Whose auto-approval rule approved the order: 'project' or 'customer'; null when no rule did."},
			"auto_approved_by_rule_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "The auto-approval rule that approved the order: the project's or the organization's, as auto_approved_by_rule_scope says."},
			"auto_approved_cost_limit_snapshot": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Auto Approved Cost Limit Snapshot",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
				}},
			"award": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"awarded_limits": schema.MapAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Map{

							mapplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "What the award grants on the order's offering."},
					"call_name": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Call Name"},
					"call_uuid": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Call Uuid"},
					"can_read": schema.BoolAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Bool{

							boolplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Whether the viewer may open the proposal."},
					"proposal_name": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Proposal Name"},
					"proposal_uuid": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Proposal Uuid"},
					"requested_limits": schema.MapAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Map{

							mapplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "What the applicant asked for on the awarded offering; null for an item the call manager added or moved from another offering."},
					"requested_offering_uuid": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "The call's offering the resource is awarded on."},
					"round_name": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Round Name"},
				},
				Computed: true,
				PlanModifiers: []planmodifier.Object{

					objectplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Award",
			},
			"backend_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Backend Id"},
			"callback_url": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
				}, MarkdownDescription: "Sent by a Waldur that orders from this one through a remote offering: its public order pull endpoint (.../api/remote-waldur-api/pull_order/<its order uuid>). No other URL is accepted. Not stored: order callbacks are off."},
			"can_terminate": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Can Terminate"},
			"category_icon": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Category Icon"},
			"category_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Category Uuid"},
			"completed_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Completed At"},
			"consumer_message": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Consumer Message"},
			"consumer_message_attachment": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Consumer Message Attachment"},
			"consumer_message_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Consumer Message Updated At"},
			"consumer_rejection_comment": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Consumer Rejection Comment"},
			"consumer_reviewed_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Consumer Reviewed At"},
			"consumer_reviewed_by": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"consumer_reviewed_by_full_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Consumer Reviewed By Full Name"},
			"consumer_reviewed_by_username": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"cost": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Cost",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
				}},
			"created_by_civil_number": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Created By Civil Number"},
			"created_by_email": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Created By Email"},
			"created_by_full_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Created By Full Name"},
			"created_by_organization": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Created By Organization"},
			"created_by_organization_address": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Postal address of the user's organization"},
			"created_by_organization_country": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Created By Organization Country"},
			"created_by_organization_registry_code": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Company registration code of the user's organization, if known"},
			"created_by_organization_vat_code": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "VAT code of the user's organization"},
			"created_by_username": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"customer_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Customer Slug"},
			"error_message": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Error Message"},
			"error_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Error Updated At"},
			"fixed_price": schema.Float64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Float64{

					float64planmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Fixed Price"},
			"issue": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"key": schema.StringAttribute{
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Key"},
					"uuid": schema.StringAttribute{
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Uuid"},
				},
				Computed: true,
				PlanModifiers: []planmodifier.Object{

					objectplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Issue",
			},
			"limits": schema.MapAttribute{
				ElementType: types.Float64Type,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Limits"},
			"marketplace_resource_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Marketplace Resource Uuid"},
			"new_cost_estimate": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Cost estimate for the new limits. For a renewal it is what the order charges. For a limit change of prepaid components quoted on the order (attributes.cost_lines) it is the one-off prepaid charge plus the estimated change of the recurring cost of the other components; old_cost_estimate is then 0.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
				}},
			"new_plan_billing_mode": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "New Plan Billing Mode"},
			"new_plan_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "New Plan Name"},
			"new_plan_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "New Plan Uuid"},
			"offering": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
				}, MarkdownDescription: "Offering"},
			"offering_billable": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Purchase and usage is invoiced."},
			"offering_description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Description"},
			"offering_image": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Image"},
			"offering_plugin_options": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Public data used by specific plugin, such as storage mode for OpenStack."},
			"offering_shared": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Accessible to all customers."},
			"offering_thumbnail": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Thumbnail"},
			"offering_type": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Type"},
			"offering_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Uuid"},
			"old_cost_estimate": schema.Float64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Float64{

					float64planmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Cost estimate for the old limits, snapshotted when the order was created. 0 for a limit change of prepaid components quoted on the order, whose new_cost_estimate is what it charges."},
			"old_plan_billing_mode": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Old Plan Billing Mode"},
			"old_plan_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Old Plan Name"},
			"old_plan_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Old Plan Uuid"},
			"option_secrets": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Of the order's resource: whether each secret option of the offering is set, by option name. Never the value."},
			"order_subtype": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Order Subtype"},
			"output": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Output"},
			"output_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Output Updated At"},
			"plan": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Plan"},
			"plan_description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Plan Description"},
			"plan_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Plan Name"},
			"plan_unit": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Plan Unit"},
			"plan_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Plan Uuid"},
			"project": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
				}, MarkdownDescription: "Project"},
			"project_description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project Description"},
			"project_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project Slug"},
			"provider_description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Description"},
			"provider_message": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Message"},
			"provider_message_attachment": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Message Attachment"},
			"provider_message_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Message Updated At"},
			"provider_message_url": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Message Url"},
			"provider_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Name"},
			"provider_rejection_comment": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Rejection Comment"},
			"provider_reviewed_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Reviewed At"},
			"provider_reviewed_by": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"provider_reviewed_by_full_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Reviewed By Full Name"},
			"provider_reviewed_by_username": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Required. 128 characters or fewer. Lowercase letters, numbers and @/./+/-/_ characters"},
			"provider_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Slug"},
			"provider_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Uuid"},
			"request_comment": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Request Comment"},
			"resource_end_date": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Resource End Date"},
			"resource_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Resource Name"},
			"resource_type": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Resource Type"},
			"resource_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Resource Uuid"},
			"slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Slug of the new resource. Used when the caller is staff or holds RESOURCE.SET_SLUG on the project, the offering or their organizations; otherwise ignored.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
				}},
			"spending_limits": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.RequiresReplace(),
				}, MarkdownDescription: "Spending limits of the new resource on its usage-based components, per period: {component_type: {period: amount}}. Only the periods each component offers are accepted, up to their maximum."},
			"start_date": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Enables delayed processing of resource provisioning order."},
			"state": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "State"},
			"termination_comment": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Termination Comment"},
			"type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Type"},
			"url": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Url"},
		},

		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *MarketplaceOrderResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	r.client = &MarketplaceOrderClient{}
	if err := r.client.Configure(ctx, req.ProviderData); err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			err.Error(),
		)
		return
	}
}

func (r *MarketplaceOrderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {

	var data MarketplaceOrderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	requestBody := MarketplaceOrderCreateRequest{}
	if !data.AcceptingTermsOfService.IsNull() && !data.AcceptingTermsOfService.IsUnknown() {

		requestBody.AcceptingTermsOfService = data.AcceptingTermsOfService.ValueBoolPointer()
	}
	if !data.CallbackUrl.IsNull() && !data.CallbackUrl.IsUnknown() {

		requestBody.CallbackUrl = data.CallbackUrl.ValueStringPointer()
	}

	requestBody.Offering = data.Offering.ValueStringPointer()
	if !data.Plan.IsNull() && !data.Plan.IsUnknown() {

		requestBody.Plan = data.Plan.ValueStringPointer()
	}

	requestBody.Project = data.Project.ValueStringPointer()
	if !data.RequestComment.IsNull() && !data.RequestComment.IsUnknown() {

		requestBody.RequestComment = data.RequestComment.ValueStringPointer()
	}
	if !data.Slug.IsNull() && !data.Slug.IsUnknown() {

		requestBody.Slug = data.Slug.ValueStringPointer()
	}
	if !data.StartDate.IsNull() && !data.StartDate.IsUnknown() {

		requestBody.StartDate = data.StartDate.ValueStringPointer()
	}
	resp.Diagnostics.Append(common.PopulateOptionalMapField(ctx, data.Attributes, &requestBody.Attributes)...)
	resp.Diagnostics.Append(common.PopulateOptionalMapField(ctx, data.Limits, &requestBody.Limits)...)
	resp.Diagnostics.Append(common.PopulateOptionalMapField(ctx, data.SpendingLimits, &requestBody.SpendingLimits)...)

	apiResp, err := r.client.Create(ctx, &requestBody)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Marketplace Order",
			"An error occurred while creating the Marketplace Order: "+err.Error(),
		)
		return
	}
	data.UUID = types.StringPointerValue(apiResp.UUID)
	createTimeout, diags := data.Timeouts.Create(ctx, common.DefaultCreateTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err = common.WaitForOrder(ctx, r.client.Client, data.UUID.ValueString(), createTimeout)
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		resp.Diagnostics.AddError("Failed to wait for resource creation", err.Error())
		return
	}
	newResp, err := r.client.Get(ctx, data.UUID.ValueString())
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		resp.Diagnostics.AddError("Failed to wait for resource creation", err.Error())
		return
	}
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		resp.Diagnostics.AddError("Failed to wait for resource creation", err.Error())
		return
	}
	apiResp = newResp

	resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MarketplaceOrderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MarketplaceOrderResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Call Waldur API to read resource

	apiResp, err := r.client.Get(ctx, data.UUID.ValueString())
	if err != nil {
		if IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Unable to Read Marketplace Order",
			"An error occurred while reading the Marketplace Order: "+err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MarketplaceOrderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {

	var data MarketplaceOrderResourceModel
	var state MarketplaceOrderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var apiResp *MarketplaceOrderResponse
	updateTimeout, diags := data.Timeouts.Update(ctx, common.DefaultUpdateTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	_ = updateTimeout
	anyChanges := false
	requestBody := MarketplaceOrderUpdateRequest{}
	if !data.Attributes.Equal(state.Attributes) {
		anyChanges = true
	}
	if !data.Limits.Equal(state.Limits) {
		anyChanges = true
	}
	if !data.StartDate.IsNull() && !data.StartDate.IsUnknown() && !data.StartDate.Equal(state.StartDate) {
		anyChanges = true

		requestBody.StartDate = data.StartDate.ValueStringPointer()
	}

	resp.Diagnostics.Append(common.PopulateOptionalMapField(ctx, data.Attributes, &requestBody.Attributes)...)
	resp.Diagnostics.Append(common.PopulateOptionalMapField(ctx, data.Limits, &requestBody.Limits)...)

	if anyChanges {
		var err error
		apiResp, err = r.client.Update(ctx, data.UUID.ValueString(), &requestBody)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to Update Marketplace Order",
				"An error occurred while updating the Marketplace Order: "+err.Error(),
			)
			return
		}
		// Wait for the resource to return to OK state
		newResp, err := common.WaitForResource(ctx, func(ctx context.Context) (*MarketplaceOrderResponse, error) {
			return r.client.Get(ctx, data.UUID.ValueString())
		}, updateTimeout)
		if err != nil {
			resp.Diagnostics.AddError("Wait for update failed", err.Error())
			return
		}
		apiResp = newResp
	}

	newResp, err := r.client.Get(ctx, data.UUID.ValueString())
	if err != nil {
		if IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to Read Resource After Update", err.Error())
		return
	}
	apiResp = newResp

	resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MarketplaceOrderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

	var data MarketplaceOrderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Marketplace Orders are immutable history records and cannot be deleted.
	// We just remove them from state.
	resp.State.RemoveResource(ctx)
	return
}

func (r *MarketplaceOrderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {

	uuid := req.ID
	if uuid == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID cannot be empty. Please provide the UUID of the Marketplace Order.",
		)
		return
	}

	tflog.Info(ctx, "Importing Marketplace Order", map[string]interface{}{
		"uuid": uuid,
	})

	apiResp, err := r.client.Get(ctx, uuid)
	if err != nil {
		if IsNotFoundError(err) {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Marketplace Order with UUID '%s' does not exist or is not accessible.", uuid),
			)
			return
		}
		resp.Diagnostics.AddError(
			"Unable to Import Marketplace Order",
			fmt.Sprintf("An error occurred while fetching the Marketplace Order: %s", err.Error()),
		)
		return
	}

	var data MarketplaceOrderResourceModel
	resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Timeouts = timeouts.Value{
		Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		}),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

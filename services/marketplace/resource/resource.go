package resource

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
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
var _ resource.Resource = &MarketplaceResourceResource{}
var _ resource.ResourceWithImportState = &MarketplaceResourceResource{}

func NewMarketplaceResourceResource() resource.Resource {
	return &MarketplaceResourceResource{}
}

// MarketplaceResourceResource defines the resource implementation.
type MarketplaceResourceResource struct {
	client *MarketplaceResourceClient
}

// MarketplaceResourceResourceModel describes the resource data model.
type MarketplaceResourceResourceModel struct {
	MarketplaceResourceModel
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func (r *MarketplaceResourceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_marketplace_resource"
}

func (r *MarketplaceResourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Marketplace Resource resource",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Marketplace Resource UUID (used as Terraform ID)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"api_key_counts": schema.MapAttribute{
				ElementType: types.Int64Type,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "How many keys the resource has in each state, deleted ones left out, as {state: count}. States with no keys are absent."},
			"attributes": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Attributes"},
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
					"open_run_phase": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "The phase of the proposal's open run, as on the proposal: an extension that was asked for, or the closing with its final report. Null when none is open."},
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
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Backend Id"},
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
			"customer_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Customer Slug"},
			"delivery_problems": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"problem": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Problem",
							Validators: []validator.String{
								stringvalidator.OneOf("flags_not_applied", "never_confirmed"),
							}},
						"reason": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Reason"},
					},
				},
				Computed: true,
				PlanModifiers: []planmodifier.List{

					listplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Delivery Problems",
			},
			"description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Description"},
			"display_limits": schema.MapAttribute{
				ElementType: types.Float64Type,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Resource option values shown as the limits of usage-based components. Display only: not stored in limits, billed or enforced."},
			"downscaled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.RequiresReplace(),
					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Downscaled"},
			"effective_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Effective Id"},
			"end_date": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "The resource is scheduled for termination on this date, so the day before is the last full day of use."},
			"end_date_requested_by": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "End Date Requested By"},
			"end_date_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Timestamp of the last end_date change."},
			"endpoints": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Name"},
						"url": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "URL of the access endpoint"},
						"uuid": schema.StringAttribute{
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true,
				PlanModifiers: []planmodifier.List{

					listplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Endpoints",
			},
			"error_message": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Error Message"},
			"grace_period_end_date": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "The last day of this resource's grace window. Empty when the offering gives it no grace period."},
			"has_api_keys": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Whether the resource owns any API keys, so the portal can offer key management without knowing which backend serves the resource."},
			"is_in_grace_period": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "True when this resource is past a raw end date and still within the grace period its offering resolves. Independent of whether the resource is paused."},
			"last_sync": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Last Sync"},
			"limit_usage": schema.MapAttribute{
				ElementType: types.Float64Type,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Dictionary mapping limit-based component types to their consumed usage. Sums the ComponentUsage rows of the component's current period (the monthly billing period unless the component defines a longer limit_period), i.e. the period's high-watermark rather than the instantaneous current_usages value."},
			"limits": schema.MapAttribute{
				ElementType: types.Float64Type,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Limits"},
			"name": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Name"},
			"offering": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering"},
			"offering_account_settings": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"account_scope": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "The value the setting resolves to."},
								},
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Object{

									objectplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "The value the setting resolves to."},
						},
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Object{

							objectplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Account Scope",
					},
					"homedir_prefix": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "The value the setting resolves to."},
								},
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Object{

									objectplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "The value the setting resolves to."},
						},
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Object{

							objectplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Homedir Prefix",
					},
					"login_shell": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "The value the setting resolves to."},
								},
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Object{

									objectplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "The value the setting resolves to."},
						},
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Object{

							objectplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Login Shell",
					},
					"username_anonymized_prefix": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "The value the setting resolves to."},
								},
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Object{

									objectplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "The value the setting resolves to."},
						},
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Object{

							objectplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Username Anonymized Prefix",
					},
					"username_generation_policy": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.String{

											stringplanmodifier.UseStateForUnknown(),
										}, MarkdownDescription: "The value the setting resolves to."},
								},
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Object{

									objectplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.String{

									stringplanmodifier.UseStateForUnknown(),
								}, MarkdownDescription: "The value the setting resolves to."},
						},
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Object{

							objectplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Username Generation Policy",
					},
				},
				Computed: true,
				PlanModifiers: []planmodifier.Object{

					objectplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Account Settings",
			},
			"offering_backend_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Backend Id"},
			"offering_billable": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Purchase and usage is invoiced."},
			"offering_components": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"article_code": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Article Code"},
						"billing_type": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Billing Type",
							Validators: []validator.String{
								stringvalidator.OneOf("fixed", "usage", "limit", "one", "few"),
							}},
						"default_limit": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Default Limit",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"description": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Description"},
						"factor": schema.Int64Attribute{
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Factor"},
						"is_boolean": schema.BoolAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Bool{

								boolplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Is Boolean"},
						"is_builtin": schema.BoolAttribute{
							Computed: true,
							PlanModifiers: []planmodifier.Bool{

								boolplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "The API's older name for ``billed_per_plan``. It used to ask the plugin registry whether this component's type is one the plugin declares, which left out the OpenStack per-volume-type quotas: they are created by the volume type sync rather than declared, so the API called them provider components while the billing resolver treated them as builtin. Reading the stored flag makes the two agree."},
						"is_prepaid": schema.BoolAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Bool{

								boolplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Is Prepaid"},
						"limit_amount": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Limit Amount",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"limit_decimal_places": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Number of decimal places accepted for this component's limit. 0 keeps the limit integer-only.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2),
							}},
						"limit_increase_only": schema.BoolAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Bool{

								boolplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "If set, a consumer cannot lower this component's limit below the resource's current limit."},
						"limit_period": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Limit Period"},
						"max_available_limit": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Max Available Limit",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"max_prepaid_duration": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Max Prepaid Duration",
							Validators: []validator.Int64{
								int64validator.AtLeast(-2147483648),
								int64validator.AtMost(2147483647),
							}},
						"max_renewal_duration": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Maximum number of months allowed for a renewal.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_value": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Max Value",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"measured_unit": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Unit of measurement, for example, GB."},
						"min_prepaid_duration": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Min Prepaid Duration",
							Validators: []validator.Int64{
								int64validator.AtLeast(-2147483648),
								int64validator.AtMost(2147483647),
							}},
						"min_renewal_duration": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Minimum number of months allowed for a renewal.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"min_value": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Min Value",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"name": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Display name for the measured unit, for example, Floating IP."},
						"offering_uuid": schema.StringAttribute{
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Offering Uuid"},
						"overage_component": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Overage Component"},
						"prepaid_duration_step": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Step size in months for the initial prepaid duration at order creation. If set, only multiples of this value (starting from min_prepaid_duration) are valid. Defaults to 1 (any value between min and max).",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"renewal_duration_step": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Step size in months for renewal. Only multiples of this value (starting from min_renewal_duration) are valid. Defaults to 1.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"spending_limit_periods": schema.MapAttribute{
							ElementType: types.StringType,
							Optional:    true,
							Computed:    true,
							PlanModifiers: []planmodifier.Map{

								mapplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Periods (day, week, month, quarter, year, total) for which customers can set a spending limit on this usage-based component; total counts all the usage since the resource started and never resets. Day and week need the integration to report usage per day. Empty when customers cannot set spending limits."},
						"type": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Unique internal name of the measured unit, for example floating_ip.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9_\-\/:]+$`), ""),
							}},
						"unit_factor": schema.Int64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Int64{

								int64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "The conversion factor from backend units to measured_unit",
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
								int64validator.AtMost(2147483647),
							}},
						"uuid": schema.StringAttribute{
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true,
				PlanModifiers: []planmodifier.List{

					listplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Components",
			},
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
			"offering_release_settings": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Bool{

							boolplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Enabled"},
					"label": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "What the offering calls a release."},
					"upgrade_policy": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Upgrade Policy",
						Validators: []validator.String{
							stringvalidator.OneOf("none", "patch", "minor", "any"),
						}},
				},
				Computed: true,
				PlanModifiers: []planmodifier.Object{

					objectplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Release Settings",
			},
			"offering_shared": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Accessible to all customers."},
			"offering_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering Slug"},
			"offering_state": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Offering State"},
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
			"option_secrets": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Whether each secret option of the offering is set, by option name. Never the value; the reveal_option_secret action returns it to whom may read it."},
			"options": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Options"},
			"order_in_progress": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"activation_price": schema.Float64Attribute{
						Computed: true,
						PlanModifiers: []planmodifier.Float64{

							float64planmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Activation Price"},
					"attachment": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Attachment"},
					"attributes": schema.MapAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Computed:    true,
						PlanModifiers: []planmodifier.Map{

							mapplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Attributes"},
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

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Backend Id"},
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

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Consumer Message"},
					"consumer_message_attachment": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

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
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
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

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Provider Message"},
					"provider_message_attachment": schema.StringAttribute{
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.String{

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
						}, MarkdownDescription: "Slug",
						Validators: []validator.String{
							stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
						}},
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

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Type"},
					"url": schema.StringAttribute{
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Url"},
					"uuid": schema.StringAttribute{
						Computed: true,
						PlanModifiers: []planmodifier.String{

							stringplanmodifier.UseStateForUnknown(),
						}, MarkdownDescription: "Uuid"},
				},
				Computed: true,
				PlanModifiers: []planmodifier.Object{

					objectplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Order In Progress",
			},
			"parent_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Parent Name"},
			"parent_offering_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Parent Offering Name"},
			"parent_offering_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Parent Offering Slug"},
			"parent_offering_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Parent Offering Uuid"},
			"parent_uuid": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Parent Uuid"},
			"paused": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.RequiresReplace(),
					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Paused"},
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
			"prepaid_total_component_types": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.List{

					listplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Component types whose limit_usage covers the whole subscription, so the UI shows their limit as the monthly limit times the months ordered. Empty unless the offering shows prepaid limits as a total (display_prepaid_limits_as_total)."},
			"project": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project"},
			"project_description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project Description"},
			"project_effective_end_date": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Effective project end date including grace period. After this date, resources are terminated, except resources of offerings that disable the grace period — those are terminated on the raw project end date."},
			"project_end_date": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "The project's resources are scheduled for termination on this date plus the grace period, if one is configured. Offerings that disable the grace period terminate them on this date."},
			"project_end_date_requested_by": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project End Date Requested By"},
			"project_is_in_grace_period": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "True if the project is past its end date but still within the organization and project grace period. This is the project clock. is_in_grace_period is the clock this resource's offering resolves."},
			"project_slug": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project Slug"},
			"project_start_date": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Project Start Date"},
			"provider_description": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Description"},
			"provider_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Provider Name"},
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
			"renewal_date": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Renewal Date"},
			"report": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"body": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Section body content"},
						"header": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Section header text"},
					},
				},
				Computed: true,
				PlanModifiers: []planmodifier.List{

					listplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Report",
			},
			"resource_effective_end_date": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "The date this resource is scheduled to terminate: the earliest of its own end date and the project end date, each plus the grace length the offering resolves. Unset offering grace keeps a resource end date as a hard stop and inherits the project grace. grace_period_days 0, and disable_grace_period, use the raw project end date."},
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
			"restrict_member_access": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Restrict Member Access"},
			"scope": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Scope"},
			"slug": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "URL-friendly identifier. Only editable by staff users.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
				}},
			"spending_limit_status": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"component_type": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Component Type"},
						"last_reported_at": schema.StringAttribute{
							CustomType: timetypes.RFC3339Type{},
							Optional:   true,
							Computed:   true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "When usage of the component was last reported."},
						"limit": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Limit"},
						"period": schema.StringAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Period",
							Validators: []validator.String{
								stringvalidator.OneOf("day", "week", "month", "quarter", "year", "total"),
							}},
						"reached": schema.BoolAttribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Bool{

								boolplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Reached"},
						"resets_at": schema.StringAttribute{
							CustomType: timetypes.RFC3339Type{},
							Optional:   true,
							Computed:   true,
							PlanModifiers: []planmodifier.String{

								stringplanmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "When the current period ends and its usage starts from zero. Null for total, which never resets."},
						"used": schema.Float64Attribute{
							Optional: true,
							Computed: true,
							PlanModifiers: []planmodifier.Float64{

								float64planmodifier.UseStateForUnknown(),
							}, MarkdownDescription: "Usage reported in the current period."},
					},
				},
				Computed: true,
				PlanModifiers: []planmodifier.List{

					listplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Spending Limit Status",
			},
			"spending_limits": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{

					mapplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Spending limits on usage-based components, per period. Changed with the set_spending_limits action."},
			"state": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "State"},
			"terminated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "When the resource was terminated. Unlike end_date, which is the planned date, this is the moment it happened. It stays set during a restore and is cleared once the resource is OK again, so check the state before reading it as the end of a live resource. Empty if the date is not known."},
			"url": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Url"},
			"usage_limit_restriction": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Which restriction (paused or downscaled) was automatically applied because reported usage reached a component limit. Empty when no such restriction is active. Used so the automatic lift never clears a restriction that was set for another reason."},
			"usage_limit_resumes_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "When the spending limits that restrict the resource reset and the restriction lifts. Empty when no spending limit restricts the resource, when a limit-based component's limit does too, or while a reached total limit holds it: a total never resets, so the restriction lifts only when that limit is raised or cleared."},
			"user_requires_reconsent": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{

					boolplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Whether the current user is on the resource's project team and has not accepted the offering's current Terms of Service."},
			"username": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{

					stringplanmodifier.UseStateForUnknown(),
				}, MarkdownDescription: "Username"},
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

func (r *MarketplaceResourceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	r.client = &MarketplaceResourceClient{}
	if err := r.client.Configure(ctx, req.ProviderData); err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			err.Error(),
		)
		return
	}
}

func (r *MarketplaceResourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {

	resp.Diagnostics.AddError("Creation Not Supported", "This resource cannot be created via the API.")
}

func (r *MarketplaceResourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MarketplaceResourceResourceModel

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
			"Unable to Read Marketplace Resource",
			"An error occurred while reading the Marketplace Resource: "+err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MarketplaceResourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {

	var data MarketplaceResourceResourceModel
	var state MarketplaceResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var apiResp *MarketplaceResourceResponse
	updateTimeout, diags := data.Timeouts.Update(ctx, common.DefaultUpdateTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	_ = updateTimeout
	anyChanges := false
	requestBody := MarketplaceResourceUpdateRequest{}
	if !data.Description.IsNull() && !data.Description.IsUnknown() && !data.Description.Equal(state.Description) {
		anyChanges = true

		requestBody.Description = data.Description.ValueStringPointer()
	}
	if !data.EndDate.IsNull() && !data.EndDate.IsUnknown() && !data.EndDate.Equal(state.EndDate) {
		anyChanges = true

		requestBody.EndDate = data.EndDate.ValueStringPointer()
	}
	if !data.Name.IsNull() && !data.Name.IsUnknown() && !data.Name.Equal(state.Name) {
		anyChanges = true

		requestBody.Name = data.Name.ValueStringPointer()
	}

	if anyChanges {
		var err error
		apiResp, err = r.client.Update(ctx, data.UUID.ValueString(), &requestBody)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to Update Marketplace Resource",
				"An error occurred while updating the Marketplace Resource: "+err.Error(),
			)
			return
		}
		// Wait for the resource to return to OK state
		newResp, err := common.WaitForResource(ctx, func(ctx context.Context) (*MarketplaceResourceResponse, error) {
			return r.client.Get(ctx, data.UUID.ValueString())
		}, updateTimeout)
		if err != nil {
			resp.Diagnostics.AddError("Wait for update failed", err.Error())
			return
		}
		apiResp = newResp
	}
	if !data.Limits.Equal(state.Limits) {
		// Convert Terraform value to API payload for the specific action
		var req MarketplaceResourceUpdateLimitsActionRequest
		resp.Diagnostics.Append(common.PopulateMapField(ctx, data.Limits, &req.Limits)...)

		// Execute the Action
		if err := r.client.UpdateLimits(ctx, data.UUID.ValueString(), &req); err != nil {
			resp.Diagnostics.AddError("RPC Action Failed: update_limits", err.Error())
			return
		}
		// Wait for the resource to return to OK state
		_, err := common.WaitForResource(ctx, func(ctx context.Context) (*MarketplaceResourceResponse, error) {
			return r.client.Get(ctx, data.UUID.ValueString())
		}, updateTimeout)
		if err != nil {
			resp.Diagnostics.AddError("Wait for RPC action failed", err.Error())
			return
		}
		state = data
	}
	if !data.Options.Equal(state.Options) {
		// Convert Terraform value to API payload for the specific action
		var req MarketplaceResourceUpdateOptionsActionRequest
		resp.Diagnostics.Append(common.PopulateMapField(ctx, data.Options, &req.Options)...)

		// Execute the Action
		if err := r.client.UpdateOptions(ctx, data.UUID.ValueString(), &req); err != nil {
			resp.Diagnostics.AddError("RPC Action Failed: update_options", err.Error())
			return
		}
		// Wait for the resource to return to OK state
		_, err := common.WaitForResource(ctx, func(ctx context.Context) (*MarketplaceResourceResponse, error) {
			return r.client.Get(ctx, data.UUID.ValueString())
		}, updateTimeout)
		if err != nil {
			resp.Diagnostics.AddError("Wait for RPC action failed", err.Error())
			return
		}
		state = data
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

func (r *MarketplaceResourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

	resp.Diagnostics.AddError("Deletion Not Supported", "This resource cannot be deleted via the API.")
}

func (r *MarketplaceResourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {

	uuid := req.ID
	if uuid == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID cannot be empty. Please provide the UUID of the Marketplace Resource.",
		)
		return
	}

	tflog.Info(ctx, "Importing Marketplace Resource", map[string]interface{}{
		"uuid": uuid,
	})

	apiResp, err := r.client.Get(ctx, uuid)
	if err != nil {
		if IsNotFoundError(err) {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Marketplace Resource with UUID '%s' does not exist or is not accessible.", uuid),
			)
			return
		}
		resp.Diagnostics.AddError(
			"Unable to Import Marketplace Resource",
			fmt.Sprintf("An error occurred while fetching the Marketplace Resource: %s", err.Error()),
		)
		return
	}

	var data MarketplaceResourceResourceModel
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

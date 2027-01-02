package offering

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &MarketplaceOfferingDataSource{}

func NewMarketplaceOfferingDataSource() datasource.DataSource {
	return &MarketplaceOfferingDataSource{}
}

type MarketplaceOfferingDataSource struct {
	client *MarketplaceOfferingClient
}

type MarketplaceOfferingDataSourceModel struct {
	MarketplaceOfferingModel
	Filters *MarketplaceOfferingFiltersModel `tfsdk:"filters"`
}

func (d *MarketplaceOfferingDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_marketplace_offering"
}

func (d *MarketplaceOfferingDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Marketplace Offering data source - lookup by name or UUID",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Marketplace Offering UUID",
			},
			"filters": (&MarketplaceOfferingFiltersModel{}).GetSchema(),
			"account_settings": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"account_scope": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Computed: true, MarkdownDescription: "The value the setting resolves to."},
								},
								Computed: true, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Computed: true, MarkdownDescription: "The value the setting resolves to."},
						},
						Computed: true, MarkdownDescription: "Account Scope",
					},
					"homedir_prefix": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Computed: true, MarkdownDescription: "The value the setting resolves to."},
								},
								Computed: true, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Computed: true, MarkdownDescription: "The value the setting resolves to."},
						},
						Computed: true, MarkdownDescription: "Homedir Prefix",
					},
					"login_shell": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Computed: true, MarkdownDescription: "The value the setting resolves to."},
								},
								Computed: true, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Computed: true, MarkdownDescription: "The value the setting resolves to."},
						},
						Computed: true, MarkdownDescription: "Login Shell",
					},
					"username_anonymized_prefix": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Computed: true, MarkdownDescription: "The value the setting resolves to."},
								},
								Computed: true, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Computed: true, MarkdownDescription: "The value the setting resolves to."},
						},
						Computed: true, MarkdownDescription: "Username Anonymized Prefix",
					},
					"username_generation_policy": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"inherited": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"source": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
									"value": schema.StringAttribute{
										Computed: true, MarkdownDescription: "The value the setting resolves to."},
								},
								Computed: true, MarkdownDescription: "What the setting resolves to without the offering's own value: the service provider's, else the built-in default. Removing the offering's override leads to it.",
							},
							"source": schema.StringAttribute{
								Computed: true, MarkdownDescription: "Where the value comes from: the offering's own plugin option, the service provider's account options, or the built-in default."},
							"value": schema.StringAttribute{
								Computed: true, MarkdownDescription: "The value the setting resolves to."},
						},
						Computed: true, MarkdownDescription: "Username Generation Policy",
					},
				},
				Computed: true, MarkdownDescription: "Account Settings",
			},
			"aggregated_offering_count": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "For an aggregate in a list with collapse_child_offerings: how many of the child offerings it stands for the caller could order, in the organization and project the list is narrowed to (for example the caller's tenants of an OpenStack cloud). Null otherwise."},
			"attributes": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Attributes"},
			"backend_id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Backend Id"},
			"billable": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Purchase and usage is invoiced."},
			"billing_mode_components": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Per plan billing mode, every component of this offering as a plan in that mode would bill it: billing type, measured unit, prepaid flag and limit period."},
			"billing_period_applies": schema.MapAttribute{
				ElementType: types.BoolType,
				Computed:    true, MarkdownDescription: "Per plan billing mode, whether a plan's billing period changes what is invoiced. False means every component of this offering would price a quantity of its own under that mode, so the period is inert on the invoice."},
			"billing_type_classification": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Classify offering components by billing type. Returns 'limit_only', 'usage_only', or 'mixed'."},
			"can_update_integration": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Can Update Integration"},
			"can_update_options": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Can Update Options"},
			"category": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Category"},
			"category_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Category Uuid"},
			"citation_count": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Number of citations of a DOI"},
			"compliance_checklist": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Compliance Checklist"},
			"compliance_checklist_details": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"description": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Description"},
					"name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Name"},
					"questions_count": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Questions Count"},
					"uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Uuid"},
				},
				Computed: true, MarkdownDescription: "Compliance Checklist Details",
			},
			"components": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"article_code": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Article Code"},
						"billing_type": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Billing Type",
							Validators: []validator.String{
								stringvalidator.OneOf("fixed", "usage", "limit", "one", "few"),
							}},
						"default_limit": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Default Limit",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"description": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Description"},
						"factor": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Factor"},
						"is_boolean": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Is Boolean"},
						"is_builtin": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "The API's older name for ``billed_per_plan``. It used to ask the plugin registry whether this component's type is one the plugin declares, which left out the OpenStack per-volume-type quotas: they are created by the volume type sync rather than declared, so the API called them provider components while the billing resolver treated them as builtin. Reading the stored flag makes the two agree."},
						"is_prepaid": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Is Prepaid"},
						"limit_amount": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Limit Amount",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"limit_decimal_places": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Number of decimal places accepted for this component's limit. 0 keeps the limit integer-only.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2),
							}},
						"limit_increase_only": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "If set, a consumer cannot lower this component's limit below the resource's current limit."},
						"limit_period": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Limit Period"},
						"max_available_limit": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Max Available Limit",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"max_prepaid_duration": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Max Prepaid Duration",
							Validators: []validator.Int64{
								int64validator.AtLeast(-2147483648),
								int64validator.AtMost(2147483647),
							}},
						"max_renewal_duration": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum number of months allowed for a renewal.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_value": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Max Value",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"measured_unit": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Unit of measurement, for example, GB."},
						"min_prepaid_duration": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Min Prepaid Duration",
							Validators: []validator.Int64{
								int64validator.AtLeast(-2147483648),
								int64validator.AtMost(2147483647),
							}},
						"min_renewal_duration": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Minimum number of months allowed for a renewal.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"min_value": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Min Value",
							Validators: []validator.Float64{
								float64validator.AtLeast(-1e+18),
								float64validator.AtMost(1e+18),
							}},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Display name for the measured unit, for example, Floating IP."},
						"offering_uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Offering Uuid"},
						"overage_component": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Overage Component"},
						"prepaid_duration_step": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Step size in months for the initial prepaid duration at order creation. If set, only multiples of this value (starting from min_prepaid_duration) are valid. Defaults to 1 (any value between min and max).",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"renewal_duration_step": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Step size in months for renewal. Only multiples of this value (starting from min_renewal_duration) are valid. Defaults to 1.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"spending_limit_periods": schema.MapAttribute{
							ElementType: types.StringType,
							Computed:    true, MarkdownDescription: "Periods (day, week, month, quarter, year, total) for which customers can set a spending limit on this usage-based component; total counts all the usage since the resource started and never resets. Day and week need the integration to report usage per day. Empty when customers cannot set spending limits."},
						"type": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Unique internal name of the measured unit, for example floating_ip.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9_\-\/:]+$`), ""),
							}},
						"unit_factor": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "The conversion factor from backend units to measured_unit",
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
								int64validator.AtMost(2147483647),
							}},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Components",
			},
			"config_drive_default": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Config Drive Default"},
			"country": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Country code (ISO 3166-1 alpha-2)"},
			"customer": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Customer"},
			"datacite_doi": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Datacite Doi"},
			"default_access_subnets": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"description": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Description"},
						"inet": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Inet"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Default Access Subnets",
			},
			"description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Description"},
			"documentation_url": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Documentation Url"},
			"effective_available_limits": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Effective Available Limits"},
			"endpoints": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"url": schema.StringAttribute{
							Computed: true, MarkdownDescription: "URL of the access endpoint"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Endpoints",
			},
			"files": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"file": schema.StringAttribute{
							Computed: true, MarkdownDescription: "File"},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
					},
				},
				Computed: true, MarkdownDescription: "Files",
			},
			"full_description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Full Description"},
			"getting_started": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Getting Started"},
			"has_compliance_requirements": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Has Compliance Requirements"},
			"helpdesk_url": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Helpdesk Url"},
			"image": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Image"},
			"integration_guide": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Integration Guide"},
			"is_accessible": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Is Accessible"},
			"name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Name"},
			"offering_group": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Group"},
			"offering_group_title": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Group Title"},
			"offering_group_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Offering Group Uuid"},
			"open_for_proposals": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Offering can be requested via a proposal in an active call with an open or upcoming round."},
			"options": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"options": schema.MapAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Options"},
					"order": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Order"},
				},
				Computed: true, MarkdownDescription: "Options",
			},
			"order_count": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Order Count"},
			"organization_groups": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"backend_id": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Backend Id"},
						"customers_count": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Number of customers in this organization group"},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"parent": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Parent"},
						"parent_name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name of the parent organization group"},
						"parent_uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "UUID of the parent organization group"},
						"url": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Url"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Organization Groups",
			},
			"parent_description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Parent Description"},
			"parent_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Parent Name"},
			"parent_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Parent Uuid"},
			"partitions": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"cpu_arch": schema.StringAttribute{
							Computed: true, MarkdownDescription: "CPU architecture of the partition (e.g., x86_64/amd/zen3)"},
						"cpu_bind": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default task binding policy (SLURM cpu_bind)",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"def_cpu_per_gpu": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default CPUs allocated per GPU",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"def_mem_per_cpu": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default memory per CPU in MB",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							}},
						"def_mem_per_gpu": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default memory per GPU in MB",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							}},
						"def_mem_per_node": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default memory per node in MB",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							}},
						"default_time": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default time limit in minutes",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"exclusive_topo": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Exclusive topology access required"},
						"exclusive_user": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Exclusive user access required"},
						"gpu_arch": schema.StringAttribute{
							Computed: true, MarkdownDescription: "GPU architecture of the partition (e.g., nvidia/cc90, amd/gfx90a)"},
						"grace_time": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Preemption grace time in seconds",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_cpus_per_node": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum allocated CPUs per node",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_cpus_per_socket": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum allocated CPUs per socket",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_mem_per_cpu": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum memory per CPU in MB",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							}},
						"max_mem_per_node": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum memory per node in MB",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							}},
						"max_nodes": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum nodes per job",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_time": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum time limit in minutes",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"min_nodes": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Minimum nodes per job",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"partition_name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name of the SLURM partition"},
						"priority_tier": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Priority tier for scheduling and preemption",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(32767),
							}},
						"qos": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Quality of Service (QOS) name"},
						"qos_options": schema.ListNestedAttribute{
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"is_default": schema.BoolAttribute{
										Computed: true, MarkdownDescription: "Default QOS for this partition (seeds SLURM DefaultQOS)."},
									"qos": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Qos"},
									"qos_name": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Qos Name"},
									"uuid": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Uuid"},
								},
							},
							Computed: true, MarkdownDescription: "Qos Options",
						},
						"req_resv": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Require reservation for job allocation"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Partitions",
			},
			"paused_reason": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Paused Reason"},
			"plans": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"archived": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Forbids creation of new resources."},
						"article_code": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Article Code"},
						"backend_id": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Backend Id"},
						"billing_mode": schema.StringAttribute{
							Computed: true, MarkdownDescription: "How the offering's builtin components are billed under this plan. Custom components keep their own accounting type."},
						"components": schema.ListNestedAttribute{
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"amount": schema.Int64Attribute{
										Computed: true, MarkdownDescription: "Amount",
										Validators: []validator.Int64{
											int64validator.AtLeast(0),
											int64validator.AtMost(2147483647),
										}},
									"billing_type": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Billing Type"},
									"discount_aggregation": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Whether the volume discount is computed on a single resource's usage or aggregated across all of the customer's resources of this offering."},
									"discount_description": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Discount Description"},
									"discount_formula": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Volume discount formula evaluated with the billed quantity bound to `usage`; returns a discount percentage (clamped to 0-100). Empty means no discount. Example: '10 if usage >= 100 else 0'."},
									"future_price": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Future Price",
										Validators: []validator.String{
											stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
										}},
									"is_prepaid": schema.BoolAttribute{
										Computed: true, MarkdownDescription: "Is Prepaid"},
									"limit_period": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Limit Period"},
									"measured_unit": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Measured Unit"},
									"name": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Display name for the measured unit, for example, Floating IP."},
									"price": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Price",
										Validators: []validator.String{
											stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
										}},
									"type": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Unique internal name of the measured unit, for example floating_ip."},
								},
							},
							Computed: true, MarkdownDescription: "Components",
						},
						"description": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Description"},
						"future_prices": schema.MapAttribute{
							ElementType: types.StringType,
							Computed:    true, MarkdownDescription: "Future Prices"},
						"init_price": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Init Price"},
						"is_active": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Is Active"},
						"max_amount": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum number of plans that could be active. Plan is disabled when maximum amount is reached.",
							Validators: []validator.Int64{
								int64validator.AtLeast(1),
								int64validator.AtMost(32767),
							}},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"organization_groups": schema.ListNestedAttribute{
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"backend_id": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Backend Id"},
									"customers_count": schema.Int64Attribute{
										Computed: true, MarkdownDescription: "Number of customers in this organization group"},
									"name": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Name"},
									"parent": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Parent"},
									"parent_name": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Name of the parent organization group"},
									"parent_uuid": schema.StringAttribute{
										Computed: true, MarkdownDescription: "UUID of the parent organization group"},
									"url": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Url"},
									"uuid": schema.StringAttribute{
										Computed: true, MarkdownDescription: "Uuid"},
								},
							},
							Computed: true, MarkdownDescription: "Organization Groups",
						},
						"plan_type": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Plan Type"},
						"prices": schema.MapAttribute{
							ElementType: types.StringType,
							Computed:    true, MarkdownDescription: "Prices"},
						"quotas": schema.MapAttribute{
							ElementType: types.Int64Type,
							Computed:    true, MarkdownDescription: "Quotas"},
						"resources_count": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Resources Count"},
						"switch_price": schema.Float64Attribute{
							Computed: true, MarkdownDescription: "Switch Price"},
						"unit": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Unit",
							Validators: []validator.String{
								stringvalidator.OneOf("month", "quarter", "half_month", "day", "hour", "quantity"),
							}},
						"unit_price": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Unit Price",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,12}(?:\.\d{0,10})?$`), ""),
							}},
						"url": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Url"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Plans",
			},
			"plugin_options": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"account_scope": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Where accounts are held: 'offering' keeps one account per offering (the historical behavior); 'provider' shares one account per user across the provider's offerings."},
					"action_on_usage_limit": schema.StringAttribute{
						Computed: true, MarkdownDescription: "If set to 'pause' or 'downscale', resources are automatically paused or downscaled when reported usage in the current period reaches a component's limit_amount, and the restriction is lifted when usage drops below the limit again (e.g. a new billing period or a raised limit)."},
					"api_key_daily_usage": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Declares that the site agent reports each API key's usage per day. Only then are keys offered the day and week periods, and the quarter and year, that a component offers to resources; month, and total where the component offers it, are offered without it, as they need no usage per day. Off unless set; needs enable_api_key_provisioning. Nothing checks the claim: turn it on only if the agent reports per-key daily usage, or those limits are never reached."},
					"api_key_limits": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Lets consumers set spending limits on API keys one by one. On unless set to false; needs enable_api_key_provisioning. Turned off, no new key limit is accepted, and limits keys already hold stay until cleared."},
					"auto_approve_for_roles": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "List of project or organization role names (e.g. 'PROJECT.MANAGER') whose orders skip consumer review for this offering. The creator must hold the role on the target project or its organization. Independent of restricted_to_roles (which governs visibility/ordering) and of the ORDER.APPROVE permission. Provider review and purchase-order requirements still apply. Only staff can change this option."},
					"auto_approve_in_service_provider_projects": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Skip approval of public offering belonging to the same organization under which the request is done"},
					"auto_approve_marketplace_script": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to False, all orders require manual provider approval, including for service provider owners and staff"},
					"auto_approve_remote_orders": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, an order can be processed without approval"},
					"auto_ok_resource_projects": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, newly-created resource projects are immediately transitioned from CREATING to OK on save, bypassing the provider/site-agent reconciliation callback. Use for offerings that have no external backend to reconcile against."},
					"backend_id_display_label": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Label used by UI for showing value of the backend_id"},
					"bill_flavor_gpus": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Bill GPUs by usage. The GPU model and count are read from pci_passthrough:alias in the server's flavor, for example B200_180G:1. Each model needs a usage component whose type is that name (B200_180G). Stopped servers keep their GPUs and stay billed for them, whatever bill_inactive_instances says; offloaded servers do not."},
					"bill_inactive_instances": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Bill the cores, RAM and other compute of instances that are not running (SHUTOFF, SUSPENDED, SHELVED, SHELVED_OFFLOADED) under usage-based billing (default: true). Storage is billed either way."},
					"billing_source": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Source for OpenStack instance compute ComponentUsage: 'quota' (flavor-derived Nova quota, default) or 'placement' (Placement allocations; also bills VGPU/PCI/custom resource classes)."},
					"can_restore_resource": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, resource can be restored."},
					"conceal_billing_data": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, pricing and components tab would be concealed."},
					"conceal_subnet_restricted_resources": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, a resource of this offering that has access subnets is hidden from the consumer API unless the caller's IP is in the resource's allow-list. Staff and support are exempt; resources without any subnet stay visible."},
					"create_orders_on_resource_option_change": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, create orders when options of related resources are changed."},
					"create_orders_on_resource_project_change": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, create orders when resource projects are created, updated or deleted."},
					"default_internal_network_mtu": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "If set, it will be used as a default MTU for the first network in a tenant",
						Validators: []validator.Int64{
							int64validator.AtLeast(68),
							int64validator.AtMost(9000),
						}},
					"default_resource_termination_offset_in_days": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "If set, it will be used as a default resource termination offset in days",
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						}},
					"deployment_mode": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Rancher deployment mode"},
					"disable_autoapprove": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, orders for this offering will always require manual consumer approval, overriding every other consumer-side auto-approve mechanism (auto_approve_in_service_provider_projects, auto_approve_for_roles, project auto-approval rules, and the ORDER.APPROVE permission). Termination orders, staff users and provider approval are not affected"},
					"disable_grace_period": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Deprecated. If set to True, and grace_period_days is unset, this offering's resources ignore the project grace period and are terminated on the project end date. Prefer grace_period_days: 0. Only staff can change this option."},
					"disabled_resource_actions": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "List of disabled marketplace resource actions for this offering."},
					"display_prepaid_limits_as_total": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, the UI shows each prepaid component as the total for the whole subscription (the monthly amount times the months ordered) instead of a monthly amount, and the resource's limit_usage sums its usage over the whole subscription. Ordering and billing do not change."},
					"dns_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If True, Designate DNS zones are intended to be available for tenants from this offering."},
					"emit_display_name": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Emit the user's full name as a GLAuth displayName custom attribute (rendered to LDAP displayName)."},
					"emit_waldur_username": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Emit the Waldur username as a GLAuth waldurUsername custom attribute, alongside the generated POSIX login name."},
					"enable_api_key_provisioning": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Declares that the site agent can govern resource API keys one by one: request, assign, limit, pause, resume and delete them. Without it a resource's keys can only be revealed and rotated. Nothing checks the claim: turn it on only if the agent's backend supports per-key commands (such as the Envoy AI Gateway); on one that does not (such as Ceph S3) every such command errs."},
					"enable_display_of_order_actions_for_service_provider": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Enable display of order actions for service provider"},
					"enable_issues_for_membership_changes": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Enable issues for membership changes"},
					"enable_membership_sync_status": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Enable per-member sync status reporting by the site agent: team views show whether each role grant has propagated to the provider backend, and providers can trigger a resync."},
					"enable_posix_account": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Manage a POSIX/LDAP account (UID, GID, home directory, login shell and GLAuth exposure) for this offering's users. Disable for offerings that only need a username."},
					"enable_provider_consumer_messaging": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, service providers can send messages with attachments to consumers on pending orders, and consumers can respond."},
					"enable_purchase_order_upload": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, users will be able to upload purchase orders."},
					"enable_resource_access_subnets": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, an Access subnets tab is shown on resource detail pages, letting consumers curate the IPs allowed to reach the backend entity. The list is advisory data for external firewalls."},
					"enable_resource_end_date_change_requests": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, users with RESOURCE.REQUEST_END_DATE_CHANGE and without RESOURCE.SET_END_DATE can request an end date change, and holders of RESOURCE.SET_END_DATE approve or reject. Approval writes the date directly; no order is created. Requests are published as events so an external approval system can decide instead. Not applicable to prepaid offerings, which extend through renewal instead."},
					"enable_resource_limit_change_requests": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, users with RESOURCE.REQUEST_LIMITS_CHANGE who cannot change resource limits directly (RESOURCE.SET_LIMITS together with ORDER.CREATE) can request a limit change, and holders of RESOURCE.SET_LIMITS approve or reject. Approval submits an update order for the requested limits."},
					"enable_resource_projects": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Enable sub-project management within resources."},
					"enable_s3_browser": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Lets consumers browse, download from and manage the buckets of an S3 resource in HomePort, through one of its API keys. Mastermind signs the S3 calls itself, so it must reach the resource's s3_endpoint, and staff must list that host in S3_BROWSER_ALLOWED_ENDPOINTS."},
					"enable_scim_entitlements": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Include this offering in outbound SCIM user entitlement sync. Login hosts are read from scim_login_nodes. When unset or false, this offering is not pushed to the remote SCIM service even if SCIM_MEMBERSHIP_SYNC_ENABLED is on."},
					"enforce_qos": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "When enabled, the site agent enforces the offering's QoS selection by granting the chosen QoS on the SLURM association (QosLevel/DefaultQOS). When disabled (default), QoS is informational only — profiles are shown and the selection is recorded on the resource, but the agent does not touch SLURM QoS. The agent config may override this per deployment."},
					"expose_inference_playground": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Show an in-browser inference playground action for resources of this offering (for offerings whose resources expose an OpenAI-compatible endpoint)."},
					"firecrest_api_url": schema.StringAttribute{
						Computed: true, MarkdownDescription: "FirecREST v2 API URL users of this SLURM offering work through (jobs, files, cluster status). Must also be listed in the FIRECREST_ALLOWED_API_URLS setting. Leave empty to run no jobs through Waldur; with a slurm-monitor URL the workspace is then read-only."},
					"firecrest_system_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Name of the cluster in FirecREST's systems list."},
					"flavors_regex": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Regular expression to limit flavors list"},
					"gid_source": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Where each offering user's primary GID comes from: the POSIX ID pool (default), or the user's primary_gid attribute."},
					"grace_period_days": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Days after a project or resource end date before this offering's resources are terminated. Unset inherits the organization and project grace period for the project end date, and keeps a resource's own end date a hard stop. 0 terminates on the raw end date. A value above 0 is that many days past either end date and overrides the organization and project length. Null clears the setting so the offering inherits again. Only staff can change it.",
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						}},
					"heappe_cluster_id": schema.StringAttribute{
						Computed: true, MarkdownDescription: "HEAppE cluster id"},
					"heappe_identifier": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Identifier of the HEAppE instance this offering targets, e.g. 'it4i-heappe-prod'. Lets providers with multiple HEAppE deployments disambiguate which one a given offering uses."},
					"heappe_local_base_path": schema.StringAttribute{
						Computed: true, MarkdownDescription: "HEAppE local base path"},
					"heappe_url": schema.StringAttribute{
						Computed: true, MarkdownDescription: "HEAppE url"},
					"heappe_username": schema.StringAttribute{
						Computed: true, MarkdownDescription: "HEAppE username"},
					"hide_api_keys_tab": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Hide the API keys tab on resources of this offering."},
					"highlight_backend_id_display": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Defines if backend_id should be shown more prominently by the UI"},
					"homedir_prefix": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Prefix of each account's home directory; the username follows."},
					"include_purchase_orders_in_operator_report": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, the weekly operator report lists this offering's orders with a purchase order and attaches the documents. Only staff can change this option."},
					"instance_metrics": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Instance and volume metrics shown to projects; empty shows all of them."},
					"instance_metrics_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Collect custom metrics of the instances in tenants of this offering and show them to their projects."},
					"instance_metrics_poll_interval_minutes": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Minutes between custom metrics polls of each instance in tenants of this offering (default: 360).",
						Validators: []validator.Int64{
							int64validator.AtLeast(5),
							int64validator.AtMost(1440),
						}},
					"is_order_start_date_required": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, orders for new resources must carry a start date. Takes effect only when ENABLE_ORDER_START_DATE is enabled."},
					"is_resource_termination_date_required": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, resource termination date is required"},
					"latest_date_for_resource_termination": schema.StringAttribute{
						Computed: true, MarkdownDescription: "If set, it will be used as a latest date for resource termination. Format: YYYY-MM-DD"},
					"lbaas_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If True, Octavia LBaaS (load balancers) is intended to be available for tenants from this offering."},
					"limit_decrease_policy": schema.StringAttribute{
						Computed: true, MarkdownDescription: "What lowering a prepaid limit outside a renewal does with the value already paid for the rest of the term: 'credit' (the difference is credited for the calendar months left, a partial month as the fraction of its own days, default) or 'stretch_paid_term' (nothing is credited and the end date moves out: the days left x the old limit / the new limit, from the day the new limits apply, at most by the components' maximum renewal duration). Staff only."},
					"login_shell": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Login shell assigned to GLAuth/LDAP accounts."},
					"managed_rancher_load_balancer_data_volume_size_gb": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Data volume size in GB for managed Rancher load balancer"},
					"managed_rancher_load_balancer_data_volume_type_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Data volume type name for managed Rancher load balancer"},
					"managed_rancher_load_balancer_flavor_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Flavor name for managed Rancher load balancer"},
					"managed_rancher_load_balancer_system_volume_size_gb": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "System volume size in GB for managed Rancher load balancer"},
					"managed_rancher_load_balancer_system_volume_type_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "System volume type name for managed Rancher load balancer"},
					"managed_rancher_server_data_volume_size_gb": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Data volume size in GB for managed Rancher server"},
					"managed_rancher_server_data_volume_type_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Data volume type name for managed Rancher server"},
					"managed_rancher_server_flavor_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Flavor name for managed Rancher server instances"},
					"managed_rancher_server_system_volume_size_gb": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "System volume size in GB for managed Rancher server"},
					"managed_rancher_server_system_volume_type_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "System volume type name for managed Rancher server"},
					"managed_rancher_tenant_max_cpu": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Max number of vCPUs for tenants"},
					"managed_rancher_tenant_max_disk": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Max size of disk space for tenants (GB)"},
					"managed_rancher_tenant_max_ram": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Max number of RAM for tenants (GB)"},
					"managed_rancher_worker_system_volume_size_gb": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "System volume size in GB for managed Rancher worker nodes"},
					"managed_rancher_worker_system_volume_type_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "System volume type name for managed Rancher worker nodes"},
					"max_instances": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Default limit for number of instances in OpenStack tenant",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
						}},
					"max_resource_termination_offset_in_days": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Maximum resource termination offset in days",
						Validators: []validator.Int64{
							int64validator.AtLeast(0),
						}},
					"max_security_groups": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Default limit for number of security groups in OpenStack tenant",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
						}},
					"max_volumes": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Default limit for number of volumes in OpenStack tenant",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
						}},
					"maximal_resource_count_per_project": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Maximal number of offering resources allowed per project"},
					"minimal_team_count_for_provisioning": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Minimal team count required for provisioning of resources",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
						}},
					"notify_about_provider_consumer_messages": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, send email notifications when providers or consumers exchange messages on pending orders."},
					"offering_user_auto_deletion": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, offering users will be automatically marked for deletion by the cleanup task when users lose project access. If False (default), deletion must be triggered manually by the service provider."},
					"openstack_offering_uuid_list": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "List of UUID of OpenStack offerings where tenant can be created"},
					"pre_flight_check_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Check the tenant's quotas before an instance is ordered"},
					"project_permanent_directory": schema.StringAttribute{
						Computed: true, MarkdownDescription: "HEAppE project permanent directory"},
					"release_allow_downgrade": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, a resource may also move to an earlier release."},
					"release_minimum_stability": schema.StringAttribute{
						Computed: true, MarkdownDescription: "The least stable release that may be ordered or moved to: stable, rc, beta or alpha. Stable when omitted."},
					"release_upgrade_policy": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Which releases a resource may move to: none; patch, within its major.minor; minor, within its major version; or any. Any when omitted."},
					"releases_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, the offering publishes releases: an order may name one through the offering's release option, and a resource may move to another under the rules below."},
					"renewal_limit_decrease_policy": schema.StringAttribute{
						Computed: true, MarkdownDescription: "What a renewal that only lowers prepaid limits does with the value already paid for the rest of the current term: 'no_credit' (the lower limits apply at once and the extension starts at the current end date, default) or 'stretch_paid_term' (the value is spread over the lower limits, so the paid-up period lasts longer, and the extension starts when it runs out). Neither refunds or credits anything."},
					"require_effective_id_for_highlighted_display": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, highlighted backend ID display is only shown when the resource has an effective_id."},
					"require_purchase_order_upload": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, users will be required to upload purchase orders."},
					"required_team_role_for_provisioning": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Required user role in a project for provisioning of resources"},
					"resource_expiration_reminders": schema.ListAttribute{
						ElementType: types.Int64Type,
						Computed:    true, MarkdownDescription: "Days before a resource's end date on which its users are reminded, by email and on the dashboard. When empty or unset, the email follows RESOURCE_ENDING_EMAIL_REMINDERS, and goes out 7 days and 1 day before the end when that is empty too; the dashboard follows USER_ACTIONS_DEFAULT_EXPIRATION_REMINDERS. Only staff can change it."},
					"resource_expiration_threshold": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Resource expiration threshold in days."},
					"resource_name_pattern": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Python format string for generating resource names. Available variables: {customer_name}, {customer_slug}, {project_name}, {project_slug}, {offering_name}, {offering_slug}, {plan_name}, {counter}, {attributes[KEY]}."},
					"resource_project_role_group_template": schema.StringAttribute{
						Computed: true, MarkdownDescription: "string.Template for resource-project-scope role group names. Adds ${rp_uuid}, ${rp_uuid_short}, ${project_name} to the variables available for resource-scope templates."},
					"resource_project_role_map": schema.MapAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Mapping of Waldur role names (on ResourceProject scope) to emitted role tokens. Same semantics as resource_role_map."},
					"resource_projects_limit_policy": schema.StringAttribute{
						Computed: true, MarkdownDescription: "How parent resource limits are enforced on child resource projects: 'none' (accepted as-is, default), 'per_project' (each resource project limit must be within the parent resource limit), or 'aggregate' (the sum of all resource project limits must be within the parent limit)."},
					"resource_projects_limits_required": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, every limit-billing component declared by the offering must have a value when creating or updating a resource project. Use this for backends that reject projects without resource quotas (e.g. the rancher-keycloak-operator's project-level resourceQuota.limit cap)."},
					"resource_role_group_template": schema.StringAttribute{
						Computed: true, MarkdownDescription: "string.Template for resource-scope role group names. Variables: ${role_name}, ${resource_slug}, ${customer_slug}, ${project_slug}."},
					"resource_role_map": schema.MapAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Mapping of Waldur role names (on Resource scope) to emitted role tokens used in group name rendering. Roles outside the map are skipped. Example: {\"PI\": \"admin\", \"Member\": \"member\"}."},
					"resource_slug_max_length": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Maximum length of auto-generated resource slugs derived from the resource name, overriding the default of 10 characters (up to 40). Ignored when a resource slug template is set.",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
							int64validator.AtMost(40),
						}},
					"resource_slug_template": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Template for resource slugs, overriding the default 10-character slugified name. Available variables: {customer_slug}, {project_slug}, {project_name}, {offering_slug}, {year}, {month}, {counter}, {counter_padded}. Default: slugified resource name (max 10 characters)."},
					"restrict_deletion_with_active_resources": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, offering cannot be deleted while it has non-terminated resources."},
					"restricted_to_roles": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "List of project or organization role names (e.g. 'PROJECT.MANAGER') allowed to view and order this offering. When set, the offering is hidden from the catalog for other users and they cannot create orders for it. Whether their orders skip consumer review still depends on the role having the order-approval permission."},
					"s3_browser_flavor": schema.StringAttribute{
						Computed: true, MarkdownDescription: "The kind of S3 gateway behind the resources, which decides what the bucket browser reads and shows: bucket sizes only on Ceph, and on Garage none of the versioning, ACL, policy, lock, encryption or tag details it does not implement. 'generic' (the default) asks for every detail and hides those the gateway refuses."},
					"scim_login_nodes": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Bare hostnames of login nodes included in outbound SCIM entitlements when enable_scim_entitlements is set. Each entry is a DNS hostname only (for example login.example.org): stored lowercased, with no ssh:// URL, user@host, or host:port. These are not access links and do not appear in the resource access dropdown."},
					"scim_login_port": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "SSH port clients should use for every host in scim_login_nodes. When unset, clients use port 22. Outbound SCIM entitlements carry the hostname only and ignore this value.",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
							int64validator.AtMost(65535),
						}},
					"scratch_project_directory": schema.StringAttribute{
						Computed: true, MarkdownDescription: "HEAppE scratch project directory"},
					"service_provider_can_create_offering_user": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Service provider can create offering user"},
					"show_order_period_totals": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, the UI can show each limit-based component of a resource for the whole order period: the usage summed since the resource was created against the current limit times the months of the order. Ordering, billing and enforcement do not change."},
					"show_ssh_key_loss_warning": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Show a warning about unrecoverable loss of the SSH private key on the OpenStack instance order form."},
					"slurm_maintenance_sync_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "When enabled, the site agent turns published maintenance announcements for this offering into Slurm MAINT reservations (full outage: all nodes; partial outage: the named partitions), so the scheduler holds back jobs that would run into them, and imports maintenance reservations made on the cluster as draft announcements."},
					"slurm_monitor_api_url": schema.StringAttribute{
						Computed: true, MarkdownDescription: "slurm-monitor API URL (ending in /api/v2) with the cluster's per-job samples (GPU, CPU, memory over time). Must also be listed in the SLURM_MONITOR_ALLOWED_API_URLS setting. Leave empty to hide job performance. Without FirecREST, the allocations get a read-only workspace from it: jobs, their performance, job statistics and software."},
					"slurm_monitor_cluster_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Name of the cluster in slurm-monitor (Sonar's cluster name)."},
					"slurm_periodic_policy_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Enable SLURM periodic usage policy configuration. When enabled, allows configuring QoS-based threshold enforcement, carryover logic, and raw usage resets for site-agent managed SLURM offerings."},
					"snapshot_size_limit_gb": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Default limit for snapshot size in GB",
						Validators: []validator.Int64{
							int64validator.AtLeast(1),
						}},
					"software_requests_enabled": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Let signed-in users request installation of software from the offering's Software tab. Off when unset."},
					"storage_mode": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Storage mode for OpenStack offering"},
					"supports_downscaling": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, it will be possible to downscale resources"},
					"supports_pausing": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "If set to True, it will be possible to pause resources"},
					"ticket_description_format": schema.StringAttribute{
						Computed: true, MarkdownDescription: "How a create-order ticket describes the request. 'text' (default) writes a line per option; 'yaml' writes the order, organization, project, resource and every option as one YAML document, with a Kubernetes cluster's sites named and the project's tenants there listed."},
					"uid_source": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Where each offering user's UID comes from: allocated from the POSIX ID pool (default), or taken from the user's uid_number attribute (e.g. an OIDC claim). Pair 'user_attribute' with a GID-only pool to avoid UID collisions."},
					"unique_resource_per_attribute": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Attribute name to enforce uniqueness per value. E.g., 'storage_data_type' ensures only one resource per storage type per project."},
					"usage_poll_interval_minutes": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Interval in minutes between usage polling for this offering (default: 60)",
						Validators: []validator.Int64{
							int64validator.AtLeast(15),
							int64validator.AtMost(1440),
						}},
					"username_anonymized_prefix": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Prefix for anonymized usernames; the name is the prefix followed by the account's POSIX UID."},
					"username_generation_policy": schema.StringAttribute{
						Computed: true, MarkdownDescription: "How the usernames of offering users are generated."},
					"uses_robot_accounts": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "This offering's identity model is per-resource robot accounts rather than automatic offering users. Unset means false. Cannot be combined with service_provider_can_create_offering_user. Does not block creating robot accounts on offerings that use offering users."},
				},
				Computed: true, MarkdownDescription: "Plugin Options",
			},
			"privacy_policy_link": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Privacy Policy Link"},
			"profile_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Profile Name"},
			"profile_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Profile Uuid"},
			"project": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project"},
			"promotion_campaigns": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"description": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Description"},
						"discount": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Discount",
							Validators: []validator.Int64{
								int64validator.AtLeast(-2147483648),
								int64validator.AtMost(2147483647),
							}},
						"discount_type": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Discount Type",
							Validators: []validator.String{
								stringvalidator.OneOf("discount", "special_price"),
							}},
						"end_date": schema.StringAttribute{
							Computed: true, MarkdownDescription: "The last day the campaign is active."},
						"months": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "How many months in a row should the related service (when activated) get special deal (0 for indefinitely until active)",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"service_provider": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Service Provider"},
						"start_date": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Starting from this date, the campaign is active."},
						"stock": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Stock",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Promotion Campaigns",
			},
			"qos_profiles": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"default_time": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Default time limit in minutes",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"description": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Description"},
						"flags": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Comma-separated QOS flags (e.g. DenyOnLimit, OverPartQOS)"},
						"grace_time": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Preemption grace time in seconds",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"grp_tres": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Aggregate TRES the QOS may allocate at once (GrpTRES)",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?(,([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?)*$`), ""),
							}},
						"max_nodes": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum nodes per job",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_time": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Maximum wall time in minutes",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"max_tres_mins_per_job": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Max TRES-minutes per job (MaxTRESMinsPerJob)",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?(,([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?)*$`), ""),
							}},
						"max_tres_per_job": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Max TRES per job (MaxTRESPerJob)",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?(,([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?)*$`), ""),
							}},
						"max_tres_per_node": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Max TRES per node (MaxTRESPerNode)",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?(,([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?)*$`), ""),
							}},
						"max_tres_per_user": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Max TRES per user (MaxTRESPerUser)",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?(,([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?)*$`), ""),
							}},
						"min_nodes": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Minimum nodes per job",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"min_tres_per_job": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Min TRES per job (MinTRESPerJob)",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?(,([A-Za-z][\w/:.@-]*|[1-9]\d*)=\d+[KMGTPkmgtp]?)*$`), ""),
							}},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name of the SLURM QOS.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^\d+$`), ""),
							}},
						"priority": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Scheduling priority",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
								int64validator.AtMost(2147483647),
							}},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Qos Profiles",
			},
			"quotas": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"limit": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Limit"},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"usage": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Usage"},
					},
				},
				Computed: true, MarkdownDescription: "Quotas",
			},
			"resource_options": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"options": schema.MapAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Options"},
					"order": schema.ListAttribute{
						ElementType: types.StringType,
						Computed:    true, MarkdownDescription: "Order"},
				},
				Computed: true, MarkdownDescription: "Resource Options",
			},
			"scope": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope"},
			"scope_error_message": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope Error Message"},
			"scope_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope Name"},
			"scope_resource": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope Resource"},
			"scope_resource_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope Resource Name"},
			"scope_resource_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope Resource Uuid"},
			"scope_state": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope State"},
			"scope_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Scope Uuid"},
			"screenshots": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"description": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Description"},
						"image": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Image"},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"thumbnail": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Thumbnail"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Screenshots",
			},
			"shared": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Accessible to all customers."},
			"slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "URL-friendly identifier. Only editable by staff users.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
				}},
			"software_catalogs": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"catalog": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"description": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Description"},
								"name": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Catalog name (e.g., EESSI, Spack)"},
								"supports_cpu_target_restrictions": schema.BoolAttribute{
									Computed: true, MarkdownDescription: "Supports Cpu Target Restrictions"},
								"uuid": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Uuid"},
								"version": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Catalog version (e.g., 2023.06, 0.21.0)"},
							},
							Computed: true, MarkdownDescription: "Catalog",
						},
						"enabled_cpu_family": schema.ListAttribute{
							ElementType: types.StringType,
							Computed:    true, MarkdownDescription: "List of enabled CPU families: ['x86_64', 'aarch64']"},
						"enabled_cpu_microarchitectures": schema.ListAttribute{
							ElementType: types.StringType,
							Computed:    true, MarkdownDescription: "List of enabled CPU microarchitectures: ['generic', 'zen3']"},
						"package_count": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Package Count"},
						"partition": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"cpu_arch": schema.StringAttribute{
									Computed: true, MarkdownDescription: "CPU architecture of the partition (e.g., x86_64/amd/zen3)"},
								"gpu_arch": schema.StringAttribute{
									Computed: true, MarkdownDescription: "GPU architecture of the partition (e.g., nvidia/cc90, amd/gfx90a)"},
								"partition_name": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Name of the SLURM partition"},
								"priority_tier": schema.Int64Attribute{
									Computed: true, MarkdownDescription: "Priority tier for scheduling and preemption",
									Validators: []validator.Int64{
										int64validator.AtLeast(0),
										int64validator.AtMost(32767),
									}},
								"qos": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Quality of Service (QOS) name"},
								"uuid": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Uuid"},
							},
							Computed: true, MarkdownDescription: "Partition",
						},
						"tracks_installation": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Whether the offering records which versions of this catalog are installed. When disabled, every version counts as available."},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Software Catalogs",
			},
			"state": schema.StringAttribute{
				Computed: true, MarkdownDescription: "State"},
			"supplier_details": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"address": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Address"},
					"city": schema.StringAttribute{
						Computed: true, MarkdownDescription: "City"},
					"contact_details": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Contact Details"},
					"country": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Country"},
					"email": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Email"},
					"house_nr": schema.StringAttribute{
						Computed: true, MarkdownDescription: "House Nr"},
					"name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Name"},
					"phone_number": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Phone Number"},
					"postal": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Postal"},
					"registration_code": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Company registration number"},
					"street": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Street"},
					"vat_code": schema.StringAttribute{
						Computed: true, MarkdownDescription: "VAT number"},
				},
				Computed: true, MarkdownDescription: "The provider organization's contact details (name, address, phone, email, VAT and registration numbers, contact details), with only the fields that are set. The service provider chooses to show them to every signed-in user who can see its offerings; null when it does not, and for anonymous visitors.",
			},
			"tags": schema.SetNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Tags",
			},
			"thumbnail": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Thumbnail"},
			"type": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Type"},
			"url": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Url"},
			"user_has_consent": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "User Has Consent"},
			"user_has_offering_user": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Deprecated, use user_uses_offering."},
			"user_uses_offering": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Whether the current user has an account of the offering, or a project role on a project with a live resource of it: the offerings whose Terms of Service concern the user."},
			"vendor_details": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Vendor Details"},
		},
	}
}

func (d *MarketplaceOfferingDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	d.client = &MarketplaceOfferingClient{}
	if err := d.client.Configure(ctx, req.ProviderData); err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			err.Error(),
		)
		return
	}
}

func (d *MarketplaceOfferingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data MarketplaceOfferingDataSourceModel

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
				"Unable to Read Marketplace Offering",
				"An error occurred while reading the Marketplace Offering by UUID: "+err.Error(),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)

	} else {
		filters := common.BuildQueryFilters(data.Filters)

		if len(filters) == 0 {
			resp.Diagnostics.AddError(
				"Missing Filter Parameters",
				"At least one filter parameter (or 'id') must be provided to lookup marketplace_offering.",
			)
			return
		}

		results, err := d.client.List(ctx, filters)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to List Marketplace Offering",
				"An error occurred while filtering Marketplace Offering: "+err.Error(),
			)
			return
		}

		// Check results
		if len(results) == 0 {
			resp.Diagnostics.AddError(
				"Marketplace Offering Not Found",
				"No Marketplace Offering found with provided filters.",
			)
			return
		}

		if len(results) > 1 {
			resp.Diagnostics.AddError(
				"Multiple Marketplace Offerings Found",
				fmt.Sprintf("Found %d Marketplace Offerings with provided filters. Please use more specific filters or lookup by UUID.", len(results)),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, results[0])...)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

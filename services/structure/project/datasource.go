package project

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &StructureProjectDataSource{}

func NewStructureProjectDataSource() datasource.DataSource {
	return &StructureProjectDataSource{}
}

type StructureProjectDataSource struct {
	client *StructureProjectClient
}

type StructureProjectDataSourceModel struct {
	StructureProjectModel
	Filters *StructureProjectFiltersModel `tfsdk:"filters"`
}

func (d *StructureProjectDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_structure_project"
}

func (d *StructureProjectDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Structure Project data source - lookup by name or UUID",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Structure Project UUID",
			},
			"filters": (&StructureProjectFiltersModel{}).GetSchema(),
			"affiliation": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"abbreviation": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Abbreviation"},
					"address": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Address"},
					"code": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Unique short identifier, e.g. CERN, EMBL."},
					"country": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Country"},
					"description": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Description"},
					"email": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Email"},
					"homepage": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Homepage"},
					"name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Name"},
					"projects_count": schema.Int64Attribute{
						Computed: true, MarkdownDescription: "Number of active projects affiliated with this organization"},
					"url": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Url"},
					"uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Uuid"},
				},
				Computed: true, MarkdownDescription: "Affiliation",
			},
			"affiliation_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Unique short identifier, e.g. CERN, EMBL."},
			"affiliation_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Affiliation Name"},
			"affiliation_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Affiliation Uuid"},
			"awarded_proposal": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"call_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Call Name"},
					"call_uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Call Uuid"},
					"can_read": schema.BoolAttribute{
						Computed: true, MarkdownDescription: "Whether the viewer may open the proposal: its team and the call's overseers do; a collaborator added to the project later sees only where it came from."},
					"proposal_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Proposal Name"},
					"proposal_uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Proposal Uuid"},
					"round_name": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Round Name"},
					"round_uuid": schema.StringAttribute{
						Computed: true, MarkdownDescription: "Round Uuid"},
				},
				Computed: true, MarkdownDescription: "Awarded Proposal",
			},
			"backend_id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Backend Id"},
			"billing_price_estimate": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"current": schema.Float64Attribute{
						Computed: true, MarkdownDescription: "Current"},
					"tax": schema.Float64Attribute{
						Computed: true, MarkdownDescription: "Tax"},
					"tax_current": schema.Float64Attribute{
						Computed: true, MarkdownDescription: "Tax Current"},
					"total": schema.Float64Attribute{
						Computed: true, MarkdownDescription: "Total"},
				},
				Computed: true, MarkdownDescription: "Billing Price Estimate",
			},
			"customer": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Customer"},
			"customer_display_billing_info_in_projects": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Deprecated: use customer_project_billing_visibility. True when some of the project's own users see its costs."},
			"customer_grace_period_days": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Grace period days set at the customer (organization) level. Used as default when project-level is not set."},
			"customer_membership_review_enabled": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "The organization's setting, followed while the project's own is empty."},
			"customer_project_billing_visibility": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Who among a project's own users sees its costs and credit. Organization roles are not affected."},
			"customer_slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Customer Slug"},
			"description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project description (HTML content will be sanitized)"},
			"effective_end_date": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Effective end date including grace period. After this date, project resources will be terminated."},
			"end_date": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project end date. Setting this field requires DELETE_PROJECT permission."},
			"end_date_requested_by": schema.StringAttribute{
				Computed: true, MarkdownDescription: "End Date Requested By"},
			"end_date_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Timestamp of the last end_date change."},
			"grace_period_days": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Number of extra days after project end date before resources are terminated. Overrides customer-level setting.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					int64validator.AtMost(2147483647),
				}},
			"has_metrics": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Has Metrics"},
			"image": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Image"},
			"is_in_grace_period": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "True if the project is past its end date but still within the grace period."},
			"is_industry": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Is Industry"},
			"is_removed": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Is Removed"},
			"kind": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Kind"},
			"marketplace_resource_count": schema.MapAttribute{
				ElementType: types.Int64Type,
				Computed:    true, MarkdownDescription: "Marketplace Resource Count"},
			"max_service_accounts": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Maximum number of service accounts allowed",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					int64validator.AtMost(32767),
				}},
			"membership_review_enabled": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Review project members every quarter. Empty follows the organization."},
			"name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Name"},
			"oecd_fos_2007_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Oecd Fos 2007 Code"},
			"oecd_fos_2007_label": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Human-readable label for the OECD FOS 2007 classification code"},
			"project_credit": schema.Float64Attribute{
				Computed: true, MarkdownDescription: "Project Credit"},
			"project_metadata": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"likert_high_label": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Likert High Label"},
						"likert_low_label": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Likert Low Label"},
						"likert_scale_length": schema.Int64Attribute{
							Computed: true, MarkdownDescription: "Likert Scale Length"},
						"max_value": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Max Value",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,16}(?:\.\d{0,4})?$`), ""),
							}},
						"min_value": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Min Value",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,16}(?:\.\d{0,4})?$`), ""),
							}},
						"question": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Question description."},
						"question_type": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Question Type"},
						"question_uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Question Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Answers to the customer's project-metadata checklist (read-only): the latest answer per question.",
			},
			"resources_count": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Number of active resources in this project"},
			"science_domain_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Domain code (e.g. '1'). Auto-derived if left blank."},
			"science_domain_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Science Domain Name"},
			"science_domain_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Science Domain Uuid"},
			"science_sub_domain": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Science Sub Domain"},
			"science_sub_domain_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Sub-domain code (e.g. '1.1'). Auto-derived from domain code if left blank."},
			"science_sub_domain_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Science Sub Domain Name"},
			"slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "URL-friendly identifier. Editable by staff; on create also by holders of PROJECT.SET_SLUG on the organization, otherwise ignored.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
				}},
			"staff_notes": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Internal notes visible only to staff and support users (HTML content will be sanitized)"},
			"start_date": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Project start date. Cannot be edited after the start date has arrived."},
			"team": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"role_name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Role Name"},
						"role_uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Role Uuid"},
						"user_email": schema.StringAttribute{
							Computed: true, MarkdownDescription: "User Email"},
						"user_full_name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "User Full Name"},
						"user_username": schema.StringAttribute{
							Computed: true, MarkdownDescription: "User Username"},
						"user_uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "User Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Active roles on the project, one entry per user and role. Null when the current user may not list the project's team. Loaded only when requested with field=team.",
			},
			"termination_metadata": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Metadata about project termination (read-only)"},
			"type": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Type"},
			"type_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Type Name"},
			"type_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Type Uuid"},
			"url": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Url"},
			"user_affiliations": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "User Affiliations"},
			"user_assurance_levels": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Required assurance URIs (REFEDS). User must have all of these."},
			"user_email_patterns": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "User Email Patterns"},
			"user_identity_sources": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "User Identity Sources"},
			"user_nationalities": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Allowed nationality codes (ISO 3166-1 alpha-2). User must have one."},
			"user_organization_types": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true, MarkdownDescription: "Allowed organization type URNs (SCHAC). User must match one."},
		},
	}
}

func (d *StructureProjectDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	d.client = &StructureProjectClient{}
	if err := d.client.Configure(ctx, req.ProviderData); err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			err.Error(),
		)
		return
	}
}

func (d *StructureProjectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data StructureProjectDataSourceModel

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
				"Unable to Read Structure Project",
				"An error occurred while reading the Structure Project by UUID: "+err.Error(),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)

	} else {
		filters := common.BuildQueryFilters(data.Filters)

		if len(filters) == 0 {
			resp.Diagnostics.AddError(
				"Missing Filter Parameters",
				"At least one filter parameter (or 'id') must be provided to lookup structure_project.",
			)
			return
		}

		results, err := d.client.List(ctx, filters)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to List Structure Project",
				"An error occurred while filtering Structure Project: "+err.Error(),
			)
			return
		}

		// Check results
		if len(results) == 0 {
			resp.Diagnostics.AddError(
				"Structure Project Not Found",
				"No Structure Project found with provided filters.",
			)
			return
		}

		if len(results) > 1 {
			resp.Diagnostics.AddError(
				"Multiple Structure Projects Found",
				fmt.Sprintf("Found %d Structure Projects with provided filters. Please use more specific filters or lookup by UUID.", len(results)),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, results[0])...)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

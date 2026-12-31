package customer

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
var _ datasource.DataSource = &StructureCustomerDataSource{}

func NewStructureCustomerDataSource() datasource.DataSource {
	return &StructureCustomerDataSource{}
}

type StructureCustomerDataSource struct {
	client *StructureCustomerClient
}

type StructureCustomerDataSourceModel struct {
	StructureCustomerModel
	Filters *StructureCustomerFiltersModel `tfsdk:"filters"`
}

func (d *StructureCustomerDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_structure_customer"
}

func (d *StructureCustomerDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Structure Customer data source - lookup by name or UUID",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Structure Customer UUID",
			},
			"filters": (&StructureCustomerFiltersModel{}).GetSchema(),
			"abbreviation": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Abbreviation"},
			"access_subnets": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Enter a comma separated list of IPv4 or IPv6 CIDR addresses from where connection to self-service is allowed."},
			"accounting_start_date": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true, MarkdownDescription: "Accounting Start Date"},
			"address": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Address"},
			"agreement_number": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Agreement Number"},
			"allow_project_invitations_before_start": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "When enabled, project invitations are sent and can be accepted before the project's start date. Turning this on sends invitations that are already waiting. Turning it off does not withdraw invitations already sent. Resource orders still wait for the start date. An invitation sent early stays valid until the invitation lifetime has passed after the start date."},
			"apartment_nr": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Apartment Nr"},
			"archived": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Archived"},
			"backend_id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Organization identifier in another application."},
			"bank_account": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Bank Account"},
			"bank_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Bank Name"},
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
			"blocked": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Blocked"},
			"call_managing_organization_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Call Managing Organization Uuid"},
			"city": schema.StringAttribute{
				Computed: true, MarkdownDescription: "City"},
			"contact_details": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Contact Details"},
			"country": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Country code (ISO 3166-1 alpha-2)"},
			"country_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Human-readable country name"},
			"customer_credit": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Customer Credit"},
			"customer_unallocated_credit": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Customer Unallocated Credit"},
			"default_affiliations": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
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
				},
				Computed: true, MarkdownDescription: "Affiliations offered to project creators of this organization.",
			},
			"default_tax_percent": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Default Tax Percent",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,3}(?:\.\d{0,2})?$`), ""),
				}},
			"description": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Description"},
			"display_billing_info_in_projects": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Deprecated: use project_billing_visibility. True when some of a project's own users see its costs. Writing false hides them from everyone in the project; writing true shows them to everyone unless they are already shown to managers."},
			"display_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Display name of the organization (includes native name if available)"},
			"domain": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Domain"},
			"email": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Email"},
			"grace_period_days": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Number of extra days after project end date before resources are terminated",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					int64validator.AtMost(2147483647),
				}},
			"has_active_helpdesk": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Has Active Helpdesk"},
			"has_affiliate_links": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Has Affiliate Links"},
			"homepage": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Homepage"},
			"house_nr": schema.StringAttribute{
				Computed: true, MarkdownDescription: "House Nr"},
			"household": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Household"},
			"image": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Image"},
			"invoice_emails": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Comma-separated list of email addresses that receive invoice notifications instead of the organization owners"},
			"is_private_person": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Organization represents a private person rather than a legal entity. Used for EU VAT calculation."},
			"is_service_provider": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Is Service Provider"},
			"is_service_provider_manager_only": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "True when the requesting user's only link to this organization is a role on its service provider. Such a row carries only identity fields."},
			"latitude": schema.Float64Attribute{
				Computed: true, MarkdownDescription: "Latitude"},
			"longitude": schema.Float64Attribute{
				Computed: true, MarkdownDescription: "Longitude"},
			"max_service_accounts": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Maximum number of service accounts allowed",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					int64validator.AtMost(32767),
				}},
			"membership_review_emails": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Email reviewers when a membership review is due and when it is overdue."},
			"membership_review_enabled": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Every quarter, the people who may remove members of a project confirm who still belongs to it. A project's own setting wins."},
			"membership_review_popup": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Show a due membership review as a pop-up when a reviewer opens the project, once per session."},
			"name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Name"},
			"native_name": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Native Name"},
			"notification_emails": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Comma-separated list of notification email addresses"},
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
				Computed: true, MarkdownDescription: "Organization groups this customer belongs to",
			},
			"parish": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Parish"},
			"payment_profiles": schema.ListNestedAttribute{
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"attributes": schema.SingleNestedAttribute{
							Attributes: map[string]schema.Attribute{
								"agreement_number": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Agreement Number"},
								"contract_sum": schema.StringAttribute{
									Computed: true, MarkdownDescription: "Contract Sum"},
								"end_date": schema.StringAttribute{
									Computed: true, MarkdownDescription: "End Date"},
							},
							Computed: true, MarkdownDescription: "Attributes",
						},
						"is_active": schema.BoolAttribute{
							Computed: true, MarkdownDescription: "Is Active"},
						"name": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Name"},
						"organization": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Organization"},
						"organization_uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Organization Uuid"},
						"payment_type": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Payment Type",
							Validators: []validator.String{
								stringvalidator.OneOf("fixed_price", "invoices", "payment_gw_monthly"),
							}},
						"payment_type_display": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Payment Type Display"},
						"url": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Url"},
						"uuid": schema.StringAttribute{
							Computed: true, MarkdownDescription: "Uuid"},
					},
				},
				Computed: true, MarkdownDescription: "Payment Profiles",
			},
			"phone_number": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Phone Number"},
			"postal": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Postal"},
			"project_billing_visibility": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Who among a project's own users sees its costs and credit. Organization roles are not affected."},
			"project_metadata_checklist": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Checklist to be used for project metadata validation in this organization"},
			"project_slug_template": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Template for project slugs. Supports: {customer_slug}, {project_name}, {year}, {month}, {counter}, {counter_padded}. Default: slugified project name"},
			"projects_count": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Number of projects in this organization"},
			"registration_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Registration Code"},
			"service_provider": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Service Provider"},
			"service_provider_uuid": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Service Provider Uuid"},
			"slug": schema.StringAttribute{
				Computed: true, MarkdownDescription: "URL-friendly identifier. Only editable by staff users.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^[-a-zA-Z0-9_]+$`), ""),
				}},
			"sponsor_number": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "External ID of the sponsor covering the costs",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					int64validator.AtMost(2147483647),
				}},
			"street": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Street"},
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
			"users_count": schema.Int64Attribute{
				Computed: true, MarkdownDescription: "Number of users with access to this organization"},
			"vat_code": schema.StringAttribute{
				Computed: true, MarkdownDescription: "VAT number"},
			"vat_code_verified": schema.BoolAttribute{
				Computed: true, MarkdownDescription: "Whether the EU VIES service confirmed the current VAT number."},
			"vat_percent": schema.StringAttribute{
				Computed: true, MarkdownDescription: "VAT percent calculated from EU VAT rules, when VAT taxation is on.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^-?\d{0,2}(?:\.\d{0,2})?$`), ""),
				}},
			"vat_rule": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Which EU VAT rule picked vat_percent, or why it cannot be calculated."},
			"state": schema.StringAttribute{
				Computed: true, MarkdownDescription: "State"},
		},
	}
}

func (d *StructureCustomerDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	d.client = &StructureCustomerClient{}
	if err := d.client.Configure(ctx, req.ProviderData); err != nil {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			err.Error(),
		)
		return
	}
}

func (d *StructureCustomerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data StructureCustomerDataSourceModel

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
				"Unable to Read Structure Customer",
				"An error occurred while reading the Structure Customer by UUID: "+err.Error(),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, *apiResp)...)

	} else {
		filters := common.BuildQueryFilters(data.Filters)

		if len(filters) == 0 {
			resp.Diagnostics.AddError(
				"Missing Filter Parameters",
				"At least one filter parameter (or 'id') must be provided to lookup structure_customer.",
			)
			return
		}

		results, err := d.client.List(ctx, filters)
		if err != nil {
			resp.Diagnostics.AddError(
				"Unable to List Structure Customer",
				"An error occurred while filtering Structure Customer: "+err.Error(),
			)
			return
		}

		// Check results
		if len(results) == 0 {
			resp.Diagnostics.AddError(
				"Structure Customer Not Found",
				"No Structure Customer found with provided filters.",
			)
			return
		}

		if len(results) > 1 {
			resp.Diagnostics.AddError(
				"Multiple Structure Customers Found",
				fmt.Sprintf("Found %d Structure Customers with provided filters. Please use more specific filters or lookup by UUID.", len(results)),
			)
			return
		}

		resp.Diagnostics.Append(data.CopyFrom(ctx, results[0])...)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

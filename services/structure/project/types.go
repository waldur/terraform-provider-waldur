package project

import (
	"github.com/waldur/terraform-provider-waldur/internal/sdk/common"
)

type StructureProjectCreateRequest struct {
	AffiliationUuid *string `json:"affiliation_uuid,omitempty" tfsdk:"affiliation_uuid"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	Customer *string `json:"customer" tfsdk:"customer"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`

	GracePeriodDays *int64 `json:"grace_period_days,omitempty" tfsdk:"grace_period_days"`

	Image *string `json:"image,omitempty" tfsdk:"image"`

	IsIndustry *bool `json:"is_industry,omitempty" tfsdk:"is_industry"`

	Kind *string `json:"kind,omitempty" tfsdk:"kind"`

	MembershipReviewEnabled *bool `json:"membership_review_enabled,omitempty" tfsdk:"membership_review_enabled"`

	Name *string `json:"name" tfsdk:"name"`

	OecdFos2007Code *string `json:"oecd_fos_2007_code,omitempty" tfsdk:"oecd_fos_2007_code"`

	ScienceSubDomain *string `json:"science_sub_domain,omitempty" tfsdk:"science_sub_domain"`

	Slug *string `json:"slug,omitempty" tfsdk:"slug"`

	StaffNotes *string `json:"staff_notes,omitempty" tfsdk:"staff_notes"`

	StartDate *string `json:"start_date,omitempty" tfsdk:"start_date"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	UserAffiliations *[]string `json:"user_affiliations,omitempty" tfsdk:"user_affiliations"`

	UserAssuranceLevels *[]string `json:"user_assurance_levels,omitempty" tfsdk:"user_assurance_levels"`

	UserEmailPatterns *[]string `json:"user_email_patterns,omitempty" tfsdk:"user_email_patterns"`

	UserIdentitySources *[]string `json:"user_identity_sources,omitempty" tfsdk:"user_identity_sources"`

	UserNationalities *[]string `json:"user_nationalities,omitempty" tfsdk:"user_nationalities"`

	UserOrganizationTypes *[]string `json:"user_organization_types,omitempty" tfsdk:"user_organization_types"`
}

type StructureProjectUpdateRequest struct {
	AffiliationUuid *string `json:"affiliation_uuid,omitempty" tfsdk:"affiliation_uuid"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`

	GracePeriodDays *int64 `json:"grace_period_days,omitempty" tfsdk:"grace_period_days"`

	Image *string `json:"image,omitempty" tfsdk:"image"`

	IsIndustry *bool `json:"is_industry,omitempty" tfsdk:"is_industry"`

	Kind *string `json:"kind,omitempty" tfsdk:"kind"`

	MembershipReviewEnabled *bool `json:"membership_review_enabled,omitempty" tfsdk:"membership_review_enabled"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	OecdFos2007Code *string `json:"oecd_fos_2007_code,omitempty" tfsdk:"oecd_fos_2007_code"`

	ScienceSubDomain *string `json:"science_sub_domain,omitempty" tfsdk:"science_sub_domain"`

	Slug *string `json:"slug,omitempty" tfsdk:"slug"`

	StaffNotes *string `json:"staff_notes,omitempty" tfsdk:"staff_notes"`

	StartDate *string `json:"start_date,omitempty" tfsdk:"start_date"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	UserAffiliations *[]string `json:"user_affiliations,omitempty" tfsdk:"user_affiliations"`

	UserAssuranceLevels *[]string `json:"user_assurance_levels,omitempty" tfsdk:"user_assurance_levels"`

	UserEmailPatterns *[]string `json:"user_email_patterns,omitempty" tfsdk:"user_email_patterns"`

	UserIdentitySources *[]string `json:"user_identity_sources,omitempty" tfsdk:"user_identity_sources"`

	UserNationalities *[]string `json:"user_nationalities,omitempty" tfsdk:"user_nationalities"`

	UserOrganizationTypes *[]string `json:"user_organization_types,omitempty" tfsdk:"user_organization_types"`
}

type StructureProjectResponse struct {
	UUID *string `json:"uuid"`

	Affiliation *StructureProjectAffiliationResponse `json:"affiliation,omitempty" tfsdk:"affiliation"`

	AffiliationCode *string `json:"affiliation_code,omitempty" tfsdk:"affiliation_code"`

	AffiliationName *string `json:"affiliation_name,omitempty" tfsdk:"affiliation_name"`

	AffiliationUuid *string `json:"affiliation_uuid,omitempty" tfsdk:"affiliation_uuid"`

	AwardedProposal *StructureProjectAwardedProposalResponse `json:"awarded_proposal,omitempty" tfsdk:"awarded_proposal"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	BillingPriceEstimate *StructureProjectBillingPriceEstimateResponse `json:"billing_price_estimate,omitempty" tfsdk:"billing_price_estimate"`

	Customer *string `json:"customer" tfsdk:"customer"`

	CustomerDisplayBillingInfoInProjects *bool `json:"customer_display_billing_info_in_projects,omitempty" tfsdk:"customer_display_billing_info_in_projects"`

	CustomerGracePeriodDays *int64 `json:"customer_grace_period_days,omitempty" tfsdk:"customer_grace_period_days"`

	CustomerMembershipReviewEnabled *bool `json:"customer_membership_review_enabled,omitempty" tfsdk:"customer_membership_review_enabled"`

	CustomerProjectBillingVisibility *string `json:"customer_project_billing_visibility,omitempty" tfsdk:"customer_project_billing_visibility"`

	CustomerSlug *string `json:"customer_slug,omitempty" tfsdk:"customer_slug"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	EffectiveEndDate *string `json:"effective_end_date,omitempty" tfsdk:"effective_end_date"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`

	EndDateRequestedBy *string `json:"end_date_requested_by,omitempty" tfsdk:"end_date_requested_by"`

	EndDateUpdatedAt *string `json:"end_date_updated_at,omitempty" tfsdk:"end_date_updated_at"`

	GracePeriodDays *int64 `json:"grace_period_days,omitempty" tfsdk:"grace_period_days"`

	HasMetrics *bool `json:"has_metrics,omitempty" tfsdk:"has_metrics"`

	Image *string `json:"image,omitempty" tfsdk:"image"`

	IsInGracePeriod *bool `json:"is_in_grace_period,omitempty" tfsdk:"is_in_grace_period"`

	IsIndustry *bool `json:"is_industry,omitempty" tfsdk:"is_industry"`

	IsRemoved *bool `json:"is_removed,omitempty" tfsdk:"is_removed"`

	Kind *string `json:"kind,omitempty" tfsdk:"kind"`

	MarketplaceResourceCount map[string]int64 `json:"marketplace_resource_count,omitempty" tfsdk:"marketplace_resource_count"`

	MaxServiceAccounts *int64 `json:"max_service_accounts,omitempty" tfsdk:"max_service_accounts"`

	MembershipReviewEnabled *bool `json:"membership_review_enabled,omitempty" tfsdk:"membership_review_enabled"`

	Name *string `json:"name" tfsdk:"name"`

	OecdFos2007Code *string `json:"oecd_fos_2007_code,omitempty" tfsdk:"oecd_fos_2007_code"`

	OecdFos2007Label *string `json:"oecd_fos_2007_label,omitempty" tfsdk:"oecd_fos_2007_label"`

	ProjectCredit common.FlexibleNumber `json:"project_credit,omitempty" tfsdk:"project_credit"`

	ProjectMetadata *[]common.ProjectMetadataAnswer `json:"project_metadata,omitempty" tfsdk:"project_metadata"`

	ResourcesCount *int64 `json:"resources_count,omitempty" tfsdk:"resources_count"`

	ScienceDomainCode *string `json:"science_domain_code,omitempty" tfsdk:"science_domain_code"`

	ScienceDomainName *string `json:"science_domain_name,omitempty" tfsdk:"science_domain_name"`

	ScienceDomainUuid *string `json:"science_domain_uuid,omitempty" tfsdk:"science_domain_uuid"`

	ScienceSubDomain *string `json:"science_sub_domain,omitempty" tfsdk:"science_sub_domain"`

	ScienceSubDomainCode *string `json:"science_sub_domain_code,omitempty" tfsdk:"science_sub_domain_code"`

	ScienceSubDomainName *string `json:"science_sub_domain_name,omitempty" tfsdk:"science_sub_domain_name"`

	Slug *string `json:"slug,omitempty" tfsdk:"slug"`

	StaffNotes *string `json:"staff_notes,omitempty" tfsdk:"staff_notes"`

	StartDate *string `json:"start_date,omitempty" tfsdk:"start_date"`

	Team *[]common.ProjectTeamMember `json:"team,omitempty" tfsdk:"team"`

	TerminationMetadata common.JSONStringMap `json:"termination_metadata,omitempty" tfsdk:"termination_metadata"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	TypeName *string `json:"type_name,omitempty" tfsdk:"type_name"`

	TypeUuid *string `json:"type_uuid,omitempty" tfsdk:"type_uuid"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	UserAffiliations *[]string `json:"user_affiliations,omitempty" tfsdk:"user_affiliations"`

	UserAssuranceLevels *[]string `json:"user_assurance_levels,omitempty" tfsdk:"user_assurance_levels"`

	UserEmailPatterns *[]string `json:"user_email_patterns,omitempty" tfsdk:"user_email_patterns"`

	UserIdentitySources *[]string `json:"user_identity_sources,omitempty" tfsdk:"user_identity_sources"`

	UserNationalities *[]string `json:"user_nationalities,omitempty" tfsdk:"user_nationalities"`

	UserOrganizationTypes *[]string `json:"user_organization_types,omitempty" tfsdk:"user_organization_types"`
}

type StructureProjectAffiliationResponse struct {
	Abbreviation *string `json:"abbreviation,omitempty" tfsdk:"abbreviation"`

	Address *string `json:"address,omitempty" tfsdk:"address"`

	Code *string `json:"code,omitempty" tfsdk:"code"`

	Country *string `json:"country,omitempty" tfsdk:"country"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Email *string `json:"email,omitempty" tfsdk:"email"`

	Homepage *string `json:"homepage,omitempty" tfsdk:"homepage"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	ProjectsCount *int64 `json:"projects_count,omitempty" tfsdk:"projects_count"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type StructureProjectAwardedProposalResponse struct {
	CallName *string `json:"call_name,omitempty" tfsdk:"call_name"`

	CallUuid *string `json:"call_uuid,omitempty" tfsdk:"call_uuid"`

	CanRead *bool `json:"can_read,omitempty" tfsdk:"can_read"`

	ProposalName *string `json:"proposal_name,omitempty" tfsdk:"proposal_name"`

	ProposalUuid *string `json:"proposal_uuid,omitempty" tfsdk:"proposal_uuid"`

	RoundName *string `json:"round_name,omitempty" tfsdk:"round_name"`

	RoundUuid *string `json:"round_uuid,omitempty" tfsdk:"round_uuid"`
}

type StructureProjectBillingPriceEstimateResponse struct {
	Current common.FlexibleNumber `json:"current,omitempty" tfsdk:"current"`

	Tax common.FlexibleNumber `json:"tax,omitempty" tfsdk:"tax"`

	TaxCurrent common.FlexibleNumber `json:"tax_current,omitempty" tfsdk:"tax_current"`

	Total common.FlexibleNumber `json:"total,omitempty" tfsdk:"total"`
}

type StructureProjectMarketplaceResourceCountResponse struct {
}

type StructureProjectProjectMetadataResponse struct {
	LikertHighLabel *string `json:"likert_high_label,omitempty" tfsdk:"likert_high_label"`

	LikertLowLabel *string `json:"likert_low_label,omitempty" tfsdk:"likert_low_label"`

	LikertScaleLength *int64 `json:"likert_scale_length,omitempty" tfsdk:"likert_scale_length"`

	MaxValue *string `json:"max_value,omitempty" tfsdk:"max_value"`

	MinValue *string `json:"min_value,omitempty" tfsdk:"min_value"`

	Question *string `json:"question,omitempty" tfsdk:"question"`

	QuestionType *string `json:"question_type,omitempty" tfsdk:"question_type"`

	QuestionUuid *string `json:"question_uuid,omitempty" tfsdk:"question_uuid"`
}

type StructureProjectTeamResponse struct {
	RoleName *string `json:"role_name,omitempty" tfsdk:"role_name"`

	RoleUuid *string `json:"role_uuid,omitempty" tfsdk:"role_uuid"`

	UserEmail *string `json:"user_email,omitempty" tfsdk:"user_email"`

	UserFullName *string `json:"user_full_name,omitempty" tfsdk:"user_full_name"`

	UserUsername *string `json:"user_username,omitempty" tfsdk:"user_username"`

	UserUuid *string `json:"user_uuid,omitempty" tfsdk:"user_uuid"`
}

type StructureProjectTerminationMetadataResponse struct {
}

func (r *StructureProjectResponse) GetState() string {
	return "OK"
}

func (r *StructureProjectResponse) GetErrorMessage() string {
	return ""
}

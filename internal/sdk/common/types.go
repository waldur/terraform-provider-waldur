package common

import (
	"os"
	"time"
)

var (
	DefaultCreateTimeout  = 15 * time.Minute
	DefaultUpdateTimeout  = 15 * time.Minute
	DefaultDeleteTimeout  = 15 * time.Minute
	DefaultActionTimeout  = 15 * time.Minute
	DefaultPollDelay      = 10 * time.Second
	DefaultPollMinTimeout = 5 * time.Second
)

func init() {
	if delay := os.Getenv("WALDUR_POLL_DELAY"); delay != "" {
		if d, err := time.ParseDuration(delay); err == nil {
			DefaultPollDelay = d
		}
	}
	if timeout := os.Getenv("WALDUR_POLL_MIN_TIMEOUT"); timeout != "" {
		if t, err := time.ParseDuration(timeout); err == nil {
			DefaultPollMinTimeout = t
		}
	}
}

type AccountSetting struct {
	Inherited *AccountSettingInherited `json:"inherited,omitempty" tfsdk:"inherited"`

	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}
type AccountSettingInherited struct {
	Source *string `json:"source,omitempty" tfsdk:"source"`

	Value *string `json:"value,omitempty" tfsdk:"value"`
}

type AffiliatedOrganization struct {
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

type BasePublicPlan struct {
	Archived *bool `json:"archived,omitempty" tfsdk:"archived"`

	ArticleCode *string `json:"article_code,omitempty" tfsdk:"article_code"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	BillingMode *string `json:"billing_mode,omitempty" tfsdk:"billing_mode"`

	Components *[]NestedPlanComponent `json:"components,omitempty" tfsdk:"components"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	FuturePrices map[string]string `json:"future_prices,omitempty" tfsdk:"future_prices"`

	InitPrice FlexibleNumber `json:"init_price,omitempty" tfsdk:"init_price"`

	IsActive *bool `json:"is_active,omitempty" tfsdk:"is_active"`

	MaxAmount *int64 `json:"max_amount,omitempty" tfsdk:"max_amount"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	OrganizationGroups *[]OrganizationGroup `json:"organization_groups,omitempty" tfsdk:"organization_groups"`

	PlanType *string `json:"plan_type,omitempty" tfsdk:"plan_type"`

	Prices map[string]string `json:"prices,omitempty" tfsdk:"prices"`

	Quotas map[string]int64 `json:"quotas,omitempty" tfsdk:"quotas"`

	ResourcesCount *int64 `json:"resources_count,omitempty" tfsdk:"resources_count"`

	SwitchPrice FlexibleNumber `json:"switch_price,omitempty" tfsdk:"switch_price"`

	Unit *string `json:"unit,omitempty" tfsdk:"unit"`

	UnitPrice *string `json:"unit_price,omitempty" tfsdk:"unit_price"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}
type BasePublicPlanFuturePrices struct {
}
type BasePublicPlanPrices struct {
}
type BasePublicPlanQuotas struct {
}

type DeliveryProblem struct {
	Problem *string `json:"problem,omitempty" tfsdk:"problem"`

	Reason *string `json:"reason,omitempty" tfsdk:"reason"`
}

type NestedCampaign struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	Discount *int64 `json:"discount,omitempty" tfsdk:"discount"`

	DiscountType *string `json:"discount_type,omitempty" tfsdk:"discount_type"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`

	Months *int64 `json:"months,omitempty" tfsdk:"months"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	ServiceProvider *string `json:"service_provider,omitempty" tfsdk:"service_provider"`

	StartDate *string `json:"start_date,omitempty" tfsdk:"start_date"`

	Stock *int64 `json:"stock,omitempty" tfsdk:"stock"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedEndpoint struct {
	Name *string `json:"name,omitempty" tfsdk:"name"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedOfferingAccessSubnet struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	Inet *string `json:"inet,omitempty" tfsdk:"inet"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedOfferingFile struct {
	File *string `json:"file,omitempty" tfsdk:"file"`

	Name *string `json:"name,omitempty" tfsdk:"name"`
}

type NestedPartition struct {
	CpuArch *string `json:"cpu_arch,omitempty" tfsdk:"cpu_arch"`

	CpuBind *int64 `json:"cpu_bind,omitempty" tfsdk:"cpu_bind"`

	DefCpuPerGpu *int64 `json:"def_cpu_per_gpu,omitempty" tfsdk:"def_cpu_per_gpu"`

	DefMemPerCpu *int64 `json:"def_mem_per_cpu,omitempty" tfsdk:"def_mem_per_cpu"`

	DefMemPerGpu *int64 `json:"def_mem_per_gpu,omitempty" tfsdk:"def_mem_per_gpu"`

	DefMemPerNode *int64 `json:"def_mem_per_node,omitempty" tfsdk:"def_mem_per_node"`

	DefaultTime *int64 `json:"default_time,omitempty" tfsdk:"default_time"`

	ExclusiveTopo *bool `json:"exclusive_topo,omitempty" tfsdk:"exclusive_topo"`

	ExclusiveUser *bool `json:"exclusive_user,omitempty" tfsdk:"exclusive_user"`

	GpuArch *string `json:"gpu_arch,omitempty" tfsdk:"gpu_arch"`

	GraceTime *int64 `json:"grace_time,omitempty" tfsdk:"grace_time"`

	MaxCpusPerNode *int64 `json:"max_cpus_per_node,omitempty" tfsdk:"max_cpus_per_node"`

	MaxCpusPerSocket *int64 `json:"max_cpus_per_socket,omitempty" tfsdk:"max_cpus_per_socket"`

	MaxMemPerCpu *int64 `json:"max_mem_per_cpu,omitempty" tfsdk:"max_mem_per_cpu"`

	MaxMemPerNode *int64 `json:"max_mem_per_node,omitempty" tfsdk:"max_mem_per_node"`

	MaxNodes *int64 `json:"max_nodes,omitempty" tfsdk:"max_nodes"`

	MaxTime *int64 `json:"max_time,omitempty" tfsdk:"max_time"`

	MinNodes *int64 `json:"min_nodes,omitempty" tfsdk:"min_nodes"`

	PartitionName *string `json:"partition_name,omitempty" tfsdk:"partition_name"`

	PriorityTier *int64 `json:"priority_tier,omitempty" tfsdk:"priority_tier"`

	Qos *string `json:"qos,omitempty" tfsdk:"qos"`

	QosOptions *[]NestedPartitionQoS `json:"qos_options,omitempty" tfsdk:"qos_options"`

	ReqResv *bool `json:"req_resv,omitempty" tfsdk:"req_resv"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedPartitionQoS struct {
	IsDefault *bool `json:"is_default,omitempty" tfsdk:"is_default"`

	Qos *string `json:"qos,omitempty" tfsdk:"qos"`

	QosName *string `json:"qos_name,omitempty" tfsdk:"qos_name"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedPlanComponent struct {
	Amount *int64 `json:"amount,omitempty" tfsdk:"amount"`

	BillingType *string `json:"billing_type,omitempty" tfsdk:"billing_type"`

	DiscountAggregation *string `json:"discount_aggregation,omitempty" tfsdk:"discount_aggregation"`

	DiscountDescription *string `json:"discount_description,omitempty" tfsdk:"discount_description"`

	DiscountFormula *string `json:"discount_formula,omitempty" tfsdk:"discount_formula"`

	FuturePrice *string `json:"future_price,omitempty" tfsdk:"future_price"`

	IsPrepaid *bool `json:"is_prepaid,omitempty" tfsdk:"is_prepaid"`

	LimitPeriod *string `json:"limit_period,omitempty" tfsdk:"limit_period"`

	MeasuredUnit *string `json:"measured_unit,omitempty" tfsdk:"measured_unit"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Price *string `json:"price,omitempty" tfsdk:"price"`

	Type *string `json:"type,omitempty" tfsdk:"type"`
}

type NestedQoS struct {
	DefaultTime *int64 `json:"default_time,omitempty" tfsdk:"default_time"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Flags *string `json:"flags,omitempty" tfsdk:"flags"`

	GraceTime *int64 `json:"grace_time,omitempty" tfsdk:"grace_time"`

	GrpTres *string `json:"grp_tres,omitempty" tfsdk:"grp_tres"`

	MaxNodes *int64 `json:"max_nodes,omitempty" tfsdk:"max_nodes"`

	MaxTime *int64 `json:"max_time,omitempty" tfsdk:"max_time"`

	MaxTresMinsPerJob *string `json:"max_tres_mins_per_job,omitempty" tfsdk:"max_tres_mins_per_job"`

	MaxTresPerJob *string `json:"max_tres_per_job,omitempty" tfsdk:"max_tres_per_job"`

	MaxTresPerNode *string `json:"max_tres_per_node,omitempty" tfsdk:"max_tres_per_node"`

	MaxTresPerUser *string `json:"max_tres_per_user,omitempty" tfsdk:"max_tres_per_user"`

	MinNodes *int64 `json:"min_nodes,omitempty" tfsdk:"min_nodes"`

	MinTresPerJob *string `json:"min_tres_per_job,omitempty" tfsdk:"min_tres_per_job"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Priority *int64 `json:"priority,omitempty" tfsdk:"priority"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedScreenshot struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	Image *string `json:"image,omitempty" tfsdk:"image"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Thumbnail *string `json:"thumbnail,omitempty" tfsdk:"thumbnail"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedSecurityGroupRule struct {
	Cidr *string `json:"cidr,omitempty" tfsdk:"cidr"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Direction *string `json:"direction,omitempty" tfsdk:"direction"`

	Ethertype *string `json:"ethertype,omitempty" tfsdk:"ethertype"`

	FromPort *int64 `json:"from_port,omitempty" tfsdk:"from_port"`

	Id *int64 `json:"id,omitempty" tfsdk:"id"`

	Protocol *string `json:"protocol,omitempty" tfsdk:"protocol"`

	RemoteGroupName *string `json:"remote_group_name,omitempty" tfsdk:"remote_group_name"`

	RemoteGroupUuid *string `json:"remote_group_uuid,omitempty" tfsdk:"remote_group_uuid"`

	ToPort *int64 `json:"to_port,omitempty" tfsdk:"to_port"`
}

type NestedSoftwareCatalog struct {
	Catalog *NestedSoftwareCatalogCatalog `json:"catalog,omitempty" tfsdk:"catalog"`

	EnabledCpuFamily *[]string `json:"enabled_cpu_family,omitempty" tfsdk:"enabled_cpu_family"`

	EnabledCpuMicroarchitectures *[]string `json:"enabled_cpu_microarchitectures,omitempty" tfsdk:"enabled_cpu_microarchitectures"`

	PackageCount *int64 `json:"package_count,omitempty" tfsdk:"package_count"`

	Partition *NestedSoftwareCatalogPartition `json:"partition,omitempty" tfsdk:"partition"`

	TracksInstallation *bool `json:"tracks_installation,omitempty" tfsdk:"tracks_installation"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}
type NestedSoftwareCatalogCatalog struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	SupportsCpuTargetRestrictions *bool `json:"supports_cpu_target_restrictions,omitempty" tfsdk:"supports_cpu_target_restrictions"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`

	Version *string `json:"version,omitempty" tfsdk:"version"`
}
type NestedSoftwareCatalogPartition struct {
	CpuArch *string `json:"cpu_arch,omitempty" tfsdk:"cpu_arch"`

	GpuArch *string `json:"gpu_arch,omitempty" tfsdk:"gpu_arch"`

	PartitionName *string `json:"partition_name,omitempty" tfsdk:"partition_name"`

	PriorityTier *int64 `json:"priority_tier,omitempty" tfsdk:"priority_tier"`

	Qos *string `json:"qos,omitempty" tfsdk:"qos"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NestedTag struct {
	Name *string `json:"name,omitempty" tfsdk:"name"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type NetworkRBACPolicy struct {
	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	Direction *string `json:"direction,omitempty" tfsdk:"direction"`

	Network *string `json:"network,omitempty" tfsdk:"network"`

	NetworkName *string `json:"network_name,omitempty" tfsdk:"network_name"`

	PolicyType *string `json:"policy_type,omitempty" tfsdk:"policy_type"`

	SourceTenantName *string `json:"source_tenant_name,omitempty" tfsdk:"source_tenant_name"`

	SourceTenantUuid *string `json:"source_tenant_uuid,omitempty" tfsdk:"source_tenant_uuid"`

	TargetLabel *string `json:"target_label,omitempty" tfsdk:"target_label"`

	TargetTenant *string `json:"target_tenant,omitempty" tfsdk:"target_tenant"`

	TargetTenantName *string `json:"target_tenant_name,omitempty" tfsdk:"target_tenant_name"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OfferingComponent struct {
	ArticleCode *string `json:"article_code,omitempty" tfsdk:"article_code"`

	BillingType *string `json:"billing_type,omitempty" tfsdk:"billing_type"`

	DefaultLimit FlexibleNumber `json:"default_limit,omitempty" tfsdk:"default_limit"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Factor *int64 `json:"factor,omitempty" tfsdk:"factor"`

	IsBoolean *bool `json:"is_boolean,omitempty" tfsdk:"is_boolean"`

	IsBuiltin *bool `json:"is_builtin,omitempty" tfsdk:"is_builtin"`

	IsPrepaid *bool `json:"is_prepaid,omitempty" tfsdk:"is_prepaid"`

	LimitAmount FlexibleNumber `json:"limit_amount,omitempty" tfsdk:"limit_amount"`

	LimitDecimalPlaces *int64 `json:"limit_decimal_places,omitempty" tfsdk:"limit_decimal_places"`

	LimitIncreaseOnly *bool `json:"limit_increase_only,omitempty" tfsdk:"limit_increase_only"`

	LimitPeriod *string `json:"limit_period,omitempty" tfsdk:"limit_period"`

	MaxAvailableLimit FlexibleNumber `json:"max_available_limit,omitempty" tfsdk:"max_available_limit"`

	MaxPrepaidDuration *int64 `json:"max_prepaid_duration,omitempty" tfsdk:"max_prepaid_duration"`

	MaxRenewalDuration *int64 `json:"max_renewal_duration,omitempty" tfsdk:"max_renewal_duration"`

	MaxValue FlexibleNumber `json:"max_value,omitempty" tfsdk:"max_value"`

	MeasuredUnit *string `json:"measured_unit,omitempty" tfsdk:"measured_unit"`

	MinPrepaidDuration *int64 `json:"min_prepaid_duration,omitempty" tfsdk:"min_prepaid_duration"`

	MinRenewalDuration *int64 `json:"min_renewal_duration,omitempty" tfsdk:"min_renewal_duration"`

	MinValue FlexibleNumber `json:"min_value,omitempty" tfsdk:"min_value"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	OfferingUuid *string `json:"offering_uuid,omitempty" tfsdk:"offering_uuid"`

	OverageComponent *string `json:"overage_component,omitempty" tfsdk:"overage_component"`

	PrepaidDurationStep *int64 `json:"prepaid_duration_step,omitempty" tfsdk:"prepaid_duration_step"`

	RenewalDurationStep *int64 `json:"renewal_duration_step,omitempty" tfsdk:"renewal_duration_step"`

	SpendingLimitPeriods map[string]interface{} `json:"spending_limit_periods,omitempty" tfsdk:"spending_limit_periods"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	UnitFactor *int64 `json:"unit_factor,omitempty" tfsdk:"unit_factor"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}
type OfferingComponentSpendingLimitPeriods struct {
}

type OpenStackAllowedAddressPair struct {
	IpAddress *string `json:"ip_address,omitempty" tfsdk:"ip_address"`

	MacAddress *string `json:"mac_address,omitempty" tfsdk:"mac_address"`
}

type OpenStackCreateFloatingIPRequest struct {
	Address *string `json:"address,omitempty" tfsdk:"address"`

	ExternalNetwork *string `json:"external_network,omitempty" tfsdk:"external_network"`

	IpAddress *string `json:"ip_address,omitempty" tfsdk:"ip_address"`

	PortFixedIps *[]OpenStackFixedIp `json:"port_fixed_ips,omitempty" tfsdk:"port_fixed_ips"`

	PortMacAddress *string `json:"port_mac_address,omitempty" tfsdk:"port_mac_address"`

	Subnet *string `json:"subnet" tfsdk:"subnet"`

	SubnetCidr *string `json:"subnet_cidr,omitempty" tfsdk:"subnet_cidr"`

	SubnetDescription *string `json:"subnet_description,omitempty" tfsdk:"subnet_description"`

	SubnetName *string `json:"subnet_name,omitempty" tfsdk:"subnet_name"`

	SubnetUuid *string `json:"subnet_uuid,omitempty" tfsdk:"subnet_uuid"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackCreateInstancePortRequest struct {
	AllowedAddressPairs *[]OpenStackAllowedAddressPair `json:"allowed_address_pairs,omitempty" tfsdk:"allowed_address_pairs"`

	DeviceId *string `json:"device_id,omitempty" tfsdk:"device_id"`

	DeviceOwner *string `json:"device_owner,omitempty" tfsdk:"device_owner"`

	FixedIps *[]OpenStackFixedIpRequest `json:"fixed_ips,omitempty" tfsdk:"fixed_ips"`

	MacAddress *string `json:"mac_address,omitempty" tfsdk:"mac_address"`

	Port *string `json:"port,omitempty" tfsdk:"port"`

	PortSecurityEnabled *bool `json:"port_security_enabled,omitempty" tfsdk:"port_security_enabled"`

	SecurityGroups *[]OpenStackSecurityGroup `json:"security_groups,omitempty" tfsdk:"security_groups"`

	Subnet *string `json:"subnet,omitempty" tfsdk:"subnet"`

	SubnetCidr *string `json:"subnet_cidr,omitempty" tfsdk:"subnet_cidr"`

	SubnetDescription *string `json:"subnet_description,omitempty" tfsdk:"subnet_description"`

	SubnetName *string `json:"subnet_name,omitempty" tfsdk:"subnet_name"`

	SubnetUuid *string `json:"subnet_uuid,omitempty" tfsdk:"subnet_uuid"`

	Url *string `json:"url,omitempty" tfsdk:"url"`
}

type OpenStackDataVolumeRequest struct {
	Size *int64 `json:"size" tfsdk:"size"`

	VolumeType *string `json:"volume_type,omitempty" tfsdk:"volume_type"`
}

type OpenStackFixedIp struct {
	IpAddress *string `json:"ip_address,omitempty" tfsdk:"ip_address"`

	SubnetId *string `json:"subnet_id,omitempty" tfsdk:"subnet_id"`
}

type OpenStackFixedIpRequest struct {
	IpAddress *string `json:"ip_address" tfsdk:"ip_address"`

	SubnetId *string `json:"subnet_id" tfsdk:"subnet_id"`
}

type OpenStackNestedInstance struct {
	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackNestedSubNet struct {
	AllocationPools *[]OpenStackSubNetAllocationPool `json:"allocation_pools,omitempty" tfsdk:"allocation_pools"`

	Cidr *string `json:"cidr,omitempty" tfsdk:"cidr"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	EnableDhcp *bool `json:"enable_dhcp,omitempty" tfsdk:"enable_dhcp"`

	GatewayIp *string `json:"gateway_ip,omitempty" tfsdk:"gateway_ip"`

	IpVersion *int64 `json:"ip_version,omitempty" tfsdk:"ip_version"`

	Ipv6AddressMode *string `json:"ipv6_address_mode,omitempty" tfsdk:"ipv6_address_mode"`

	Ipv6RaMode *string `json:"ipv6_ra_mode,omitempty" tfsdk:"ipv6_ra_mode"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	PortSecurityEnabled *bool `json:"port_security_enabled,omitempty" tfsdk:"port_security_enabled"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackNestedVolume struct {
	Bootable *bool `json:"bootable,omitempty" tfsdk:"bootable"`

	Device *string `json:"device,omitempty" tfsdk:"device"`

	ImageName *string `json:"image_name,omitempty" tfsdk:"image_name"`

	MarketplaceResourceUuid *string `json:"marketplace_resource_uuid,omitempty" tfsdk:"marketplace_resource_uuid"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	ResourceType *string `json:"resource_type,omitempty" tfsdk:"resource_type"`

	Size *int64 `json:"size,omitempty" tfsdk:"size"`

	State *string `json:"state,omitempty" tfsdk:"state"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	TypeName *string `json:"type_name,omitempty" tfsdk:"type_name"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackPortFloatingIp struct {
	Address *string `json:"address,omitempty" tfsdk:"address"`

	ExternalAddress *string `json:"external_address,omitempty" tfsdk:"external_address"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackPortNestedSecurityGroupRequest struct {
	Name *string `json:"name,omitempty" tfsdk:"name"`

	Url *string `json:"url" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackSecurityGroup struct {
	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	Customer *string `json:"customer,omitempty" tfsdk:"customer"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	ErrorMessage *string `json:"error_message,omitempty" tfsdk:"error_message"`

	InstanceCount *int64 `json:"instance_count,omitempty" tfsdk:"instance_count"`

	MarketplaceOfferingType *string `json:"marketplace_offering_type,omitempty" tfsdk:"marketplace_offering_type"`

	MarketplaceResourceUuid *string `json:"marketplace_resource_uuid,omitempty" tfsdk:"marketplace_resource_uuid"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Project *string `json:"project,omitempty" tfsdk:"project"`

	ResourceType *string `json:"resource_type,omitempty" tfsdk:"resource_type"`

	Rules *[]OpenStackSecurityGroupRuleCreate `json:"rules,omitempty" tfsdk:"rules"`

	State *string `json:"state,omitempty" tfsdk:"state"`

	Tenant *string `json:"tenant,omitempty" tfsdk:"tenant"`

	TenantName *string `json:"tenant_name,omitempty" tfsdk:"tenant_name"`

	TenantUuid *string `json:"tenant_uuid,omitempty" tfsdk:"tenant_uuid"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type OpenStackSecurityGroupHyperlinkRequest struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Rules *[]NestedSecurityGroupRule `json:"rules,omitempty" tfsdk:"rules"`

	State *string `json:"state,omitempty" tfsdk:"state"`

	Url *string `json:"url" tfsdk:"url"`
}

type OpenStackSecurityGroupRuleCreate struct {
	Cidr *string `json:"cidr,omitempty" tfsdk:"cidr"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Direction *string `json:"direction,omitempty" tfsdk:"direction"`

	Ethertype *string `json:"ethertype,omitempty" tfsdk:"ethertype"`

	FromPort *int64 `json:"from_port,omitempty" tfsdk:"from_port"`

	Id *int64 `json:"id,omitempty" tfsdk:"id"`

	Protocol *string `json:"protocol,omitempty" tfsdk:"protocol"`

	RemoteGroup *string `json:"remote_group,omitempty" tfsdk:"remote_group"`

	RemoteGroupName *string `json:"remote_group_name,omitempty" tfsdk:"remote_group_name"`

	RemoteGroupUuid *string `json:"remote_group_uuid,omitempty" tfsdk:"remote_group_uuid"`

	ToPort *int64 `json:"to_port,omitempty" tfsdk:"to_port"`
}

type OpenStackSecurityGroupRuleCreateRequest struct {
	Cidr *string `json:"cidr,omitempty" tfsdk:"cidr"`

	Description *string `json:"description,omitempty" tfsdk:"description"`

	Direction *string `json:"direction,omitempty" tfsdk:"direction"`

	Ethertype *string `json:"ethertype,omitempty" tfsdk:"ethertype"`

	FromPort *int64 `json:"from_port,omitempty" tfsdk:"from_port"`

	Id *int64 `json:"id,omitempty" tfsdk:"id"`

	Protocol *string `json:"protocol,omitempty" tfsdk:"protocol"`

	RemoteGroup *string `json:"remote_group,omitempty" tfsdk:"remote_group"`

	RemoteGroupName *string `json:"remote_group_name,omitempty" tfsdk:"remote_group_name"`

	RemoteGroupUuid *string `json:"remote_group_uuid,omitempty" tfsdk:"remote_group_uuid"`

	ToPort *int64 `json:"to_port,omitempty" tfsdk:"to_port"`
}

type OpenStackStaticRouteRequest struct {
	Destination *string `json:"destination" tfsdk:"destination"`

	Nexthop *string `json:"nexthop" tfsdk:"nexthop"`
}

type OpenStackSubNetAllocationPool struct {
	End *string `json:"end,omitempty" tfsdk:"end"`

	Start *string `json:"start,omitempty" tfsdk:"start"`
}

type OpenStackSubNetAllocationPoolRequest struct {
	End *string `json:"end" tfsdk:"end"`

	Start *string `json:"start" tfsdk:"start"`
}

type OpenStackTenantSecurityGroupRequest struct {
	Description *string `json:"description,omitempty" tfsdk:"description"`

	Name *string `json:"name" tfsdk:"name"`

	Rules *[]OpenStackSecurityGroupRuleCreateRequest `json:"rules,omitempty" tfsdk:"rules"`
}

type OrderDetails struct {
	ActivationPrice FlexibleNumber `json:"activation_price,omitempty" tfsdk:"activation_price"`

	Attachment *string `json:"attachment,omitempty" tfsdk:"attachment"`

	Attributes map[string]interface{} `json:"attributes,omitempty" tfsdk:"attributes"`

	AutoApproved *bool `json:"auto_approved,omitempty" tfsdk:"auto_approved"`

	AutoApprovedByRuleScope *string `json:"auto_approved_by_rule_scope,omitempty" tfsdk:"auto_approved_by_rule_scope"`

	AutoApprovedByRuleUuid *string `json:"auto_approved_by_rule_uuid,omitempty" tfsdk:"auto_approved_by_rule_uuid"`

	AutoApprovedCostLimitSnapshot *string `json:"auto_approved_cost_limit_snapshot,omitempty" tfsdk:"auto_approved_cost_limit_snapshot"`

	Award *OrderDetailsAward `json:"award,omitempty" tfsdk:"award"`

	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	CanTerminate *bool `json:"can_terminate,omitempty" tfsdk:"can_terminate"`

	CategoryIcon *string `json:"category_icon,omitempty" tfsdk:"category_icon"`

	CategoryUuid *string `json:"category_uuid,omitempty" tfsdk:"category_uuid"`

	CompletedAt *string `json:"completed_at,omitempty" tfsdk:"completed_at"`

	ConsumerMessage *string `json:"consumer_message,omitempty" tfsdk:"consumer_message"`

	ConsumerMessageAttachment *string `json:"consumer_message_attachment,omitempty" tfsdk:"consumer_message_attachment"`

	ConsumerMessageUpdatedAt *string `json:"consumer_message_updated_at,omitempty" tfsdk:"consumer_message_updated_at"`

	ConsumerRejectionComment *string `json:"consumer_rejection_comment,omitempty" tfsdk:"consumer_rejection_comment"`

	ConsumerReviewedAt *string `json:"consumer_reviewed_at,omitempty" tfsdk:"consumer_reviewed_at"`

	ConsumerReviewedBy *string `json:"consumer_reviewed_by,omitempty" tfsdk:"consumer_reviewed_by"`

	ConsumerReviewedByFullName *string `json:"consumer_reviewed_by_full_name,omitempty" tfsdk:"consumer_reviewed_by_full_name"`

	ConsumerReviewedByUsername *string `json:"consumer_reviewed_by_username,omitempty" tfsdk:"consumer_reviewed_by_username"`

	Cost *string `json:"cost,omitempty" tfsdk:"cost"`

	CreatedByCivilNumber *string `json:"created_by_civil_number,omitempty" tfsdk:"created_by_civil_number"`

	CreatedByEmail *string `json:"created_by_email,omitempty" tfsdk:"created_by_email"`

	CreatedByFullName *string `json:"created_by_full_name,omitempty" tfsdk:"created_by_full_name"`

	CreatedByOrganization *string `json:"created_by_organization,omitempty" tfsdk:"created_by_organization"`

	CreatedByOrganizationAddress *string `json:"created_by_organization_address,omitempty" tfsdk:"created_by_organization_address"`

	CreatedByOrganizationCountry *string `json:"created_by_organization_country,omitempty" tfsdk:"created_by_organization_country"`

	CreatedByOrganizationRegistryCode *string `json:"created_by_organization_registry_code,omitempty" tfsdk:"created_by_organization_registry_code"`

	CreatedByOrganizationVatCode *string `json:"created_by_organization_vat_code,omitempty" tfsdk:"created_by_organization_vat_code"`

	CreatedByUsername *string `json:"created_by_username,omitempty" tfsdk:"created_by_username"`

	CustomerSlug *string `json:"customer_slug,omitempty" tfsdk:"customer_slug"`

	ErrorMessage *string `json:"error_message,omitempty" tfsdk:"error_message"`

	ErrorUpdatedAt *string `json:"error_updated_at,omitempty" tfsdk:"error_updated_at"`

	FixedPrice FlexibleNumber `json:"fixed_price,omitempty" tfsdk:"fixed_price"`

	Issue *OrderDetailsIssue `json:"issue,omitempty" tfsdk:"issue"`

	Limits map[string]float64 `json:"limits,omitempty" tfsdk:"limits"`

	MarketplaceResourceUuid *string `json:"marketplace_resource_uuid,omitempty" tfsdk:"marketplace_resource_uuid"`

	NewCostEstimate *string `json:"new_cost_estimate,omitempty" tfsdk:"new_cost_estimate"`

	NewPlanBillingMode *string `json:"new_plan_billing_mode,omitempty" tfsdk:"new_plan_billing_mode"`

	NewPlanName *string `json:"new_plan_name,omitempty" tfsdk:"new_plan_name"`

	NewPlanUuid *string `json:"new_plan_uuid,omitempty" tfsdk:"new_plan_uuid"`

	Offering *string `json:"offering,omitempty" tfsdk:"offering"`

	OfferingBillable *bool `json:"offering_billable,omitempty" tfsdk:"offering_billable"`

	OfferingDescription *string `json:"offering_description,omitempty" tfsdk:"offering_description"`

	OfferingImage *string `json:"offering_image,omitempty" tfsdk:"offering_image"`

	OfferingPluginOptions map[string]interface{} `json:"offering_plugin_options,omitempty" tfsdk:"offering_plugin_options"`

	OfferingShared *bool `json:"offering_shared,omitempty" tfsdk:"offering_shared"`

	OfferingThumbnail *string `json:"offering_thumbnail,omitempty" tfsdk:"offering_thumbnail"`

	OfferingType *string `json:"offering_type,omitempty" tfsdk:"offering_type"`

	OfferingUuid *string `json:"offering_uuid,omitempty" tfsdk:"offering_uuid"`

	OldCostEstimate FlexibleNumber `json:"old_cost_estimate,omitempty" tfsdk:"old_cost_estimate"`

	OldPlanBillingMode *string `json:"old_plan_billing_mode,omitempty" tfsdk:"old_plan_billing_mode"`

	OldPlanName *string `json:"old_plan_name,omitempty" tfsdk:"old_plan_name"`

	OldPlanUuid *string `json:"old_plan_uuid,omitempty" tfsdk:"old_plan_uuid"`

	OptionSecrets map[string]interface{} `json:"option_secrets,omitempty" tfsdk:"option_secrets"`

	OrderSubtype *string `json:"order_subtype,omitempty" tfsdk:"order_subtype"`

	Output *string `json:"output,omitempty" tfsdk:"output"`

	OutputUpdatedAt *string `json:"output_updated_at,omitempty" tfsdk:"output_updated_at"`

	Plan *string `json:"plan,omitempty" tfsdk:"plan"`

	PlanDescription *string `json:"plan_description,omitempty" tfsdk:"plan_description"`

	PlanName *string `json:"plan_name,omitempty" tfsdk:"plan_name"`

	PlanUnit *string `json:"plan_unit,omitempty" tfsdk:"plan_unit"`

	PlanUuid *string `json:"plan_uuid,omitempty" tfsdk:"plan_uuid"`

	ProjectDescription *string `json:"project_description,omitempty" tfsdk:"project_description"`

	ProjectSlug *string `json:"project_slug,omitempty" tfsdk:"project_slug"`

	ProviderDescription *string `json:"provider_description,omitempty" tfsdk:"provider_description"`

	ProviderMessage *string `json:"provider_message,omitempty" tfsdk:"provider_message"`

	ProviderMessageAttachment *string `json:"provider_message_attachment,omitempty" tfsdk:"provider_message_attachment"`

	ProviderMessageUpdatedAt *string `json:"provider_message_updated_at,omitempty" tfsdk:"provider_message_updated_at"`

	ProviderMessageUrl *string `json:"provider_message_url,omitempty" tfsdk:"provider_message_url"`

	ProviderName *string `json:"provider_name,omitempty" tfsdk:"provider_name"`

	ProviderRejectionComment *string `json:"provider_rejection_comment,omitempty" tfsdk:"provider_rejection_comment"`

	ProviderReviewedAt *string `json:"provider_reviewed_at,omitempty" tfsdk:"provider_reviewed_at"`

	ProviderReviewedBy *string `json:"provider_reviewed_by,omitempty" tfsdk:"provider_reviewed_by"`

	ProviderReviewedByFullName *string `json:"provider_reviewed_by_full_name,omitempty" tfsdk:"provider_reviewed_by_full_name"`

	ProviderReviewedByUsername *string `json:"provider_reviewed_by_username,omitempty" tfsdk:"provider_reviewed_by_username"`

	ProviderSlug *string `json:"provider_slug,omitempty" tfsdk:"provider_slug"`

	ProviderUuid *string `json:"provider_uuid,omitempty" tfsdk:"provider_uuid"`

	RequestComment *string `json:"request_comment,omitempty" tfsdk:"request_comment"`

	ResourceEndDate *string `json:"resource_end_date,omitempty" tfsdk:"resource_end_date"`

	ResourceName *string `json:"resource_name,omitempty" tfsdk:"resource_name"`

	ResourceType *string `json:"resource_type,omitempty" tfsdk:"resource_type"`

	ResourceUuid *string `json:"resource_uuid,omitempty" tfsdk:"resource_uuid"`

	Slug *string `json:"slug,omitempty" tfsdk:"slug"`

	StartDate *string `json:"start_date,omitempty" tfsdk:"start_date"`

	State *string `json:"state,omitempty" tfsdk:"state"`

	TerminationComment *string `json:"termination_comment,omitempty" tfsdk:"termination_comment"`

	Type *string `json:"type,omitempty" tfsdk:"type"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}
type OrderDetailsAttributes struct {
}
type OrderDetailsAward struct {
	AwardedLimits map[string]interface{} `json:"awarded_limits,omitempty" tfsdk:"awarded_limits"`

	CallName *string `json:"call_name,omitempty" tfsdk:"call_name"`

	CallUuid *string `json:"call_uuid,omitempty" tfsdk:"call_uuid"`

	CanRead *bool `json:"can_read,omitempty" tfsdk:"can_read"`

	ProposalName *string `json:"proposal_name,omitempty" tfsdk:"proposal_name"`

	ProposalUuid *string `json:"proposal_uuid,omitempty" tfsdk:"proposal_uuid"`

	RequestedLimits map[string]interface{} `json:"requested_limits,omitempty" tfsdk:"requested_limits"`

	RequestedOfferingUuid *string `json:"requested_offering_uuid,omitempty" tfsdk:"requested_offering_uuid"`

	RoundName *string `json:"round_name,omitempty" tfsdk:"round_name"`
}
type OrderDetailsAwardAwardedLimits struct {
}
type OrderDetailsAwardRequestedLimits struct {
}
type OrderDetailsIssue struct {
	Key *string `json:"key,omitempty" tfsdk:"key"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}
type OrderDetailsLimits struct {
}
type OrderDetailsOfferingPluginOptions struct {
}
type OrderDetailsOptionSecrets struct {
}

type OrganizationGroup struct {
	BackendId *string `json:"backend_id,omitempty" tfsdk:"backend_id"`

	CustomersCount *int64 `json:"customers_count,omitempty" tfsdk:"customers_count"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Parent *string `json:"parent,omitempty" tfsdk:"parent"`

	ParentName *string `json:"parent_name,omitempty" tfsdk:"parent_name"`

	ParentUuid *string `json:"parent_uuid,omitempty" tfsdk:"parent_uuid"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type PaymentProfile struct {
	Attributes *PaymentProfileAttributes `json:"attributes,omitempty" tfsdk:"attributes"`

	IsActive *bool `json:"is_active,omitempty" tfsdk:"is_active"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Organization *string `json:"organization,omitempty" tfsdk:"organization"`

	OrganizationUuid *string `json:"organization_uuid,omitempty" tfsdk:"organization_uuid"`

	PaymentType *string `json:"payment_type,omitempty" tfsdk:"payment_type"`

	PaymentTypeDisplay *string `json:"payment_type_display,omitempty" tfsdk:"payment_type_display"`

	Url *string `json:"url,omitempty" tfsdk:"url"`

	Uuid *string `json:"uuid,omitempty" tfsdk:"uuid"`
}

type PaymentProfileAttributes struct {
	AgreementNumber *string `json:"agreement_number,omitempty" tfsdk:"agreement_number"`

	ContractSum *string `json:"contract_sum,omitempty" tfsdk:"contract_sum"`

	EndDate *string `json:"end_date,omitempty" tfsdk:"end_date"`
}

type ProjectMetadataAnswer struct {
	LikertHighLabel *string `json:"likert_high_label,omitempty" tfsdk:"likert_high_label"`

	LikertLowLabel *string `json:"likert_low_label,omitempty" tfsdk:"likert_low_label"`

	LikertScaleLength *int64 `json:"likert_scale_length,omitempty" tfsdk:"likert_scale_length"`

	MaxValue *string `json:"max_value,omitempty" tfsdk:"max_value"`

	MinValue *string `json:"min_value,omitempty" tfsdk:"min_value"`

	Question *string `json:"question,omitempty" tfsdk:"question"`

	QuestionType *string `json:"question_type,omitempty" tfsdk:"question_type"`

	QuestionUuid *string `json:"question_uuid,omitempty" tfsdk:"question_uuid"`
}

type ProjectTeamMember struct {
	RoleName *string `json:"role_name,omitempty" tfsdk:"role_name"`

	RoleUuid *string `json:"role_uuid,omitempty" tfsdk:"role_uuid"`

	UserEmail *string `json:"user_email,omitempty" tfsdk:"user_email"`

	UserFullName *string `json:"user_full_name,omitempty" tfsdk:"user_full_name"`

	UserUsername *string `json:"user_username,omitempty" tfsdk:"user_username"`

	UserUuid *string `json:"user_uuid,omitempty" tfsdk:"user_uuid"`
}

type Quota struct {
	Limit *int64 `json:"limit,omitempty" tfsdk:"limit"`

	Name *string `json:"name,omitempty" tfsdk:"name"`

	Usage *int64 `json:"usage,omitempty" tfsdk:"usage"`
}

type ReportSection struct {
	Body *string `json:"body,omitempty" tfsdk:"body"`

	Header *string `json:"header,omitempty" tfsdk:"header"`
}

type SpendingLimitStatus struct {
	ComponentType *string `json:"component_type,omitempty" tfsdk:"component_type"`

	LastReportedAt *string `json:"last_reported_at,omitempty" tfsdk:"last_reported_at"`

	Limit FlexibleNumber `json:"limit,omitempty" tfsdk:"limit"`

	Period *string `json:"period,omitempty" tfsdk:"period"`

	Reached *bool `json:"reached,omitempty" tfsdk:"reached"`

	ResetsAt *string `json:"resets_at,omitempty" tfsdk:"resets_at"`

	Used FlexibleNumber `json:"used,omitempty" tfsdk:"used"`
}

type SpendingLimitUsage struct {
	ComponentType *string `json:"component_type" tfsdk:"component_type"`

	Limit FlexibleNumber `json:"limit" tfsdk:"limit"`

	Period *string `json:"period" tfsdk:"period"`

	Reached *bool `json:"reached" tfsdk:"reached"`

	ResetsAt *string `json:"resets_at" tfsdk:"resets_at"`

	Used FlexibleNumber `json:"used" tfsdk:"used"`
}

// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

// Package resource provides methods and message types of the resource v1 API.
package resource

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/scaleway/scaleway-sdk-go/marshaler"
	"github.com/scaleway/scaleway-sdk-go/namegenerator"
	"github.com/scaleway/scaleway-sdk-go/parameter"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// always import dependencies
var (
	_ fmt.Stringer
	_ json.Unmarshaler
	_ url.URL
	_ net.IP
	_ http.Header
	_ bytes.Reader
	_ time.Time
	_ = strings.Join

	_ scw.ScalewayRequest
	_ marshaler.Duration
	_ scw.File
	_ = parameter.AddToQuery
	_ = namegenerator.GetRandomName
)

type ResourceType string

const (
	ResourceTypeUnknownResourceType                = ResourceType("unknown_resource_type")
	ResourceTypeIamSSHKey                          = ResourceType("iam_ssh_key")
	ResourceTypeIamUser                            = ResourceType("iam_user")
	ResourceTypeIamApplication                     = ResourceType("iam_application")
	ResourceTypeIamGroup                           = ResourceType("iam_group")
	ResourceTypeIamRule                            = ResourceType("iam_rule")
	ResourceTypeIamPolicy                          = ResourceType("iam_policy")
	ResourceTypeIamAPIKey                          = ResourceType("iam_api_key")
	ResourceTypeIamQuotum                          = ResourceType("iam_quotum")
	ResourceTypeIamCustomerLevel                   = ResourceType("iam_customer_level")
	ResourceTypeIamPermissionSet                   = ResourceType("iam_permission_set")
	ResourceTypeIamLimit                           = ResourceType("iam_limit")
	ResourceTypeIamJwt                             = ResourceType("iam_jwt")
	ResourceTypeIamLog                             = ResourceType("iam_log")
	ResourceTypeIamSaml                            = ResourceType("iam_saml")
	ResourceTypeIamSamlCertificate                 = ResourceType("iam_saml_certificate")
	ResourceTypeIamScim                            = ResourceType("iam_scim")
	ResourceTypeIamScimToken                       = ResourceType("iam_scim_token")
	ResourceTypeSecretManagerSecret                = ResourceType("secret_manager_secret")
	ResourceTypeSecretManagerSecretVersion         = ResourceType("secret_manager_secret_version")
	ResourceTypeKeyManagerKey                      = ResourceType("key_manager_key")
	ResourceTypeFileFileSystem                     = ResourceType("file_file_system")
	ResourceTypeFileAttachment                     = ResourceType("file_attachment")
	ResourceTypeIpamIP                             = ResourceType("ipam_ip")
	ResourceTypeBlockVolumeType                    = ResourceType("block_volume_type")
	ResourceTypeBlockVolume                        = ResourceType("block_volume")
	ResourceTypeBlockSnapshot                      = ResourceType("block_snapshot")
	ResourceTypeDatawarehouseDeployment            = ResourceType("datawarehouse_deployment")
	ResourceTypeDatawarehouseUser                  = ResourceType("datawarehouse_user")
	ResourceTypeDatawarehouseDatabase              = ResourceType("datawarehouse_database")
	ResourceTypeDatawarehouseEndpoint              = ResourceType("datawarehouse_endpoint")
	ResourceTypeK8sCluster                         = ResourceType("k8s_cluster")
	ResourceTypeK8sACLRule                         = ResourceType("k8s_acl_rule")
	ResourceTypeK8sPool                            = ResourceType("k8s_pool")
	ResourceTypeK8sNode                            = ResourceType("k8s_node")
	ResourceTypeK8sVersion                         = ResourceType("k8s_version")
	ResourceTypeK8sClusterType                     = ResourceType("k8s_cluster_type")
	ResourceTypeK8sNodeType                        = ResourceType("k8s_node_type")
	ResourceTypeRegistryNamespace                  = ResourceType("registry_namespace")
	ResourceTypeRegistryImage                      = ResourceType("registry_image")
	ResourceTypeRegistryTag                        = ResourceType("registry_tag")
	ResourceTypeArtifactRegistryRegistry           = ResourceType("artifact_registry_registry")
	ResourceTypeArtifactRegistryNamespace          = ResourceType("artifact_registry_namespace")
	ResourceTypeArtifactRegistryRepository         = ResourceType("artifact_registry_repository")
	ResourceTypeArtifactRegistryArtifact           = ResourceType("artifact_registry_artifact")
	ResourceTypePublicGatewayGateway               = ResourceType("public_gateway_gateway")
	ResourceTypePublicGatewayGatewayNetwork        = ResourceType("public_gateway_gateway_network")
	ResourceTypePublicGatewayPatRule               = ResourceType("public_gateway_pat_rule")
	ResourceTypePublicGatewayIP                    = ResourceType("public_gateway_ip")
	ResourceTypeVpcVpc                             = ResourceType("vpc_vpc")
	ResourceTypeVpcSubnet                          = ResourceType("vpc_subnet")
	ResourceTypeVpcPrivateNetwork                  = ResourceType("vpc_private_network")
	ResourceTypeVpcRoute                           = ResourceType("vpc_route")
	ResourceTypeVpcVpcConnector                    = ResourceType("vpc_vpc_connector")
	ResourceTypeVpcIngressRule                     = ResourceType("vpc_ingress_rule")
	ResourceTypeFlexibleIPFlexibleIP               = ResourceType("flexible_ip_flexible_ip")
	ResourceTypeInterlinkDedicatedConnection       = ResourceType("interlink_dedicated_connection")
	ResourceTypeInterlinkPartner                   = ResourceType("interlink_partner")
	ResourceTypeInterlinkPop                       = ResourceType("interlink_pop")
	ResourceTypeInterlinkLink                      = ResourceType("interlink_link")
	ResourceTypeInterlinkRoutingPolicy             = ResourceType("interlink_routing_policy")
	ResourceTypeS2sVpnVpnGateway                   = ResourceType("s2s_vpn_vpn_gateway")
	ResourceTypeS2sVpnConnection                   = ResourceType("s2s_vpn_connection")
	ResourceTypeS2sVpnCustomerGateway              = ResourceType("s2s_vpn_customer_gateway")
	ResourceTypeS2sVpnRoutingPolicy                = ResourceType("s2s_vpn_routing_policy")
	ResourceTypeServerlessDbDatabase               = ResourceType("serverless_db_database")
	ResourceTypeServerlessDbBackup                 = ResourceType("serverless_db_backup")
	ResourceTypeServerlessDbVersion                = ResourceType("serverless_db_version")
	ResourceTypeInstanceVolume                     = ResourceType("instance_volume")
	ResourceTypeInstanceSnapshot                   = ResourceType("instance_snapshot")
	ResourceTypeInstanceServer                     = ResourceType("instance_server")
	ResourceTypeInstanceSecurityGroup              = ResourceType("instance_security_group")
	ResourceTypeInstancePlacementGroup             = ResourceType("instance_placement_group")
	ResourceTypeInstancePrivateNetworkInterface    = ResourceType("instance_private_network_interface")
	ResourceTypeInstanceTemplate                   = ResourceType("instance_template")
	ResourceTypeAccountProject                     = ResourceType("account_project")
	ResourceTypeAccountUser                        = ResourceType("account_user")
	ResourceTypeAccountOrganization                = ResourceType("account_organization")
	ResourceTypeAccountContract                    = ResourceType("account_contract")
	ResourceTypeAccountSupportPlan                 = ResourceType("account_support_plan")
	ResourceTypeAccountTechnicalAccountManager     = ResourceType("account_technical_account_manager")
	ResourceTypeAccountAccount                     = ResourceType("account_account")
	ResourceTypeAccountMailingListSubscription     = ResourceType("account_mailing_list_subscription")
	ResourceTypeAccountPhoneValidation             = ResourceType("account_phone_validation")
	ResourceTypeAccountMfaOtp                      = ResourceType("account_mfa_otp")
	ResourceTypeAccountContractSignature           = ResourceType("account_contract_signature")
	ResourceTypeAppleSiliconServer                 = ResourceType("apple_silicon_server")
	ResourceTypeAppleSiliconConnectivityDiagnostic = ResourceType("apple_silicon_connectivity_diagnostic")
	ResourceTypeAppleSiliconRunner                 = ResourceType("apple_silicon_runner")
	ResourceTypeAuditTrailExportJob                = ResourceType("audit_trail_export_job")
	ResourceTypeAuditTrailCustomAlertRule          = ResourceType("audit_trail_custom_alert_rule")
	ResourceTypeAuditTrailAlertRule                = ResourceType("audit_trail_alert_rule")
	ResourceTypeSupportTicket                      = ResourceType("support_ticket")
	ResourceTypeSupportAnswer                      = ResourceType("support_answer")
	ResourceTypeAnnotationsKey                     = ResourceType("annotations_key")
	ResourceTypeAnnotationsValue                   = ResourceType("annotations_value")
	ResourceTypeAnnotationsBinding                 = ResourceType("annotations_binding")
	ResourceTypeMongodbInstance                    = ResourceType("mongodb_instance")
	ResourceTypeMongodbSnapshot                    = ResourceType("mongodb_snapshot")
	ResourceTypeMongodbMaintenance                 = ResourceType("mongodb_maintenance")
	ResourceTypeRedisCluster                       = ResourceType("redis_cluster")
	ResourceTypeContainersNamespace                = ResourceType("containers_namespace")
	ResourceTypeContainersContainer                = ResourceType("containers_container")
	ResourceTypeContainersDomain                   = ResourceType("containers_domain")
	ResourceTypeContainersTrigger                  = ResourceType("containers_trigger")
	ResourceTypeFunctionsNamespace                 = ResourceType("functions_namespace")
	ResourceTypeFunctionsFunction                  = ResourceType("functions_function")
	ResourceTypeFunctionsDomain                    = ResourceType("functions_domain")
	ResourceTypeFunctionsTrigger                   = ResourceType("functions_trigger")
	ResourceTypeFunctionsCron                      = ResourceType("functions_cron")
	ResourceTypeFileSnapshot                       = ResourceType("file_snapshot")
	ResourceTypeAutoscalingGroup                   = ResourceType("autoscaling_group")
	ResourceTypeWebhostingHosting                  = ResourceType("webhosting_hosting")
	ResourceTypeInstanceDedicatedPool              = ResourceType("instance_dedicated_pool")
	ResourceTypeDatavizDeployment                  = ResourceType("dataviz_deployment")
	ResourceTypeDatavizEndpoint                    = ResourceType("dataviz_endpoint")
	ResourceTypeDatavizNodeType                    = ResourceType("dataviz_node_type")
	ResourceTypeDatavizUser                        = ResourceType("dataviz_user")
	ResourceTypeDatavizVersion                     = ResourceType("dataviz_version")
	ResourceTypeDatavizCertificate                 = ResourceType("dataviz_certificate")
	ResourceTypeMessageqDeployment                 = ResourceType("messageq_deployment")
	ResourceTypeMessageqEndpoint                   = ResourceType("messageq_endpoint")
	ResourceTypeMessageqNodeType                   = ResourceType("messageq_node_type")
	ResourceTypeMessageqUser                       = ResourceType("messageq_user")
	ResourceTypeMessageqVersion                    = ResourceType("messageq_version")
	ResourceTypeSearchdbDeployment                 = ResourceType("searchdb_deployment")
	ResourceTypeSearchdbEndpoint                   = ResourceType("searchdb_endpoint")
	ResourceTypeSearchdbNodeType                   = ResourceType("searchdb_node_type")
	ResourceTypeSearchdbUser                       = ResourceType("searchdb_user")
	ResourceTypeSearchdbVersion                    = ResourceType("searchdb_version")
	ResourceTypeRedisInstance                      = ResourceType("redis_instance")
	ResourceTypeRedisNodeType                      = ResourceType("redis_node_type")
	ResourceTypeRedisVersion                       = ResourceType("redis_version")
	ResourceTypeRedisEndpoint                      = ResourceType("redis_endpoint")
	ResourceTypeRedisMaintenance                   = ResourceType("redis_maintenance")
	ResourceTypeCockpitExporter                    = ResourceType("cockpit_exporter")
	ResourceTypeCockpitDataSource                  = ResourceType("cockpit_data_source")
	ResourceTypeCockpitAlertManager                = ResourceType("cockpit_alert_manager")
	ResourceTypeCockpitGrafana                     = ResourceType("cockpit_grafana")
	ResourceTypeNotificationCenterContact          = ResourceType("notification_center_contact")
	ResourceTypeNotificationCenterNotification     = ResourceType("notification_center_notification")
	ResourceTypeDataOrchestratorWorkflowDefinition = ResourceType("data_orchestrator_workflow_definition")
	ResourceTypeDataOrchestratorWorkflowRun        = ResourceType("data_orchestrator_workflow_run")
	ResourceTypeVpsServer                          = ResourceType("vps_server")
	ResourceTypeVpsOffer                           = ResourceType("vps_offer")
	ResourceTypeVpsOs                              = ResourceType("vps_os")
	ResourceTypeVpsLocation                        = ResourceType("vps_location")
	ResourceTypeLBLB                               = ResourceType("lb_lb")
	ResourceTypeLBIP                               = ResourceType("lb_ip")
	ResourceTypeLBBackend                          = ResourceType("lb_backend")
	ResourceTypeLBFrontend                         = ResourceType("lb_frontend")
	ResourceTypeLBACL                              = ResourceType("lb_acl")
	ResourceTypeLBCertificate                      = ResourceType("lb_certificate")
	ResourceTypeLBRoute                            = ResourceType("lb_route")
	ResourceTypeLBLBType                           = ResourceType("lb_lb_type")
	ResourceTypeLBSubscriber                       = ResourceType("lb_subscriber")
	ResourceTypeQuantumJob                         = ResourceType("quantum_job")
	ResourceTypeQuantumModel                       = ResourceType("quantum_model")
	ResourceTypeQuantumPlatform                    = ResourceType("quantum_platform")
	ResourceTypeQuantumSession                     = ResourceType("quantum_session")
	ResourceTypeQuantumApplication                 = ResourceType("quantum_application")
	ResourceTypeQuantumProcess                     = ResourceType("quantum_process")
	ResourceTypeQuantumBooking                     = ResourceType("quantum_booking")
	ResourceTypeJobsJobDefinition                  = ResourceType("jobs_job_definition")
	ResourceTypeJobsJobRun                         = ResourceType("jobs_job_run")
	ResourceTypeJobsSecret                         = ResourceType("jobs_secret")
	ResourceTypeJobsTrigger                        = ResourceType("jobs_trigger")
	ResourceTypeAbuseComplaint                     = ResourceType("abuse_complaint")
	ResourceTypeAbuseReport                        = ResourceType("abuse_report")
	ResourceTypeAbuseCase                          = ResourceType("abuse_case")
	ResourceTypeDomainDomain                       = ResourceType("domain_domain")
	ResourceTypeDomainDNSZone                      = ResourceType("domain_dns_zone")
	ResourceTypeDomainContact                      = ResourceType("domain_contact")
	ResourceTypeDomainTask                         = ResourceType("domain_task")
	ResourceTypeDomainTld                          = ResourceType("domain_tld")
	ResourceTypeDomainSslCertificate               = ResourceType("domain_ssl_certificate")
	ResourceTypeElasticMetalServer                 = ResourceType("elastic_metal_server")
	ResourceTypeElasticMetalOffer                  = ResourceType("elastic_metal_offer")
	ResourceTypeElasticMetalOption                 = ResourceType("elastic_metal_option")
	ResourceTypeElasticMetalSetting                = ResourceType("elastic_metal_setting")
	ResourceTypeElasticMetalOs                     = ResourceType("elastic_metal_os")
	ResourceTypeElasticMetalBmcAccess              = ResourceType("elastic_metal_bmc_access")
	ResourceTypeInferenceModel                     = ResourceType("inference_model")
	ResourceTypeInferenceDeployment                = ResourceType("inference_deployment")
	ResourceTypeGenerativeAPIsConsumptionLimits    = ResourceType("generative_apis_consumption_limits")
	ResourceTypeIotHubHub                          = ResourceType("iot_hub_hub")
	ResourceTypeIotHubDevice                       = ResourceType("iot_hub_device")
	ResourceTypeIotHubRoute                        = ResourceType("iot_hub_route")
	ResourceTypeIotHubNetwork                      = ResourceType("iot_hub_network")
	ResourceTypeUncsWorkflow                       = ResourceType("uncs_workflow")
	ResourceTypeUncsResource                       = ResourceType("uncs_resource")
	ResourceTypeUncsWorkflowRun                    = ResourceType("uncs_workflow_run")
	ResourceTypeUncsTaskRun                        = ResourceType("uncs_task_run")
	ResourceTypeUncsArtifact                       = ResourceType("uncs_artifact")
	ResourceTypeKafkaCluster                       = ResourceType("kafka_cluster")
	ResourceTypeKafkaEndpoint                      = ResourceType("kafka_endpoint")
	ResourceTypeKafkaCertificateAuthority          = ResourceType("kafka_certificate_authority")
	ResourceTypeKafkaNodeType                      = ResourceType("kafka_node_type")
	ResourceTypeKafkaVersion                       = ResourceType("kafka_version")
	ResourceTypeKafkaUser                          = ResourceType("kafka_user")
	ResourceTypeNatsCluster                        = ResourceType("nats_cluster")
	ResourceTypeNatsEndpoint                       = ResourceType("nats_endpoint")
	ResourceTypeNatsVersion                        = ResourceType("nats_version")
	ResourceTypeNatsNodeType                       = ResourceType("nats_node_type")
	ResourceTypeObjectBucket                       = ResourceType("object_bucket")
	ResourceTypeDatalabDatalab                     = ResourceType("datalab_datalab")
	ResourceTypeDatalabNodeType                    = ResourceType("datalab_node_type")
	ResourceTypeDatalabNotebookVersion             = ResourceType("datalab_notebook_version")
	ResourceTypeDatalabClusterVersion              = ResourceType("datalab_cluster_version")
	ResourceTypeDatalabJobDefinition               = ResourceType("datalab_job_definition")
	ResourceTypeDatalabJobRun                      = ResourceType("datalab_job_run")
)

func (enum ResourceType) String() string {
	if enum == "" {
		// return default value if empty
		return string(ResourceTypeUnknownResourceType)
	}
	return string(enum)
}

func (enum ResourceType) Values() []ResourceType {
	return []ResourceType{
		"unknown_resource_type",
		"iam_ssh_key",
		"iam_user",
		"iam_application",
		"iam_group",
		"iam_rule",
		"iam_policy",
		"iam_api_key",
		"iam_quotum",
		"iam_customer_level",
		"iam_permission_set",
		"iam_limit",
		"iam_jwt",
		"iam_log",
		"iam_saml",
		"iam_saml_certificate",
		"iam_scim",
		"iam_scim_token",
		"secret_manager_secret",
		"secret_manager_secret_version",
		"key_manager_key",
		"file_file_system",
		"file_attachment",
		"ipam_ip",
		"block_volume_type",
		"block_volume",
		"block_snapshot",
		"datawarehouse_deployment",
		"datawarehouse_user",
		"datawarehouse_database",
		"datawarehouse_endpoint",
		"k8s_cluster",
		"k8s_acl_rule",
		"k8s_pool",
		"k8s_node",
		"k8s_version",
		"k8s_cluster_type",
		"k8s_node_type",
		"registry_namespace",
		"registry_image",
		"registry_tag",
		"artifact_registry_registry",
		"artifact_registry_namespace",
		"artifact_registry_repository",
		"artifact_registry_artifact",
		"public_gateway_gateway",
		"public_gateway_gateway_network",
		"public_gateway_pat_rule",
		"public_gateway_ip",
		"vpc_vpc",
		"vpc_subnet",
		"vpc_private_network",
		"vpc_route",
		"vpc_vpc_connector",
		"vpc_ingress_rule",
		"flexible_ip_flexible_ip",
		"interlink_dedicated_connection",
		"interlink_partner",
		"interlink_pop",
		"interlink_link",
		"interlink_routing_policy",
		"s2s_vpn_vpn_gateway",
		"s2s_vpn_connection",
		"s2s_vpn_customer_gateway",
		"s2s_vpn_routing_policy",
		"serverless_db_database",
		"serverless_db_backup",
		"serverless_db_version",
		"instance_volume",
		"instance_snapshot",
		"instance_server",
		"instance_security_group",
		"instance_placement_group",
		"instance_private_network_interface",
		"instance_template",
		"account_project",
		"account_user",
		"account_organization",
		"account_contract",
		"account_support_plan",
		"account_technical_account_manager",
		"account_account",
		"account_mailing_list_subscription",
		"account_phone_validation",
		"account_mfa_otp",
		"account_contract_signature",
		"apple_silicon_server",
		"apple_silicon_connectivity_diagnostic",
		"apple_silicon_runner",
		"audit_trail_export_job",
		"audit_trail_custom_alert_rule",
		"audit_trail_alert_rule",
		"support_ticket",
		"support_answer",
		"annotations_key",
		"annotations_value",
		"annotations_binding",
		"mongodb_instance",
		"mongodb_snapshot",
		"mongodb_maintenance",
		"redis_cluster",
		"containers_namespace",
		"containers_container",
		"containers_domain",
		"containers_trigger",
		"functions_namespace",
		"functions_function",
		"functions_domain",
		"functions_trigger",
		"functions_cron",
		"file_snapshot",
		"autoscaling_group",
		"webhosting_hosting",
		"instance_dedicated_pool",
		"dataviz_deployment",
		"dataviz_endpoint",
		"dataviz_node_type",
		"dataviz_user",
		"dataviz_version",
		"dataviz_certificate",
		"messageq_deployment",
		"messageq_endpoint",
		"messageq_node_type",
		"messageq_user",
		"messageq_version",
		"searchdb_deployment",
		"searchdb_endpoint",
		"searchdb_node_type",
		"searchdb_user",
		"searchdb_version",
		"redis_instance",
		"redis_node_type",
		"redis_version",
		"redis_endpoint",
		"redis_maintenance",
		"cockpit_exporter",
		"cockpit_data_source",
		"cockpit_alert_manager",
		"cockpit_grafana",
		"notification_center_contact",
		"notification_center_notification",
		"data_orchestrator_workflow_definition",
		"data_orchestrator_workflow_run",
		"vps_server",
		"vps_offer",
		"vps_os",
		"vps_location",
		"lb_lb",
		"lb_ip",
		"lb_backend",
		"lb_frontend",
		"lb_acl",
		"lb_certificate",
		"lb_route",
		"lb_lb_type",
		"lb_subscriber",
		"quantum_job",
		"quantum_model",
		"quantum_platform",
		"quantum_session",
		"quantum_application",
		"quantum_process",
		"quantum_booking",
		"jobs_job_definition",
		"jobs_job_run",
		"jobs_secret",
		"jobs_trigger",
		"abuse_complaint",
		"abuse_report",
		"abuse_case",
		"domain_domain",
		"domain_dns_zone",
		"domain_contact",
		"domain_task",
		"domain_tld",
		"domain_ssl_certificate",
		"elastic_metal_server",
		"elastic_metal_offer",
		"elastic_metal_option",
		"elastic_metal_setting",
		"elastic_metal_os",
		"elastic_metal_bmc_access",
		"inference_model",
		"inference_deployment",
		"generative_apis_consumption_limits",
		"iot_hub_hub",
		"iot_hub_device",
		"iot_hub_route",
		"iot_hub_network",
		"uncs_workflow",
		"uncs_resource",
		"uncs_workflow_run",
		"uncs_task_run",
		"uncs_artifact",
		"kafka_cluster",
		"kafka_endpoint",
		"kafka_certificate_authority",
		"kafka_node_type",
		"kafka_version",
		"kafka_user",
		"nats_cluster",
		"nats_endpoint",
		"nats_version",
		"nats_node_type",
		"object_bucket",
		"datalab_datalab",
		"datalab_node_type",
		"datalab_notebook_version",
		"datalab_cluster_version",
		"datalab_job_definition",
		"datalab_job_run",
	}
}

func (enum ResourceType) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ResourceType) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ResourceType(ResourceType(tmp).String())
	return nil
}

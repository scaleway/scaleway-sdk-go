// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

// Package audit_trail provides methods and message types of the audit_trail v1alpha1 API.
package audit_trail

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	resource_v1 "github.com/scaleway/scaleway-sdk-go/api/resource/v1"
	std "github.com/scaleway/scaleway-sdk-go/api/std"
	"github.com/scaleway/scaleway-sdk-go/errors"
	"github.com/scaleway/scaleway-sdk-go/internal/async"
	"github.com/scaleway/scaleway-sdk-go/marshaler"
	"github.com/scaleway/scaleway-sdk-go/namegenerator"
	"github.com/scaleway/scaleway-sdk-go/parameter"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

const (
	defaultAuditTrailRetryInterval = 15 * time.Second
	defaultAuditTrailTimeout       = 5 * time.Minute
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

type Action string

const (
	ActionUnknownAction = Action("unknown_action")
	ActionCreate        = Action("create")
	ActionUpdate        = Action("update")
	ActionDelete        = Action("delete")
	ActionAttach        = Action("attach")
	ActionDetach        = Action("detach")
)

func (enum Action) String() string {
	if enum == "" {
		// return default value if empty
		return string(ActionUnknownAction)
	}
	return string(enum)
}

func (enum Action) Values() []Action {
	return []Action{
		"unknown_action",
		"create",
		"update",
		"delete",
		"attach",
		"detach",
	}
}

func (enum Action) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *Action) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = Action(Action(tmp).String())
	return nil
}

type AlertRuleStatus string

const (
	AlertRuleStatusUnknownStatus = AlertRuleStatus("unknown_status")
	AlertRuleStatusEnabled       = AlertRuleStatus("enabled")
	AlertRuleStatusDisabled      = AlertRuleStatus("disabled")
	AlertRuleStatusEnabling      = AlertRuleStatus("enabling")
	AlertRuleStatusDisabling     = AlertRuleStatus("disabling")
)

func (enum AlertRuleStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(AlertRuleStatusUnknownStatus)
	}
	return string(enum)
}

func (enum AlertRuleStatus) Values() []AlertRuleStatus {
	return []AlertRuleStatus{
		"unknown_status",
		"enabled",
		"disabled",
		"enabling",
		"disabling",
	}
}

func (enum AlertRuleStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *AlertRuleStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = AlertRuleStatus(AlertRuleStatus(tmp).String())
	return nil
}

// Reason for authentication failure.
type AuthenticationEventFailureReason string

const (
	// Unknown failure reason.
	AuthenticationEventFailureReasonUnknownFailureReason = AuthenticationEventFailureReason("unknown_failure_reason")
	// Invalid MFA code.
	AuthenticationEventFailureReasonInvalidMfa = AuthenticationEventFailureReason("invalid_mfa")
	// Invalid password.
	AuthenticationEventFailureReasonInvalidPassword = AuthenticationEventFailureReason("invalid_password")
	// Invalid captcha.
	AuthenticationEventFailureReasonInvalidCaptcha = AuthenticationEventFailureReason("invalid_captcha")
	// Invalid authentication code.
	AuthenticationEventFailureReasonInvalidAuthenticationCode = AuthenticationEventFailureReason("invalid_authentication_code")
	// Invalid passkey assertion.
	AuthenticationEventFailureReasonInvalidPasskey = AuthenticationEventFailureReason("invalid_passkey")
	// Passkey user verification requirement not met.
	AuthenticationEventFailureReasonPasskeyUvNotMet = AuthenticationEventFailureReason("passkey_uv_not_met")
	// Passkey user verification not verified.
	AuthenticationEventFailureReasonPasskeyUvNotVerified = AuthenticationEventFailureReason("passkey_uv_not_verified")
	// Login session expired.
	AuthenticationEventFailureReasonExpiredSession = AuthenticationEventFailureReason("expired_session")
	// Password was correct but an authentication code is required.
	AuthenticationEventFailureReasonAuthenticationCodeRequired = AuthenticationEventFailureReason("authentication_code_required")
	// Password was correct but a second factor (OTP or WebAuthn) is required.
	AuthenticationEventFailureReasonMfaRequired = AuthenticationEventFailureReason("mfa_required")
	// Invalid, expired or already used magic link.
	AuthenticationEventFailureReasonInvalidMagicLink = AuthenticationEventFailureReason("invalid_magic_link")
)

func (enum AuthenticationEventFailureReason) String() string {
	if enum == "" {
		// return default value if empty
		return string(AuthenticationEventFailureReasonUnknownFailureReason)
	}
	return string(enum)
}

func (enum AuthenticationEventFailureReason) Values() []AuthenticationEventFailureReason {
	return []AuthenticationEventFailureReason{
		"unknown_failure_reason",
		"invalid_mfa",
		"invalid_password",
		"invalid_captcha",
		"invalid_authentication_code",
		"invalid_passkey",
		"passkey_uv_not_met",
		"passkey_uv_not_verified",
		"expired_session",
		"authentication_code_required",
		"mfa_required",
		"invalid_magic_link",
	}
}

func (enum AuthenticationEventFailureReason) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *AuthenticationEventFailureReason) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = AuthenticationEventFailureReason(AuthenticationEventFailureReason(tmp).String())
	return nil
}

// MFA type used for the authentication attempt.
type AuthenticationEventMFAType string

const (
	// Unknown MFA type.
	AuthenticationEventMFATypeUnknownMfaType = AuthenticationEventMFAType("unknown_mfa_type")
	// Time-based one-time password (TOTP).
	AuthenticationEventMFATypeTotp = AuthenticationEventMFAType("totp")
	// WebAuthn-based MFA.
	AuthenticationEventMFATypeWebauthn = AuthenticationEventMFAType("webauthn")
)

func (enum AuthenticationEventMFAType) String() string {
	if enum == "" {
		// return default value if empty
		return string(AuthenticationEventMFATypeUnknownMfaType)
	}
	return string(enum)
}

func (enum AuthenticationEventMFAType) Values() []AuthenticationEventMFAType {
	return []AuthenticationEventMFAType{
		"unknown_mfa_type",
		"totp",
		"webauthn",
	}
}

func (enum AuthenticationEventMFAType) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *AuthenticationEventMFAType) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = AuthenticationEventMFAType(AuthenticationEventMFAType(tmp).String())
	return nil
}

// Authentication method used.
type AuthenticationEventMethod string

const (
	// Unknown authentication method.
	AuthenticationEventMethodUnknownMethod = AuthenticationEventMethod("unknown_method")
	// Password-based authentication.
	AuthenticationEventMethodPassword = AuthenticationEventMethod("password")
	// Authentication code.
	AuthenticationEventMethodAuthenticationCode = AuthenticationEventMethod("authentication_code")
	// OAuth 2.0 / OpenID Connect.
	AuthenticationEventMethodOauth2 = AuthenticationEventMethod("oauth2")
	// SAML-based authentication.
	AuthenticationEventMethodSaml = AuthenticationEventMethod("saml")
	// WebAuthn passkey authentication.
	AuthenticationEventMethodPasskey = AuthenticationEventMethod("passkey")
	// Passwordless magic link sent by email.
	AuthenticationEventMethodMagicLink = AuthenticationEventMethod("magic_link")
)

func (enum AuthenticationEventMethod) String() string {
	if enum == "" {
		// return default value if empty
		return string(AuthenticationEventMethodUnknownMethod)
	}
	return string(enum)
}

func (enum AuthenticationEventMethod) Values() []AuthenticationEventMethod {
	return []AuthenticationEventMethod{
		"unknown_method",
		"password",
		"authentication_code",
		"oauth2",
		"saml",
		"passkey",
		"magic_link",
	}
}

func (enum AuthenticationEventMethod) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *AuthenticationEventMethod) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = AuthenticationEventMethod(AuthenticationEventMethod(tmp).String())
	return nil
}

type AuthenticationEventOrigin string

const (
	AuthenticationEventOriginUnknownOrigin = AuthenticationEventOrigin("unknown_origin")
	AuthenticationEventOriginPublicAPI     = AuthenticationEventOrigin("public_api")
	AuthenticationEventOriginAdminAPI      = AuthenticationEventOrigin("admin_api")
)

func (enum AuthenticationEventOrigin) String() string {
	if enum == "" {
		// return default value if empty
		return string(AuthenticationEventOriginUnknownOrigin)
	}
	return string(enum)
}

func (enum AuthenticationEventOrigin) Values() []AuthenticationEventOrigin {
	return []AuthenticationEventOrigin{
		"unknown_origin",
		"public_api",
		"admin_api",
	}
}

func (enum AuthenticationEventOrigin) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *AuthenticationEventOrigin) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = AuthenticationEventOrigin(AuthenticationEventOrigin(tmp).String())
	return nil
}

type AuthenticationEventResult string

const (
	AuthenticationEventResultUnknownResult = AuthenticationEventResult("unknown_result")
	AuthenticationEventResultSuccess       = AuthenticationEventResult("success")
	AuthenticationEventResultFailure       = AuthenticationEventResult("failure")
)

func (enum AuthenticationEventResult) String() string {
	if enum == "" {
		// return default value if empty
		return string(AuthenticationEventResultUnknownResult)
	}
	return string(enum)
}

func (enum AuthenticationEventResult) Values() []AuthenticationEventResult {
	return []AuthenticationEventResult{
		"unknown_result",
		"success",
		"failure",
	}
}

func (enum AuthenticationEventResult) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *AuthenticationEventResult) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = AuthenticationEventResult(AuthenticationEventResult(tmp).String())
	return nil
}

// The supported CEL data types for alert rule fields.
type CustomAlertRuleFieldFieldType string

const (
	// Unknown type.
	CustomAlertRuleFieldFieldTypeUnknownFieldType = CustomAlertRuleFieldFieldType("unknown_field_type")
	// Represents a CEL string type.
	CustomAlertRuleFieldFieldTypeFieldTypeString = CustomAlertRuleFieldFieldType("field_type_string")
	// Represents a CEL integer type.
	CustomAlertRuleFieldFieldTypeFieldTypeInt = CustomAlertRuleFieldFieldType("field_type_int")
)

func (enum CustomAlertRuleFieldFieldType) String() string {
	if enum == "" {
		// return default value if empty
		return string(CustomAlertRuleFieldFieldTypeUnknownFieldType)
	}
	return string(enum)
}

func (enum CustomAlertRuleFieldFieldType) Values() []CustomAlertRuleFieldFieldType {
	return []CustomAlertRuleFieldFieldType{
		"unknown_field_type",
		"field_type_string",
		"field_type_int",
	}
}

func (enum CustomAlertRuleFieldFieldType) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *CustomAlertRuleFieldFieldType) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = CustomAlertRuleFieldFieldType(CustomAlertRuleFieldFieldType(tmp).String())
	return nil
}

// The supported int CEL operators for alert rule fields.
type CustomAlertRuleFieldIntOperator string

const (
	// Default unspecified operator.
	CustomAlertRuleFieldIntOperatorUnknownIntOperator = CustomAlertRuleFieldIntOperator("unknown_int_operator")
	// Equal operator (`==`).
	CustomAlertRuleFieldIntOperatorIntEqual = CustomAlertRuleFieldIntOperator("int_equal")
	// Not equal operator (`!=`).
	CustomAlertRuleFieldIntOperatorIntNotEqual = CustomAlertRuleFieldIntOperator("int_not_equal")
	// Less than or equal operator (`<=`).
	CustomAlertRuleFieldIntOperatorIntLessThanOrEqual = CustomAlertRuleFieldIntOperator("int_less_than_or_equal")
	// Less than operator (`<`).
	CustomAlertRuleFieldIntOperatorIntLessThan = CustomAlertRuleFieldIntOperator("int_less_than")
	// Greater than or equal operator (`>=`).
	CustomAlertRuleFieldIntOperatorIntGreaterThanOrEqual = CustomAlertRuleFieldIntOperator("int_greater_than_or_equal")
	// Greater than operator (`>`).
	CustomAlertRuleFieldIntOperatorIntGreaterThan = CustomAlertRuleFieldIntOperator("int_greater_than")
)

func (enum CustomAlertRuleFieldIntOperator) String() string {
	if enum == "" {
		// return default value if empty
		return string(CustomAlertRuleFieldIntOperatorUnknownIntOperator)
	}
	return string(enum)
}

func (enum CustomAlertRuleFieldIntOperator) Values() []CustomAlertRuleFieldIntOperator {
	return []CustomAlertRuleFieldIntOperator{
		"unknown_int_operator",
		"int_equal",
		"int_not_equal",
		"int_less_than_or_equal",
		"int_less_than",
		"int_greater_than_or_equal",
		"int_greater_than",
	}
}

func (enum CustomAlertRuleFieldIntOperator) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *CustomAlertRuleFieldIntOperator) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = CustomAlertRuleFieldIntOperator(CustomAlertRuleFieldIntOperator(tmp).String())
	return nil
}

// The supported string CEL operators for alert rule fields.
type CustomAlertRuleFieldStringOperator string

const (
	CustomAlertRuleFieldStringOperatorUnknownStringOperator = CustomAlertRuleFieldStringOperator("unknown_string_operator")
	// String contains operator (`contains`).
	CustomAlertRuleFieldStringOperatorStringContains = CustomAlertRuleFieldStringOperator("string_contains")
	// String regex matches operator (`matches`).
	CustomAlertRuleFieldStringOperatorStringMatches = CustomAlertRuleFieldStringOperator("string_matches")
	// String starts with operator (`startsWith`).
	CustomAlertRuleFieldStringOperatorStringStartsWith = CustomAlertRuleFieldStringOperator("string_starts_with")
	// String ends with operator (`endsWith`).
	CustomAlertRuleFieldStringOperatorStringEndsWith = CustomAlertRuleFieldStringOperator("string_ends_with")
	// Equal operator (`==`).
	CustomAlertRuleFieldStringOperatorStringEqual = CustomAlertRuleFieldStringOperator("string_equal")
	// Not equal operator (`!=`).
	CustomAlertRuleFieldStringOperatorStringNotEqual = CustomAlertRuleFieldStringOperator("string_not_equal")
)

func (enum CustomAlertRuleFieldStringOperator) String() string {
	if enum == "" {
		// return default value if empty
		return string(CustomAlertRuleFieldStringOperatorUnknownStringOperator)
	}
	return string(enum)
}

func (enum CustomAlertRuleFieldStringOperator) Values() []CustomAlertRuleFieldStringOperator {
	return []CustomAlertRuleFieldStringOperator{
		"unknown_string_operator",
		"string_contains",
		"string_matches",
		"string_starts_with",
		"string_ends_with",
		"string_equal",
		"string_not_equal",
	}
}

func (enum CustomAlertRuleFieldStringOperator) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *CustomAlertRuleFieldStringOperator) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = CustomAlertRuleFieldStringOperator(CustomAlertRuleFieldStringOperator(tmp).String())
	return nil
}

type CustomAlertRuleSeverity string

const (
	CustomAlertRuleSeverityUnknownSeverity = CustomAlertRuleSeverity("unknown_severity")
	CustomAlertRuleSeverityInfo            = CustomAlertRuleSeverity("info")
	CustomAlertRuleSeverityError           = CustomAlertRuleSeverity("error")
	CustomAlertRuleSeverityWarning         = CustomAlertRuleSeverity("warning")
	CustomAlertRuleSeverityCritical        = CustomAlertRuleSeverity("critical")
)

func (enum CustomAlertRuleSeverity) String() string {
	if enum == "" {
		// return default value if empty
		return string(CustomAlertRuleSeverityUnknownSeverity)
	}
	return string(enum)
}

func (enum CustomAlertRuleSeverity) Values() []CustomAlertRuleSeverity {
	return []CustomAlertRuleSeverity{
		"unknown_severity",
		"info",
		"error",
		"warning",
		"critical",
	}
}

func (enum CustomAlertRuleSeverity) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *CustomAlertRuleSeverity) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = CustomAlertRuleSeverity(CustomAlertRuleSeverity(tmp).String())
	return nil
}

type CustomAlertRuleStatus string

const (
	CustomAlertRuleStatusUnknownStatus = CustomAlertRuleStatus("unknown_status")
	CustomAlertRuleStatusEnabled       = CustomAlertRuleStatus("enabled")
	CustomAlertRuleStatusDisabled      = CustomAlertRuleStatus("disabled")
	CustomAlertRuleStatusEnabling      = CustomAlertRuleStatus("enabling")
	CustomAlertRuleStatusDisabling     = CustomAlertRuleStatus("disabling")
)

func (enum CustomAlertRuleStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(CustomAlertRuleStatusUnknownStatus)
	}
	return string(enum)
}

func (enum CustomAlertRuleStatus) Values() []CustomAlertRuleStatus {
	return []CustomAlertRuleStatus{
		"unknown_status",
		"enabled",
		"disabled",
		"enabling",
		"disabling",
	}
}

func (enum CustomAlertRuleStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *CustomAlertRuleStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = CustomAlertRuleStatus(CustomAlertRuleStatus(tmp).String())
	return nil
}

type ExportJobStatusCode string

const (
	ExportJobStatusCodeUnknownCode = ExportJobStatusCode("unknown_code")
	ExportJobStatusCodeSuccess     = ExportJobStatusCode("success")
	ExportJobStatusCodeFailure     = ExportJobStatusCode("failure")
)

func (enum ExportJobStatusCode) String() string {
	if enum == "" {
		// return default value if empty
		return string(ExportJobStatusCodeUnknownCode)
	}
	return string(enum)
}

func (enum ExportJobStatusCode) Values() []ExportJobStatusCode {
	return []ExportJobStatusCode{
		"unknown_code",
		"success",
		"failure",
	}
}

func (enum ExportJobStatusCode) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ExportJobStatusCode) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ExportJobStatusCode(ExportJobStatusCode(tmp).String())
	return nil
}

type ListAuthenticationEventsRequestOrderBy string

const (
	ListAuthenticationEventsRequestOrderByRecordedAtDesc = ListAuthenticationEventsRequestOrderBy("recorded_at_desc")
	ListAuthenticationEventsRequestOrderByRecordedAtAsc  = ListAuthenticationEventsRequestOrderBy("recorded_at_asc")
)

func (enum ListAuthenticationEventsRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListAuthenticationEventsRequestOrderByRecordedAtDesc)
	}
	return string(enum)
}

func (enum ListAuthenticationEventsRequestOrderBy) Values() []ListAuthenticationEventsRequestOrderBy {
	return []ListAuthenticationEventsRequestOrderBy{
		"recorded_at_desc",
		"recorded_at_asc",
	}
}

func (enum ListAuthenticationEventsRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListAuthenticationEventsRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListAuthenticationEventsRequestOrderBy(ListAuthenticationEventsRequestOrderBy(tmp).String())
	return nil
}

type ListCombinedEventsRequestOrderBy string

const (
	ListCombinedEventsRequestOrderByRecordedAtDesc = ListCombinedEventsRequestOrderBy("recorded_at_desc")
	ListCombinedEventsRequestOrderByRecordedAtAsc  = ListCombinedEventsRequestOrderBy("recorded_at_asc")
)

func (enum ListCombinedEventsRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListCombinedEventsRequestOrderByRecordedAtDesc)
	}
	return string(enum)
}

func (enum ListCombinedEventsRequestOrderBy) Values() []ListCombinedEventsRequestOrderBy {
	return []ListCombinedEventsRequestOrderBy{
		"recorded_at_desc",
		"recorded_at_asc",
	}
}

func (enum ListCombinedEventsRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListCombinedEventsRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListCombinedEventsRequestOrderBy(ListCombinedEventsRequestOrderBy(tmp).String())
	return nil
}

type ListEventsRequestOrderBy string

const (
	ListEventsRequestOrderByRecordedAtDesc = ListEventsRequestOrderBy("recorded_at_desc")
	ListEventsRequestOrderByRecordedAtAsc  = ListEventsRequestOrderBy("recorded_at_asc")
)

func (enum ListEventsRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListEventsRequestOrderByRecordedAtDesc)
	}
	return string(enum)
}

func (enum ListEventsRequestOrderBy) Values() []ListEventsRequestOrderBy {
	return []ListEventsRequestOrderBy{
		"recorded_at_desc",
		"recorded_at_asc",
	}
}

func (enum ListEventsRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListEventsRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListEventsRequestOrderBy(ListEventsRequestOrderBy(tmp).String())
	return nil
}

type ListExportJobsRequestOrderBy string

const (
	ListExportJobsRequestOrderByNameAsc       = ListExportJobsRequestOrderBy("name_asc")
	ListExportJobsRequestOrderByNameDesc      = ListExportJobsRequestOrderBy("name_desc")
	ListExportJobsRequestOrderByCreatedAtAsc  = ListExportJobsRequestOrderBy("created_at_asc")
	ListExportJobsRequestOrderByCreatedAtDesc = ListExportJobsRequestOrderBy("created_at_desc")
)

func (enum ListExportJobsRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListExportJobsRequestOrderByNameAsc)
	}
	return string(enum)
}

func (enum ListExportJobsRequestOrderBy) Values() []ListExportJobsRequestOrderBy {
	return []ListExportJobsRequestOrderBy{
		"name_asc",
		"name_desc",
		"created_at_asc",
		"created_at_desc",
	}
}

func (enum ListExportJobsRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListExportJobsRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListExportJobsRequestOrderBy(ListExportJobsRequestOrderBy(tmp).String())
	return nil
}

type ListSystemEventsRequestOrderBy string

const (
	ListSystemEventsRequestOrderByRecordedAtDesc = ListSystemEventsRequestOrderBy("recorded_at_desc")
	ListSystemEventsRequestOrderByRecordedAtAsc  = ListSystemEventsRequestOrderBy("recorded_at_asc")
)

func (enum ListSystemEventsRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListSystemEventsRequestOrderByRecordedAtDesc)
	}
	return string(enum)
}

func (enum ListSystemEventsRequestOrderBy) Values() []ListSystemEventsRequestOrderBy {
	return []ListSystemEventsRequestOrderBy{
		"recorded_at_desc",
		"recorded_at_asc",
	}
}

func (enum ListSystemEventsRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListSystemEventsRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListSystemEventsRequestOrderBy(ListSystemEventsRequestOrderBy(tmp).String())
	return nil
}

type ResourceType string

const (
	ResourceTypeUnknownType                     = ResourceType("unknown_type")
	ResourceTypeSecmSecret                      = ResourceType("secm_secret")
	ResourceTypeSecmSecretVersion               = ResourceType("secm_secret_version")
	ResourceTypeKubeCluster                     = ResourceType("kube_cluster")
	ResourceTypeKubePool                        = ResourceType("kube_pool")
	ResourceTypeKubeNode                        = ResourceType("kube_node")
	ResourceTypeKubeACL                         = ResourceType("kube_acl")
	ResourceTypeKeymKey                         = ResourceType("keym_key")
	ResourceTypeIamUser                         = ResourceType("iam_user")
	ResourceTypeIamApplication                  = ResourceType("iam_application")
	ResourceTypeIamGroup                        = ResourceType("iam_group")
	ResourceTypeIamPolicy                       = ResourceType("iam_policy")
	ResourceTypeIamAPIKey                       = ResourceType("iam_api_key")
	ResourceTypeIamSSHKey                       = ResourceType("iam_ssh_key")
	ResourceTypeIamRule                         = ResourceType("iam_rule")
	ResourceTypeIamSaml                         = ResourceType("iam_saml")
	ResourceTypeIamSamlCertificate              = ResourceType("iam_saml_certificate")
	ResourceTypeIamScim                         = ResourceType("iam_scim")
	ResourceTypeIamScimToken                    = ResourceType("iam_scim_token")
	ResourceTypeSecretManagerSecret             = ResourceType("secret_manager_secret")
	ResourceTypeSecretManagerVersion            = ResourceType("secret_manager_version")
	ResourceTypeKeyManagerKey                   = ResourceType("key_manager_key")
	ResourceTypeAccountUser                     = ResourceType("account_user")
	ResourceTypeAccountOrganization             = ResourceType("account_organization")
	ResourceTypeAccountProject                  = ResourceType("account_project")
	ResourceTypeAccountContractSignature        = ResourceType("account_contract_signature")
	ResourceTypeInstanceDedicatedPool           = ResourceType("instance_dedicated_pool")
	ResourceTypeInstanceServer                  = ResourceType("instance_server")
	ResourceTypeInstancePlacementGroup          = ResourceType("instance_placement_group")
	ResourceTypeInstanceSecurityGroup           = ResourceType("instance_security_group")
	ResourceTypeInstanceVolume                  = ResourceType("instance_volume")
	ResourceTypeInstanceSnapshot                = ResourceType("instance_snapshot")
	ResourceTypeInstanceImage                   = ResourceType("instance_image")
	ResourceTypeInstanceTemplate                = ResourceType("instance_template")
	ResourceTypeInstancePrivateNetworkInterface = ResourceType("instance_private_network_interface")
	ResourceTypeAppleSiliconServer              = ResourceType("apple_silicon_server")
	ResourceTypeBaremetalServer                 = ResourceType("baremetal_server")
	ResourceTypeBaremetalSetting                = ResourceType("baremetal_setting")
	ResourceTypeIpamIP                          = ResourceType("ipam_ip")
	ResourceTypeSbsVolume                       = ResourceType("sbs_volume")
	ResourceTypeSbsSnapshot                     = ResourceType("sbs_snapshot")
	ResourceTypeLoadBalancerLB                  = ResourceType("load_balancer_lb")
	ResourceTypeLoadBalancerIP                  = ResourceType("load_balancer_ip")
	ResourceTypeLoadBalancerFrontend            = ResourceType("load_balancer_frontend")
	ResourceTypeLoadBalancerBackend             = ResourceType("load_balancer_backend")
	ResourceTypeLoadBalancerRoute               = ResourceType("load_balancer_route")
	ResourceTypeLoadBalancerACL                 = ResourceType("load_balancer_acl")
	ResourceTypeLoadBalancerCertificate         = ResourceType("load_balancer_certificate")
	ResourceTypeSfsFilesystem                   = ResourceType("sfs_filesystem")
	ResourceTypeVpcPrivateNetwork               = ResourceType("vpc_private_network")
	ResourceTypeVpcVpc                          = ResourceType("vpc_vpc")
	ResourceTypeVpcSubnet                       = ResourceType("vpc_subnet")
	ResourceTypeVpcRoute                        = ResourceType("vpc_route")
	ResourceTypeVpcACL                          = ResourceType("vpc_acl")
	ResourceTypeVpcConnector                    = ResourceType("vpc_connector")
	ResourceTypeVpcIngressRule                  = ResourceType("vpc_ingress_rule")
	ResourceTypeEdgeServicesPlan                = ResourceType("edge_services_plan")
	ResourceTypeEdgeServicesPipeline            = ResourceType("edge_services_pipeline")
	ResourceTypeEdgeServicesVpcEndpoint         = ResourceType("edge_services_vpc_endpoint")
	ResourceTypeEdgeServicesDNSStage            = ResourceType("edge_services_dns_stage")
	ResourceTypeEdgeServicesTLSStage            = ResourceType("edge_services_tls_stage")
	ResourceTypeEdgeServicesCacheStage          = ResourceType("edge_services_cache_stage")
	ResourceTypeEdgeServicesRouteStage          = ResourceType("edge_services_route_stage")
	ResourceTypeEdgeServicesRouteRules          = ResourceType("edge_services_route_rules")
	ResourceTypeEdgeServicesWafStage            = ResourceType("edge_services_waf_stage")
	ResourceTypeEdgeServicesBackendStage        = ResourceType("edge_services_backend_stage")
	ResourceTypeS2sVpnGateway                   = ResourceType("s2s_vpn_gateway")
	ResourceTypeS2sCustomerGateway              = ResourceType("s2s_customer_gateway")
	ResourceTypeS2sRoutingPolicy                = ResourceType("s2s_routing_policy")
	ResourceTypeS2sConnection                   = ResourceType("s2s_connection")
	ResourceTypeVpcGwGateway                    = ResourceType("vpc_gw_gateway")
	ResourceTypeVpcGwGatewayNetwork             = ResourceType("vpc_gw_gateway_network")
	ResourceTypeVpcGwDHCP                       = ResourceType("vpc_gw_dhcp")
	ResourceTypeVpcGwDHCPEntry                  = ResourceType("vpc_gw_dhcp_entry")
	ResourceTypeVpcGwPatRule                    = ResourceType("vpc_gw_pat_rule")
	ResourceTypeVpcGwIP                         = ResourceType("vpc_gw_ip")
	ResourceTypeAuditTrailExportJob             = ResourceType("audit_trail_export_job")
	ResourceTypeRdbInstance                     = ResourceType("rdb_instance")
	ResourceTypeRdbInstanceBackup               = ResourceType("rdb_instance_backup")
	ResourceTypeRdbInstanceEndpoint             = ResourceType("rdb_instance_endpoint")
	ResourceTypeRdbInstanceLogs                 = ResourceType("rdb_instance_logs")
	ResourceTypeRdbInstanceReadReplica          = ResourceType("rdb_instance_read_replica")
	ResourceTypeRdbInstanceSnapshot             = ResourceType("rdb_instance_snapshot")
	ResourceTypeMongodbInstance                 = ResourceType("mongodb_instance")
	ResourceTypeMongodbInstanceSnapshot         = ResourceType("mongodb_instance_snapshot")
	ResourceTypeMongodbInstanceEndpoint         = ResourceType("mongodb_instance_endpoint")
	ResourceTypeMongodbInstanceMaintenance      = ResourceType("mongodb_instance_maintenance")
	ResourceTypeAppleSiliconRunner              = ResourceType("apple_silicon_runner")
	ResourceTypeAuditTrailAlertRule             = ResourceType("audit_trail_alert_rule")
	ResourceTypeAuditTrailCustomAlertRule       = ResourceType("audit_trail_custom_alert_rule")
	ResourceTypeDtwhDeployment                  = ResourceType("dtwh_deployment")
	ResourceTypeDtwhDeploymentEndpoint          = ResourceType("dtwh_deployment_endpoint")
	ResourceTypeDtwhDeploymentDatabase          = ResourceType("dtwh_deployment_database")
	ResourceTypeDtwhDeploymentUser              = ResourceType("dtwh_deployment_user")
	ResourceTypeSsdbDatabase                    = ResourceType("ssdb_database")
	ResourceTypeSsdbDatabaseBackup              = ResourceType("ssdb_database_backup")
	ResourceTypeObservabilityDatasource         = ResourceType("observability_datasource")
	ResourceTypeObservabilityToken              = ResourceType("observability_token")
	ResourceTypeObservabilityExporter           = ResourceType("observability_exporter")
	ResourceTypeIliPartner                      = ResourceType("ili_partner")
	ResourceTypeIliConnection                   = ResourceType("ili_connection")
	ResourceTypeIliLink                         = ResourceType("ili_link")
	ResourceTypeIliRoutingPolicy                = ResourceType("ili_routing_policy")
	ResourceTypeAutoscalingGroup                = ResourceType("autoscaling_group")
	ResourceTypeGapiDedicatedDeployment         = ResourceType("gapi_dedicated_deployment")
	ResourceTypeGapiDedicatedModel              = ResourceType("gapi_dedicated_model")
	ResourceTypeServerlessContainersNamespace   = ResourceType("serverless_containers_namespace")
	ResourceTypeServerlessContainersContainer   = ResourceType("serverless_containers_container")
	ResourceTypeServerlessContainersDomain      = ResourceType("serverless_containers_domain")
	ResourceTypeServerlessContainersTrigger     = ResourceType("serverless_containers_trigger")
	ResourceTypeServerlessFunctionsNamespace    = ResourceType("serverless_functions_namespace")
	ResourceTypeServerlessFunctionsFunction     = ResourceType("serverless_functions_function")
	ResourceTypeServerlessFunctionsDomain       = ResourceType("serverless_functions_domain")
	ResourceTypeServerlessFunctionsCron         = ResourceType("serverless_functions_cron")
	ResourceTypeServerlessFunctionsTrigger      = ResourceType("serverless_functions_trigger")
	ResourceTypeWoflWorkflowDefinition          = ResourceType("wofl_workflow_definition")
	ResourceTypeWoflWorkflowRun                 = ResourceType("wofl_workflow_run")
	ResourceTypeWoflWorkflowVersion             = ResourceType("wofl_workflow_version")
	ResourceTypeAnnotationsKey                  = ResourceType("annotations_key")
	ResourceTypeAnnotationsValue                = ResourceType("annotations_value")
	ResourceTypeAnnotationsBinding              = ResourceType("annotations_binding")
	ResourceTypeServerlessJobsJobDefinition     = ResourceType("serverless_jobs_job_definition")
	ResourceTypeServerlessJobsJobRun            = ResourceType("serverless_jobs_job_run")
	ResourceTypeServerlessJobsSecret            = ResourceType("serverless_jobs_secret")
	ResourceTypeServerlessJobsTrigger           = ResourceType("serverless_jobs_trigger")
	ResourceTypeKafkaCluster                    = ResourceType("kafka_cluster")
	ResourceTypeAccountFolder                   = ResourceType("account_folder")
)

func (enum ResourceType) String() string {
	if enum == "" {
		// return default value if empty
		return string(ResourceTypeUnknownType)
	}
	return string(enum)
}

func (enum ResourceType) Values() []ResourceType {
	return []ResourceType{
		"unknown_type",
		"secm_secret",
		"secm_secret_version",
		"kube_cluster",
		"kube_pool",
		"kube_node",
		"kube_acl",
		"keym_key",
		"iam_user",
		"iam_application",
		"iam_group",
		"iam_policy",
		"iam_api_key",
		"iam_ssh_key",
		"iam_rule",
		"iam_saml",
		"iam_saml_certificate",
		"iam_scim",
		"iam_scim_token",
		"secret_manager_secret",
		"secret_manager_version",
		"key_manager_key",
		"account_user",
		"account_organization",
		"account_project",
		"account_contract_signature",
		"instance_dedicated_pool",
		"instance_server",
		"instance_placement_group",
		"instance_security_group",
		"instance_volume",
		"instance_snapshot",
		"instance_image",
		"instance_template",
		"instance_private_network_interface",
		"apple_silicon_server",
		"baremetal_server",
		"baremetal_setting",
		"ipam_ip",
		"sbs_volume",
		"sbs_snapshot",
		"load_balancer_lb",
		"load_balancer_ip",
		"load_balancer_frontend",
		"load_balancer_backend",
		"load_balancer_route",
		"load_balancer_acl",
		"load_balancer_certificate",
		"sfs_filesystem",
		"vpc_private_network",
		"vpc_vpc",
		"vpc_subnet",
		"vpc_route",
		"vpc_acl",
		"vpc_connector",
		"vpc_ingress_rule",
		"edge_services_plan",
		"edge_services_pipeline",
		"edge_services_vpc_endpoint",
		"edge_services_dns_stage",
		"edge_services_tls_stage",
		"edge_services_cache_stage",
		"edge_services_route_stage",
		"edge_services_route_rules",
		"edge_services_waf_stage",
		"edge_services_backend_stage",
		"s2s_vpn_gateway",
		"s2s_customer_gateway",
		"s2s_routing_policy",
		"s2s_connection",
		"vpc_gw_gateway",
		"vpc_gw_gateway_network",
		"vpc_gw_dhcp",
		"vpc_gw_dhcp_entry",
		"vpc_gw_pat_rule",
		"vpc_gw_ip",
		"audit_trail_export_job",
		"rdb_instance",
		"rdb_instance_backup",
		"rdb_instance_endpoint",
		"rdb_instance_logs",
		"rdb_instance_read_replica",
		"rdb_instance_snapshot",
		"mongodb_instance",
		"mongodb_instance_snapshot",
		"mongodb_instance_endpoint",
		"mongodb_instance_maintenance",
		"apple_silicon_runner",
		"audit_trail_alert_rule",
		"audit_trail_custom_alert_rule",
		"dtwh_deployment",
		"dtwh_deployment_endpoint",
		"dtwh_deployment_database",
		"dtwh_deployment_user",
		"ssdb_database",
		"ssdb_database_backup",
		"observability_datasource",
		"observability_token",
		"observability_exporter",
		"ili_partner",
		"ili_connection",
		"ili_link",
		"ili_routing_policy",
		"autoscaling_group",
		"gapi_dedicated_deployment",
		"gapi_dedicated_model",
		"serverless_containers_namespace",
		"serverless_containers_container",
		"serverless_containers_domain",
		"serverless_containers_trigger",
		"serverless_functions_namespace",
		"serverless_functions_function",
		"serverless_functions_domain",
		"serverless_functions_cron",
		"serverless_functions_trigger",
		"wofl_workflow_definition",
		"wofl_workflow_run",
		"wofl_workflow_version",
		"annotations_key",
		"annotations_value",
		"annotations_binding",
		"serverless_jobs_job_definition",
		"serverless_jobs_job_run",
		"serverless_jobs_secret",
		"serverless_jobs_trigger",
		"kafka_cluster",
		"account_folder",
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

type RunStatus string

const (
	RunStatusUnknownRunStatus = RunStatus("unknown_run_status")
	RunStatusInitialized      = RunStatus("initialized")
	RunStatusValidated        = RunStatus("validated")
	RunStatusQueued           = RunStatus("queued")
	RunStatusRunning          = RunStatus("running")
	RunStatusSucceeded        = RunStatus("succeeded")
	RunStatusFailed           = RunStatus("failed")
	RunStatusInterrupting     = RunStatus("interrupting")
	RunStatusInterrupted      = RunStatus("interrupted")
	RunStatusPausing          = RunStatus("pausing")
	RunStatusPaused           = RunStatus("paused")
)

func (enum RunStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(RunStatusUnknownRunStatus)
	}
	return string(enum)
}

func (enum RunStatus) Values() []RunStatus {
	return []RunStatus{
		"unknown_run_status",
		"initialized",
		"validated",
		"queued",
		"running",
		"succeeded",
		"failed",
		"interrupting",
		"interrupted",
		"pausing",
		"paused",
	}
}

func (enum RunStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *RunStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = RunStatus(RunStatus(tmp).String())
	return nil
}

type ServerlessContainersTriggerInfoSourceType string

const (
	ServerlessContainersTriggerInfoSourceTypeUnknownSourceType = ServerlessContainersTriggerInfoSourceType("unknown_source_type")
	ServerlessContainersTriggerInfoSourceTypeCron              = ServerlessContainersTriggerInfoSourceType("cron")
	ServerlessContainersTriggerInfoSourceTypeSqs               = ServerlessContainersTriggerInfoSourceType("sqs")
	ServerlessContainersTriggerInfoSourceTypeNats              = ServerlessContainersTriggerInfoSourceType("nats")
)

func (enum ServerlessContainersTriggerInfoSourceType) String() string {
	if enum == "" {
		// return default value if empty
		return string(ServerlessContainersTriggerInfoSourceTypeUnknownSourceType)
	}
	return string(enum)
}

func (enum ServerlessContainersTriggerInfoSourceType) Values() []ServerlessContainersTriggerInfoSourceType {
	return []ServerlessContainersTriggerInfoSourceType{
		"unknown_source_type",
		"cron",
		"sqs",
		"nats",
	}
}

func (enum ServerlessContainersTriggerInfoSourceType) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ServerlessContainersTriggerInfoSourceType) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ServerlessContainersTriggerInfoSourceType(ServerlessContainersTriggerInfoSourceType(tmp).String())
	return nil
}

type ServerlessFunctionsTriggerInfoInputType string

const (
	ServerlessFunctionsTriggerInfoInputTypeUnknownInputType = ServerlessFunctionsTriggerInfoInputType("unknown_input_type")
	ServerlessFunctionsTriggerInfoInputTypeScwSqs           = ServerlessFunctionsTriggerInfoInputType("scw_sqs")
	ServerlessFunctionsTriggerInfoInputTypeScwNats          = ServerlessFunctionsTriggerInfoInputType("scw_nats")
)

func (enum ServerlessFunctionsTriggerInfoInputType) String() string {
	if enum == "" {
		// return default value if empty
		return string(ServerlessFunctionsTriggerInfoInputTypeUnknownInputType)
	}
	return string(enum)
}

func (enum ServerlessFunctionsTriggerInfoInputType) Values() []ServerlessFunctionsTriggerInfoInputType {
	return []ServerlessFunctionsTriggerInfoInputType{
		"unknown_input_type",
		"scw_sqs",
		"scw_nats",
	}
}

func (enum ServerlessFunctionsTriggerInfoInputType) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ServerlessFunctionsTriggerInfoInputType) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ServerlessFunctionsTriggerInfoInputType(ServerlessFunctionsTriggerInfoInputType(tmp).String())
	return nil
}

type ServerlessJobsTriggerInfoSourceType string

const (
	ServerlessJobsTriggerInfoSourceTypeUnknownSourceType = ServerlessJobsTriggerInfoSourceType("unknown_source_type")
	ServerlessJobsTriggerInfoSourceTypeCron              = ServerlessJobsTriggerInfoSourceType("cron")
)

func (enum ServerlessJobsTriggerInfoSourceType) String() string {
	if enum == "" {
		// return default value if empty
		return string(ServerlessJobsTriggerInfoSourceTypeUnknownSourceType)
	}
	return string(enum)
}

func (enum ServerlessJobsTriggerInfoSourceType) Values() []ServerlessJobsTriggerInfoSourceType {
	return []ServerlessJobsTriggerInfoSourceType{
		"unknown_source_type",
		"cron",
	}
}

func (enum ServerlessJobsTriggerInfoSourceType) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ServerlessJobsTriggerInfoSourceType) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ServerlessJobsTriggerInfoSourceType(ServerlessJobsTriggerInfoSourceType(tmp).String())
	return nil
}

type SystemEventKind string

const (
	SystemEventKindUnknownKind  = SystemEventKind("unknown_kind")
	SystemEventKindCron         = SystemEventKind("cron")
	SystemEventKindNotification = SystemEventKind("notification")
)

func (enum SystemEventKind) String() string {
	if enum == "" {
		// return default value if empty
		return string(SystemEventKindUnknownKind)
	}
	return string(enum)
}

func (enum SystemEventKind) Values() []SystemEventKind {
	return []SystemEventKind{
		"unknown_kind",
		"cron",
		"notification",
	}
}

func (enum SystemEventKind) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *SystemEventKind) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = SystemEventKind(SystemEventKind(tmp).String())
	return nil
}

// AccountContractSignatureInfoAccountContractInfo: account contract signature info account contract info.
type AccountContractSignatureInfoAccountContractInfo struct {
	ID string `json:"id"`

	Type string `json:"type"`

	Name string `json:"name"`

	Version int32 `json:"version"`

	CreatedAt *time.Time `json:"created_at"`

	UpdatedAt *time.Time `json:"updated_at"`
}

// AccountContractSignatureInfo: account contract signature info.
type AccountContractSignatureInfo struct {
	SignedAt *time.Time `json:"signed_at"`

	SignedByAccountRootUserID string `json:"signed_by_account_root_user_id"`

	ExpiresAt *time.Time `json:"expires_at"`

	Contract *AccountContractSignatureInfoAccountContractInfo `json:"contract"`
}

// AccountFolderInfo: account folder info.
type AccountFolderInfo struct{}

// AccountOrganizationInfo: account organization info.
type AccountOrganizationInfo struct{}

// AccountProjectInfo: account project info.
type AccountProjectInfo struct {
	Description string `json:"description"`
}

// AccountUserInfo: account user info.
type AccountUserInfo struct {
	Email string `json:"email"`

	PhoneNumber *string `json:"phone_number"`
}

// AnnotationsBindingInfo: annotations binding info.
type AnnotationsBindingInfo struct {
	TargetSrn string `json:"target_srn"`

	ValueID string `json:"value_id"`

	ValueName string `json:"value_name"`

	KeyID string `json:"key_id"`

	KeyName string `json:"key_name"`
}

// AnnotationsValueInfo: annotations value info.
type AnnotationsValueInfo struct {
	KeyID string `json:"key_id"`

	KeyName string `json:"key_name"`
}

// AppleSiliconRunnerInfo: apple silicon runner info.
type AppleSiliconRunnerInfo struct {
	ID string `json:"id"`

	Name string `json:"name"`
}

// AppleSiliconServerInfo: apple silicon server info.
type AppleSiliconServerInfo struct {
	ID string `json:"id"`

	Name string `json:"name"`
}

// AuditTrailAlertRuleInfo: audit trail alert rule info.
type AuditTrailAlertRuleInfo struct{}

// AuditTrailCustomAlertRuleInfo: audit trail custom alert rule info.
type AuditTrailCustomAlertRuleInfo struct{}

// AuditTrailExportJobInfo: audit trail export job info.
type AuditTrailExportJobInfo struct{}

// BaremetalServerInfo: baremetal server info.
type BaremetalServerInfo struct {
	Description string `json:"description"`

	Tags []string `json:"tags"`
}

// BaremetalSettingInfo: baremetal setting info.
type BaremetalSettingInfo struct {
	Type string `json:"type"`
}

// EdgeServicesBackendStageInfo: edge services backend stage info.
type EdgeServicesBackendStageInfo struct {
	PipelineID *string `json:"pipeline_id"`
}

// EdgeServicesCacheStageInfo: edge services cache stage info.
type EdgeServicesCacheStageInfo struct {
	PipelineID *string `json:"pipeline_id"`
}

// EdgeServicesDNSStageInfo: edge services dns stage info.
type EdgeServicesDNSStageInfo struct {
	PipelineID *string `json:"pipeline_id"`
}

// EdgeServicesPipelineInfo: edge services pipeline info.
type EdgeServicesPipelineInfo struct {
	Name string `json:"name"`
}

// EdgeServicesPlanInfo: edge services plan info.
type EdgeServicesPlanInfo struct{}

// EdgeServicesRouteRulesInfo: edge services route rules info.
type EdgeServicesRouteRulesInfo struct {
	RouteStageID string `json:"route_stage_id"`
}

// EdgeServicesRouteStageInfo: edge services route stage info.
type EdgeServicesRouteStageInfo struct {
	PipelineID *string `json:"pipeline_id"`
}

// EdgeServicesTLSStageInfo: edge services tls stage info.
type EdgeServicesTLSStageInfo struct {
	PipelineID *string `json:"pipeline_id"`
}

// EdgeServicesVPCEndpointInfo: edge services vpc endpoint info.
type EdgeServicesVPCEndpointInfo struct {
	PrivateNetworkID string `json:"private_network_id"`
}

// EdgeServicesWAFStageInfo: edge services waf stage info.
type EdgeServicesWAFStageInfo struct {
	PipelineID *string `json:"pipeline_id"`
}

// InstancePrivateNetworkInterfaceInfo: instance private network interface info.
type InstancePrivateNetworkInterfaceInfo struct {
	PrivateNetworkID string `json:"private_network_id"`

	ServerID *string `json:"server_id"`

	SecurityGroupID *string `json:"security_group_id"`
}

// InstanceServerInfo: instance server info.
type InstanceServerInfo struct {
	Name string `json:"name"`
}

// IpamIPInfo: ipam ip info.
type IpamIPInfo struct {
	Address scw.IPNet `json:"address"`
}

// KafkaClusterInfo: kafka cluster info.
type KafkaClusterInfo struct {
	Version string `json:"version"`

	Tags []string `json:"tags"`

	Endpoint string `json:"endpoint"`

	PnID string `json:"pn_id"`
}

// KeyManagerKeyInfo: key manager key info.
type KeyManagerKeyInfo struct{}

// KubernetesACLInfo: kubernetes acl info.
type KubernetesACLInfo struct{}

// KubernetesClusterInfo: kubernetes cluster info.
type KubernetesClusterInfo struct{}

// KubernetesNodeInfo: kubernetes node info.
type KubernetesNodeInfo struct {
	ID string `json:"id"`

	Name string `json:"name"`
}

// KubernetesPoolInfo: kubernetes pool info.
type KubernetesPoolInfo struct {
	ID string `json:"id"`

	Name string `json:"name"`
}

// LoadBalancerACLInfo: load balancer acl info.
type LoadBalancerACLInfo struct {
	FrontendID string `json:"frontend_id"`
}

// LoadBalancerBackendInfo: load balancer backend info.
type LoadBalancerBackendInfo struct {
	LBID string `json:"lb_id"`

	Name string `json:"name"`
}

// LoadBalancerCertificateInfo: load balancer certificate info.
type LoadBalancerCertificateInfo struct {
	LBID string `json:"lb_id"`

	Name string `json:"name"`
}

// LoadBalancerFrontendInfo: load balancer frontend info.
type LoadBalancerFrontendInfo struct {
	LBID string `json:"lb_id"`

	Name string `json:"name"`
}

// LoadBalancerIPInfo: load balancer ip info.
type LoadBalancerIPInfo struct {
	IPAddress string `json:"ip_address"`

	LBID *string `json:"lb_id"`
}

// LoadBalancerLBInfo: load balancer lb info.
type LoadBalancerLBInfo struct {
	Name string `json:"name"`
}

// LoadBalancerRouteInfo: load balancer route info.
type LoadBalancerRouteInfo struct {
	FrontendID string `json:"frontend_id"`

	BackendID string `json:"backend_id"`
}

// ObservabilityAlertRuleInfo: observability alert rule info.
type ObservabilityAlertRuleInfo struct {
	RuleIDs []string `json:"rule_ids"`
}

// ObservabilityContactPointInfo: observability contact point info.
type ObservabilityContactPointInfo struct {
	Email string `json:"email"`
}

// SecretManagerSecretInfo: secret manager secret info.
type SecretManagerSecretInfo struct {
	Path string `json:"path"`

	KeyID *string `json:"key_id"`
}

// SecretManagerSecretVersionInfo: secret manager secret version info.
type SecretManagerSecretVersionInfo struct {
	Revision uint32 `json:"revision"`
}

// ServerlessContainersContainerInfo: serverless containers container info.
type ServerlessContainersContainerInfo struct {
	NamespaceID string `json:"namespace_id"`
}

// ServerlessContainersDomainInfo: serverless containers domain info.
type ServerlessContainersDomainInfo struct {
	ContainerID string `json:"container_id"`
}

// ServerlessContainersNamespaceInfo: serverless containers namespace info.
type ServerlessContainersNamespaceInfo struct{}

// ServerlessContainersTriggerInfo: serverless containers trigger info.
type ServerlessContainersTriggerInfo struct {
	ContainerID string `json:"container_id"`

	// SourceType: default value: unknown_source_type
	SourceType ServerlessContainersTriggerInfoSourceType `json:"source_type"`
}

// ServerlessFunctionsCronInfo: serverless functions cron info.
type ServerlessFunctionsCronInfo struct {
	FunctionID string `json:"function_id"`
}

// ServerlessFunctionsDomainInfo: serverless functions domain info.
type ServerlessFunctionsDomainInfo struct {
	FunctionID string `json:"function_id"`
}

// ServerlessFunctionsFunctionInfo: serverless functions function info.
type ServerlessFunctionsFunctionInfo struct {
	NamespaceID string `json:"namespace_id"`
}

// ServerlessFunctionsNamespaceInfo: serverless functions namespace info.
type ServerlessFunctionsNamespaceInfo struct{}

// ServerlessFunctionsTriggerInfo: serverless functions trigger info.
type ServerlessFunctionsTriggerInfo struct {
	FunctionID string `json:"function_id"`

	// InputType: default value: unknown_input_type
	InputType ServerlessFunctionsTriggerInfoInputType `json:"input_type"`
}

// ServerlessJobsJobDefinitionInfo: serverless jobs job definition info.
type ServerlessJobsJobDefinitionInfo struct{}

// ServerlessJobsJobRunInfo: serverless jobs job run info.
type ServerlessJobsJobRunInfo struct {
	JobDefinitionID string `json:"job_definition_id"`
}

// ServerlessJobsSecretInfo: serverless jobs secret info.
type ServerlessJobsSecretInfo struct {
	JobDefinitionID string `json:"job_definition_id"`
}

// ServerlessJobsTriggerInfo: serverless jobs trigger info.
type ServerlessJobsTriggerInfo struct {
	JobDefinitionID string `json:"job_definition_id"`

	// SourceType: default value: unknown_source_type
	SourceType ServerlessJobsTriggerInfoSourceType `json:"source_type"`
}

// VpcConnectorInfo: vpc connector info.
type VpcConnectorInfo struct {
	VpcID string `json:"vpc_id"`

	TargetVpcID string `json:"target_vpc_id"`
}

// VpcGwGatewayInfo: vpc gw gateway info.
type VpcGwGatewayInfo struct {
	VpcID *string `json:"vpc_id"`

	GatewayTypeID string `json:"gateway_type_id"`

	PublicIPID *string `json:"public_ip_id"`
}

// VpcGwGatewayNetworkInfo: vpc gw gateway network info.
type VpcGwGatewayNetworkInfo struct {
	GatewayID string `json:"gateway_id"`

	PnID string `json:"pn_id"`

	Address *scw.IPNet `json:"address"`
}

// VpcIngressRuleInfo: vpc ingress rule info.
type VpcIngressRuleInfo struct {
	VpcID string `json:"vpc_id"`

	Source scw.IPNet `json:"source"`

	NexthopPrivateNetworkID string `json:"nexthop_private_network_id"`

	NexthopResourceIP net.IP `json:"nexthop_resource_ip"`
}

// VpcPrivateNetworkInfo: vpc private network info.
type VpcPrivateNetworkInfo struct {
	VpcID string `json:"vpc_id"`

	PushDefaultRoute bool `json:"push_default_route"`
}

// VpcRouteInfo: vpc route info.
type VpcRouteInfo struct {
	VpcID string `json:"vpc_id"`

	Destination scw.IPNet `json:"destination"`

	NexthopResourceKey *string `json:"nexthop_resource_key"`

	NexthopPrivateNetworkKey *string `json:"nexthop_private_network_key"`
}

// VpcSubnetInfo: vpc subnet info.
type VpcSubnetInfo struct {
	SubnetCidr scw.IPNet `json:"subnet_cidr"`

	VpcID string `json:"vpc_id"`
}

// WoflWorkflowDefinitionInfo: wofl workflow definition info.
type WoflWorkflowDefinitionInfo struct {
	Name string `json:"name"`

	Description *string `json:"description"`
}

// WoflWorkflowRunInfo: wofl workflow run info.
type WoflWorkflowRunInfo struct {
	WorkflowDefinitionID string `json:"workflow_definition_id"`

	WorkflowDefinitionName *string `json:"workflow_definition_name"`

	// Status: default value: unknown_run_status
	Status RunStatus `json:"status"`
}

// WoflWorkflowVersionInfo: wofl workflow version info.
type WoflWorkflowVersionInfo struct {
	WorkflowDefinitionID string `json:"workflow_definition_id"`

	WorkflowDefinitionName *string `json:"workflow_definition_name"`

	Name string `json:"name"`
}

// Resource: resource.
type Resource struct {
	ID string `json:"id"`

	// Deprecated: Type: default value: unknown_type
	Type ResourceType `json:"type,omitempty"`

	CreatedAt *time.Time `json:"created_at"`

	UpdatedAt *time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"deleted_at"`

	Name *string `json:"name"`

	// Action: default value: unknown_action
	Action *Action `json:"action"`

	// ResourceType: default value: unknown_resource_type
	ResourceType resource_v1.ResourceType `json:"resource_type"`

	ResourceSrn string `json:"resource_srn"`

	// Deprecated
	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	SecmSecretInfo *SecretManagerSecretInfo `json:"secm_secret_info,omitempty"`

	// Deprecated
	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	SecmSecretVersionInfo *SecretManagerSecretVersionInfo `json:"secm_secret_version_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KubeClusterInfo *KubernetesClusterInfo `json:"kube_cluster_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KubePoolInfo *KubernetesPoolInfo `json:"kube_pool_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KubeNodeInfo *KubernetesNodeInfo `json:"kube_node_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KubeACLInfo *KubernetesACLInfo `json:"kube_acl_info,omitempty"`

	// Deprecated
	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KeymKeyInfo *KeyManagerKeyInfo `json:"keym_key_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	SecretManagerSecretInfo *SecretManagerSecretInfo `json:"secret_manager_secret_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	SecretManagerVersionInfo *SecretManagerSecretVersionInfo `json:"secret_manager_version_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KeyManagerKeyInfo *KeyManagerKeyInfo `json:"key_manager_key_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AccountUserInfo *AccountUserInfo `json:"account_user_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AccountOrganizationInfo *AccountOrganizationInfo `json:"account_organization_info,omitempty"`

	// Deprecated
	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	InstanceServerInfo *InstanceServerInfo `json:"instance_server_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AppleSiliconServerInfo *AppleSiliconServerInfo `json:"apple_silicon_server_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AccountProjectInfo *AccountProjectInfo `json:"account_project_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	BaremetalServerInfo *BaremetalServerInfo `json:"baremetal_server_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	BaremetalSettingInfo *BaremetalSettingInfo `json:"baremetal_setting_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	IpamIPInfo *IpamIPInfo `json:"ipam_ip_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerLBInfo *LoadBalancerLBInfo `json:"load_balancer_lb_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerIPInfo *LoadBalancerIPInfo `json:"load_balancer_ip_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerFrontendInfo *LoadBalancerFrontendInfo `json:"load_balancer_frontend_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerBackendInfo *LoadBalancerBackendInfo `json:"load_balancer_backend_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerRouteInfo *LoadBalancerRouteInfo `json:"load_balancer_route_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerACLInfo *LoadBalancerACLInfo `json:"load_balancer_acl_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	LoadBalancerCertificateInfo *LoadBalancerCertificateInfo `json:"load_balancer_certificate_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesPlanInfo *EdgeServicesPlanInfo `json:"edge_services_plan_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesPipelineInfo *EdgeServicesPipelineInfo `json:"edge_services_pipeline_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesDNSStageInfo *EdgeServicesDNSStageInfo `json:"edge_services_dns_stage_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesTLSStageInfo *EdgeServicesTLSStageInfo `json:"edge_services_tls_stage_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesCacheStageInfo *EdgeServicesCacheStageInfo `json:"edge_services_cache_stage_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesRouteStageInfo *EdgeServicesRouteStageInfo `json:"edge_services_route_stage_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesRouteRulesInfo *EdgeServicesRouteRulesInfo `json:"edge_services_route_rules_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesWafStageInfo *EdgeServicesWAFStageInfo `json:"edge_services_waf_stage_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesBackendStageInfo *EdgeServicesBackendStageInfo `json:"edge_services_backend_stage_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AccountContractSignatureInfo *AccountContractSignatureInfo `json:"account_contract_signature_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcSubnetInfo *VpcSubnetInfo `json:"vpc_subnet_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcRouteInfo *VpcRouteInfo `json:"vpc_route_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcPrivateNetworkInfo *VpcPrivateNetworkInfo `json:"vpc_private_network_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AuditTrailExportJobInfo *AuditTrailExportJobInfo `json:"audit_trail_export_job_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcGwGatewayInfo *VpcGwGatewayInfo `json:"vpc_gw_gateway_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcGwGatewayNetworkInfo *VpcGwGatewayNetworkInfo `json:"vpc_gw_gateway_network_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AppleSiliconRunnerInfo *AppleSiliconRunnerInfo `json:"apple_silicon_runner_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AuditTrailAlertRuleInfo *AuditTrailAlertRuleInfo `json:"audit_trail_alert_rule_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcConnectorInfo *VpcConnectorInfo `json:"vpc_connector_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	InstancePrivateNetworkInterfaceInfo *InstancePrivateNetworkInterfaceInfo `json:"instance_private_network_interface_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	VpcIngressRuleInfo *VpcIngressRuleInfo `json:"vpc_ingress_rule_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ObservabilityContactPointInfo *ObservabilityContactPointInfo `json:"observability_contact_point_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ObservabilityAlertRuleInfo *ObservabilityAlertRuleInfo `json:"observability_alert_rule_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	EdgeServicesVpcEndpointInfo *EdgeServicesVPCEndpointInfo `json:"edge_services_vpc_endpoint_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AuditTrailCustomAlertRuleInfo *AuditTrailCustomAlertRuleInfo `json:"audit_trail_custom_alert_rule_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessContainersNamespaceInfo *ServerlessContainersNamespaceInfo `json:"serverless_containers_namespace_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessContainersContainerInfo *ServerlessContainersContainerInfo `json:"serverless_containers_container_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessContainersDomainInfo *ServerlessContainersDomainInfo `json:"serverless_containers_domain_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessContainersTriggerInfo *ServerlessContainersTriggerInfo `json:"serverless_containers_trigger_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessFunctionsNamespaceInfo *ServerlessFunctionsNamespaceInfo `json:"serverless_functions_namespace_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessFunctionsFunctionInfo *ServerlessFunctionsFunctionInfo `json:"serverless_functions_function_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessFunctionsDomainInfo *ServerlessFunctionsDomainInfo `json:"serverless_functions_domain_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessFunctionsCronInfo *ServerlessFunctionsCronInfo `json:"serverless_functions_cron_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessFunctionsTriggerInfo *ServerlessFunctionsTriggerInfo `json:"serverless_functions_trigger_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AnnotationsValueInfo *AnnotationsValueInfo `json:"annotations_value_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AnnotationsBindingInfo *AnnotationsBindingInfo `json:"annotations_binding_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessJobsJobDefinitionInfo *ServerlessJobsJobDefinitionInfo `json:"serverless_jobs_job_definition_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessJobsJobRunInfo *ServerlessJobsJobRunInfo `json:"serverless_jobs_job_run_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessJobsSecretInfo *ServerlessJobsSecretInfo `json:"serverless_jobs_secret_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	ServerlessJobsTriggerInfo *ServerlessJobsTriggerInfo `json:"serverless_jobs_trigger_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	KafkaClusterInfo *KafkaClusterInfo `json:"kafka_cluster_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	AccountFolderInfo *AccountFolderInfo `json:"account_folder_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	WoflWorkflowDefinitionInfo *WoflWorkflowDefinitionInfo `json:"wofl_workflow_definition_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	WoflWorkflowRunInfo *WoflWorkflowRunInfo `json:"wofl_workflow_run_info,omitempty"`

	// Precisely one of SecmSecretInfo, SecmSecretVersionInfo, KubeClusterInfo, KubePoolInfo, KubeNodeInfo, KubeACLInfo, KeymKeyInfo, SecretManagerSecretInfo, SecretManagerVersionInfo, KeyManagerKeyInfo, AccountUserInfo, AccountOrganizationInfo, InstanceServerInfo, AppleSiliconServerInfo, AccountProjectInfo, BaremetalServerInfo, BaremetalSettingInfo, IpamIPInfo, LoadBalancerLBInfo, LoadBalancerIPInfo, LoadBalancerFrontendInfo, LoadBalancerBackendInfo, LoadBalancerRouteInfo, LoadBalancerACLInfo, LoadBalancerCertificateInfo, EdgeServicesPlanInfo, EdgeServicesPipelineInfo, EdgeServicesDNSStageInfo, EdgeServicesTLSStageInfo, EdgeServicesCacheStageInfo, EdgeServicesRouteStageInfo, EdgeServicesRouteRulesInfo, EdgeServicesWafStageInfo, EdgeServicesBackendStageInfo, AccountContractSignatureInfo, VpcSubnetInfo, VpcRouteInfo, VpcPrivateNetworkInfo, AuditTrailExportJobInfo, VpcGwGatewayInfo, VpcGwGatewayNetworkInfo, AppleSiliconRunnerInfo, AuditTrailAlertRuleInfo, VpcConnectorInfo, InstancePrivateNetworkInterfaceInfo, VpcIngressRuleInfo, ObservabilityContactPointInfo, ObservabilityAlertRuleInfo, EdgeServicesVpcEndpointInfo, AuditTrailCustomAlertRuleInfo, ServerlessContainersNamespaceInfo, ServerlessContainersContainerInfo, ServerlessContainersDomainInfo, ServerlessContainersTriggerInfo, ServerlessFunctionsNamespaceInfo, ServerlessFunctionsFunctionInfo, ServerlessFunctionsDomainInfo, ServerlessFunctionsCronInfo, ServerlessFunctionsTriggerInfo, AnnotationsValueInfo, AnnotationsBindingInfo, ServerlessJobsJobDefinitionInfo, ServerlessJobsJobRunInfo, ServerlessJobsSecretInfo, ServerlessJobsTriggerInfo, KafkaClusterInfo, AccountFolderInfo, WoflWorkflowDefinitionInfo, WoflWorkflowRunInfo, WoflWorkflowVersionInfo must be set.
	WoflWorkflowVersionInfo *WoflWorkflowVersionInfo `json:"wofl_workflow_version_info,omitempty"`
}

// EventPrincipal: event principal.
type EventPrincipal struct {
	ID string `json:"id"`
}

// AuthenticationEvent: authentication event.
type AuthenticationEvent struct {
	// ID: ID of the event.
	ID string `json:"id"`

	// RecordedAt: timestamp of the event.
	RecordedAt *time.Time `json:"recorded_at"`

	// OrganizationID: organization ID containing the event.
	OrganizationID string `json:"organization_id"`

	// SourceIP: IP address at the origin of the event.
	SourceIP net.IP `json:"source_ip"`

	// UserAgent: user Agent at the origin of the event.
	UserAgent *string `json:"user_agent"`

	// Resources: resources attached to the event.
	Resources []*Resource `json:"resources"`

	// Result: result of the authentication attempt.
	// Default value: unknown_result
	Result AuthenticationEventResult `json:"result"`

	// FailureReason: (Optional) Reason for authentication failure.
	// Default value: unknown_failure_reason
	FailureReason *AuthenticationEventFailureReason `json:"failure_reason"`

	// CountryCode: (Optional) ISO 3166-1 alpha-2 country code of the source IP.
	// Default value: unknown_country_code
	CountryCode *std.CountryCode `json:"country_code"`

	// Method: authentication method used.
	// Default value: unknown_method
	Method AuthenticationEventMethod `json:"method"`

	// Origin: origin of the authentication attempt.
	// Default value: unknown_origin
	Origin AuthenticationEventOrigin `json:"origin"`

	// MfaType: (Optional) MFA type used for the authentication attempt.
	// Default value: unknown_mfa_type
	MfaType *AuthenticationEventMFAType `json:"mfa_type"`
}

// Event: event.
type Event struct {
	// ID: ID of the event.
	ID string `json:"id"`

	// RecordedAt: timestamp of the event.
	RecordedAt *time.Time `json:"recorded_at"`

	// Locality: locality of the resource attached to the event.
	Locality string `json:"locality"`

	// Principal: user or IAM application at the origin of the event.
	// Precisely one of Principal must be set.
	Principal *EventPrincipal `json:"principal,omitempty"`

	// OrganizationID: organization ID containing the event.
	OrganizationID string `json:"organization_id"`

	// ProjectID: (Optional) Project of the resource attached to the event.
	ProjectID *string `json:"project_id"`

	// SourceIP: IP address at the origin of the event.
	SourceIP net.IP `json:"source_ip"`

	// UserAgent: user Agent at the origin of the event.
	UserAgent *string `json:"user_agent"`

	// ProductName: product name of the resource attached to the event.
	ProductName string `json:"product_name"`

	// ServiceName: API name called to trigger the event.
	ServiceName string `json:"service_name"`

	// MethodName: API method called to trigger the event.
	MethodName string `json:"method_name"`

	// Resources: resources attached to the event.
	Resources []*Resource `json:"resources"`

	// RequestID: unique identifier of the request at the origin of the event.
	RequestID string `json:"request_id"`

	// RequestBody: request at the origin of the event.
	RequestBody *scw.JSONObject `json:"request_body"`

	// StatusCode: HTTP status code resulting of the API call.
	StatusCode uint32 `json:"status_code"`
}

// SystemEvent: system event.
type SystemEvent struct {
	// ID: ID of the system event.
	ID string `json:"id"`

	// RecordedAt: timestamp of the system event.
	RecordedAt *time.Time `json:"recorded_at"`

	// Locality: locality of the system event.
	Locality string `json:"locality"`

	// OrganizationID: organization ID containing the system event.
	OrganizationID string `json:"organization_id"`

	// ProjectID: project of the resource attached to the system event.
	ProjectID *string `json:"project_id"`

	// ProductName: name of the Scaleway product in a hyphenated format.
	ProductName string `json:"product_name"`

	// Source: source of the system event.
	Source string `json:"source"`

	// SystemName: name of the jobs, notification, etc.
	SystemName string `json:"system_name"`

	// Resources: resources attached to the event.
	Resources []*Resource `json:"resources"`

	// Kind: source of the event (unknown, cron or notification).
	// Default value: unknown_kind
	Kind SystemEventKind `json:"kind"`
}

// ExportJobS3: export job s3.
type ExportJobS3 struct {
	Bucket string `json:"bucket"`

	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"region"`

	Prefix *string `json:"prefix"`

	ProjectID *string `json:"project_id"`
}

// ExportJobStatus: export job status.
type ExportJobStatus struct {
	// Code: default value: unknown_code
	Code ExportJobStatusCode `json:"code"`

	Message *string `json:"message"`
}

// ProductService: product service.
type ProductService struct {
	Name string `json:"name"`

	Methods []string `json:"methods"`
}

// CustomAlertRuleFieldIntOperators: custom alert rule field int operators.
type CustomAlertRuleFieldIntOperators struct {
	Operators []CustomAlertRuleFieldIntOperator `json:"operators"`
}

// CustomAlertRuleFieldStringOperators: custom alert rule field string operators.
type CustomAlertRuleFieldStringOperators struct {
	Operators []CustomAlertRuleFieldStringOperator `json:"operators"`
}

// AlertRule: alert rule.
type AlertRule struct {
	// ID: ID of the alert rule.
	ID string `json:"id"`

	// Srn: the SRN of the alert rule.
	Srn string `json:"srn"`

	// Name: name of the alert rule.
	Name string `json:"name"`

	// Description: description of the alert rule.
	Description string `json:"description"`

	// Status: current status of the alert rule.
	// Default value: unknown_status
	Status AlertRuleStatus `json:"status"`

	// Region: region of the alert rule.
	Region scw.Region `json:"region"`
}

// CustomAlertRule: custom alert rule.
type CustomAlertRule struct {
	// ID: ID of the alert rule.
	ID string `json:"id"`

	// Srn: the SRN of the alert rule.
	Srn string `json:"srn"`

	// Name: name of the alert rule.
	Name string `json:"name"`

	// Description: (Optional) Description of the alert rule.
	Description *string `json:"description"`

	// Status: current status of the alert rule.
	// Default value: unknown_status
	Status CustomAlertRuleStatus `json:"status"`

	// Query: the Common Expression Language (CEL) string defining the logic for the alert rule.
	Query string `json:"query"`

	// EvaluationWindow: the duration of time over which to evaluate the rule (how far back to look for matching events).
	EvaluationWindow *scw.Duration `json:"evaluation_window"`

	// Occurrences: the minimum number of matched occurrences required within the evaluation window to trigger the alert.
	Occurrences uint32 `json:"occurrences"`

	// Severity: the severity level assigned to the custom alert rule.
	// Default value: unknown_severity
	Severity CustomAlertRuleSeverity `json:"severity"`

	// CreatedAt: custom alert rule creation date.
	CreatedAt *time.Time `json:"created_at"`

	// UpdatedAt: custom alert rule last modification date.
	UpdatedAt *time.Time `json:"updated_at"`

	// Region: region of the alert rule.
	Region scw.Region `json:"region"`
}

// ListCombinedEventsResponseCombinedEvent: list combined events response combined event.
type ListCombinedEventsResponseCombinedEvent struct {
	// Precisely one of API, Auth, System must be set.
	API *Event `json:"api,omitempty"`

	// Precisely one of API, Auth, System must be set.
	Auth *AuthenticationEvent `json:"auth,omitempty"`

	// Precisely one of API, Auth, System must be set.
	System *SystemEvent `json:"system,omitempty"`
}

// ExportJob: export job.
type ExportJob struct {
	// ID: ID of the export job.
	ID string `json:"id"`

	// Srn: the SRN of the export job.
	Srn string `json:"srn"`

	// OrganizationID: ID of the targeted Organization.
	OrganizationID string `json:"organization_id"`

	// Name: name of the export job.
	Name string `json:"name"`

	// S3: destination in an S3 storage.
	// Precisely one of S3 must be set.
	S3 *ExportJobS3 `json:"s3,omitempty"`

	// CreatedAt: export job creation date.
	CreatedAt *time.Time `json:"created_at"`

	// LastRunAt: last run of export job.
	LastRunAt *time.Time `json:"last_run_at"`

	// Tags: tags of the export job.
	Tags []string `json:"tags"`

	// LastStatus: status of last export job.
	LastStatus *ExportJobStatus `json:"last_status"`

	// Region: region of the export job.
	Region scw.Region `json:"region"`
}

// Product: product.
type Product struct {
	// Title: product title.
	Title string `json:"title"`

	// Name: product name.
	Name string `json:"name"`

	// Services: specifies the API versions of the products integrated with Audit Trail. Each version defines the methods logged by Audit Trail.
	Services []*ProductService `json:"services"`
}

// CustomAlertRuleField: custom alert rule field.
type CustomAlertRuleField struct {
	// Name: the field name to be used in the CEL expression (e.g., `productName`, `status`).
	Name string `json:"name"`

	// Type: the expected data type of the field within the CEL environment.
	// Default value: unknown_field_type
	Type CustomAlertRuleFieldFieldType `json:"type"`

	// StringOperators: a list of string CEL operators that are supported and valid for this field.
	// Precisely one of StringOperators, IntOperators must be set.
	StringOperators *CustomAlertRuleFieldStringOperators `json:"string_operators,omitempty"`

	// IntOperators: a list of int CEL operators that are supported and valid for this field.
	// Precisely one of StringOperators, IntOperators must be set.
	IntOperators *CustomAlertRuleFieldIntOperators `json:"int_operators,omitempty"`
}

// TrailCockpit: trail cockpit.
type TrailCockpit struct {
	// TargetProjectID: ID of the Project under which the Organization's Audit Trail events are pushed to Cockpit.
	TargetProjectID string `json:"target_project_id"`
}

// CreateCustomAlertRuleRequest: create custom alert rule request.
type CreateCustomAlertRuleRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// Name: name of the custom alert rule.
	Name string `json:"name"`

	// Description: (Optional) Description of the custom alert rule.
	Description *string `json:"description,omitempty"`

	// Query: the Common Expression Language (CEL) string defining the logic for the alert rule.
	Query string `json:"query"`

	// EvaluationWindow: the duration of time over which to evaluate the rule (how far back to look for matching events).
	EvaluationWindow *scw.Duration `json:"evaluation_window,omitempty"`

	// Occurrences: the minimum number of matched occurrences required within the evaluation window to trigger the alert.
	Occurrences uint32 `json:"occurrences"`

	// Severity: (Optional) The severity level assigned to the custom alert rule. By default, the severity will be set to info.
	// Default value: unknown_severity
	Severity CustomAlertRuleSeverity `json:"severity"`
}

// CreateExportJobRequest: create export job request.
type CreateExportJobRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// Name: name of the export.
	Name string `json:"name"`

	// S3: the configuration specifying the bucket where the audit trail events will be exported.
	// Precisely one of S3 must be set.
	S3 *ExportJobS3 `json:"s3,omitempty"`

	// Tags: tags of the export.
	Tags []string `json:"tags"`
}

// DeleteCustomAlertRuleRequest: delete custom alert rule request.
type DeleteCustomAlertRuleRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// CustomAlertRuleID: ID of the custom alert rule to delete.
	CustomAlertRuleID string `json:"-"`
}

// DeleteExportJobRequest: delete export job request.
type DeleteExportJobRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// ExportJobID: ID of the export job.
	ExportJobID string `json:"-"`
}

// DisableAlertRulesRequest: disable alert rules request.
type DisableAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// AlertRuleIDs: list of IDs of the rules to disable.
	AlertRuleIDs []string `json:"alert_rule_ids"`
}

// DisableAlertRulesResponse: disable alert rules response.
type DisableAlertRulesResponse struct {
	// AlertRules: list of the preconfigured rules that were disabled.
	AlertRules []*AlertRule `json:"alert_rules"`
}

// DisableCustomAlertRulesRequest: disable custom alert rules request.
type DisableCustomAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// CustomAlertRuleIDs: list of IDs of the custom rules to disable.
	CustomAlertRuleIDs []string `json:"custom_alert_rule_ids"`
}

// DisableCustomAlertRulesResponse: disable custom alert rules response.
type DisableCustomAlertRulesResponse struct {
	// CustomAlertRules: list of the custom rules that were disabled.
	CustomAlertRules []*CustomAlertRule `json:"custom_alert_rules"`
}

// EnableAlertRulesRequest: enable alert rules request.
type EnableAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// AlertRuleIDs: list of IDs of the rules to enable.
	AlertRuleIDs []string `json:"alert_rule_ids"`
}

// EnableAlertRulesResponse: enable alert rules response.
type EnableAlertRulesResponse struct {
	// AlertRules: list of the preconfigured rules that were enabled.
	AlertRules []*AlertRule `json:"alert_rules"`
}

// EnableCustomAlertRulesRequest: enable custom alert rules request.
type EnableCustomAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// CustomAlertRuleIDs: list of IDs of the custom rules to enable.
	CustomAlertRuleIDs []string `json:"custom_alert_rule_ids"`
}

// EnableCustomAlertRulesResponse: enable custom alert rules response.
type EnableCustomAlertRulesResponse struct {
	// CustomAlertRules: list of the custom rules that were enabled.
	CustomAlertRules []*CustomAlertRule `json:"custom_alert_rules"`
}

// EventsOverview: events overview.
type EventsOverview struct {
	LastEvents []*Event `json:"last_events"`
}

// GetCustomAlertRuleRequest: get custom alert rule request.
type GetCustomAlertRuleRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// CustomAlertRuleID: ID of the custom alert rule to retrieve.
	CustomAlertRuleID string `json:"-"`
}

// GetLastEventsOverviewRequest: get last events overview request.
type GetLastEventsOverviewRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	OrganizationID string `json:"-"`

	ProjectID *string `json:"-"`
}

// GetTrailRequest: get trail request.
type GetTrailRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization whose trail is to be retrieved.
	OrganizationID string `json:"-"`
}

// ListAlertRulesRequest: list alert rules request.
type ListAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"-"`

	// Status: (Optional) Status of the alert rule.
	// Default value: unknown_status
	Status *AlertRuleStatus `json:"-"`

	Page *int32 `json:"-"`

	PageSize *uint32 `json:"-"`
}

// ListAlertRulesResponse: list alert rules response.
type ListAlertRulesResponse struct {
	// AlertRules: single page of preconfigured alert rules matching the requested criteria.
	AlertRules []*AlertRule `json:"alert_rules"`

	// TotalCount: total count of alert rules matching the requested criteria.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListAlertRulesResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListAlertRulesResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListAlertRulesResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.AlertRules = append(r.AlertRules, results.AlertRules...)
	r.TotalCount += uint64(len(results.AlertRules))
	return uint64(len(results.AlertRules)), nil
}

// ListAuthenticationEventsRequest: list authentication events request.
type ListAuthenticationEventsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	OrganizationID string `json:"-"`

	RecordedAfter *time.Time `json:"-"`

	RecordedBefore *time.Time `json:"-"`

	// OrderBy: default value: recorded_at_desc
	OrderBy ListAuthenticationEventsRequestOrderBy `json:"-"`

	PageSize *uint32 `json:"-"`

	PageToken *string `json:"-"`
}

// ListAuthenticationEventsResponse: list authentication events response.
type ListAuthenticationEventsResponse struct {
	Events []*AuthenticationEvent `json:"events"`

	NextPageToken *string `json:"next_page_token"`
}

// UnsafeNextPageToken should not be used
// Internal usage only
func (r *ListAuthenticationEventsResponse) UnsafeNextPageToken() *string {
	return r.NextPageToken
}

// ListCombinedEventsRequest: list combined events request.
type ListCombinedEventsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	OrganizationID string `json:"-"`

	ProjectID *string `json:"-"`

	// ResourceType: default value: unknown_type
	ResourceType ResourceType `json:"-"`

	RecordedAfter *time.Time `json:"-"`

	RecordedBefore *time.Time `json:"-"`

	// OrderBy: default value: recorded_at_desc
	OrderBy ListCombinedEventsRequestOrderBy `json:"-"`

	PageSize *uint32 `json:"-"`

	PageToken *string `json:"-"`
}

// ListCombinedEventsResponse: list combined events response.
type ListCombinedEventsResponse struct {
	Events []*ListCombinedEventsResponseCombinedEvent `json:"events"`

	NextPageToken *string `json:"next_page_token"`
}

// UnsafeNextPageToken should not be used
// Internal usage only
func (r *ListCombinedEventsResponse) UnsafeNextPageToken() *string {
	return r.NextPageToken
}

// ListCustomAlertRulesRequest: list custom alert rules request.
type ListCustomAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"-"`

	// Status: (Optional) Status of the custom alert rule.
	// Default value: unknown_status
	Status *CustomAlertRuleStatus `json:"-"`

	Page *int32 `json:"-"`

	PageSize *uint32 `json:"-"`
}

// ListCustomAlertRulesResponse: list custom alert rules response.
type ListCustomAlertRulesResponse struct {
	// CustomAlertRules: single page of custom alert rules matching the requested criteria.
	CustomAlertRules []*CustomAlertRule `json:"custom_alert_rules"`

	// TotalCount: total count of custom alert rules matching the requested criteria.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListCustomAlertRulesResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListCustomAlertRulesResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListCustomAlertRulesResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.CustomAlertRules = append(r.CustomAlertRules, results.CustomAlertRules...)
	r.TotalCount += uint64(len(results.CustomAlertRules))
	return uint64(len(results.CustomAlertRules)), nil
}

// ListEventsRequest: list events request.
type ListEventsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// ProjectID: (Optional) ID of the Project containing the Audit Trail events.
	ProjectID *string `json:"-"`

	// OrganizationID: ID of the Organization containing the Audit Trail events.
	OrganizationID string `json:"-"`

	// ResourceType: (Optional) Type of the Scaleway resource.
	// Default value: unknown_type
	ResourceType ResourceType `json:"-"`

	// MethodName: (Optional) Name of the method of the API call performed.
	MethodName *string `json:"-"`

	// Status: (Optional) HTTP status code of the request. Returns either `200` if the request was successful or `403` if the permission was denied.
	Status *uint32 `json:"-"`

	// RecordedAfter: (Optional) The `recorded_after` parameter defines the earliest timestamp from which Audit Trail events are retrieved. Returns `one hour ago` by default.
	RecordedAfter *time.Time `json:"-"`

	// RecordedBefore: (Optional) The `recorded_before` parameter defines the latest timestamp up to which Audit Trail events are retrieved. Returns `now` by default.
	RecordedBefore *time.Time `json:"-"`

	// OrderBy: default value: recorded_at_desc
	OrderBy ListEventsRequestOrderBy `json:"-"`

	PageSize *uint32 `json:"-"`

	PageToken *string `json:"-"`

	// ProductName: (Optional) Name of the Scaleway product in a hyphenated format.
	ProductName *string `json:"-"`

	// ServiceName: (Optional) Name of the service of the API call performed.
	ServiceName *string `json:"-"`

	// ResourceID: (Optional) ID of the Scaleway resource.
	ResourceID *string `json:"-"`

	// PrincipalID: (Optional) ID of the User or IAM application at the origin of the event.
	PrincipalID *string `json:"-"`

	// SourceIP: (Optional) IP address at the origin of the event.
	SourceIP *string `json:"-"`
}

// ListEventsResponse: list events response.
type ListEventsResponse struct {
	// Events: single page of events matching the requested criteria.
	Events []*Event `json:"events"`

	// NextPageToken: page token to use in following calls to keep listing.
	NextPageToken *string `json:"next_page_token"`
}

// UnsafeNextPageToken should not be used
// Internal usage only
func (r *ListEventsResponse) UnsafeNextPageToken() *string {
	return r.NextPageToken
}

// ListExportJobsRequest: list export jobs request.
type ListExportJobsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: filter by Organization ID.
	OrganizationID string `json:"-"`

	// Name: (Optional) Filter by export name.
	Name *string `json:"-"`

	// Tags: (Optional) List of tags to filter on.
	Tags []string `json:"-"`

	Page *int32 `json:"-"`

	PageSize *uint32 `json:"-"`

	// OrderBy: default value: name_asc
	OrderBy ListExportJobsRequestOrderBy `json:"-"`
}

// ListExportJobsResponse: list export jobs response.
type ListExportJobsResponse struct {
	// ExportJobs: single page of export jobs matching the requested criteria.
	ExportJobs []*ExportJob `json:"export_jobs"`

	// TotalCount: total count of export jobs matching the requested criteria.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListExportJobsResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListExportJobsResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListExportJobsResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.ExportJobs = append(r.ExportJobs, results.ExportJobs...)
	r.TotalCount += uint64(len(results.ExportJobs))
	return uint64(len(results.ExportJobs)), nil
}

// ListProductsRequest: list products request.
type ListProductsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization containing the Audit Trail events.
	OrganizationID string `json:"organization_id"`
}

// ListProductsResponse: list products response.
type ListProductsResponse struct {
	// Products: list of all products integrated with Audit Trail.
	Products []*Product `json:"products"`

	// TotalCount: number of integrated products.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListProductsResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListProductsResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListProductsResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.Products = append(r.Products, results.Products...)
	r.TotalCount += uint64(len(results.Products))
	return uint64(len(results.Products)), nil
}

// ListSystemEventsRequest: list system events request.
type ListSystemEventsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization containing the Audit Trail system events.
	OrganizationID string `json:"-"`

	// RecordedAfter: (Optional) The `recorded_after` parameter defines the earliest timestamp from which Audit Trail system events are retrieved. Returns `one hour ago` by default.
	RecordedAfter *time.Time `json:"-"`

	// RecordedBefore: (Optional) The `recorded_before` parameter defines the latest timestamp up to which Audit Trail system events are retrieved. Returns `now` by default.
	RecordedBefore *time.Time `json:"-"`

	// OrderBy: default value: recorded_at_desc
	OrderBy ListSystemEventsRequestOrderBy `json:"-"`

	PageSize *uint32 `json:"-"`

	PageToken *string `json:"-"`
}

// ListSystemEventsResponse: list system events response.
type ListSystemEventsResponse struct {
	// Events: single page of system events matching the requested criteria.
	Events []*SystemEvent `json:"events"`

	// NextPageToken: page token to use in following calls to keep listing.
	NextPageToken *string `json:"next_page_token"`
}

// UnsafeNextPageToken should not be used
// Internal usage only
func (r *ListSystemEventsResponse) UnsafeNextPageToken() *string {
	return r.NextPageToken
}

// RetrieveAvailableFieldsForCustomAlertRulesRequest: retrieve available fields for custom alert rules request.
type RetrieveAvailableFieldsForCustomAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: region to target. If none is passed will use default region from the config.
	OrganizationID string `json:"organization_id"`
}

// RetrieveAvailableFieldsForCustomAlertRulesResponse: retrieve available fields for custom alert rules response.
type RetrieveAvailableFieldsForCustomAlertRulesResponse struct {
	// Fields: a list of fields that are authorized to be used in a CEL expression.
	Fields []*CustomAlertRuleField `json:"fields"`

	// TotalCount: number of fields.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *RetrieveAvailableFieldsForCustomAlertRulesResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *RetrieveAvailableFieldsForCustomAlertRulesResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*RetrieveAvailableFieldsForCustomAlertRulesResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.Fields = append(r.Fields, results.Fields...)
	r.TotalCount += uint64(len(results.Fields))
	return uint64(len(results.Fields)), nil
}

// SetEnabledAlertRulesRequest: set enabled alert rules request.
type SetEnabledAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// EnabledAlertRuleIDs: list of IDs of the rules that must be enabled after the update.
	EnabledAlertRuleIDs []string `json:"enabled_alert_rule_ids"`
}

// SetEnabledAlertRulesResponse: set enabled alert rules response.
type SetEnabledAlertRulesResponse struct {
	// AlertRules: list of the preconfigured rules that were enabled.
	AlertRules []*AlertRule `json:"alert_rules"`
}

// SetEnabledCustomAlertRulesRequest: set enabled custom alert rules request.
type SetEnabledCustomAlertRulesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// EnabledCustomAlertRuleIDs: list of IDs of the custom rules that must be enabled after the update.
	EnabledCustomAlertRuleIDs []string `json:"enabled_custom_alert_rule_ids"`
}

// SetEnabledCustomAlertRulesResponse: set enabled custom alert rules response.
type SetEnabledCustomAlertRulesResponse struct {
	// CustomAlertRules: list of the custom rules that were enabled.
	CustomAlertRules []*CustomAlertRule `json:"custom_alert_rules"`
}

// TestCustomAlertRuleRequest: test custom alert rule request.
type TestCustomAlertRuleRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization to target.
	OrganizationID string `json:"organization_id"`

	// Query: the Common Expression Language (CEL) string defining the logic for the alert rule.
	Query string `json:"query"`

	// EvaluationWindow: the duration of time over which to evaluate the rule (how far back to look for matching events).
	EvaluationWindow *scw.Duration `json:"evaluation_window,omitempty"`

	// Occurrences: the minimum number of matched occurrences required within the evaluation window to trigger the alert.
	Occurrences uint32 `json:"occurrences"`
}

// TestCustomAlertRuleResponse: test custom alert rule response.
type TestCustomAlertRuleResponse struct {
	// Firing: a false return value does not mean the alert rule is incorrect, only that it is not currently firing.
	Firing bool `json:"firing"`
}

// Trail: trail.
type Trail struct {
	// OrganizationID: ID of the Organization the trail belongs to.
	OrganizationID string `json:"organization_id"`

	// Cockpit: the Cockpit destination of the trail. When set, Audit Trail events are pushed to the targeted Cockpit project. When null, forwarding is disabled.
	Cockpit *TrailCockpit `json:"cockpit"`
}

// UpdateCustomAlertRuleRequest: update custom alert rule request.
type UpdateCustomAlertRuleRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// CustomAlertRuleID: ID of the custom alert rule to update.
	CustomAlertRuleID string `json:"-"`

	// Name: (Optional) New name for the custom alert rule.
	Name *string `json:"name,omitempty"`

	// Description: (Optional) New description for the custom alert rule.
	Description *string `json:"description,omitempty"`
}

// UpdateTrailRequest: update trail request.
type UpdateTrailRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// OrganizationID: ID of the Organization whose trail is to be updated.
	OrganizationID string `json:"-"`

	// Cockpit: an omitted or `null` `cockpit` clears the destination and disables forwarding.
	Cockpit *TrailCockpit `json:"cockpit,omitempty"`
}

// This API allows you to ensure accountability and security by recording events and changes performed within your Scaleway Organization.
type API struct {
	client *scw.Client
}

// NewAPI returns a API object from a Scaleway client.
func NewAPI(client *scw.Client) *API {
	return &API{
		client: client,
	}
}

func (s *API) Regions() []scw.Region {
	return []scw.Region{scw.RegionFrPar, scw.RegionNlAms}
}

// ListEvents: Retrieve the list of Audit Trail events for a Scaleway Organization and/or Project. You must specify the `organization_id` and optionally, the `project_id`.
func (s *API) ListEvents(req *ListEventsRequest, opts ...scw.RequestOption) (*ListEventsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "project_id", req.ProjectID)
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "resource_type", req.ResourceType)
	parameter.AddToQuery(query, "method_name", req.MethodName)
	parameter.AddToQuery(query, "status", req.Status)
	parameter.AddToQuery(query, "recorded_after", req.RecordedAfter)
	parameter.AddToQuery(query, "recorded_before", req.RecordedBefore)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "page_token", req.PageToken)
	parameter.AddToQuery(query, "product_name", req.ProductName)
	parameter.AddToQuery(query, "service_name", req.ServiceName)
	parameter.AddToQuery(query, "resource_id", req.ResourceID)
	parameter.AddToQuery(query, "principal_id", req.PrincipalID)
	parameter.AddToQuery(query, "source_ip", req.SourceIP)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/events",
		Query:  query,
	}

	var resp ListEventsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAuthenticationEvents: Retrieve the list of Audit Trail authentication events for a Scaleway Organization. You must specify the `organization_id`.
func (s *API) ListAuthenticationEvents(req *ListAuthenticationEventsRequest, opts ...scw.RequestOption) (*ListAuthenticationEventsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "recorded_after", req.RecordedAfter)
	parameter.AddToQuery(query, "recorded_before", req.RecordedBefore)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "page_token", req.PageToken)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/authentication-events",
		Query:  query,
	}

	var resp ListAuthenticationEventsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListSystemEvents: Retrieve the list of Audit Trail system events for a Scaleway Organization. You must specify the `organization_id`.
func (s *API) ListSystemEvents(req *ListSystemEventsRequest, opts ...scw.RequestOption) (*ListSystemEventsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "recorded_after", req.RecordedAfter)
	parameter.AddToQuery(query, "recorded_before", req.RecordedBefore)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "page_token", req.PageToken)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/system-events",
		Query:  query,
	}

	var resp ListSystemEventsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListCombinedEvents:
func (s *API) ListCombinedEvents(req *ListCombinedEventsRequest, opts ...scw.RequestOption) (*ListCombinedEventsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "project_id", req.ProjectID)
	parameter.AddToQuery(query, "resource_type", req.ResourceType)
	parameter.AddToQuery(query, "recorded_after", req.RecordedAfter)
	parameter.AddToQuery(query, "recorded_before", req.RecordedBefore)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "page_token", req.PageToken)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/combined-events",
		Query:  query,
	}

	var resp ListCombinedEventsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListProducts: Retrieve the list of Scaleway resources for which you have Audit Trail events.
func (s *API) ListProducts(req *ListProductsRequest, opts ...scw.RequestOption) (*ListProductsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/products",
		Query:  query,
	}

	var resp ListProductsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetLastEventsOverview:
func (s *API) GetLastEventsOverview(req *GetLastEventsOverviewRequest, opts ...scw.RequestOption) (*EventsOverview, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "project_id", req.ProjectID)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/last-events-overview",
		Query:  query,
	}

	var resp EventsOverview

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateExportJob: Create an export job for a specified organization. This allows you to export audit trail events to a destination, such as an S3 bucket. The request requires the organization ID, a name for the export, and a destination configuration.
func (s *API) CreateExportJob(req *CreateExportJobRequest, opts ...scw.RequestOption) (*ExportJob, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/export-jobs",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp ExportJob

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteExportJob: Deletes an export job for a specified id.
func (s *API) DeleteExportJob(req *DeleteExportJobRequest, opts ...scw.RequestOption) error {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.ExportJobID) == "" {
		return errors.New("field ExportJobID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/export-jobs/" + fmt.Sprint(req.ExportJobID) + "",
	}

	err = s.client.Do(scwReq, nil, opts...)
	if err != nil {
		return err
	}
	return nil
}

// ListExportJobs:
func (s *API) ListExportJobs(req *ListExportJobsRequest, opts ...scw.RequestOption) (*ListExportJobsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "name", req.Name)
	parameter.AddToQuery(query, "tags", req.Tags)
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "order_by", req.OrderBy)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/export-jobs",
		Query:  query,
	}

	var resp ListExportJobsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAlertRules: List alert rules for a specified organization and their current status (enabled or disabled).
func (s *API) ListAlertRules(req *ListAlertRulesRequest, opts ...scw.RequestOption) (*ListAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "status", req.Status)
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/alert-rules",
		Query:  query,
	}

	var resp ListAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListCustomAlertRules: List custom alert rules for a specified organization and their current status (enabled or disabled).
func (s *API) ListCustomAlertRules(req *ListCustomAlertRulesRequest, opts ...scw.RequestOption) (*ListCustomAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)
	parameter.AddToQuery(query, "status", req.Status)
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rules",
		Query:  query,
	}

	var resp ListCustomAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCustomAlertRule: Retrieve metadata for a specified custom alert rule using the `region` and `custom_alert_rule_id` parameters.
func (s *API) GetCustomAlertRule(req *GetCustomAlertRuleRequest, opts ...scw.RequestOption) (*CustomAlertRule, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.CustomAlertRuleID) == "" {
		return nil, errors.New("field CustomAlertRuleID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rules/" + fmt.Sprint(req.CustomAlertRuleID) + "",
	}

	var resp CustomAlertRule

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// WaitForCustomAlertRuleRequest is used by WaitForCustomAlertRule method.
type WaitForCustomAlertRuleRequest struct {
	Region            scw.Region
	CustomAlertRuleID string
	Timeout           *time.Duration
	RetryInterval     *time.Duration
}

// WaitForCustomAlertRule waits for the CustomAlertRule to reach a terminal state.
func (s *API) WaitForCustomAlertRule(req *WaitForCustomAlertRuleRequest, opts ...scw.RequestOption) (*CustomAlertRule, error) {
	timeout := defaultAuditTrailTimeout
	if req.Timeout != nil {
		timeout = *req.Timeout
	}

	retryInterval := defaultAuditTrailRetryInterval
	if req.RetryInterval != nil {
		retryInterval = *req.RetryInterval
	}
	transientStatuses := map[CustomAlertRuleStatus]struct{}{
		CustomAlertRuleStatusEnabling:  {},
		CustomAlertRuleStatusDisabling: {},
	}

	res, err := async.WaitSync(&async.WaitSyncConfig{
		Get: func() (any, bool, error) {
			res, err := s.GetCustomAlertRule(&GetCustomAlertRuleRequest{
				Region:            req.Region,
				CustomAlertRuleID: req.CustomAlertRuleID,
			}, opts...)
			if err != nil {
				return nil, false, err
			}

			_, isTransient := transientStatuses[res.Status]

			return res, !isTransient, nil
		},
		IntervalStrategy: async.LinearIntervalStrategy(retryInterval),
		Timeout:          timeout,
	})
	if err != nil {
		return nil, errors.Wrap(err, "waiting for CustomAlertRule failed")
	}

	return res.(*CustomAlertRule), nil
}

// EnableAlertRules: Enable alert rules for a specified organization. Enabled rules will trigger alerts when matching events occur.
func (s *API) EnableAlertRules(req *EnableAlertRulesRequest, opts ...scw.RequestOption) (*EnableAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/enable-alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp EnableAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// EnableCustomAlertRules: Enable custom alert rules for a specified organization. Enabled custom rules will trigger alerts when matching events occur.
func (s *API) EnableCustomAlertRules(req *EnableCustomAlertRulesRequest, opts ...scw.RequestOption) (*EnableCustomAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/enable-custom-alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp EnableCustomAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DisableAlertRules: Disable alert rules for a specified organization. Disabled rules will no longer trigger alerts when matching events occur.
func (s *API) DisableAlertRules(req *DisableAlertRulesRequest, opts ...scw.RequestOption) (*DisableAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/disable-alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp DisableAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DisableCustomAlertRules: Disable custom alert rules for a specified organization. Disabled rules will no longer trigger alerts when matching events occur.
func (s *API) DisableCustomAlertRules(req *DisableCustomAlertRulesRequest, opts ...scw.RequestOption) (*DisableCustomAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/disable-custom-alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp DisableCustomAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetEnabledAlertRules: Set the alert rules to enabled by replacing the set of enabled alert rules for a specified organization. The provided list defines the complete set of rules that should be enabled. Any previously enabled rule not included in the request will be disabled.
func (s *API) SetEnabledAlertRules(req *SetEnabledAlertRulesRequest, opts ...scw.RequestOption) (*SetEnabledAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "PATCH",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp SetEnabledAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetEnabledCustomAlertRules: Set the custom alert rules to enabled by replacing the set of enabled custom alert rules for a specified organization. The provided list defines the complete set of custom rules that should be enabled. Any previously enabled custom rule not included in the request will be disabled.
func (s *API) SetEnabledCustomAlertRules(req *SetEnabledCustomAlertRulesRequest, opts ...scw.RequestOption) (*SetEnabledCustomAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "PUT",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp SetEnabledCustomAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateCustomAlertRule: Create a custom alert rule in a given region specified by the `region` parameter.
func (s *API) CreateCustomAlertRule(req *CreateCustomAlertRuleRequest, opts ...scw.RequestOption) (*CustomAlertRule, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rules",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp CustomAlertRule

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateCustomAlertRule: Modify a custom alert rule's metadata including name and description, specified by the `alert_rule_id` and `region` parameters.
func (s *API) UpdateCustomAlertRule(req *UpdateCustomAlertRuleRequest, opts ...scw.RequestOption) (*CustomAlertRule, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.CustomAlertRuleID) == "" {
		return nil, errors.New("field CustomAlertRuleID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "PATCH",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rules/" + fmt.Sprint(req.CustomAlertRuleID) + "",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp CustomAlertRule

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteCustomAlertRule: Permanently delete a custom alert rule specified by the `region` and `alert_rule_id` parameters. This action is irreversible.
func (s *API) DeleteCustomAlertRule(req *DeleteCustomAlertRuleRequest, opts ...scw.RequestOption) error {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.CustomAlertRuleID) == "" {
		return errors.New("field CustomAlertRuleID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rules/" + fmt.Sprint(req.CustomAlertRuleID) + "",
	}

	err = s.client.Do(scwReq, nil, opts...)
	if err != nil {
		return err
	}
	return nil
}

// TestCustomAlertRule: Test whether a custom alert rule's condition is currently satisfied, without needing to create or enable it.
func (s *API) TestCustomAlertRule(req *TestCustomAlertRuleRequest, opts ...scw.RequestOption) (*TestCustomAlertRuleResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/test-custom-alert-rule",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp TestCustomAlertRuleResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetrieveAvailableFieldsForCustomAlertRules: Retrieve all available fields that can be used to construct Common Expression Language (CEL) queries for custom alert rules.
func (s *API) RetrieveAvailableFieldsForCustomAlertRules(req *RetrieveAvailableFieldsForCustomAlertRulesRequest, opts ...scw.RequestOption) (*RetrieveAvailableFieldsForCustomAlertRulesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	query := url.Values{}
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/custom-alert-rule-fields",
		Query:  query,
	}

	var resp RetrieveAvailableFieldsForCustomAlertRulesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTrail: Retrieve the trail of a specified Organization, including Cockpit's target Project ID to which Audit Trail events are pushed. You must specify the `organization_id`.
func (s *API) GetTrail(req *GetTrailRequest, opts ...scw.RequestOption) (*Trail, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.OrganizationID) == "" {
		return nil, errors.New("field OrganizationID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/trails/" + fmt.Sprint(req.OrganizationID) + "",
	}

	var resp Trail

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateTrail: Update the trail of a specified Organization. Set the `cockpit` destination to change the `target_project_id` to which Audit Trail events are pushed. An omitted or `null` `cockpit` clears the destination and disables forwarding.
func (s *API) UpdateTrail(req *UpdateTrailRequest, opts ...scw.RequestOption) (*Trail, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.OrganizationID == "" {
		defaultOrganizationID, _ := s.client.GetDefaultOrganizationID()
		req.OrganizationID = defaultOrganizationID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.OrganizationID) == "" {
		return nil, errors.New("field OrganizationID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "PATCH",
		Path:   "/audit-trail/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/trails/" + fmt.Sprint(req.OrganizationID) + "",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp Trail

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

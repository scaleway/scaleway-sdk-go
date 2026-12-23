// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

// Package artifactregistry provides methods and message types of the artifactregistry v1alpha1 API.
package artifactregistry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/scaleway/scaleway-sdk-go/errors"
	"github.com/scaleway/scaleway-sdk-go/internal/async"
	"github.com/scaleway/scaleway-sdk-go/marshaler"
	"github.com/scaleway/scaleway-sdk-go/namegenerator"
	"github.com/scaleway/scaleway-sdk-go/parameter"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

const (
	defaultArtifactregistryRetryInterval = 15 * time.Second
	defaultArtifactregistryTimeout       = 5 * time.Minute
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

type ArtifactStatus string

const (
	ArtifactStatusUnknownStatus = ArtifactStatus("unknown_status")
	ArtifactStatusReady         = ArtifactStatus("ready")
	ArtifactStatusLocked        = ArtifactStatus("locked")
)

func (enum ArtifactStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(ArtifactStatusUnknownStatus)
	}
	return string(enum)
}

func (enum ArtifactStatus) Values() []ArtifactStatus {
	return []ArtifactStatus{
		"unknown_status",
		"ready",
		"locked",
	}
}

func (enum ArtifactStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ArtifactStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ArtifactStatus(ArtifactStatus(tmp).String())
	return nil
}

type ListArtifactsRequestOrderBy string

const (
	ListArtifactsRequestOrderByCreatedAtAsc  = ListArtifactsRequestOrderBy("created_at_asc")
	ListArtifactsRequestOrderByCreatedAtDesc = ListArtifactsRequestOrderBy("created_at_desc")
	ListArtifactsRequestOrderByNameAsc       = ListArtifactsRequestOrderBy("name_asc")
	ListArtifactsRequestOrderByNameDesc      = ListArtifactsRequestOrderBy("name_desc")
)

func (enum ListArtifactsRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListArtifactsRequestOrderByCreatedAtAsc)
	}
	return string(enum)
}

func (enum ListArtifactsRequestOrderBy) Values() []ListArtifactsRequestOrderBy {
	return []ListArtifactsRequestOrderBy{
		"created_at_asc",
		"created_at_desc",
		"name_asc",
		"name_desc",
	}
}

func (enum ListArtifactsRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListArtifactsRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListArtifactsRequestOrderBy(ListArtifactsRequestOrderBy(tmp).String())
	return nil
}

type ListArtifactsRequestTagsFilter string

const (
	ListArtifactsRequestTagsFilterAll          = ListArtifactsRequestTagsFilter("all")
	ListArtifactsRequestTagsFilterTaggedOnly   = ListArtifactsRequestTagsFilter("tagged_only")
	ListArtifactsRequestTagsFilterUntaggedOnly = ListArtifactsRequestTagsFilter("untagged_only")
)

func (enum ListArtifactsRequestTagsFilter) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListArtifactsRequestTagsFilterAll)
	}
	return string(enum)
}

func (enum ListArtifactsRequestTagsFilter) Values() []ListArtifactsRequestTagsFilter {
	return []ListArtifactsRequestTagsFilter{
		"all",
		"tagged_only",
		"untagged_only",
	}
}

func (enum ListArtifactsRequestTagsFilter) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListArtifactsRequestTagsFilter) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListArtifactsRequestTagsFilter(ListArtifactsRequestTagsFilter(tmp).String())
	return nil
}

type ListNamespacesRequestOrderBy string

const (
	ListNamespacesRequestOrderByCreatedAtAsc  = ListNamespacesRequestOrderBy("created_at_asc")
	ListNamespacesRequestOrderByCreatedAtDesc = ListNamespacesRequestOrderBy("created_at_desc")
	ListNamespacesRequestOrderByNameAsc       = ListNamespacesRequestOrderBy("name_asc")
	ListNamespacesRequestOrderByNameDesc      = ListNamespacesRequestOrderBy("name_desc")
)

func (enum ListNamespacesRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListNamespacesRequestOrderByCreatedAtAsc)
	}
	return string(enum)
}

func (enum ListNamespacesRequestOrderBy) Values() []ListNamespacesRequestOrderBy {
	return []ListNamespacesRequestOrderBy{
		"created_at_asc",
		"created_at_desc",
		"name_asc",
		"name_desc",
	}
}

func (enum ListNamespacesRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListNamespacesRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListNamespacesRequestOrderBy(ListNamespacesRequestOrderBy(tmp).String())
	return nil
}

type ListRegistriesRequestOrderBy string

const (
	ListRegistriesRequestOrderByCreatedAtAsc  = ListRegistriesRequestOrderBy("created_at_asc")
	ListRegistriesRequestOrderByCreatedAtDesc = ListRegistriesRequestOrderBy("created_at_desc")
	ListRegistriesRequestOrderByNameAsc       = ListRegistriesRequestOrderBy("name_asc")
	ListRegistriesRequestOrderByNameDesc      = ListRegistriesRequestOrderBy("name_desc")
)

func (enum ListRegistriesRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListRegistriesRequestOrderByCreatedAtAsc)
	}
	return string(enum)
}

func (enum ListRegistriesRequestOrderBy) Values() []ListRegistriesRequestOrderBy {
	return []ListRegistriesRequestOrderBy{
		"created_at_asc",
		"created_at_desc",
		"name_asc",
		"name_desc",
	}
}

func (enum ListRegistriesRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListRegistriesRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListRegistriesRequestOrderBy(ListRegistriesRequestOrderBy(tmp).String())
	return nil
}

type ListRepositoriesRequestOrderBy string

const (
	ListRepositoriesRequestOrderByCreatedAtAsc  = ListRepositoriesRequestOrderBy("created_at_asc")
	ListRepositoriesRequestOrderByCreatedAtDesc = ListRepositoriesRequestOrderBy("created_at_desc")
	ListRepositoriesRequestOrderByNameAsc       = ListRepositoriesRequestOrderBy("name_asc")
	ListRepositoriesRequestOrderByNameDesc      = ListRepositoriesRequestOrderBy("name_desc")
)

func (enum ListRepositoriesRequestOrderBy) String() string {
	if enum == "" {
		// return default value if empty
		return string(ListRepositoriesRequestOrderByCreatedAtAsc)
	}
	return string(enum)
}

func (enum ListRepositoriesRequestOrderBy) Values() []ListRepositoriesRequestOrderBy {
	return []ListRepositoriesRequestOrderBy{
		"created_at_asc",
		"created_at_desc",
		"name_asc",
		"name_desc",
	}
}

func (enum ListRepositoriesRequestOrderBy) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *ListRepositoriesRequestOrderBy) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = ListRepositoriesRequestOrderBy(ListRepositoriesRequestOrderBy(tmp).String())
	return nil
}

type NamespaceStatus string

const (
	NamespaceStatusUnknownStatus = NamespaceStatus("unknown_status")
	NamespaceStatusReady         = NamespaceStatus("ready")
	NamespaceStatusDeleting      = NamespaceStatus("deleting")
	NamespaceStatusLocked        = NamespaceStatus("locked")
	NamespaceStatusKeyRotating   = NamespaceStatus("key_rotating")
)

func (enum NamespaceStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(NamespaceStatusUnknownStatus)
	}
	return string(enum)
}

func (enum NamespaceStatus) Values() []NamespaceStatus {
	return []NamespaceStatus{
		"unknown_status",
		"ready",
		"deleting",
		"locked",
		"key_rotating",
	}
}

func (enum NamespaceStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *NamespaceStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = NamespaceStatus(NamespaceStatus(tmp).String())
	return nil
}

type RegistryStatus string

const (
	RegistryStatusUnknownStatus = RegistryStatus("unknown_status")
	RegistryStatusReady         = RegistryStatus("ready")
	RegistryStatusDeleting      = RegistryStatus("deleting")
	RegistryStatusLocked        = RegistryStatus("locked")
)

func (enum RegistryStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(RegistryStatusUnknownStatus)
	}
	return string(enum)
}

func (enum RegistryStatus) Values() []RegistryStatus {
	return []RegistryStatus{
		"unknown_status",
		"ready",
		"deleting",
		"locked",
	}
}

func (enum RegistryStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *RegistryStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = RegistryStatus(RegistryStatus(tmp).String())
	return nil
}

type RepositoryStatus string

const (
	RepositoryStatusUnknownStatus = RepositoryStatus("unknown_status")
	RepositoryStatusReady         = RepositoryStatus("ready")
	RepositoryStatusLocked        = RepositoryStatus("locked")
)

func (enum RepositoryStatus) String() string {
	if enum == "" {
		// return default value if empty
		return string(RepositoryStatusUnknownStatus)
	}
	return string(enum)
}

func (enum RepositoryStatus) Values() []RepositoryStatus {
	return []RepositoryStatus{
		"unknown_status",
		"ready",
		"locked",
	}
}

func (enum RepositoryStatus) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, enum)), nil
}

func (enum *RepositoryStatus) UnmarshalJSON(data []byte) error {
	tmp := ""

	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	*enum = RepositoryStatus(RepositoryStatus(tmp).String())
	return nil
}

// Artifact: artifact.
type Artifact struct {
	// ID: artifact ID.
	ID string `json:"id"`

	// RepositoryID: ID of the Repository the artifact is bound to.
	RepositoryID string `json:"repository_id"`

	// Name: the full path name that identify the artifact.
	Name string `json:"name"`

	// Digest: digest of the artifact.
	Digest string `json:"digest"`

	// Size: size of the artifact.
	Size scw.Size `json:"size"`

	// Status: artifact status.
	// Default value: unknown_status
	Status ArtifactStatus `json:"status"`

	// CreatedAt: date and time of creation.
	CreatedAt *time.Time `json:"created_at"`

	// Region: region.
	Region scw.Region `json:"region"`

	// Tags: list of bound tags.
	Tags []string `json:"tags"`

	// Srn: the SRN of the artifact.
	Srn string `json:"srn"`
}

// Namespace: namespace.
type Namespace struct {
	// ID: namespace ID.
	ID string `json:"id"`

	// Name: namespace name, unique in a registry_id.
	Name string `json:"name"`

	// Description: description of the namespace.
	Description string `json:"description"`

	// Status: namespace status.
	// Default value: unknown_status
	Status NamespaceStatus `json:"status"`

	// CreatedAt: date and time of creation.
	CreatedAt *time.Time `json:"created_at"`

	// UpdatedAt: date and time of last update.
	UpdatedAt *time.Time `json:"updated_at"`

	// KmsKeyID: the KMS Key ID used to encrypt the data.
	KmsKeyID *string `json:"kms_key_id"`

	// Region: region.
	Region scw.Region `json:"region"`

	// Srn: the SRN of the namespace.
	Srn string `json:"srn"`

	// RegistryID: registry ID the namespace belongs to.
	RegistryID string `json:"registry_id"`

	// Size: namespace total size in bytes; the cumulated repositories size.
	Size scw.Size `json:"size"`
}

// Registry: registry.
type Registry struct {
	// ID: registry ID.
	ID string `json:"id"`

	// Name: registry name, unique in a project_id.
	Name string `json:"name"`

	// Description: description of the registry.
	Description string `json:"description"`

	// Status: registry status.
	// Default value: unknown_status
	Status RegistryStatus `json:"status"`

	// CreatedAt: date and time of creation.
	CreatedAt *time.Time `json:"created_at"`

	// UpdatedAt: date and time of last update.
	UpdatedAt *time.Time `json:"updated_at"`

	// DefaultKmsKeyID: the KMS Key ID used by the namespaces to encrypt the data.
	DefaultKmsKeyID *string `json:"default_kms_key_id"`

	// Hostname: the hostname of the registry.
	Hostname string `json:"hostname"`

	// Region: region.
	Region scw.Region `json:"region"`

	// Srn: the SRN of the registry.
	Srn string `json:"srn"`

	// ProjectID: project ID the registry belongs to.
	ProjectID string `json:"project_id"`

	// OrganizationID: organization ID the registry belongs to.
	OrganizationID string `json:"organization_id"`

	// Size: registry total size in bytes; the cumulated namespaces size.
	Size scw.Size `json:"size"`
}

// Repository: repository.
type Repository struct {
	// ID: repository ID.
	ID string `json:"id"`

	// Name: repository name.
	Name string `json:"name"`

	// NamespaceID: namespace ID in which the repository is located into.
	NamespaceID string `json:"namespace_id"`

	// Status: repository status.
	// Default value: unknown_status
	Status RepositoryStatus `json:"status"`

	// Size: repository total size in bytes.
	Size scw.Size `json:"size"`

	// CreatedAt: date on which the repository was created.
	CreatedAt *time.Time `json:"created_at"`

	// UpdatedAt: date on which the repository was last updated.
	UpdatedAt *time.Time `json:"updated_at"`

	// Region: region.
	Region scw.Region `json:"region"`

	// Srn: the SRN of the repository.
	Srn string `json:"srn"`
}

// CreateArtifactTagRequest: create artifact tag request.
type CreateArtifactTagRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// ArtifactID: ID of the artifact to attach the tag to.
	ArtifactID string `json:"-"`

	// Name: name of the tag.
	Name string `json:"name"`
}

// CreateNamespaceRequest: create namespace request.
type CreateNamespaceRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// Name: namespace name.
	Name string `json:"name"`

	// Description: namespace description.
	Description *string `json:"description,omitempty"`

	// KmsKeyID: the KMS Key ID used to encrypt the data.
	KmsKeyID *string `json:"kms_key_id,omitempty"`

	// RegistryID: registry ID the namespace belongs to.
	RegistryID string `json:"registry_id"`
}

// CreateRegistryRequest: create registry request.
type CreateRegistryRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// Name: registry name.
	Name string `json:"name"`

	// Description: registry description.
	Description *string `json:"description,omitempty"`

	// ProjectID: project ID on which the registry will be created.
	ProjectID string `json:"project_id"`

	// DefaultKmsKeyID: the default KMS Key ID populated to namespaces.
	DefaultKmsKeyID *string `json:"default_kms_key_id,omitempty"`
}

// DeleteArtifactTagsRequest: delete artifact tags request.
type DeleteArtifactTagsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// ArtifactID: ID of the artifact to detach the tag from.
	ArtifactID string `json:"-"`

	// Names: names of the tags to delete.
	Names []string `json:"names"`
}

// DeleteArtifactsRequest: delete artifacts request.
type DeleteArtifactsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	ArtifactIDs []string `json:"artifact_ids"`
}

// DeleteNamespaceRequest: delete namespace request.
type DeleteNamespaceRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// NamespaceID: ID of the namespace to delete.
	NamespaceID string `json:"-"`
}

// DeleteRegistryRequest: delete registry request.
type DeleteRegistryRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// RegistryID: ID of the registry to delete.
	RegistryID string `json:"-"`
}

// DeleteRepositoryRequest: delete repository request.
type DeleteRepositoryRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// RepositoryID: ID of the repository to delete.
	RepositoryID string `json:"-"`
}

// GetArtifactRequest: get artifact request.
type GetArtifactRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// ArtifactID: ID of the artifact to get.
	ArtifactID string `json:"-"`
}

// GetNamespaceRequest: get namespace request.
type GetNamespaceRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// NamespaceID: ID of the namespace to get.
	NamespaceID string `json:"-"`
}

// GetRegistryRequest: get registry request.
type GetRegistryRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// RegistryID: ID of the registry to get.
	RegistryID string `json:"-"`
}

// GetRepositoryRequest: get repository request.
type GetRepositoryRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// RepositoryID: ID of the repository to get.
	RepositoryID string `json:"-"`
}

// ListArtifactsRequest: list artifacts request.
type ListArtifactsRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// Page: page number to return for artifacts, from the paginated results.
	Page *int32 `json:"-"`

	// PageSize: maximum number of artifacts per page.
	PageSize *uint32 `json:"-"`

	// OrderBy: sort order of returned artifacts, defaults to `created_at_asc`.
	// Default value: created_at_asc
	OrderBy ListArtifactsRequestOrderBy `json:"-"`

	// RepositoryID: repository ID on which to filter the returned artifacts.
	RepositoryID string `json:"-"`

	// TagsFilter: filter on artifacts that are tagged or untagged (sha256 addressed).
	// Default value: all
	TagsFilter ListArtifactsRequestTagsFilter `json:"-"`
}

// ListArtifactsResponse: list artifacts response.
type ListArtifactsResponse struct {
	// Artifacts: paginated list of artifacts that match the selected filters.
	Artifacts []*Artifact `json:"artifacts"`

	// TotalCount: total number of artifacts that match the selected filters.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListArtifactsResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListArtifactsResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListArtifactsResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.Artifacts = append(r.Artifacts, results.Artifacts...)
	r.TotalCount += uint64(len(results.Artifacts))
	return uint64(len(results.Artifacts)), nil
}

// ListNamespacesRequest: list namespaces request.
type ListNamespacesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// Page: page number to return for namespaces, from the paginated results.
	Page *int32 `json:"-"`

	// PageSize: maximum number of namespaces per page.
	PageSize *uint32 `json:"-"`

	// OrderBy: sort order of returned namespaces, defaults to `created_at_asc`.
	// Default value: created_at_asc
	OrderBy ListNamespacesRequestOrderBy `json:"-"`

	// Name: name on which to filter the returned namespaces (partial match).
	Name *string `json:"-"`

	// RegistryID: registry ID the namespace belongs to.
	RegistryID string `json:"-"`
}

// ListNamespacesResponse: list namespaces response.
type ListNamespacesResponse struct {
	// Namespaces: paginated list of namespaces that match the selected filters.
	Namespaces []*Namespace `json:"namespaces"`

	// TotalCount: total number of namespaces that match the selected filters.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListNamespacesResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListNamespacesResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListNamespacesResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.Namespaces = append(r.Namespaces, results.Namespaces...)
	r.TotalCount += uint64(len(results.Namespaces))
	return uint64(len(results.Namespaces)), nil
}

// ListRegistriesRequest: list registries request.
type ListRegistriesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// Page: page number to return for registries, from the paginated results.
	Page *int32 `json:"-"`

	// PageSize: maximum number of registries per page.
	PageSize *uint32 `json:"-"`

	// OrderBy: sort order of returned registries, defaults to `created_at_asc`.
	// Default value: created_at_asc
	OrderBy ListRegistriesRequestOrderBy `json:"-"`

	// Name: name on which to filter the returned registries (partial match).
	Name *string `json:"-"`

	// ProjectID: project ID on which to filter on.
	// Precisely one of ProjectID, OrganizationID must be set.
	ProjectID *string `json:"project_id,omitempty"`

	// OrganizationID: organization ID on which to filter on.
	// Precisely one of ProjectID, OrganizationID must be set.
	OrganizationID *string `json:"organization_id,omitempty"`
}

// ListRegistriesResponse: list registries response.
type ListRegistriesResponse struct {
	// Registries: paginated list of registries that match the selected filters.
	Registries []*Registry `json:"registries"`

	// TotalCount: total number of registries that match the selected filters.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListRegistriesResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListRegistriesResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListRegistriesResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.Registries = append(r.Registries, results.Registries...)
	r.TotalCount += uint64(len(results.Registries))
	return uint64(len(results.Registries)), nil
}

// ListRepositoriesRequest: list repositories request.
type ListRepositoriesRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// Page: page number to return for repositories, from the paginated results.
	Page *int32 `json:"-"`

	// PageSize: maximum number of repositories per page.
	PageSize *uint32 `json:"-"`

	// OrderBy: sort order of returned repositories, defaults to `created_at_asc`.
	// Default value: created_at_asc
	OrderBy ListRepositoriesRequestOrderBy `json:"-"`

	// NamespaceID: namespace ID on which to filter the returned repositories.
	NamespaceID string `json:"-"`

	// Name: name on which to filter the returned repositories (partial match).
	Name *string `json:"-"`
}

// ListRepositoriesResponse: list repositories response.
type ListRepositoriesResponse struct {
	// Repositories: paginated list of repositories that match the selected filters.
	Repositories []*Repository `json:"repositories"`

	// TotalCount: total number of repositories that match the selected filters.
	TotalCount uint64 `json:"total_count"`
}

// UnsafeGetTotalCount should not be used
// Internal usage only
func (r *ListRepositoriesResponse) UnsafeGetTotalCount() uint64 {
	return r.TotalCount
}

// UnsafeAppend should not be used
// Internal usage only
func (r *ListRepositoriesResponse) UnsafeAppend(res any) (uint64, error) {
	results, ok := res.(*ListRepositoriesResponse)
	if !ok {
		return 0, errors.New("%T type cannot be appended to type %T", res, r)
	}

	r.Repositories = append(r.Repositories, results.Repositories...)
	r.TotalCount += uint64(len(results.Repositories))
	return uint64(len(results.Repositories)), nil
}

// UpdateNamespaceRequest: update namespace request.
type UpdateNamespaceRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// NamespaceID: ID of the namespace to update.
	NamespaceID string `json:"-"`

	// Description: namespace description.
	Description *string `json:"description,omitempty"`

	// KmsKeyID: the KMS Key ID used to encrypt the data.
	KmsKeyID *string `json:"kms_key_id,omitempty"`
}

// UpdateRegistryRequest: update registry request.
type UpdateRegistryRequest struct {
	// Region: region to target. If none is passed will use default region from the config.
	Region scw.Region `json:"-"`

	// RegistryID: ID of the registry to update.
	RegistryID string `json:"-"`

	// Description: registry description.
	Description *string `json:"description,omitempty"`

	// DefaultKmsKeyID: the default KMS Key ID populated to namespaces.
	DefaultKmsKeyID *string `json:"default_kms_key_id,omitempty"`
}

// This API allows you to manage your OCI compliant resources, containers, helm charts...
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
	return []scw.Region{scw.RegionItMil}
}

// ListRegistries: List all registries for an organization.
func (s *API) ListRegistries(req *ListRegistriesRequest, opts ...scw.RequestOption) (*ListRegistriesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	defaultProjectID, exist := s.client.GetDefaultProjectID()
	if exist && req.ProjectID == nil && req.OrganizationID == nil {
		req.ProjectID = &defaultProjectID
	}

	defaultOrganizationID, exist := s.client.GetDefaultOrganizationID()
	if exist && req.ProjectID == nil && req.OrganizationID == nil {
		req.OrganizationID = &defaultOrganizationID
	}

	query := url.Values{}
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "name", req.Name)
	parameter.AddToQuery(query, "project_id", req.ProjectID)
	parameter.AddToQuery(query, "organization_id", req.OrganizationID)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/registries",
		Query:  query,
	}

	var resp ListRegistriesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetRegistry: Retrieve information about a given registry.
func (s *API) GetRegistry(req *GetRegistryRequest, opts ...scw.RequestOption) (*Registry, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.RegistryID) == "" {
		return nil, errors.New("field RegistryID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/registries/" + fmt.Sprint(req.RegistryID) + "",
	}

	var resp Registry

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// WaitForRegistryRequest is used by WaitForRegistry method.
type WaitForRegistryRequest struct {
	Region        scw.Region
	RegistryID    string
	Timeout       *time.Duration
	RetryInterval *time.Duration
}

// WaitForRegistry waits for the Registry to reach a terminal state.
func (s *API) WaitForRegistry(req *WaitForRegistryRequest, opts ...scw.RequestOption) (*Registry, error) {
	timeout := defaultArtifactregistryTimeout
	if req.Timeout != nil {
		timeout = *req.Timeout
	}

	retryInterval := defaultArtifactregistryRetryInterval
	if req.RetryInterval != nil {
		retryInterval = *req.RetryInterval
	}
	transientStatuses := map[RegistryStatus]struct{}{
		RegistryStatusDeleting: {},
	}

	res, err := async.WaitSync(&async.WaitSyncConfig{
		Get: func() (any, bool, error) {
			res, err := s.GetRegistry(&GetRegistryRequest{
				Region:     req.Region,
				RegistryID: req.RegistryID,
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
		return nil, errors.Wrap(err, "waiting for Registry failed")
	}

	return res.(*Registry), nil
}

// CreateRegistry: Create a new registry. You must specify the `name` and the `project_id`.
func (s *API) CreateRegistry(req *CreateRegistryRequest, opts ...scw.RequestOption) (*Registry, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if req.ProjectID == "" {
		defaultProjectID, _ := s.client.GetDefaultProjectID()
		req.ProjectID = defaultProjectID
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/registries",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp Registry

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateRegistry: Update properties for a given registry.
func (s *API) UpdateRegistry(req *UpdateRegistryRequest, opts ...scw.RequestOption) (*Registry, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.RegistryID) == "" {
		return nil, errors.New("field RegistryID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "PATCH",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/registries/" + fmt.Sprint(req.RegistryID) + "",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp Registry

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteRegistry: Delete a given registry and all the namespaces it contains.
func (s *API) DeleteRegistry(req *DeleteRegistryRequest, opts ...scw.RequestOption) (*Registry, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.RegistryID) == "" {
		return nil, errors.New("field RegistryID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/registries/" + fmt.Sprint(req.RegistryID) + "",
	}

	var resp Registry

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListNamespaces: List all namespaces for a registry.
func (s *API) ListNamespaces(req *ListNamespacesRequest, opts ...scw.RequestOption) (*ListNamespacesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "name", req.Name)
	parameter.AddToQuery(query, "registry_id", req.RegistryID)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/namespaces",
		Query:  query,
	}

	var resp ListNamespacesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetNamespace: Retrieve information about a given namespace.
func (s *API) GetNamespace(req *GetNamespaceRequest, opts ...scw.RequestOption) (*Namespace, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.NamespaceID) == "" {
		return nil, errors.New("field NamespaceID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/namespaces/" + fmt.Sprint(req.NamespaceID) + "",
	}

	var resp Namespace

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// WaitForNamespaceRequest is used by WaitForNamespace method.
type WaitForNamespaceRequest struct {
	Region        scw.Region
	NamespaceID   string
	Timeout       *time.Duration
	RetryInterval *time.Duration
}

// WaitForNamespace waits for the Namespace to reach a terminal state.
func (s *API) WaitForNamespace(req *WaitForNamespaceRequest, opts ...scw.RequestOption) (*Namespace, error) {
	timeout := defaultArtifactregistryTimeout
	if req.Timeout != nil {
		timeout = *req.Timeout
	}

	retryInterval := defaultArtifactregistryRetryInterval
	if req.RetryInterval != nil {
		retryInterval = *req.RetryInterval
	}
	transientStatuses := map[NamespaceStatus]struct{}{
		NamespaceStatusDeleting:    {},
		NamespaceStatusKeyRotating: {},
	}

	res, err := async.WaitSync(&async.WaitSyncConfig{
		Get: func() (any, bool, error) {
			res, err := s.GetNamespace(&GetNamespaceRequest{
				Region:      req.Region,
				NamespaceID: req.NamespaceID,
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
		return nil, errors.Wrap(err, "waiting for Namespace failed")
	}

	return res.(*Namespace), nil
}

// CreateNamespace: Create a new Artifact Registry namespace. You must specify the `name` and the `registry_id`.
func (s *API) CreateNamespace(req *CreateNamespaceRequest, opts ...scw.RequestOption) (*Namespace, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/namespaces",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp Namespace

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateNamespace: Update properties for a given namespace.
func (s *API) UpdateNamespace(req *UpdateNamespaceRequest, opts ...scw.RequestOption) (*Namespace, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.NamespaceID) == "" {
		return nil, errors.New("field NamespaceID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "PATCH",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/namespaces/" + fmt.Sprint(req.NamespaceID) + "",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp Namespace

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteNamespace: Delete a given namespace and all the repositories it contains.
func (s *API) DeleteNamespace(req *DeleteNamespaceRequest, opts ...scw.RequestOption) (*Namespace, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.NamespaceID) == "" {
		return nil, errors.New("field NamespaceID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/namespaces/" + fmt.Sprint(req.NamespaceID) + "",
	}

	var resp Namespace

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListRepositories: List Repositories.
func (s *API) ListRepositories(req *ListRepositoriesRequest, opts ...scw.RequestOption) (*ListRepositoriesResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "namespace_id", req.NamespaceID)
	parameter.AddToQuery(query, "name", req.Name)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/repositories",
		Query:  query,
	}

	var resp ListRepositoriesResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetRepository: Retrieve information about a given OCI repository.
func (s *API) GetRepository(req *GetRepositoryRequest, opts ...scw.RequestOption) (*Repository, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.RepositoryID) == "" {
		return nil, errors.New("field RepositoryID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/repositories/" + fmt.Sprint(req.RepositoryID) + "",
	}

	var resp Repository

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteRepository: Delete a given repository and all its associated artifacts.
func (s *API) DeleteRepository(req *DeleteRepositoryRequest, opts ...scw.RequestOption) (*Repository, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.RepositoryID) == "" {
		return nil, errors.New("field RepositoryID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/repositories/" + fmt.Sprint(req.RepositoryID) + "",
	}

	var resp Repository

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListArtifacts: List Artifacts.
func (s *API) ListArtifacts(req *ListArtifactsRequest, opts ...scw.RequestOption) (*ListArtifactsResponse, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	defaultPageSize, exist := s.client.GetDefaultPageSize()
	if (req.PageSize == nil || *req.PageSize == 0) && exist {
		req.PageSize = &defaultPageSize
	}

	query := url.Values{}
	parameter.AddToQuery(query, "page", req.Page)
	parameter.AddToQuery(query, "page_size", req.PageSize)
	parameter.AddToQuery(query, "order_by", req.OrderBy)
	parameter.AddToQuery(query, "repository_id", req.RepositoryID)
	parameter.AddToQuery(query, "tags_filter", req.TagsFilter)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/artifacts",
		Query:  query,
	}

	var resp ListArtifactsResponse

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetArtifact: Retrieve information about a given artifact.
func (s *API) GetArtifact(req *GetArtifactRequest, opts ...scw.RequestOption) (*Artifact, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.ArtifactID) == "" {
		return nil, errors.New("field ArtifactID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "GET",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/artifacts/" + fmt.Sprint(req.ArtifactID) + "",
	}

	var resp Artifact

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteArtifacts: Delete one or many artifact(s), all its/their associated tags and all its/their associated blobs.
func (s *API) DeleteArtifacts(req *DeleteArtifactsRequest, opts ...scw.RequestOption) error {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	query := url.Values{}
	parameter.AddToQuery(query, "artifact_ids", req.ArtifactIDs)

	if fmt.Sprint(req.Region) == "" {
		return errors.New("field Region cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/artifacts",
		Query:  query,
	}

	err = s.client.Do(scwReq, nil, opts...)
	if err != nil {
		return err
	}
	return nil
}

// CreateArtifactTag: Bind a given tag name to an artifact.
func (s *API) CreateArtifactTag(req *CreateArtifactTagRequest, opts ...scw.RequestOption) (*Artifact, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.ArtifactID) == "" {
		return nil, errors.New("field ArtifactID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "POST",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/artifacts/" + fmt.Sprint(req.ArtifactID) + "/tags",
	}

	err = scwReq.SetBody(req)
	if err != nil {
		return nil, err
	}

	var resp Artifact

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteArtifactTags: The artifact is not deleted.
func (s *API) DeleteArtifactTags(req *DeleteArtifactTagsRequest, opts ...scw.RequestOption) (*Artifact, error) {
	var err error

	if req.Region == "" {
		defaultRegion, _ := s.client.GetDefaultRegion()
		req.Region = defaultRegion
	}

	query := url.Values{}
	parameter.AddToQuery(query, "names", req.Names)

	if fmt.Sprint(req.Region) == "" {
		return nil, errors.New("field Region cannot be empty in request")
	}

	if fmt.Sprint(req.ArtifactID) == "" {
		return nil, errors.New("field ArtifactID cannot be empty in request")
	}

	scwReq := &scw.ScalewayRequest{
		Method: "DELETE",
		Path:   "/artifact-registry/v1alpha1/regions/" + fmt.Sprint(req.Region) + "/artifacts/" + fmt.Sprint(req.ArtifactID) + "/tags",
		Query:  query,
	}

	var resp Artifact

	err = s.client.Do(scwReq, &resp, opts...)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

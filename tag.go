package myrasec

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getTagMethods returns Tag related API calls
func getTagMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"getTag": {
			Name:               "getTag",
			Action:             "tags/%d",
			Method:             http.MethodGet,
			Result:             Tag{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"listTags": {
			Name:   "listTags",
			Action: "tags",
			Method: http.MethodGet,
			Result: []Tag{},
		},
		"listTagsBySubDomainName": {
			Name:   "listTagsBySubDomainName",
			Action: "tags/%s",
			Method: http.MethodGet,
			Result: []Tag{},
		},
		"createTag": {
			Name:   "createTag",
			Action: "tags",
			Method: http.MethodPost,
			Result: Tag{},
		},
		"updateTag": {
			Name:   "updateTag",
			Action: "tags/%d",
			Method: http.MethodPut,
			Result: Tag{},
		},
		"deleteTag": {
			Name:   "deleteTag",
			Action: "tags/%d",
			Method: http.MethodDelete,
			Result: Tag{},
		},
		"cloneTag": {
			Name:   "cloneTag",
			Action: "tags/%d",
			Method: http.MethodPost,
			Result: Tag{},
		},
	}
}

// Tag represents a logical grouping container for configuration settings.
// Tags can be applied to domains or subdomains to enforce shared rules (e.g., WAF, Cache).
type Tag struct {
	// ID is the unique identifier for the tag.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the tag. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the tag was created.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// Name is the display label for the tag.
	Name string `json:"name" jsonschema:"The unique name of the tag used for identification."`

	// Type defines the functional category of the tag.
	// Valid values are: CONFIG, WAF, CACHE, INFORMATION.
	Type string `json:"type" jsonschema:"The category/type of the tag. Valid values: 'CONFIG', 'WAF', 'CACHE', 'INFORMATION'."`

	// Assignments lists the domains or subdomains linked to this tag.
	Assignments []TagAssignment `json:"assignments" jsonschema:"List of resources (domains/subdomains) assigned to this tag."`

	// Sort defines the processing order priority.
	// Specifically relevant for WAF tags to determine rule execution order.
	Sort int `json:"sort,omitempty" jsonschema:"Priority/Sorting order. Crucial for 'WAF' tags to determine the execution order of rules."`

	// Global indicates if the tag is a system-wide predefined tag.
	// Global tags cannot be renamed or modified; only assignments can be changed.
	Global bool `json:"global,omitempty" jsonschema:"If true, this is a system-managed global tag. The tag definition (Name, Type) is read-only/immutable. You can only modify the 'assignments' list."`

	// Comment is a free text note on the tag. The API writes it on create and on every
	// update: an update without it removes the stored comment.
	Comment string `json:"comment,omitempty" jsonschema:"A free text note on the tag. Written on create and on every update: an update without it removes the stored comment."`
}

// TagAssignment represents the link between a Tag and a specific resource (Domain or Subdomain).
type TagAssignment struct {
	// ID is the unique identifier for the assignment.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the assignment. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the assignment was created.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// Type defines the scope of the assignment.
	// Valid values are: DOMAIN, SUBDOMAIN.
	Type string `json:"type" jsonschema:"The scope of the assignment. Valid values: 'DOMAIN', 'SUBDOMAIN'."`

	// Title is the identifier of the assigned resource (usually the domain name).
	Title string `json:"title" jsonschema:"The identifier of the assigned resource (e.g., the Domain Name)."`

	// SubDomainName specifies the target subdomain.
	// Only required if Type is set to SUBDOMAIN.
	SubDomainName string `json:"subDomainName" jsonschema:"The specific subdomain FQDN. Required if 'type' is set to 'SUBDOMAIN'."`
}

// GetTagContext returns a single tag for the given identifier
func (api *API) GetTagContext(ctx context.Context, id int) (*Tag, error) {
	if _, ok := api.methods["getTag"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getTag")
	}

	definition := api.methods["getTag"]
	definition.Action = fmt.Sprintf(definition.Action, id)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Tag)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// GetTag is equivalent to GetTagContext with context.Background().
//
// Deprecated: use GetTagContext.
func (api *API) GetTag(id int) (*Tag, error) {
	return api.GetTagContext(context.Background(), id)
}

// ListTagsContext returns a slice containing all visible tags
func (api *API) ListTagsContext(ctx context.Context, params map[string]string) ([]Tag, error) {
	if _, ok := api.methods["listTags"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listTags")
	}

	definition := api.methods["listTags"]

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]Tag)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListTags is equivalent to ListTagsContext with context.Background().
//
// Deprecated: use ListTagsContext.
func (api *API) ListTags(params map[string]string) ([]Tag, error) {
	return api.ListTagsContext(context.Background(), params)
}

// ListTagsBySubDomainNameContext returns the tags that are assigned to the subdomain with the
// given name, for example "www.example.com". Pass "ALL-<domainId>" for the tags that are
// assigned to a whole domain. Tags a subdomain only inherits from its domain are not part
// of the list of the subdomain.
//
// Supported parameters are type (one tag type), search, page, pageSize and global. The list
// holds the tags of the organization. With global set to "true" it holds the predefined
// global tags instead. Leave global out otherwise: the API reads every value except "0" and
// "" as true, "false" too.
//
// The list holds only the tags the caller may read. A caller without the permission to read
// tags gets an empty list, not an error.
//
// The tags of a list come without their assignments. GetTagContext returns them.
func (api *API) ListTagsBySubDomainNameContext(ctx context.Context, subDomainName string, params map[string]string) ([]Tag, error) {
	if _, ok := api.methods["listTagsBySubDomainName"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listTagsBySubDomainName")
	}

	// The API reads a name that is a number as the ID of a tag and answers with that tag.
	// An empty name is refused here as well.
	if strings.Trim(subDomainName, "0123456789") == "" {
		return nil, fmt.Errorf("[%s] is not a subdomain name", subDomainName)
	}

	definition := api.methods["listTagsBySubDomainName"]
	definition.Action = fmt.Sprintf(definition.Action, subDomainName)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]Tag)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// CreateTagContext creates a new tag using the MYRA API
func (api *API) CreateTagContext(ctx context.Context, tag *Tag) (*Tag, error) {
	if _, ok := api.methods["createTag"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createTag")
	}

	definition := api.methods["createTag"]

	result, err := api.call(ctx, definition, tag)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Tag)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CreateTag is equivalent to CreateTagContext with context.Background().
//
// Deprecated: use CreateTagContext.
func (api *API) CreateTag(tag *Tag) (*Tag, error) {
	return api.CreateTagContext(context.Background(), tag)
}

// UpdateTagContext updates the passed tag using the MYRA API
func (api *API) UpdateTagContext(ctx context.Context, tag *Tag) (*Tag, error) {
	if _, ok := api.methods["updateTag"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateTag")
	}

	definition := api.methods["updateTag"]
	definition.Action = fmt.Sprintf(definition.Action, tag.ID)

	result, err := api.call(ctx, definition, tag)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Tag)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// UpdateTag is equivalent to UpdateTagContext with context.Background().
//
// Deprecated: use UpdateTagContext.
func (api *API) UpdateTag(tag *Tag) (*Tag, error) {
	return api.UpdateTagContext(context.Background(), tag)
}

// DeleteTagContext deletes the passed tag using the MYRA API
func (api *API) DeleteTagContext(ctx context.Context, tag *Tag) (*Tag, error) {
	if _, ok := api.methods["deleteTag"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteTag")
	}

	definition := api.methods["deleteTag"]
	definition.Action = fmt.Sprintf(definition.Action, tag.ID)

	_, err := api.call(ctx, definition, tag)
	if err != nil {
		return nil, err
	}

	return tag, nil
}

// DeleteTag is equivalent to DeleteTagContext with context.Background().
//
// Deprecated: use DeleteTagContext.
func (api *API) DeleteTag(tag *Tag) (*Tag, error) {
	return api.DeleteTagContext(context.Background(), tag)
}

// CloneTagContext clones the passed tag using the MYRA API
func (api *API) CloneTagContext(ctx context.Context, tag *Tag) (*Tag, error) {
	if _, ok := api.methods["cloneTag"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "cloneTag")
	}

	definition := api.methods["cloneTag"]
	definition.Action = fmt.Sprintf(definition.Action, tag.ID)

	result, err := api.call(ctx, definition, tag)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Tag)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CloneTag is equivalent to CloneTagContext with context.Background().
//
// Deprecated: use CloneTagContext.
func (api *API) CloneTag(tag *Tag) (*Tag, error) {
	return api.CloneTagContext(context.Background(), tag)
}

package myrasec

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"strings"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// Values of AuditLogEvent.Action and of the "actions" parameter.
const (
	AuditLogActionCreate      = "create"
	AuditLogActionModify      = "modify"
	AuditLogActionDelete      = "delete"
	AuditLogActionLogin       = "login"
	AuditLogActionLogout      = "logout"
	AuditLogActionLoginFailed = "login_failed"

	// AuditLogActionExport marks an export of the audit log itself.
	AuditLogActionExport = "export"
)

// Values of AuditLogEvent.Category and of the "categories" parameter.
const (
	AuditLogCategoryDomainDNS    = "domain_dns"
	AuditLogCategoryCDNSecurity  = "cdn_security"
	AuditLogCategoryCertificates = "certificates"
	AuditLogCategoryUsersAccess  = "users_access"
	AuditLogCategoryOrganization = "organization"
	AuditLogCategoryTags         = "tags"
	AuditLogCategoryNetwork      = "network"
	AuditLogCategoryOther        = "other"
)

// Values of AuditLogEvent.ActorType and AuditLogUser.ActorType.
const (
	// AuditLogActorTypeUser is a user of the organization.
	AuditLogActorTypeUser = "user"

	// AuditLogActorTypeAgent is a support agent who acted for the organization.
	AuditLogActorTypeAgent = "agent"

	// AuditLogActorTypeSystem is an automated process of Myra.
	AuditLogActorTypeSystem = "system"
)

// Values of the format of ExportAuditLogContext.
const (
	AuditLogExportFormatCSV  = "csv"
	AuditLogExportFormatJSON = "json"
	AuditLogExportFormatTXT  = "txt"
)

// auditLogPerformersParam is the name of the parameter that filters by performers.
const auditLogPerformersParam = "performers"

// getAuditLogMethods returns audit log related API calls
func getAuditLogMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"listAuditLogEvents": {
			Name:   "listAuditLogEvents",
			Action: "organization/audit-logs",
			Method: http.MethodGet,
			Result: []AuditLogEvent{},
		},
		"listAuditLogUsers": {
			Name:   "listAuditLogUsers",
			Action: "organization/audit-logs/users",
			Method: http.MethodGet,
			Result: []AuditLogUser{},
		},
		"exportAuditLog": {
			Name:               "exportAuditLog",
			Action:             "organization/audit-logs/export",
			Method:             http.MethodGet,
			ResponseDecodeFunc: decodeStringValue,
			// The file holds personal data and the API records every export. It is not kept
			// in the response cache and a repeated export is not answered from it.
			NoCache: true,
		},
	}
}

// AuditLogEvent is one entry of the audit log of the organization: what one user did to one
// object at one time, with the fields that changed. All values are read-only.
type AuditLogEvent struct {
	// ID identifies the event. It is a text, not a number.
	ID string `json:"id,omitempty" jsonschema:"The identifier of the event. A text, not a number."`

	// Created is the time of the event in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The time of the event (ISO 8601 format)."`

	// Username names who acted: the login of a user, a label for a support agent or the
	// name of an automated process. The "usernames" parameter filters by this value.
	Username string `json:"username,omitempty" jsonschema:"Who acted: the login of a user, a label for a support agent or the name of an automated process."`

	// DisplayName is the name to show for Username, for example the name of the user. It is
	// the same value as Username when the API has no other name.
	DisplayName string `json:"displayName,omitempty" jsonschema:"The name to show for the username. Equal to the username when there is no other name."`

	// ActorType tells who acted, one of the AuditLogActorType constants.
	ActorType string `json:"actorType,omitempty" jsonschema:"Who acted. Possible values: 'user', 'agent', 'system'."`

	// Action is what happened, one of the AuditLogAction constants.
	Action string `json:"action,omitempty" jsonschema:"What happened. Possible values: 'create', 'modify', 'delete', 'login', 'logout', 'login_failed', 'export'."`

	// TableName is the kind of the object the event belongs to, as the API stores it.
	TableName string `json:"tableName,omitempty" jsonschema:"The kind of the object the event belongs to, as the API stores it."`

	// Category groups the kinds of objects, one of the AuditLogCategory constants.
	Category string `json:"category,omitempty" jsonschema:"The group the object belongs to. Possible values: 'domain_dns', 'cdn_security', 'certificates', 'users_access', 'organization', 'tags', 'network', 'other'."`

	// DomainName is the domain the object belongs to, in lower case. Empty for an object
	// that belongs to no domain.
	DomainName string `json:"domainName,omitempty" jsonschema:"The domain the object belongs to. Empty for an object that belongs to no domain."`

	// SubDomainName is the subdomain the object belongs to, in lower case and without a
	// trailing dot. Empty for an object that belongs to no subdomain and when AllSubDomains
	// is set.
	SubDomainName string `json:"subDomainName,omitempty" jsonschema:"The subdomain the object belongs to, without a trailing dot. Empty for an object without a subdomain and when the event applies to all subdomains."`

	// AllSubDomains is true when the object applies to all subdomains of the domain, like a
	// setting made on the domain level.
	AllSubDomains bool `json:"allSubDomains,omitempty" jsonschema:"True when the object applies to all subdomains of the domain."`

	// IdentPath describes where the object belongs to, as the API stores it. The keys are
	// short codes for the kind of an entry, for example "D" for the domain and "S" for the
	// subdomain. DomainName and SubDomainName are read from it. This value is informational:
	// the API cuts an entry at a comma, so a name that contains one arrives incomplete.
	IdentPath map[string]string `json:"identPath,omitempty" jsonschema:"Where the object belongs to, as the API stores it. The keys are short codes such as 'D' for the domain and 'S' for the subdomain. Informational."`

	// Changes are the fields of the object that changed. The API leaves out fields with
	// secret values, so the list can hold fewer fields than the change had and can be empty.
	Changes []AuditLogChange `json:"changes,omitempty" jsonschema:"The fields of the object that changed. Fields with secret values are left out."`
}

// AuditLogChange is one changed field of an AuditLogEvent.
type AuditLogChange struct {
	// FieldName is the name of the field, as the API stores it.
	FieldName string `json:"fieldName,omitempty" jsonschema:"The name of the changed field, as the API stores it."`

	// ValueFrom is the value before the change. Empty when the field had no value or an
	// empty one, the API does not tell these apart.
	ValueFrom string `json:"valueFrom,omitempty" jsonschema:"The value before the change. Empty when the field had no value."`

	// ValueTo is the value after the change. Empty when the field has no value or an empty
	// one, the API does not tell these apart.
	ValueTo string `json:"valueTo,omitempty" jsonschema:"The value after the change. Empty when the field has no value."`
}

// AuditLogUser is one performer of the audit log: somebody with at least one event in it.
// All values are read-only.
type AuditLogUser struct {
	// Username names the performer, the same value as AuditLogEvent.Username.
	Username string `json:"username,omitempty" jsonschema:"The performer, the same value as the username of an event."`

	// DisplayName is the name to show for Username.
	DisplayName string `json:"displayName,omitempty" jsonschema:"The name to show for the username."`

	// ActorType tells who the performer is, one of the AuditLogActorType constants.
	ActorType string `json:"actorType,omitempty" jsonschema:"Who the performer is. Possible values: 'user', 'agent', 'system'."`

	// FilterValue is the value that selects this performer in the "performers" parameter,
	// see WithAuditLogPerformers. Pass it as it is.
	FilterValue string `json:"filterValue,omitempty" jsonschema:"The value that selects this performer in the 'performers' filter of the audit log. Pass it unchanged."`
}

// WithAuditLogPerformers returns a copy of params that limits the audit log to the events of
// the passed performers. Each value is the FilterValue of an AuditLogUser, as
// ListAuditLogUsersContext returns it. The API accepts up to 100 performers.
//
// The performers are sent as one parameter each, because a value can contain a comma. A
// performers filter that params holds already is replaced.
//
// A call without values clears the filter, it does not select nobody: the returned copy
// has no performers filter and the API returns the events of all performers. Check that
// the list is not empty before the call when the values come from a search, otherwise a
// search without a match lists the events of everybody.
//
// A single performer can be passed as the plain "performers" parameter as well.
func WithAuditLogPerformers(params map[string]string, filterValues ...string) map[string]string {
	result := make(map[string]string, len(params)+len(filterValues))
	maps.Copy(result, params)

	for name := range result {
		if name == auditLogPerformersParam || strings.HasPrefix(name, auditLogPerformersParam+"[") {
			delete(result, name)
		}
	}

	for i, value := range filterValues {
		result[fmt.Sprintf("%s[%d]", auditLogPerformersParam, i)] = value
	}

	return result
}

// ListAuditLogEventsContext returns events of the audit log of the organization. Without a
// "sort" parameter the newest event comes first.
//
// The API offers the audit log to organizations that have this feature enabled and to
// administrators of the organization only. An organization with support agents of its own,
// such as a partner organization, has no audit log. A request the API does not allow is
// answered with an error (status 403).
//
// The optional params are:
//   - "dateFrom" and "dateTo": the time range in ISO 8601 format: a date ("2026-01-10"),
//     optionally with a time and an offset ("2026-01-10T09:00:00+01:00"). A "dateTo" without
//     a time covers the whole day. A value without an offset is read in the time zone of the
//     API. Without "dateTo" the range ends at the time of the request, without "dateFrom" it
//     starts 30 days before its end. The API refuses a range of more than 31 days. Set both
//     when reading several pages, otherwise the range moves between the requests.
//   - "search": matches the username, the kind of the object, the names of the changed fields,
//     their values and the ident path.
//   - "usernames", "actions" and "categories": several values separated by commas. The API
//     refuses an unknown action or category.
//   - "performers": see WithAuditLogPerformers. Unlike "usernames" it also selects a name
//     that contains a comma. The API refuses a value that is not the FilterValue of a
//     performer and more than 100 performers.
//   - "domainName" and "subDomainName": only events of objects of this domain or subdomain.
//     The API refuses a value that is not a plain host name. Pass an internationalized name
//     in its ASCII form (punycode).
//   - "sort": "created", "username", "action" or "category", optionally followed by a colon
//     and the direction "asc" or "desc". Without a direction the order is ascending, so
//     "created" alone returns the oldest event first. Several entries are separated by
//     commas.
//   - "page" and "pageSize": the API returns one page per request, 50 events without
//     "pageSize" and at most 500. It refuses "-1" and every value above 500. Any other
//     value that is not a whole number above 0 is ignored and the default applies, for
//     "page" as well.
//
// The API answers params it refuses with status 400 and the reasons as violations. The
// violation for an unknown sort attribute or direction has no path.
func (api *API) ListAuditLogEventsContext(ctx context.Context, params map[string]string) ([]AuditLogEvent, error) {
	if _, ok := api.methods["listAuditLogEvents"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listAuditLogEvents")
	}

	definition := api.methods["listAuditLogEvents"]

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	events, ok := result.(*[]AuditLogEvent)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return *events, nil
}

// ListAuditLogUsersContext returns the performers of the audit log of the organization:
// everybody with at least one event in it. The FilterValue of an entry selects its events,
// see WithAuditLogPerformers.
//
// The optional params are "search" (matches the username), "page" and "pageSize". The API
// returns one page per request, 50 performers without "pageSize" and at most 500. It refuses
// "-1" and every value above 500.
func (api *API) ListAuditLogUsersContext(ctx context.Context, params map[string]string) ([]AuditLogUser, error) {
	if _, ok := api.methods["listAuditLogUsers"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listAuditLogUsers")
	}

	definition := api.methods["listAuditLogUsers"]

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	users, ok := result.(*[]AuditLogUser)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return *users, nil
}

// ExportAuditLogContext returns the events of the audit log of the organization as a file.
// format is one of the AuditLogExportFormat constants: "csv", "json" or "txt".
//
// The optional params are those of ListAuditLogEventsContext without "page" and "pageSize":
// the file holds all events that match, the API ignores a page size. The time range rules
// are the same, so one export covers up to 31 days.
//
// In the "csv" and "txt" formats all times are in UTC. The "json" format carries the times
// as the list returns them, with their offset.
//
// The API records the export in the audit log, as an event with the action "export". Every
// call reaches the API: an export is not answered from the response cache and the file is
// not stored in it, with caching enabled as well.
//
// The file is read into memory as a whole. A large export can take longer than the timeout
// of the HTTP client, which is 30 seconds by default. Set a client with a longer timeout
// with SetHTTPClient for such an export.
//
// The API sends the file while it reads the events. When it fails after the first part was
// sent, the file ends early and no error is returned. A file in the "json" format is
// incomplete JSON then and fails to decode, the other formats do not show it.
func (api *API) ExportAuditLogContext(ctx context.Context, format string, params map[string]string) (string, error) {
	if _, ok := api.methods["exportAuditLog"]; !ok {
		return "", fmt.Errorf("passed action [%s] is not supported", "exportAuditLog")
	}

	definition := api.methods["exportAuditLog"]

	// The passed map is not changed.
	query := make(map[string]string, len(params)+1)
	maps.Copy(query, params)
	query["format"] = format

	result, err := api.call(ctx, definition, query)
	if err != nil {
		return "", err
	}

	file, ok := result.(string)
	if !ok {
		return "", fmt.Errorf("unexpected result type %T", result)
	}

	return file, nil
}

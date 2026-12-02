package myrasec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getWAFMethods returns WAF related API calls
func getWAFMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"listWAFConditions": {
			Name:   "listWAFConditions",
			Action: "waf/conditions",
			Method: http.MethodGet,
			Result: []WAFCondition{},
		},
		"listWAFActions": {
			Name:   "listWAFActions",
			Action: "waf/actions",
			Method: http.MethodGet,
			Result: []WAFAction{},
		},
		"listWAFConditionMatchingTypes": {
			Name:               "listWAFConditionMatchingTypes",
			Action:             "waf/conditions/matching-types",
			Method:             http.MethodGet,
			Result:             map[string]map[string]string{},
			ResponseDecodeFunc: decodeObjectDataResponse,
		},
		"listWAFActionValues": {
			Name:               "listWAFActionValues",
			Action:             "waf/actions/values",
			Method:             http.MethodGet,
			Result:             WAFActionValues{},
			ResponseDecodeFunc: decodeObjectDataResponse,
		},
		"listWAFCountries": {
			Name:   "listWAFCountries",
			Action: "waf/countries",
			Method: http.MethodGet,
			Result: []WAFCountry{},
		},
		"listWAFRules": {
			Name:   "listWAFRules",
			Action: "domain/%d/waf-rules",
			Method: http.MethodGet,
			Result: []WAFRule{},
		},
		"listCombinedWAFRules": {
			Name:   "listCombinedWAFRules",
			Action: "domain/%d/waf-rules/list",
			Method: http.MethodGet,
			Result: []CombinedWAFRule{},
		},
		"fetchWAFRule": {
			Name:   "fetchWAFRule",
			Action: "domain/waf-rules/%d",
			Method: http.MethodGet,
			Result: []WAFRule{},
		},
		"createWAFRule": {
			Name:   "createWAFRule",
			Action: "domain/%d/%s/waf-rules",
			Method: http.MethodPost,
			Result: WAFRule{},
		},
		"updateWAFRule": {
			Name:   "updateWAFRule",
			Action: "domain/%d/%s/waf-rules/%d",
			Method: http.MethodPut,
			Result: WAFRule{},
		},
		"deleteWAFRule": {
			Name:   "deleteWAFRule",
			Action: "domain/waf-rules/%d",
			Method: http.MethodDelete,
			Result: WAFRule{},
		},
	}
}

// WAFRule represents a single Web Application Firewall rule for a specific subdomain.
// It defines a set of conditions and the actions to take when those conditions are met.
type WAFRule struct {
	// ID is the unique identifier for the WAF rule.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the rule. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the rule was added.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// ExpireDate defines when this rule automatically becomes invalid.
	// If nil, the rule never expires.
	ExpireDate *types.DateTime `json:"expireDate,omitempty" jsonschema:"The timestamp (ISO 8601) when this rule expires. If null, the rule remains valid indefinitely."`

	// Name is a unique label for the rule.
	Name string `json:"name" jsonschema:"A descriptive name to identify the WAF rule."`

	// Description provides further details about the rule's purpose.
	Description string `json:"description" jsonschema:"A detailed description explaining the purpose of this WAF rule."`

	// Direction specifies whether the rule applies to incoming requests or outgoing responses.
	// Valid values: 'in', 'out'.
	Direction string `json:"direction" jsonschema:"The traffic direction to inspect. Valid values: 'in' (incoming request) or 'out' (outgoing response)."`

	// LogIdentifier is a custom tag string used to find matches in the access logs.
	LogIdentifier string `json:"logIdentifier" jsonschema:"A custom string identifier used to tag and find rule matches in the access logs."`

	// UUID is a system-assigned unique identifier string.
	// Read-only.
	Uuid string `json:"uuid,omitempty" jsonschema:"System-assigned unique string identifier (UUID). Read-only."`

	// RuleType identifies the category or logic type of the rule.
	// Typically 'custom_rule' for user-defined rules.
	RuleType string `json:"ruleType" jsonschema:"The type classification of the rule (e.g., 'custom_rule')."`

	// SubDomainName is the FQDN this rule belongs to.
	// Usually set via URL context.
	SubDomainName string `json:"subDomainName" jsonschema:"The FQDN of the subdomain this rule belongs to. Immutable; usually inferred from the URL parameter."`

	// VHostID is the ID of the subdomain (VHost) the rule belongs to. The API fills it for a
	// rule of a subdomain. Read-only, the API ignores it on writes.
	VHostID int `json:"vhostId,omitempty" jsonschema:"The ID of the subdomain (VHost) the rule belongs to. Filled for a rule of a subdomain. Read-only."`

	// CopiedFrom marks the rule as a copy of another rule: it holds the ID of that rule. The
	// API reads it on create only and stores the value as it is sent. An update does not
	// change it.
	CopiedFrom int `json:"copiedFrom,omitempty" jsonschema:"Marks the rule as a copy of another rule: the ID of that rule. Read on create only and stored as it is sent, an update does not change it."`

	// Sort defines the execution order of rules.
	// Lower numbers are processed first.
	Sort int `json:"sort" jsonschema:"The execution order/priority. Lower numbers are processed first."`

	// Sync indicates if the rule is synchronized to the edge nodes.
	Sync bool `json:"sync" jsonschema:"Indicates synchronization status with edge nodes."`

	// Template indicates if this rule serves as a template for others.
	Template bool `json:"template" jsonschema:"If true, this rule is a template and not directly applied to traffic."`

	// ProcessNext controls the rule chain execution flow.
	// If true, subsequent rules are evaluated even if this rule matches.
	ProcessNext bool `json:"processNext" jsonschema:"Flow control: If true, the system continues to process the next rule in the chain after a match. If false, processing stops here."`

	// Enabled controls whether the rule is currently active.
	Enabled bool `json:"enabled" jsonschema:"Indicates if the WAF rule is currently active (enabled) or ignored."`

	// Actions defines what happens when the conditions are met.
	Actions []*WAFAction `json:"actions" jsonschema:"List of actions to execute when the rule conditions are met (e.g., Block, Log)."`

	// Conditions defines the logical checks required to trigger the rule.
	Conditions []*WAFCondition `json:"conditions" jsonschema:"List of logical conditions that must be satisfied for the rule to trigger."`
}

// Values of CombinedWAFRule.RuleLevel: where a rule of the combined list comes from.
const (
	// WAFRuleLevelSubDomain marks a rule of the subdomain itself.
	WAFRuleLevelSubDomain = 1

	// WAFRuleLevelDomain marks a rule of the domain that applies to all subdomains.
	WAFRuleLevelDomain = 2

	// WAFRuleLevelSubDomainTag marks a rule of a tag that is assigned to the subdomain.
	WAFRuleLevelSubDomainTag = 3

	// WAFRuleLevelDomainTag marks a rule of a tag that is assigned to the domain.
	WAFRuleLevelDomainTag = 4

	// WAFRuleLevelMyraSubDomainTag marks a rule of a tag managed by Myra that is assigned
	// to the subdomain.
	WAFRuleLevelMyraSubDomainTag = 5

	// WAFRuleLevelMyraDomainTag marks a rule of a tag managed by Myra that is assigned to
	// the domain.
	WAFRuleLevelMyraDomainTag = 6
)

// CombinedWAFRule is an entry of the combined WAF rule list: a WAF rule together with its
// origin. See ListCombinedWAFRulesContext.
type CombinedWAFRule struct {
	WAFRule

	// RuleLevel tells where the rule comes from, one of the WAFRuleLevel constants.
	RuleLevel int `json:"ruleLevel,omitempty" jsonschema:"The origin of the rule: 1 subdomain, 2 domain, 3 tag of the subdomain, 4 tag of the domain, 5 Myra tag of the subdomain, 6 Myra tag of the domain. Read-only."`

	// TagID is the ID of the tag the rule belongs to. It is set for the rules of a tag
	// only, the levels 3 to 6.
	TagID int `json:"tagId,omitempty" jsonschema:"The ID of the tag the rule belongs to. Only set for rules of a tag. Read-only."`
}

// WAFAction represents an operation executed when a WAF rule triggers.
type WAFAction struct {
	// ID is the unique identifier for the action.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the action. Server-generated; required for updates/deletes, ignored during creation."`

	// Created indicates when the action was added.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601). Required for updates and deletes."`

	// Type defines the specific action to perform (e.g., 'block', 'allow', 'log').
	Type string `json:"type" jsonschema:"The type of action to execute (e.g., 'block', 'log', 'allow')."`

	// Name is the display name of the action type.
	// Read-only; derived from Type.
	Name string `json:"name" jsonschema:"The display name of the action. Read-only."`

	// CustomKey is an optional configuration key for the action.
	// Usage depends on ForceCustomValues.
	CustomKey string `json:"customKey" jsonschema:"Optional configuration key. Usage depends on the specific action type."`

	// Value is the configuration value for the action.
	// Usage depends on ForceCustomValues.
	Value string `json:"value" jsonschema:"The configuration value for the action. Required for certain action types."`

	// ForceCustomValues is true when the action requires custom input (Value or Key+Value).
	// Read-only metadata, see ForceCustomValuesMode for the exact requirement.
	ForceCustomValues bool `json:"forceCustomValues" jsonschema:"readOnly=true,description=True when the action requires custom input. Read-only."`

	// ForceCustomValuesMode is the raw API value: 0=none, 1=value, 2=key+value.
	// Read-only metadata, populated from the API response.
	ForceCustomValuesMode int `json:"-"`

	// AvailablePhases indicates in which request phases this action is valid.
	// 1=request, 2=response, 3=both. Read-only metadata.
	AvailablePhases int `json:"availablePhases" jsonschema:"readOnly=true,description=Metadata indicating valid phases: 1=request, 2=response, 3=both. Read-only."`
}

// UnmarshalJSON accepts forceCustomValues as integer (current API) or boolean (legacy payloads).
func (a *WAFAction) UnmarshalJSON(b []byte) error {
	type alias WAFAction
	aux := struct {
		*alias
		ForceCustomValues json.RawMessage `json:"forceCustomValues"`
	}{alias: (*alias)(a)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	raw := bytes.TrimSpace(aux.ForceCustomValues)
	switch {
	case len(raw) == 0 || bytes.Equal(raw, []byte("null")):
		return nil
	case raw[0] == 't' || raw[0] == 'f':
		var v bool
		if err := json.Unmarshal(raw, &v); err != nil {
			return err
		}
		a.ForceCustomValues = v
		if v {
			a.ForceCustomValuesMode = 1
		}
	default:
		var n int
		if err := json.Unmarshal(raw, &n); err != nil {
			return err
		}
		a.ForceCustomValuesMode = n
		a.ForceCustomValues = n != 0
	}
	return nil
}

// WAFCondition represents a logical check within a WAF rule.
type WAFCondition struct {
	// ID is the unique identifier for the condition.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the condition. Server-generated; required for updates/deletes, ignored during creation."`

	// Created indicates when the condition was added.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601). Required for updates and deletes."`

	// Name identifies the type of check (e.g., 'url', 'ip', 'header').
	Name string `json:"name" jsonschema:"The type of the condition (e.g., 'url', 'ip', 'user_agent')."`

	// MatchingType defines the comparison operator.
	// Valid values: EXACT, IREGEX, REGEX, PREFIX, SUFFIX and their NOT variants.
	MatchingType string `json:"matchingType" jsonschema:"The comparison operator. Valid values: 'EXACT', 'IREGEX' (case-insensitive regex), 'REGEX', 'PREFIX', 'SUFFIX', 'NOT EXACT', 'NOT IREGEX', 'NOT REGEX', 'NOT PREFIX', 'NOT SUFFIX'."`

	// Key specifies the target of the check (e.g., the specific header name).
	// Usage depends on the condition Name.
	Key string `json:"key" jsonschema:"The specific target parameter (e.g., the name of the Header to check). Usage depends on condition type."`

	// Value specifies the pattern or content to match against.
	Value string `json:"value" jsonschema:"The value or pattern to match against."`

	// Alias is a human-readable label for the condition type.
	// Read-only; derived from Name.
	Alias string `json:"alias" jsonschema:"The display label for the condition type. Read-only."`

	// Category groups conditions types.
	// Read-only.
	Category string `json:"category" jsonschema:"The category of the condition. Read-only."`

	// ForceCustomValues is true when the condition requires a custom value.
	// Read-only metadata.
	ForceCustomValues bool `json:"forceCustomValues" jsonschema:"Metadata indicating whether the condition requires a custom value. Read-only."`

	// AvailablePhases indicates in which request phases this condition is valid.
	// 1=request, 2=response, 3=both. Read-only metadata.
	AvailablePhases int `json:"availablePhases" jsonschema:"Metadata indicating valid phases: 1=request, 2=response, 3=both. Read-only."`
}

// WAFConditionMatchingTypesDefault is the key under which
// ListWAFConditionMatchingTypesContext returns the matching types of the conditions that
// have no entry of their own. The condition "http_status" is the exception, see there.
const WAFConditionMatchingTypesDefault = "default"

// WAFActionValues holds the fixed values of the WAF actions that do not take a free
// custom key, see ListWAFActionValuesContext.
type WAFActionValues struct {
	// CustomKey lists the custom keys an action accepts. The outer key is the type of the
	// action (for example "set_http_status"), the inner map holds each accepted custom key
	// with its display label. An action without an entry takes a free custom key or none.
	CustomKey map[string]map[string]string `json:"customKey" jsonschema:"The custom keys an action accepts: action type, then custom key with its display label. Read-only."`

	// RequiresValue tells for a custom key of an action whether a rule has to set a value
	// with it. The outer key is the type of the action, the inner key the custom key. It
	// only lists the actions where that depends on the custom key. An action without an
	// entry needs a value only when the action itself takes one. "score" and
	// "origin_rate_limit" always do and are not listed here. "block", "allow", "log" and
	// "verify_human" take none and are not listed either.
	RequiresValue map[string]map[string]bool `json:"requiresValue" jsonschema:"Whether a custom key of an action needs a value: action type, then custom key. Read-only."`
}

// WAFCountry is a country the WAF conditions "country" and "continent" can match.
// Both conditions take a comma separated list of codes as value: "country" the
// CountryCode of the countries, "continent" the ContinentCode.
type WAFCountry struct {
	// ID is the unique identifier of the country. Server-generated.
	ID int `json:"id" jsonschema:"The unique identifier of the country. Read-only."`

	// CountryCode is the two-letter code of the country, for example "DE".
	CountryCode string `json:"countryCode" jsonschema:"The two-letter code of the country (e.g. 'DE'). Read-only."`

	// Country is the display name of the country.
	Country string `json:"country" jsonschema:"The display name of the country. Read-only."`

	// ContinentCode is the two-letter code of the continent the country belongs to,
	// for example "EU".
	ContinentCode string `json:"continentCode" jsonschema:"The two-letter code of the continent of the country (e.g. 'EU'). Read-only."`

	// Continent is the display name of the continent.
	Continent string `json:"continent" jsonschema:"The display name of the continent. Read-only."`
}

// ListWAFConditionMatchingTypesContext returns the matching types a WAF condition accepts.
//
// The outer key is the name of a condition, the inner map holds each matching type with
// its display label. A condition without an entry of its own uses the types under
// WAFConditionMatchingTypesDefault.
//
// The condition "http_status" is the exception: it has no entry of its own, but the API
// only accepts the regular expression types for it ("REGEX", "IREGEX", "NOT REGEX" and
// "NOT IREGEX") and refuses the other types listed under the default key.
//
// With caching enabled the result is shared with the cache: do not change the maps.
func (api *API) ListWAFConditionMatchingTypesContext(ctx context.Context) (map[string]map[string]string, error) {
	if _, ok := api.methods["listWAFConditionMatchingTypes"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listWAFConditionMatchingTypes")
	}

	result, err := api.call(ctx, api.methods["listWAFConditionMatchingTypes"])
	if err != nil {
		return nil, err
	}

	res, ok := result.(*map[string]map[string]string)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return *res, nil
}

// ListWAFActionValuesContext returns the fixed values of the WAF actions that do not take
// a free custom key: the custom keys such an action accepts and whether a custom key
// needs a value.
//
// With caching enabled the result is shared with the cache: do not change its maps.
func (api *API) ListWAFActionValuesContext(ctx context.Context) (*WAFActionValues, error) {
	if _, ok := api.methods["listWAFActionValues"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listWAFActionValues")
	}

	result, err := api.call(ctx, api.methods["listWAFActionValues"])
	if err != nil {
		return nil, err
	}

	res, ok := result.(*WAFActionValues)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return res, nil
}

// ListWAFCountriesContext returns the countries the WAF conditions "country" and
// "continent" can match. The API returns all of them in one answer, without paging.
func (api *API) ListWAFCountriesContext(ctx context.Context) ([]WAFCountry, error) {
	if _, ok := api.methods["listWAFCountries"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listWAFCountries")
	}

	result, err := api.call(ctx, api.methods["listWAFCountries"])
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]WAFCountry)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return *res, nil
}

// ListWAFConditionsContext returns a list of available WAF conditions
func (api *API) ListWAFConditionsContext(ctx context.Context) ([]WAFCondition, error) {
	if _, ok := api.methods["listWAFConditions"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listWAFConditions")
	}

	result, err := api.call(ctx, api.methods["listWAFConditions"])
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]WAFCondition)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListWAFConditions is equivalent to ListWAFConditionsContext with context.Background().
//
// Deprecated: use ListWAFConditionsContext.
func (api *API) ListWAFConditions() ([]WAFCondition, error) {
	return api.ListWAFConditionsContext(context.Background())
}

// ListWAFActionsContext returns a list of available WAF actions
func (api *API) ListWAFActionsContext(ctx context.Context) ([]WAFAction, error) {
	if _, ok := api.methods["listWAFActions"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listWAFActions")
	}

	result, err := api.call(ctx, api.methods["listWAFActions"])
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]WAFAction)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListWAFActions is equivalent to ListWAFActionsContext with context.Background().
//
// Deprecated: use ListWAFActionsContext.
func (api *API) ListWAFActions() ([]WAFAction, error) {
	return api.ListWAFActionsContext(context.Background())
}

// ListWAFRulesContext returns a list of WAF rules.
func (api *API) ListWAFRulesContext(ctx context.Context, domainId int, params map[string]string) ([]WAFRule, error) {
	if _, ok := api.methods["listWAFRules"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listWAFRules")
	}

	definition := api.methods["listWAFRules"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]WAFRule)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListWAFRules is equivalent to ListWAFRulesContext with context.Background().
//
// Deprecated: use ListWAFRulesContext.
func (api *API) ListWAFRules(domainId int, params map[string]string) ([]WAFRule, error) {
	return api.ListWAFRulesContext(context.Background(), domainId, params)
}

// ListCombinedWAFRulesContext returns all WAF rules that apply to a subdomain in one list:
// its own rules, the rules of the domain and the rules of the tags assigned to them. Every
// entry carries its origin in RuleLevel. The list is ordered by RuleLevel, then by Sort.
//
// The optional params are "subDomain" (the name of the subdomain), "page" and "pageSize".
// Without "subDomain" the list holds the rules that apply to the whole domain only: the
// levels WAFRuleLevelDomain, WAFRuleLevelDomainTag and WAFRuleLevelMyraDomainTag.
// The API returns one page per request: the first 50 rules without paging params, all rules
// with a "pageSize" of "-1".
func (api *API) ListCombinedWAFRulesContext(ctx context.Context, domainId int, params map[string]string) ([]CombinedWAFRule, error) {
	if _, ok := api.methods["listCombinedWAFRules"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listCombinedWAFRules")
	}

	definition := api.methods["listCombinedWAFRules"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]CombinedWAFRule)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// FetchWAFRuleContext returns a single WAF rule for the given ID
func (api *API) FetchWAFRuleContext(ctx context.Context, id int, params map[string]string) (*WAFRule, error) {
	if _, ok := api.methods["fetchWAFRule"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "fetchWAFRule")
	}

	definition := api.methods["fetchWAFRule"]
	definition.Action = fmt.Sprintf(definition.Action, id)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	rulesPtr, ok := result.(*[]WAFRule)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	rules := *rulesPtr
	if len(rules) <= 0 {
		return nil, fmt.Errorf("unable to fetch WAF rule for passed id [%d]", id)
	}

	return &rules[0], nil
}

// FetchWAFRule is equivalent to FetchWAFRuleContext with context.Background().
//
// Deprecated: use FetchWAFRuleContext.
func (api *API) FetchWAFRule(id int, params map[string]string) (*WAFRule, error) {
	return api.FetchWAFRuleContext(context.Background(), id, params)
}

// CreateWAFRuleContext creates a new WAF rule
func (api *API) CreateWAFRuleContext(ctx context.Context, rule *WAFRule, domainId int, subDomainName string) (*WAFRule, error) {
	if _, ok := api.methods["createWAFRule"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createWAFRule")
	}

	definition := api.methods["createWAFRule"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, rule)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*WAFRule)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CreateWAFRule is equivalent to CreateWAFRuleContext with context.Background().
//
// Deprecated: use CreateWAFRuleContext.
func (api *API) CreateWAFRule(rule *WAFRule, domainId int, subDomainName string) (*WAFRule, error) {
	return api.CreateWAFRuleContext(context.Background(), rule, domainId, subDomainName)
}

// UpdateWAFRuleContext updates the passed WAF rule
func (api *API) UpdateWAFRuleContext(ctx context.Context, rule *WAFRule, domainId int, subDomainName string) (*WAFRule, error) {
	if _, ok := api.methods["updateWAFRule"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateWAFRule")
	}

	definition := api.methods["updateWAFRule"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, rule.ID)

	result, err := api.call(ctx, definition, rule)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*WAFRule)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// UpdateWAFRule is equivalent to UpdateWAFRuleContext with context.Background().
//
// Deprecated: use UpdateWAFRuleContext.
func (api *API) UpdateWAFRule(rule *WAFRule, domainId int, subDomainName string) (*WAFRule, error) {
	return api.UpdateWAFRuleContext(context.Background(), rule, domainId, subDomainName)
}

// DeleteWAFRuleContext deletes the passed WAF rule
func (api *API) DeleteWAFRuleContext(ctx context.Context, rule *WAFRule) (*WAFRule, error) {
	if _, ok := api.methods["deleteWAFRule"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteWAFRule")
	}

	definition := api.methods["deleteWAFRule"]
	definition.Action = fmt.Sprintf(definition.Action, rule.ID)

	_, err := api.call(ctx, definition, rule)
	if err != nil {
		return nil, err
	}
	return rule, nil
}

// DeleteWAFRule is equivalent to DeleteWAFRuleContext with context.Background().
//
// Deprecated: use DeleteWAFRuleContext.
func (api *API) DeleteWAFRule(rule *WAFRule) (*WAFRule, error) {
	return api.DeleteWAFRuleContext(context.Background(), rule)
}

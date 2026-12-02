package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestFetchWAFRule(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/waf-rules/1",
			`{"error": false, "pageSize": 10, "page": 1, "count": 1, "data": [
				{"id": 1, "name": "WAF Test", "logIdentifier": "waf_test", "subDomainName": "www.example.com", "domainId": 1, "direction": "in", "processNext": false, "description": "This is a testing WAF rule",
					"actions": [
						{"name": "Log", "type": "log", "availablePhases": 1}
					],
					"conditions": [
						{"alias": "Path", "availablePhases": 1, "category": "URL", "id": 1, "matchingType": "IREGEX", "name": "url", "value": "test"}
					],
					"expireDate": null
				}
			]}`,
			"fetchWAFRule",
		),
	)
	if err != nil {
		t.Error("Unexpected error.")
	}

	rule, err := api.FetchWAFRule(1, nil)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if rule.ID != 1 {
		t.Errorf("Expected to get WAF rule with ID [%d] but got [%d]", 1, rule.ID)
	}

	if rule.Name != "WAF Test" {
		t.Errorf("Expected to get WAF rule with Name [%s] but got [%s]", "WAF Test", rule.Name)
	}

	if rule.SubDomainName != "www.example.com" {
		t.Errorf("Expected to get WAF rule with SubDomainName [%s] but got [%s]", "www.example.com", rule.SubDomainName)
	}

	if rule.Direction != "in" {
		t.Errorf("Expected to get WAF rule with Direction [%s] but got [%s]", "in", rule.Direction)
	}

	if rule.ProcessNext != false {
		t.Errorf("Expected to get WAF rule with ProcessNext [%t] but got [%t]", false, rule.ProcessNext)
	}

	if rule.Description != "This is a testing WAF rule" {
		t.Errorf("Expected to get WAF rule with Description [%s] but got [%s]", "This is a testing WAF rule", rule.Description)
	}

	if len(rule.Actions) != 1 {
		t.Errorf("Expected to get WAF rule with one Action but got [%d] Actions", len(rule.Actions))
	}

	if len(rule.Conditions) != 1 {
		t.Errorf("Expected to get WAF rule with one Condition but got [%d] Conditions", len(rule.Conditions))
	}

	for _, a := range rule.Actions {
		if a.Name != "Log" {
			t.Errorf("Expected to get WAF rule with Action Name [%s] but got [%s]", "Log", a.Name)
		}

		if a.Type != "log" {
			t.Errorf("Expected to get WAF rule with Action Type [%s] but got [%s]", "log", a.Type)
		}

		if a.AvailablePhases != 1 {
			t.Errorf("Expected to get WAF rule with Action AvailablePhases [%d] but got [%d]", 1, a.AvailablePhases)
		}
	}

	for _, c := range rule.Conditions {
		if c.Alias != "Path" {
			t.Errorf("Expected to get WAF rule with Condition Alias [%s] but got [%s]", "Path", c.Alias)
		}

		if c.AvailablePhases != 1 {
			t.Errorf("Expected to get WAF rule with Condition AvailablePhases [%d] but got [%d]", 1, c.AvailablePhases)
		}

		if c.Category != "URL" {
			t.Errorf("Expected to get WAF rule with Condition Category [%s] but got [%s]", "URL", c.Category)
		}

		if c.MatchingType != "IREGEX" {
			t.Errorf("Expected to get WAF rule with Condition MatchingType [%s] but got [%s]", "IREGEX", c.MatchingType)
		}

		if c.Name != "url" {
			t.Errorf("Expected to get WAF rule with Condition Name [%s] but got [%s]", "url", c.Name)
		}

		if c.Value != "test" {
			t.Errorf("Expected to get WAF rule with Condition Value [%s] but got [%s]", "test", c.Value)
		}
	}
}

func TestListWAFRules(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/1/waf-rules",
			`{"error": false, "pageSize": 10, "page": 1, "count": 1, "data": [
				{"id": 1, "name": "WAF Test", "logIdentifier": "waf_test", "subDomainName": "www.example.com", "domainId": 1, "direction": "in", "processNext": false, "description": "This is a testing WAF rule",
					"actions": [
						{"name": "Log", "type": "log", "availablePhases": 1}
					],
					"conditions": [
						{"alias": "Path", "availablePhases": 1, "category": "URL", "id": 1, "matchingType": "IREGEX", "name": "url", "value": "test"}
					],
					"expireDate": null
				}
			]}`,
			"listWAFRules",
		),
	)
	if err != nil {
		t.Error("Unexpected error.")
	}

	rules, err := api.ListWAFRules(1, nil)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	for _, rule := range rules {
		if rule.ID != 1 {
			t.Errorf("Expected to get WAF rule with ID [%d] but got [%d]", 1, rule.ID)
		}

		if rule.Name != "WAF Test" {
			t.Errorf("Expected to get WAF rule with Name [%s] but got [%s]", "WAF Test", rule.Name)
		}

		if rule.SubDomainName != "www.example.com" {
			t.Errorf("Expected to get WAF rule with SubDomainName [%s] but got [%s]", "www.example.com", rule.SubDomainName)
		}

		if rule.Direction != "in" {
			t.Errorf("Expected to get WAF rule with Direction [%s] but got [%s]", "in", rule.Direction)
		}

		if rule.ProcessNext != false {
			t.Errorf("Expected to get WAF rule with ProcessNext [%t] but got [%t]", false, rule.ProcessNext)
		}

		if rule.Description != "This is a testing WAF rule" {
			t.Errorf("Expected to get WAF rule with Description [%s] but got [%s]", "This is a testing WAF rule", rule.Description)
		}

		if len(rule.Actions) != 1 {
			t.Errorf("Expected to get WAF rule with one Action but got [%d] Actions", len(rule.Actions))
		}

		if len(rule.Conditions) != 1 {
			t.Errorf("Expected to get WAF rule with one Condition but got [%d] Conditions", len(rule.Conditions))
		}

		for _, a := range rule.Actions {
			if a.Name != "Log" {
				t.Errorf("Expected to get WAF rule with Action Name [%s] but got [%s]", "Log", a.Name)
			}

			if a.Type != "log" {
				t.Errorf("Expected to get WAF rule with Action Type [%s] but got [%s]", "log", a.Type)
			}

			if a.AvailablePhases != 1 {
				t.Errorf("Expected to get WAF rule with Action AvailablePhases [%d] but got [%d]", 1, a.AvailablePhases)
			}
		}

		for _, c := range rule.Conditions {
			if c.Alias != "Path" {
				t.Errorf("Expected to get WAF rule with Condition Alias [%s] but got [%s]", "Path", c.Alias)
			}

			if c.AvailablePhases != 1 {
				t.Errorf("Expected to get WAF rule with Condition AvailablePhases [%d] but got [%d]", 1, c.AvailablePhases)
			}

			if c.Category != "URL" {
				t.Errorf("Expected to get WAF rule with Condition Category [%s] but got [%s]", "URL", c.Category)
			}

			if c.MatchingType != "IREGEX" {
				t.Errorf("Expected to get WAF rule with Condition MatchingType [%s] but got [%s]", "IREGEX", c.MatchingType)
			}

			if c.Name != "url" {
				t.Errorf("Expected to get WAF rule with Condition Name [%s] but got [%s]", "url", c.Name)
			}

			if c.Value != "test" {
				t.Errorf("Expected to get WAF rule with Condition Value [%s] but got [%s]", "test", c.Value)
			}
		}

	}
}

func TestListWAFActions(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/waf/actions",
			`{"error": false, "pageSize": 10, "page": 1, "count": 3, "data": [
				{"availablePhases": 1, "forceCustomValues": 0, "name": "Allow", "type": "allow"},
				{"availablePhases": 1, "forceCustomValues": 0, "name": "Block", "type": "block"},
				{"availablePhases": 3, "forceCustomValues": 2, "name": "Add header", "type": "add_header"}
			]}`,
			"listWAFActions",
		),
	)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	actions, err := api.ListWAFActions()
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(actions) != 3 {
		t.Errorf("Expected to get [%d] WAF Actions but got [%d]", 3, len(actions))
	}

	for _, a := range actions {
		if a.Type == "allow" {
			if a.AvailablePhases != 1 {
				t.Errorf("Expected to get WAF Action with AvailablePhases [%d] but got [%d]", 1, a.AvailablePhases)
			}
			if a.ForceCustomValues != false {
				t.Errorf("Expected to get WAF Action with ForceCustomValues [%t] but got [%t]", false, a.ForceCustomValues)
			}
			if a.ForceCustomValuesMode != 0 {
				t.Errorf("Expected to get WAF Action with ForceCustomValuesMode [%d] but got [%d]", 0, a.ForceCustomValuesMode)
			}
			if a.Name != "Allow" {
				t.Errorf("Expected to get WAF Action with Name [%s] but got [%s]", "Allow", a.Name)
			}
		}

		if a.Type == "block" {
			if a.AvailablePhases != 1 {
				t.Errorf("Expected to get WAF Action with AvailablePhases [%d] but got [%d]", 1, a.AvailablePhases)
			}
			if a.ForceCustomValues != false {
				t.Errorf("Expected to get WAF Action with ForceCustomValues [%t] but got [%t]", false, a.ForceCustomValues)
			}
			if a.ForceCustomValuesMode != 0 {
				t.Errorf("Expected to get WAF Action with ForceCustomValuesMode [%d] but got [%d]", 0, a.ForceCustomValuesMode)
			}
			if a.Name != "Block" {
				t.Errorf("Expected to get WAF Action with Name [%s] but got [%s]", "Block", a.Name)
			}
		}

		if a.Type == "add_header" {
			if a.AvailablePhases != 3 {
				t.Errorf("Expected to get WAF Action with AvailablePhases [%d] but got [%d]", 3, a.AvailablePhases)
			}
			if a.ForceCustomValues != true {
				t.Errorf("Expected to get WAF Action with ForceCustomValues [%t] but got [%t]", true, a.ForceCustomValues)
			}
			if a.ForceCustomValuesMode != 2 {
				t.Errorf("Expected to get WAF Action with ForceCustomValuesMode [%d] but got [%d]", 2, a.ForceCustomValuesMode)
			}
			if a.Name != "Add header" {
				t.Errorf("Expected to get WAF Action with Name [%s] but got [%s]", "Add header", a.Name)
			}
		}

	}
}

func TestWAFActionUnmarshalForceCustomValues(t *testing.T) {
	cases := []struct {
		raw       string
		wantForce bool
		wantMode  int
	}{
		{`{"forceCustomValues": 0}`, false, 0},
		{`{"forceCustomValues": 1}`, true, 1},
		{`{"forceCustomValues": 2}`, true, 2},
		{`{"forceCustomValues": false}`, false, 0},
		{`{"forceCustomValues": true}`, true, 1},
		{`{}`, false, 0},
		{`{"forceCustomValues": null}`, false, 0},
	}

	for _, c := range cases {
		var a WAFAction
		if err := json.Unmarshal([]byte(c.raw), &a); err != nil {
			t.Errorf("Unexpected error unmarshalling %s: %v", c.raw, err)
			continue
		}
		if a.ForceCustomValues != c.wantForce {
			t.Errorf("For %s expected ForceCustomValues [%t] but got [%t]", c.raw, c.wantForce, a.ForceCustomValues)
		}
		if a.ForceCustomValuesMode != c.wantMode {
			t.Errorf("For %s expected ForceCustomValuesMode [%d] but got [%d]", c.raw, c.wantMode, a.ForceCustomValuesMode)
		}
	}
}

func TestListWAFConditions(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/waf/conditions",
			`{"error": false, "pageSize": 10, "page": 1, "count": 3, "data": [
				{"alias": "Custom header", "availablePhases": 3, "category": "HEADER", "forceCustomValues": true, "name": "custom_header", "value": ""},
				{"alias": "Host header", "availablePhases": 1, "category": "HEADER", "forceCustomValues": false, "name": "host", "value": ""},
				{"alias": "User-Agent header", "availablePhases": 1, "category": "HEADER", "forceCustomValues": false, "name": "user_agent", "value": ""}
			]}`,
			"listWAFConditions",
		),
	)
	if err != nil {
		t.Error("Unexpected error.")
	}

	conditions, err := api.ListWAFConditions()
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(conditions) != 3 {
		t.Errorf("Expected to get [%d] WAF Conditions but got [%d]", 3, len(conditions))
	}

	for _, c := range conditions {
		if c.Name == "custom_header" {
			if c.AvailablePhases != 3 {
				t.Errorf("Expected to get WAF Condition with AvailablePhases [%d] but got [%d]", 3, c.AvailablePhases)
			}
			if c.ForceCustomValues != true {
				t.Errorf("Expected to get WAF Condition with ForceCustomValues [%t] but got [%t]", true, c.ForceCustomValues)
			}
			if c.Value != "" {
				t.Errorf("Expected to get WAF Condition with Value [%s] but got [%s]", "", c.Value)
			}
			if c.Alias != "Custom header" {
				t.Errorf("Expected to get WAF Condition with Alias [%s] but got [%s]", "Custom header", c.Alias)
			}
			if c.Category != "HEADER" {
				t.Errorf("Expected to get WAF Condition with Category [%s] but got [%s]", "HEADER", c.Category)
			}
		}

		if c.Name == "host" {
			if c.AvailablePhases != 1 {
				t.Errorf("Expected to get WAF Condition with AvailablePhases [%d] but got [%d]", 1, c.AvailablePhases)
			}
			if c.ForceCustomValues != false {
				t.Errorf("Expected to get WAF Condition with ForceCustomValues [%t] but got [%t]", false, c.ForceCustomValues)
			}
			if c.Value != "" {
				t.Errorf("Expected to get WAF Condition with Value [%s] but got [%s]", "", c.Value)
			}
			if c.Alias != "Host header" {
				t.Errorf("Expected to get WAF Condition with Alias [%s] but got [%s]", "Host header", c.Alias)
			}
			if c.Category != "HEADER" {
				t.Errorf("Expected to get WAF Condition with Category [%s] but got [%s]", "HEADER", c.Category)
			}
		}

		if c.Name == "user_agent" {
			if c.AvailablePhases != 1 {
				t.Errorf("Expected to get WAF Condition with AvailablePhases [%d] but got [%d]", 1, c.AvailablePhases)
			}
			if c.ForceCustomValues != false {
				t.Errorf("Expected to get WAF Condition with ForceCustomValues [%t] but got [%t]", false, c.ForceCustomValues)
			}
			if c.Value != "" {
				t.Errorf("Expected to get WAF Condition with Value [%s] but got [%s]", "", c.Value)
			}
			if c.Alias != "User-Agent header" {
				t.Errorf("Expected to get WAF Condition with Alias [%s] but got [%s]", "User-Agent header", c.Alias)
			}
			if c.Category != "HEADER" {
				t.Errorf("Expected to get WAF Condition with Category [%s] but got [%s]", "HEADER", c.Category)
			}
		}
	}
}

// TestListCombinedWAFRules checks the route, the passed parameters and the decoding of the
// combined list: every entry is a WAF rule with its level, the rules of a tag carry the ID
// of the tag.
func TestListCombinedWAFRules(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/waf-rules/list": {
			Status: http.StatusOK,
			Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 3, "pageSize": 50, "data": [
				{"id": 11, "created": "2026-01-10T09:00:00+0100", "modified": "2026-01-10T09:00:00+0100", "name": "Block admin", "description": "Blocks the admin area", "logIdentifier": "block_admin", "direction": "in", "ruleType": "domain", "subDomainName": "www.example.com.", "vhostId": 21, "sort": 1, "sync": true, "processNext": false, "enabled": true, "ruleLevel": 1,
					"actions": [{"name": "Block", "type": "block", "availablePhases": 1}],
					"conditions": [{"alias": "Path", "availablePhases": 1, "category": "URL", "matchingType": "PREFIX", "name": "url", "value": "/admin"}]
				},
				{"id": 12, "name": "Log all", "logIdentifier": "log_all", "direction": "in", "ruleType": "domain", "subDomainName": "ALL-1.", "sort": 1, "sync": true, "processNext": true, "enabled": true, "ruleLevel": 2, "actions": [], "conditions": []},
				{"id": 31, "name": "Managed rule", "logIdentifier": "managed_rule", "direction": "in", "ruleType": "tag", "tagId": 8, "sort": 1, "sync": true, "processNext": true, "enabled": true, "ruleLevel": 5, "actions": [], "conditions": []}
			]}`,
		},
	})

	rules, err := api.ListCombinedWAFRulesContext(context.Background(), 1, map[string]string{"subDomain": "www.example.com", "pageSize": "50"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); request.Query.Get("subDomain") != "www.example.com" || request.Query.Get("pageSize") != "50" || len(request.Query) != 2 {
		t.Errorf("Expected the parameters subDomain and pageSize, got %v", request.Query)
	}

	if len(rules) != 3 {
		t.Fatalf("Expected 3 rules, got %d", len(rules))
	}

	own := rules[0]
	if own.RuleLevel != WAFRuleLevelSubDomain || own.TagID != 0 {
		t.Errorf("Expected a rule of the subdomain without tag, got level %d and tag %d", own.RuleLevel, own.TagID)
	}
	if own.ID != 11 || own.Name != "Block admin" || own.LogIdentifier != "block_admin" || own.SubDomainName != "www.example.com." || own.Sort != 1 || !own.Enabled || own.ProcessNext {
		t.Errorf("Unexpected rule of the subdomain: %+v", own.WAFRule)
	}
	if own.Created == nil || own.Modified == nil {
		t.Errorf("Expected the timestamps of the rule, got %+v", own.WAFRule)
	}
	if len(own.Actions) != 1 || own.Actions[0].Type != "block" || len(own.Conditions) != 1 || own.Conditions[0].Value != "/admin" {
		t.Errorf("Expected the action and the condition of the rule, got %+v and %+v", own.Actions, own.Conditions)
	}

	if rules[1].RuleLevel != WAFRuleLevelDomain || rules[1].ID != 12 || rules[1].TagID != 0 {
		t.Errorf("Unexpected rule of the domain: %+v", rules[1])
	}

	if rules[2].RuleLevel != WAFRuleLevelMyraSubDomainTag || rules[2].ID != 31 || rules[2].TagID != 8 || rules[2].SubDomainName != "" {
		t.Errorf("Unexpected rule of the tag: %+v", rules[2])
	}
}

// TestListCombinedWAFRulesForDomain covers the list without parameters: the rules that apply
// to the whole domain.
func TestListCombinedWAFRulesForDomain(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/waf-rules/list": {
			Status: http.StatusOK,
			Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": [
				{"id": 12, "name": "Log all", "logIdentifier": "log_all", "direction": "in", "ruleType": "domain", "subDomainName": "ALL-1.", "sort": 1, "ruleLevel": 2, "actions": [], "conditions": []},
				{"id": 41, "name": "Tag rule", "logIdentifier": "tag_rule", "direction": "in", "ruleType": "tag", "tagId": 9, "sort": 1, "ruleLevel": 4, "actions": [], "conditions": []}
			]}`,
		},
	})

	rules, err := api.ListCombinedWAFRulesContext(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if request := requests.last(t); len(request.Query) != 0 {
		t.Errorf("Expected a request without parameters, got %v", request.Query)
	}

	if len(rules) != 2 || rules[0].RuleLevel != WAFRuleLevelDomain || rules[1].RuleLevel != WAFRuleLevelDomainTag || rules[1].TagID != 9 {
		t.Errorf("Unexpected rules: %+v", rules)
	}
}

// TestCombinedWAFRuleLevels pins the values of the level constants to the ones of the API.
func TestCombinedWAFRuleLevels(t *testing.T) {
	levels := []int{WAFRuleLevelSubDomain, WAFRuleLevelDomain, WAFRuleLevelSubDomainTag, WAFRuleLevelDomainTag, WAFRuleLevelMyraSubDomainTag, WAFRuleLevelMyraDomainTag}
	for i, level := range levels {
		if level != i+1 {
			t.Errorf("Expected the level %d, got %d", i+1, level)
		}
	}
}

// TestListCombinedWAFRulesDenied covers a domain the user may not read.
func TestListCombinedWAFRulesDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/waf-rules/list": {Status: http.StatusForbidden, Body: ""},
	})

	rules, err := api.ListCombinedWAFRulesContext(context.Background(), 1, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if rules != nil {
		t.Errorf("Expected no rules, got %+v", rules)
	}
}

// TestListCombinedWAFRulesGuards covers the call without its operation in the method table
// and with a decoder that returns another type.
func TestListCombinedWAFRulesGuards(t *testing.T) {
	checkCallGuards(t, []testGuardedCall{
		{
			Operation: "listCombinedWAFRules",
			Route:     "GET /domain/1/waf-rules/list",
			Call: func(api *API) (any, error) {
				return api.ListCombinedWAFRulesContext(context.Background(), 1, nil)
			},
		},
	})
}

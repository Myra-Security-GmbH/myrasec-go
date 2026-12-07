package myrasec

import (
	"context"
	"testing"
)

// wafRuleCrudAnswer is the WAF rule 15 of www.example.com the way the API answers a write
// that left the passed modified date. The rule is a copy of the rule 14.
func wafRuleCrudAnswer(modified string) string {
	return `{"id": 15, "created": "` + crudCreated + `", "modified": "` + modified + `", "expireDate": "2027-01-01T00:00:00+0100", "name": "Block scanners",
		"description": "Blocks requests of known scanners", "direction": "in", "logIdentifier": "block_scanners", "uuid": "00000000-0000-4000-8000-000000000015",
		"ruleType": "domain", "subDomainName": "www.example.com", "vhostId": 11, "copiedFrom": 14, "sort": 3, "sync": true, "template": false, "processNext": true,
		"enabled": true, ` + wafRuleCrudLists + `}`
}

// wafRuleCrudStored returns the rule of wafRuleCrudAnswer.
func wafRuleCrudStored(modified string) *WAFRule {
	actions, conditions := wafRuleCrudAnswered()

	return &WAFRule{
		ID:            15,
		Created:       crudDate(crudCreated),
		Modified:      crudDate(modified),
		ExpireDate:    crudDate("2027-01-01T00:00:00+0100"),
		Name:          "Block scanners",
		Description:   "Blocks requests of known scanners",
		Direction:     "in",
		LogIdentifier: "block_scanners",
		Uuid:          "00000000-0000-4000-8000-000000000015",
		RuleType:      "domain",
		SubDomainName: "www.example.com",
		VHostID:       11,
		CopiedFrom:    14,
		Sort:          3,
		Sync:          true,
		ProcessNext:   true,
		Enabled:       true,
		Actions:       actions,
		Conditions:    conditions,
	}
}

// wafRuleCrudCases holds the update and the delete of a WAF rule of a subdomain. An update
// finds the rule by the ID of the body, compares its modified date and answers with a new
// one. The route of the delete names nothing but the rule.
func wafRuleCrudCases() []crudCase {
	written := func() *WAFRule {
		rule := wafRuleCrudStored(crudModified)
		rule.Actions, rule.Conditions = wafRuleCrudActions(), wafRuleCrudConditions()

		return rule
	}

	return []crudCase{
		{
			name:      "UpdateWAFRuleContext",
			operation: "updateWAFRule",
			route:     "PUT /domain/1/www.example.com/waf-rules/15",
			body:      `{"id": 15, "modified": "` + crudModified + `", ` + wafRuleCrudUpdated + `}`,
			answer:    crudAnswer(wafRuleCrudAnswer(crudUpdated)),
			want:      wafRuleCrudStored(crudUpdated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateWAFRuleContext(ctx, written(), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateWAFRule(written(), 1, "www.example.com")
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteWAFRuleContext",
			operation: "deleteWAFRule",
			route:     "DELETE /domain/waf-rules/15",
			answer:    crudDeleted,
			want:      wafRuleCrudStored(crudModified),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteWAFRuleContext(ctx, wafRuleCrudStored(crudModified))
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteWAFRule(wafRuleCrudStored(crudModified))
			},
		},
	}
}

func TestWAFRuleCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, wafRuleCrudCases())
}

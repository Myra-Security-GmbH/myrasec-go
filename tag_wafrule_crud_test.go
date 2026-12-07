package myrasec

import (
	"context"
	"testing"
)

// The parts of a WAF rule the tests of the rules of a tag and of a subdomain share.
const (
	// wafRuleCrudLists holds the actions and the conditions of a rule the way the API
	// answers them. It names an action and a condition from its own catalogue: the label,
	// the category and the phases are no part of what a caller writes. An action of a rule
	// has no ID and neither has dates.
	wafRuleCrudLists = `"actions": [
			{"name": "Add header", "type": "add_header", "availablePhases": 3, "customKey": "X-Checked", "value": "scanner"}
		],
		"conditions": [
			{"id": 71, "category": "HEADER", "name": "custom_header", "alias": "Custom header", "availablePhases": 3, "key": "User-Agent", "value": "scanner",
				"matchingType": "IREGEX"}
		]`

	// wafRuleCrudUpdated holds the fields the API reads from the body of every write of a
	// rule: of an action its type, its key and its value, of a condition its name, its
	// key, its value and its matching type.
	wafRuleCrudUpdated = `"expireDate": "2027-01-01T00:00:00+0100", "name": "Block scanners", "description": "Blocks requests of known scanners",
		"logIdentifier": "block_scanners", "sort": 3, "sync": true, "processNext": true, "enabled": true,
		"actions": [{"type": "add_header", "customKey": "X-Checked", "value": "scanner"}],
		"conditions": [{"name": "custom_header", "matchingType": "IREGEX", "key": "User-Agent", "value": "scanner"}]`

	// wafRuleCrudCreated holds the fields the API reads from the body of a create: it
	// takes the direction of a rule from the body of its create only.
	wafRuleCrudCreated = `"direction": "in", ` + wafRuleCrudUpdated
)

// wafRuleCrudActions returns the actions a caller writes and wafRuleCrudConditions the
// conditions.
func wafRuleCrudActions() []*WAFAction {
	return []*WAFAction{{Type: "add_header", CustomKey: "X-Checked", Value: "scanner"}}
}

func wafRuleCrudConditions() []*WAFCondition {
	return []*WAFCondition{{Name: "custom_header", MatchingType: "IREGEX", Key: "User-Agent", Value: "scanner"}}
}

// wafRuleCrudAnswered returns the actions and the conditions of wafRuleCrudLists.
func wafRuleCrudAnswered() ([]*WAFAction, []*WAFCondition) {
	actions := []*WAFAction{{Type: "add_header", Name: "Add header", CustomKey: "X-Checked", Value: "scanner", AvailablePhases: 3}}
	conditions := []*WAFCondition{{
		ID: 71, Name: "custom_header", MatchingType: "IREGEX", Key: "User-Agent", Value: "scanner", Alias: "Custom header", Category: "HEADER", AvailablePhases: 3,
	}}

	return actions, conditions
}

// tagWAFRuleCrudAnswer is the WAF rule 15 of the tag 21 the way the API answers a write that
// left the passed modified date.
func tagWAFRuleCrudAnswer(modified string) string {
	return `{"id": 15, "created": "` + crudCreated + `", "modified": "` + modified + `", "expireDate": "2027-01-01T00:00:00+0100", "name": "Block scanners",
		"description": "Blocks requests of known scanners", "direction": "in", "logIdentifier": "block_scanners", "uuid": "00000000-0000-4000-8000-000000000015",
		"sort": 3, "sync": true, "processNext": true, "enabled": true, "template": false, "ruleType": "tag", "tagId": 21, ` + wafRuleCrudLists + `}`
}

// tagWAFRuleCrudStored returns the rule of tagWAFRuleCrudAnswer.
func tagWAFRuleCrudStored(modified string) *TagWAFRule {
	actions, conditions := wafRuleCrudAnswered()

	return &TagWAFRule{
		ID:            15,
		Created:       crudDate(crudCreated),
		Modified:      crudDate(modified),
		ExpireDate:    crudDate("2027-01-01T00:00:00+0100"),
		Name:          "Block scanners",
		Description:   "Blocks requests of known scanners",
		Direction:     "in",
		LogIdentifier: "block_scanners",
		Uuid:          "00000000-0000-4000-8000-000000000015",
		Sort:          3,
		Sync:          true,
		ProcessNext:   true,
		Enabled:       true,
		Actions:       actions,
		Conditions:    conditions,
		TagId:         21,
	}
}

// tagWAFRuleCrudWritten returns the rule the way a caller writes it. With an ID it is the
// stored rule 15 with the modified date the caller knows.
func tagWAFRuleCrudWritten(id int) *TagWAFRule {
	rule := &TagWAFRule{
		ExpireDate:    crudDate("2027-01-01T00:00:00+0100"),
		Name:          "Block scanners",
		Description:   "Blocks requests of known scanners",
		Direction:     "in",
		LogIdentifier: "block_scanners",
		Sort:          3,
		Sync:          true,
		ProcessNext:   true,
		Enabled:       true,
		Actions:       wafRuleCrudActions(),
		Conditions:    wafRuleCrudConditions(),
		TagId:         21,
	}
	if id > 0 {
		rule.ID = id
		rule.Modified = crudDate(crudModified)
	}

	return rule
}

// tagWAFRuleCrudCases holds the create, the update and the delete of a WAF rule of a tag.
// The update and the delete take the tag from the rule. An update finds the rule by the ID
// of the body, compares its modified date and answers with a new one.
func tagWAFRuleCrudCases() []crudCase {
	return []crudCase{
		{
			name:      "CreateTagWAFRuleContext",
			operation: "createTagWAFRule",
			route:     "POST /tag/21/waf-rules",
			body:      `{"tagId": 21, ` + wafRuleCrudCreated + `}`,
			answer:    crudCreatedAnswer(tagWAFRuleCrudAnswer(crudCreated)),
			want:      tagWAFRuleCrudStored(crudCreated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateTagWAFRuleContext(ctx, tagWAFRuleCrudWritten(0), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateTagWAFRule(tagWAFRuleCrudWritten(0), 21)
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateTagWAFRuleContext",
			operation: "updateTagWAFRule",
			route:     "PUT /tag/21/waf-rules/15",
			body:      `{"id": 15, "modified": "` + crudModified + `", "tagId": 21, ` + wafRuleCrudUpdated + `}`,
			answer:    crudAnswer(tagWAFRuleCrudAnswer(crudUpdated)),
			want:      tagWAFRuleCrudStored(crudUpdated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateTagWAFRuleContext(ctx, tagWAFRuleCrudWritten(15))
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateTagWAFRule(tagWAFRuleCrudWritten(15))
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteTagWAFRuleContext",
			operation: "deleteTagWAFRule",
			route:     "DELETE /tag/21/waf-rules/15",
			answer:    crudDeleted,
			want:      tagWAFRuleCrudStored(crudModified),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteTagWAFRuleContext(ctx, tagWAFRuleCrudStored(crudModified))
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteTagWAFRule(tagWAFRuleCrudStored(crudModified))
			},
		},
	}
}

func TestTagWAFRuleCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, tagWAFRuleCrudCases())
}

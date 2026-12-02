package myrasec

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// requestBodyFields decodes the JSON object a recorded request carried as its body.
func requestBodyFields(t *testing.T, request testRequest) map[string]any {
	t.Helper()

	fields := map[string]any{}
	if err := json.Unmarshal(request.Body, &fields); err != nil {
		t.Fatalf("Expected a JSON object as request body but got [%s]: %s", request.Body, err)
	}

	return fields
}

func TestGetDomainAttributes(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domains/1": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 1, "modified": "2026-01-10T09:00:00+0100", "name": "example.com", "autoUpdate": true, "organizationId": 7,
			 "environment": "test", "template": "base", "locked": true, "maintenance": true}
		]}`},
	})

	domain, err := api.GetDomainContext(context.Background(), 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if domain.Environment != DomainEnvironmentTest {
		t.Errorf("Expected Environment to be [%s] but got [%s]", DomainEnvironmentTest, domain.Environment)
	}

	if domain.Template != "base" {
		t.Errorf("Expected Template to be [%s] but got [%s]", "base", domain.Template)
	}

	if !domain.Locked {
		t.Error("Expected Locked to be true")
	}

	if !domain.Maintenance {
		t.Error("Expected Maintenance to be true")
	}

	if domain.OrganizationID != 7 {
		t.Errorf("Expected OrganizationID to be [%d] but got [%d]", 7, domain.OrganizationID)
	}

	if domain.TagID != 0 {
		t.Errorf("Expected TagID to be empty but got [%d]", domain.TagID)
	}
}

func TestListDomainsWithTagType(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domains": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": [
			{"id": 1, "name": "example.com", "environment": "live", "tagId": 15},
			{"id": 2, "name": "example.org", "environment": "live"}
		]}`},
	})

	domains, err := api.ListDomainsContext(context.Background(), map[string]string{"tagType": "WAF"})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if tagType := requests.last(t).Query.Get("tagType"); tagType != "WAF" {
		t.Errorf("Expected the query parameter tagType to be [%s] but got [%s]", "WAF", tagType)
	}

	if len(domains) != 2 {
		t.Fatalf("Expected [%d] domains but got [%d]", 2, len(domains))
	}

	if domains[0].TagID != 15 {
		t.Errorf("Expected TagID to be [%d] but got [%d]", 15, domains[0].TagID)
	}

	if domains[1].TagID != 0 {
		t.Errorf("Expected TagID of a domain without such a tag to be empty but got [%d]", domains[1].TagID)
	}
}

func TestUpdateDomainSendsBackEnvironmentAndTemplate(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domains/1": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 1, "modified": "2026-01-10T09:00:00+0100", "name": "example.com", "autoUpdate": true, "organizationId": 7,
			 "environment": "test", "template": "base"}
		]}`},
		"PUT /domains/1": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 1, "modified": "2026-01-10T09:05:00+0100", "name": "example.com", "autoUpdate": false, "organizationId": 7,
			 "environment": "test", "template": "base"}
		]}`},
	})

	domain, err := api.GetDomainContext(context.Background(), 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	domain.AutoUpdate = false

	updated, err := api.UpdateDomainContext(context.Background(), domain)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	request := requests.last(t)
	if request.Method != http.MethodPut {
		t.Fatalf("Expected the last request to be a [%s] but got [%s]", http.MethodPut, request.Method)
	}

	fields := requestBodyFields(t, request)
	if fields["environment"] != "test" {
		t.Errorf("Expected the update to send environment [%s] but got [%v]", "test", fields["environment"])
	}

	if fields["template"] != "base" {
		t.Errorf("Expected the update to send template [%s] but got [%v]", "base", fields["template"])
	}

	if updated.Environment != DomainEnvironmentTest {
		t.Errorf("Expected Environment to be [%s] but got [%s]", DomainEnvironmentTest, updated.Environment)
	}

	if updated.Template != "base" {
		t.Errorf("Expected Template to be [%s] but got [%s]", "base", updated.Template)
	}
}

// A domain that is not read first carries no environment and no template. The update sends
// neither attribute then, so the API applies its defaults.
func TestUpdateDomainWithoutEnvironmentAndTemplate(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /domains/1": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 1, "name": "example.com", "autoUpdate": true, "environment": "live"}
		]}`},
	})

	updated, err := api.UpdateDomainContext(context.Background(), &Domain{ID: 1, Name: "example.com", AutoUpdate: true})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	fields := requestBodyFields(t, requests.last(t))
	for _, name := range []string{"environment", "template", "locked", "maintenance", "organizationId", "tagId"} {
		if _, ok := fields[name]; ok {
			t.Errorf("Expected the update not to send [%s] but got [%v]", name, fields[name])
		}
	}

	if updated.Environment != DomainEnvironmentLive {
		t.Errorf("Expected Environment to be [%s] but got [%s]", DomainEnvironmentLive, updated.Environment)
	}
}

func TestTagComment(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /tags/5": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 5, "modified": "2026-01-10T09:00:00+0100", "name": "shop", "type": "WAF", "comment": "Rules of the shop"}
		]}`},
		"PUT /tags/5": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 5, "modified": "2026-01-10T09:05:00+0100", "name": "shop", "type": "WAF", "comment": "Rules of the web shop"}
		]}`},
	})

	tag, err := api.GetTagContext(context.Background(), 5)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if tag.Comment != "Rules of the shop" {
		t.Errorf("Expected Comment to be [%s] but got [%s]", "Rules of the shop", tag.Comment)
	}

	tag.Comment = "Rules of the web shop"

	updated, err := api.UpdateTagContext(context.Background(), tag)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	fields := requestBodyFields(t, requests.last(t))
	if fields["comment"] != "Rules of the web shop" {
		t.Errorf("Expected the update to send comment [%s] but got [%v]", "Rules of the web shop", fields["comment"])
	}

	if updated.Comment != "Rules of the web shop" {
		t.Errorf("Expected Comment to be [%s] but got [%s]", "Rules of the web shop", updated.Comment)
	}
}

// A tag that is not read first carries no comment. The update sends no comment then, so the
// API removes the stored one.
func TestUpdateTagWithoutComment(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /tags/5": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 5, "name": "shop", "type": "WAF"}
		]}`},
	})

	updated, err := api.UpdateTagContext(context.Background(), &Tag{ID: 5, Name: "shop", Type: "WAF"})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if _, ok := requestBodyFields(t, requests.last(t))["comment"]; ok {
		t.Error("Expected the update not to send a comment")
	}

	if updated.Comment != "" {
		t.Errorf("Expected Comment to be empty but got [%s]", updated.Comment)
	}
}

func TestSSLCertificateRequestProviderError(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /ssl/requests/9": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 9, "status": "FAILED", "failureReason": "ORDER_FAILED", "customerActionable": true,
			 "providerErrorCode": "PROVIDER_DOMAIN_NOT_AUTHORIZED",
			 "providerErrorDetail": "The domain www.example.com is not available for enrollment.",
			 "subjectAlternativeNames": [], "assignments": []}
		]}`},
		"GET /ssl/requests/10": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 10, "status": "FAILED", "failureReason": "CERT_LOAD_FAILED", "customerActionable": false,
			 "subjectAlternativeNames": [], "assignments": []}
		]}`},
	})

	request, err := api.GetSSLCertificateRequestContext(context.Background(), 9)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if request.ProviderErrorCode != SSLCertificateRequestProviderErrorDomainNotAuthorized {
		t.Errorf("Expected ProviderErrorCode to be [%s] but got [%s]", SSLCertificateRequestProviderErrorDomainNotAuthorized, request.ProviderErrorCode)
	}

	if request.ProviderErrorDetail != "The domain www.example.com is not available for enrollment." {
		t.Errorf("Expected ProviderErrorDetail to hold the message of the provider but got [%s]", request.ProviderErrorDetail)
	}

	if !request.CustomerActionable {
		t.Error("Expected CustomerActionable to be true")
	}

	request, err = api.GetSSLCertificateRequestContext(context.Background(), 10)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if request.ProviderErrorCode != "" || request.ProviderErrorDetail != "" {
		t.Errorf("Expected no provider error but got [%s] [%s]", request.ProviderErrorCode, request.ProviderErrorDetail)
	}
}

func TestListMaintenancesVHostID(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/www.example.com/maintenances": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 1, "pageSize": 50, "data": [
			{"id": 3, "start": "2026-01-10T09:00:00+0100", "end": "2026-01-10T10:00:00+0100", "active": false,
			 "content": "<html></html>", "fqdn": "www.example.com.", "vhostId": 44}
		]}`},
	})

	maintenances, err := api.ListMaintenancesContext(context.Background(), 1, "www.example.com", nil)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(maintenances) != 1 {
		t.Fatalf("Expected [%d] maintenance but got [%d]", 1, len(maintenances))
	}

	if maintenances[0].VHostID != 44 {
		t.Errorf("Expected VHostID to be [%d] but got [%d]", 44, maintenances[0].VHostID)
	}
}

func TestFetchWAFRuleVHostIDAndCopiedFrom(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/waf-rules/8": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 8, "name": "block", "direction": "in", "subDomainName": "www.example.com.", "vhostId": 44, "copiedFrom": 5}
		]}`},
	})

	rule, err := api.FetchWAFRuleContext(context.Background(), 8, nil)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if rule.VHostID != 44 {
		t.Errorf("Expected VHostID to be [%d] but got [%d]", 44, rule.VHostID)
	}

	if rule.CopiedFrom != 5 {
		t.Errorf("Expected CopiedFrom to be [%d] but got [%d]", 5, rule.CopiedFrom)
	}
}

// The API reads copiedFrom on create only, so that is the write that carries it.
func TestCreateWAFRuleCopiedFrom(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/www.example.com/waf-rules": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 9, "name": "block", "direction": "in", "subDomainName": "www.example.com.", "vhostId": 44, "copiedFrom": 5}
		]}`},
	})

	created, err := api.CreateWAFRuleContext(context.Background(), &WAFRule{Name: "block", Direction: "in", CopiedFrom: 5}, 1, "www.example.com")
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if copiedFrom := requestBodyFields(t, requests.last(t))["copiedFrom"]; copiedFrom != float64(5) {
		t.Errorf("Expected the create to send copiedFrom [%d] but got [%v]", 5, copiedFrom)
	}

	if created.CopiedFrom != 5 || created.VHostID != 44 {
		t.Errorf("Expected CopiedFrom [%d] and VHostID [%d] but got [%d] and [%d]", 5, 44, created.CopiedFrom, created.VHostID)
	}

	// Without a value both attributes are left out.
	_, err = api.CreateWAFRuleContext(context.Background(), &WAFRule{Name: "block", Direction: "in"}, 1, "www.example.com")
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	fields := requestBodyFields(t, requests.last(t))
	for _, name := range []string{"copiedFrom", "vhostId"} {
		if _, ok := fields[name]; ok {
			t.Errorf("Expected the create not to send [%s] but got [%v]", name, fields[name])
		}
	}
}

func TestListMyPermissionsTagType(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /user/permissions": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": [
			{"id": 77, "action": "READ", "objectPermissionType": "USER", "objectInstance": 15, "name": "shop", "tagType": "WAF"},
			{"id": 78, "action": "READ", "objectPermissionType": "USER", "objectInstance": 1, "name": "example.com"}
		]}`},
	})

	permissions, err := api.ListMyPermissionsContext(context.Background(), nil)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(permissions) != 2 {
		t.Fatalf("Expected [%d] permissions but got [%d]", 2, len(permissions))
	}

	if permissions[0].TagType != "WAF" {
		t.Errorf("Expected TagType to be [%s] but got [%s]", "WAF", permissions[0].TagType)
	}

	if permissions[1].TagType != "" {
		t.Errorf("Expected TagType of a permission that belongs to no tag to be empty but got [%s]", permissions[1].TagType)
	}
}

func TestGetUserGroupOrganizationID(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /user/groups/3": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 3, "name": "Operations", "type": "USER", "organizationId": 7}
		]}`},
	})

	group, err := api.GetUserGroupContext(context.Background(), 3)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if group.OrganizationID != 7 {
		t.Errorf("Expected OrganizationID to be [%d] but got [%d]", 7, group.OrganizationID)
	}
}

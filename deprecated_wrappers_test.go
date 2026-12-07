package myrasec

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// deprecatedOnlyCases holds the entry points without a context whose siblings with a
// context have tests of their own. A case here needs the request, an answer the sibling
// decodes and the two calls.
func deprecatedOnlyCases() []crudCase {
	created := crudCreatedAnswer

	const (
		record     = `{"id": 5, "name": "www.example.com", "value": "192.0.2.10", "recordType": "A", "ttl": 300, "active": true, "enabled": true}`
		domain     = `{"id": 1, "name": "example.com", "autoUpdate": true}`
		errorPage  = `{"id": 7, "errorCode": 404, "content": "<h1>Not found</h1>", "subDomainName": "www.example.com", "created": "` + crudCreated + `", "modified": "` + crudModified + `"}`
		permission = `{"id": 77, "action": "READ", "objectType": "Domain", "objectPermissionType": "USER", "objectInstance": 1}`
		group      = `{"id": 3, "name": "operations", "type": "USER"}`
		settings   = `{"access_log": true, "cdn": false}`
	)

	newRecord := func() *DNSRecord {
		return &DNSRecord{Name: "www", Value: "192.0.2.10", RecordType: "A", TTL: 300, Active: true, Enabled: true}
	}
	storedRecord := func() *DNSRecord {
		stored := newRecord()
		stored.ID = 5
		return stored
	}
	page := func() *ErrorPage {
		return &ErrorPage{ErrorCode: 404, Content: "<h1>Not found</h1>", SubDomainName: "www.example.com"}
	}
	access := func() *ObjectPermission {
		return &ObjectPermission{Action: PermissionActionRead, ObjectType: "Domain", ObjectPermissionType: PermissionTypeUser, ObjectInstance: 1}
	}
	logging := func() *Settings {
		return &Settings{AccessLog: BoolPtr(true)}
	}
	paging := func() map[string]string {
		return map[string]string{"page": "2", "pageSize": "50"}
	}

	return []crudCase{
		{
			name:   "ClearCacheContext",
			route:  "PUT /domain/1/cache-clear",
			answer: crudAnswer(`{"fqdn": "www.example.com", "resource": "/assets/*.js", "recursive": true}`),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.ClearCacheContext(ctx, &CacheClear{FQDN: "www.example.com", Resource: "/assets/*.js", Recursive: true}, 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.ClearCache(&CacheClear{FQDN: "www.example.com", Resource: "/assets/*.js", Recursive: true}, 1)
			},
		},
		{
			name:   "CreateCacheSettingContext",
			route:  "POST /domain/1/www.example.com/cache-settings",
			answer: created(tagCacheSettingCrudAnswer(crudCreated)),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateCacheSettingContext(ctx, tagCacheSettingCrudSetting(0, ""), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateCacheSetting(tagCacheSettingCrudSetting(0, ""), 1, "www.example.com")
			},
		},
		{
			name:   "UpdateCacheSettingContext",
			route:  "PUT /domain/1/www.example.com/cache-settings/5",
			answer: crudAnswer(tagCacheSettingCrudAnswer(crudUpdated)),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateCacheSettingContext(ctx, tagCacheSettingCrudSetting(5, crudModified), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateCacheSetting(tagCacheSettingCrudSetting(5, crudModified), 1, "www.example.com")
			},
		},
		{
			name:   "CreateDNSRecordContext",
			route:  "POST /domain/1/dns-records",
			answer: created(record),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateDNSRecordContext(ctx, newRecord(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateDNSRecord(newRecord(), 1)
			},
		},
		{
			name:   "UpdateDNSRecordContext",
			route:  "PUT /domain/1/dns-records/5",
			answer: crudAnswer(record),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateDNSRecordContext(ctx, storedRecord(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateDNSRecord(storedRecord(), 1)
			},
		},
		{
			name:   "DeleteDNSRecordContext",
			route:  "DELETE /domain/1/dns-records/5",
			answer: crudDeleted,
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteDNSRecordContext(ctx, storedRecord(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteDNSRecord(storedRecord(), 1)
			},
		},
		{
			name:   "CreateDomainContext",
			route:  "POST /domains",
			answer: created(domain),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateDomainContext(ctx, &Domain{Name: "example.com", AutoUpdate: true})
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateDomain(&Domain{Name: "example.com", AutoUpdate: true})
			},
		},
		{
			name:   "UpdateDomainContext",
			route:  "PUT /domains/1",
			answer: crudAnswer(domain),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateDomainContext(ctx, &Domain{ID: 1, Name: "example.com", AutoUpdate: true})
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateDomain(&Domain{ID: 1, Name: "example.com", AutoUpdate: true})
			},
		},
		{
			name:   "CreateErrorPageContext",
			route:  "POST /domain/1/errorpages",
			answer: created(errorPage),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateErrorPageContext(ctx, page(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateErrorPage(page(), 1)
			},
		},
		{
			name:   "UpdateErrorPageContext",
			route:  "POST /domain/1/errorpages",
			answer: crudAnswer(errorPage),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateErrorPageContext(ctx, page(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateErrorPage(page(), 1)
			},
		},
		{
			name:   "CheckMyPermissionContext",
			route:  "POST /user/permissions/check",
			answer: testResponse{Status: http.StatusOK, Body: `{"error": false, "data": {"isAuthorized": true}}`},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CheckMyPermissionContext(ctx, access())
			},
			deprecated: func(api *API) (any, error) {
				return api.CheckMyPermission(access())
			},
		},
		{
			name:   "AddUserPermissionContext",
			route:  "POST /user/12/permissions",
			answer: created(permission),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.AddUserPermissionContext(ctx, access(), 12)
			},
			deprecated: func(api *API) (any, error) {
				return api.AddUserPermission(access(), 12)
			},
		},
		{
			name:   "AddUserGroupPermissionContext",
			route:  "POST /user/group/3/permissions",
			answer: created(permission),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.AddUserGroupPermissionContext(ctx, access(), 3)
			},
			deprecated: func(api *API) (any, error) {
				return api.AddUserGroupPermission(access(), 3)
			},
		},
		{
			name:   "CreateRedirectContext",
			route:  "POST /domain/1/redirects/www.example.com",
			answer: created(redirectCrudAnswer(crudCreated)),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateRedirectContext(ctx, &Redirect{Type: "permanent", Source: "/old", Destination: "/new", MatchingType: "prefix", Enabled: true}, 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateRedirect(&Redirect{Type: "permanent", Source: "/old", Destination: "/new", MatchingType: "prefix", Enabled: true}, 1, "www.example.com")
			},
		},
		{
			name:   "ListSettingsFullContext",
			route:  "GET /domain/1/www.example.com/settings",
			query:  url.Values{"page": {"2"}, "pageSize": {"50"}},
			answer: testResponse{Status: http.StatusOK, Body: `{"domain": ` + settings + `, "parent": {"access_log": false}}`},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.ListSettingsFullContext(ctx, 1, "www.example.com", paging())
			},
			deprecated: func(api *API) (any, error) {
				return api.ListSettingsFull(1, "www.example.com", paging())
			},
		},
		{
			name:   "UpdateSettingsContext",
			route:  "POST /domain/1/www.example.com/settings",
			answer: crudAnswer(settings),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateSettingsContext(ctx, logging(), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateSettings(logging(), 1, "www.example.com")
			},
		},
		{
			name:   "UpdateSettingsPartialContext",
			route:  "POST /domain/1/www.example.com/settings",
			answer: crudAnswer(settings),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateSettingsPartialContext(ctx, map[string]any{"access_log": true}, 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateSettingsPartial(map[string]any{"access_log": true}, 1, "www.example.com")
			},
		},
		{
			name:   "CreateSSLCertificateContext",
			route:  "POST /domain/1/certificates",
			answer: testResponse{Status: http.StatusOK, Body: sslCertificateSavedBody},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateSSLCertificateContext(ctx, newSSLCertificateFixture(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateSSLCertificate(newSSLCertificateFixture(), 1)
			},
		},
		{
			name:   "UpdateTagContext",
			route:  "PUT /tags/21",
			answer: crudAnswer(tagCrudAnswer),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateTagContext(ctx, tagCrudTag(21))
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateTag(tagCrudTag(21))
			},
		},
		{
			name:   "UpdateTagSettingsContext",
			route:  "PUT /tag/21/settings",
			answer: crudAnswer(settings),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateTagSettingsContext(ctx, logging(), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateTagSettings(logging(), 21)
			},
		},
		{
			name:   "UpdateTagSettingsPartialContext",
			route:  "PUT /tag/21/settings",
			answer: crudAnswer(settings),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateTagSettingsPartialContext(ctx, map[string]any{"access_log": true}, 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateTagSettingsPartial(map[string]any{"access_log": true}, 21)
			},
		},
		{
			name:   "UpdateUserGroupContext",
			route:  "PUT /user/groups/3",
			answer: crudAnswer(group),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateUserGroupContext(ctx, &UserGroup{ID: 3, Name: "operations", Type: UserGroupTypeUser})
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateUserGroup(&UserGroup{ID: 3, Name: "operations", Type: UserGroupTypeUser})
			},
		},
		{
			name:   "AddUserToGroupContext",
			route:  "POST /user/group/3/users",
			answer: created(`{"id": 91, "userId": 12, "role": "ROLE_USER"}`),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.AddUserToGroupContext(ctx, &GroupRole{UserID: 12, Role: "ROLE_USER"}, 3)
			},
			deprecated: func(api *API) (any, error) {
				return api.AddUserToGroup(&GroupRole{UserID: 12, Role: "ROLE_USER"}, 3)
			},
		},
		{
			name:   "CreateWAFRuleContext",
			route:  "POST /domain/1/www.example.com/waf-rules",
			answer: created(wafRuleCrudAnswer(crudCreated)),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateWAFRuleContext(ctx, &WAFRule{Name: "Block scanners", Direction: "in", LogIdentifier: "block_scanners", Enabled: true}, 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateWAFRule(&WAFRule{Name: "Block scanners", Direction: "in", LogIdentifier: "block_scanners", Enabled: true}, 1, "www.example.com")
			},
		},
	}
}

// TestDeprecatedEntryPoints pins that an entry point without a context is its sibling with
// context.Background(): it sends the same requests and returns the same result, for an
// answer of the API and for a refusal. It fails like its sibling when the operation of the
// sibling is missing in the method table.
func TestDeprecatedEntryPoints(t *testing.T) {
	t.Parallel()

	cases := slices.Concat(
		apiKeyCrudCases(), cacheSettingCrudCases(), domainCrudCases(), errorPageCrudCases(), ipFilterCrudCases(), maintenanceCrudCases(),
		maintenanceTemplateCrudCases(), permissionCrudCases(), redirectCrudCases(), tagCrudCases(), tagCacheSettingCrudCases(),
		tagInformationCrudCases(), tagSettingsCrudCases(), tagWAFRuleCrudCases(), userGroupCrudCases(), wafRuleCrudCases(),
		waitingRoomCrudCases(), zoneConfigCrudCases(), deprecatedOnlyCases(),
	)

	for _, c := range cases {
		name := strings.TrimSuffix(c.name, "Context")
		operation := strings.ToLower(name[:1]) + name[1:]

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			t.Run("operation missing in the method table", func(t *testing.T) {
				t.Parallel()
				api, requests := newTestAPI(t, c.routes(c.answer))
				if _, ok := api.methods[operation]; !ok {
					t.Fatalf("Expected the operation %s in the method table", operation)
				}
				delete(api.methods, operation)
				_, wantErr := c.call(context.Background(), api)

				got, err := c.deprecated(api)
				if err == nil || wantErr == nil || err.Error() != wantErr.Error() {
					t.Errorf("Expected the error of the sibling %v, got %v", wantErr, err)
				}
				if !crudIsNil(got) {
					t.Errorf("Expected a nil result, got %+v", got)
				}
				if sent := requests.all(); len(sent) != 0 {
					t.Errorf("Expected no request, got %+v", sent)
				}
			})

			for name, answer := range map[string]testResponse{
				"answer":  c.answer,
				"refusal": {Status: http.StatusBadRequest, Body: crudRefused},
			} {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					sibling, wantRequests := newTestAPI(t, c.routes(answer))
					want, wantErr := c.call(context.Background(), sibling)

					api, requests := newTestAPI(t, c.routes(answer))
					got, err := c.deprecated(api)

					sent := requests.all()
					if len(sent) != len(c.lookups)+1 || !reflect.DeepEqual(sent, wantRequests.all()) {
						t.Fatalf("Expected the requests of the sibling %+v, got %+v", wantRequests.all(), sent)
					}
					if route := sent[len(sent)-1].Method + " " + sent[len(sent)-1].Path; route != c.route {
						t.Errorf("Expected the request %s, got %s", c.route, route)
					}

					if answer.Status == http.StatusBadRequest {
						var apiErr, wantAPIErr *APIError
						if !errors.As(err, &apiErr) || !errors.As(wantErr, &wantAPIErr) || !reflect.DeepEqual(apiErr, wantAPIErr) {
							t.Errorf("Expected the error of the sibling %v, got %v", wantErr, err)
						}
						if !crudIsNil(got) || !crudIsNil(want) {
							t.Errorf("Expected nil results, got %+v and %+v from the sibling", got, want)
						}
						return
					}

					if err != nil || wantErr != nil {
						t.Fatalf("Expected not to get an error but got %v and %v from the sibling", err, wantErr)
					}
					if crudIsNil(got) || !reflect.DeepEqual(got, want) {
						t.Errorf("Expected the result of the sibling %+v, got %+v", want, got)
					}
				})
			}
		})
	}
}

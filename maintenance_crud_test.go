package myrasec

import (
	"context"
	"testing"
)

// The pages of the maintenance tests: the one a caller writes and the one of another
// subdomain the API copies.
const (
	maintenanceCrudPage   = "<html><body>Back soon</body></html>"
	maintenanceCrudCopied = "<html><body>The shop is closed</body></html>"
)

// maintenanceCrudPlanned returns the maintenance 7 of www.example.com after its create: it
// lies ahead, so the API answers it as not active.
func maintenanceCrudPlanned() *Maintenance {
	return &Maintenance{
		ID:       7,
		Created:  crudDate(crudCreated),
		Modified: crudDate(crudCreated),
		Start:    crudDate("2026-12-24T22:00:00+0100"),
		End:      crudDate("2026-12-25T02:00:00+0100"),
		Content:  maintenanceCrudPage,
		FQDN:     "www.example.com",
		VHostID:  11,
	}
}

// maintenanceCrudRunning returns the maintenance 7 after its update: it has begun and shows
// the page the API copied from another subdomain.
func maintenanceCrudRunning() *Maintenance {
	return &Maintenance{
		ID:       7,
		Created:  crudDate(crudCreated),
		Modified: crudDate(crudUpdated),
		Start:    crudDate("2026-10-02T22:00:00+0200"),
		End:      crudDate("2026-12-25T02:00:00+0100"),
		Active:   true,
		Content:  maintenanceCrudCopied,
		FQDN:     "www.example.com",
		VHostID:  11,
	}
}

// maintenanceCrudCases holds the create, the update and the delete of a maintenance. The
// API takes the subdomain from the route and reads the two dates. It reads the page of the
// body unless the body names a subdomain to copy the page from. An update finds the
// maintenance by the ID of the body, compares its modified date and answers with a new one.
func maintenanceCrudCases() []crudCase {
	create := func() *Maintenance {
		return &Maintenance{
			Start:   crudDate("2026-12-24T22:00:00+0100"),
			End:     crudDate("2026-12-25T02:00:00+0100"),
			Content: maintenanceCrudPage,
			FQDN:    "www.example.com",
		}
	}
	update := func() *Maintenance {
		return &Maintenance{
			ID:          7,
			Modified:    crudDate(crudModified),
			Start:       crudDate("2026-10-02T22:00:00+0200"),
			End:         crudDate("2026-12-25T02:00:00+0100"),
			ContentFrom: "shop.example.com",
			FQDN:        "www.example.com",
		}
	}

	return []crudCase{
		{
			name:      "CreateMaintenanceContext",
			operation: "createMaintenance",
			route:     "POST /domain/1/www.example.com/maintenances",
			body:      `{"start": "2026-12-24T22:00:00+0100", "end": "2026-12-25T02:00:00+0100", "content": "<html><body>Back soon</body></html>"}`,
			unset:     []string{"contentFrom"},
			answer: crudCreatedAnswer(`{"id": 7, "created": "` + crudCreated + `", "modified": "` + crudCreated + `", "content": "<html><body>Back soon</body></html>",
				"start": "2026-12-24T22:00:00+0100", "end": "2026-12-25T02:00:00+0100", "fqdn": "www.example.com", "active": false, "vhostId": 11}`),
			want: maintenanceCrudPlanned(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateMaintenanceContext(ctx, create(), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateMaintenance(create(), 1, "www.example.com")
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateMaintenanceContext",
			operation: "updateMaintenance",
			route:     "PUT /domain/1/www.example.com/maintenances/7",
			body: `{"id": 7, "modified": "` + crudModified + `", "start": "2026-10-02T22:00:00+0200", "end": "2026-12-25T02:00:00+0100",
				"contentFrom": "shop.example.com"}`,
			answer: crudAnswer(`{"id": 7, "created": "` + crudCreated + `", "modified": "` + crudUpdated + `", "content": "<html><body>The shop is closed</body></html>",
				"start": "2026-10-02T22:00:00+0200", "end": "2026-12-25T02:00:00+0100", "fqdn": "www.example.com", "active": true, "vhostId": 11}`),
			want: maintenanceCrudRunning(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateMaintenanceContext(ctx, update(), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateMaintenance(update(), 1, "www.example.com")
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteMaintenanceContext",
			operation: "deleteMaintenance",
			route:     "DELETE /domain/1/www.example.com/maintenances/7",
			answer:    crudDeleted,
			want:      maintenanceCrudPlanned(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteMaintenanceContext(ctx, maintenanceCrudPlanned(), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteMaintenance(maintenanceCrudPlanned(), 1, "www.example.com")
			},
		},
	}
}

func TestMaintenanceCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, maintenanceCrudCases())
}

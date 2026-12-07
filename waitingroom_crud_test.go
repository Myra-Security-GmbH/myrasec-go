package myrasec

import (
	"context"
	"net/http"
	"net/url"
	"testing"
)

// waitingRoomCrudRow is the waiting room 5 of www.example.com the way the API lists it and
// answers a write that left the passed modified date: without the page of the room. The
// read of one room adds the page.
func waitingRoomCrudRow(modified, page string) string {
	return `{"objectType": "WaitingRoomVO", "id": 5, "created": "` + crudCreated + `", "modified": "` + modified + `", "name": "Checkout", "maxConcurrent": 300,
		"sessionTimeout": 200, "waitRefresh": 100, "paths": ["/checkout", "/cart"], "subDomainName": "www.example.com", "vhostId": 11` + page + `}`
}

// waitingRoomCrudPage is the page of the waiting room. The API returns it with the read of
// one room only.
const waitingRoomCrudPage = "<html><body>Please wait</body></html>"

// waitingRoomCrudRoom returns the waiting room of waitingRoomCrudRow with the passed page.
// Without an ID it is the room before its create.
func waitingRoomCrudRoom(id int, modified, content string) *WaitingRoom {
	room := &WaitingRoom{
		Name:           "Checkout",
		VhostId:        11,
		SubDomainName:  "www.example.com",
		MaxConcurrent:  300,
		SessionTimeout: 200,
		WaitRefresh:    100,
		Paths:          []string{"/checkout", "/cart"},
		Content:        content,
	}
	if id > 0 {
		room.ID = id
		room.Created = crudDate(crudCreated)
		room.Modified = crudDate(modified)
	}

	return room
}

// waitingRoomCrudCases holds the list of the waiting rooms of a subdomain, the read of one
// room and the create, the update and the delete of a room. The API finds the subdomain of
// a new room by the ID of its virtual host and keeps it from then on. An update finds the
// room by the ID of the body, compares its modified date and answers with a new one.
func waitingRoomCrudCases() []crudCase {
	updated := `"name": "Checkout", "maxConcurrent": 300, "sessionTimeout": 200, "waitRefresh": 100, "paths": ["/checkout", "/cart"],
		"content": "<html><body>Please wait</body></html>"`
	created := `"vhostId": 11, ` + updated

	return []crudCase{
		{
			name:      "ListWaitingRoomsForSubDomainContext",
			operation: "listWaitingRoomsForSubDomain",
			route:     "GET /waiting-rooms",
			query:     url.Values{"subDomainName": {"www.example.com"}, "page": {"2"}, "pageSize": {"50"}},
			answer: testResponse{Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 2, "count": 51, "pageSize": 50, "data": [
				` + waitingRoomCrudRow(crudModified, "") + `
			]}`},
			want: []WaitingRoom{*waitingRoomCrudRoom(5, crudModified, "")},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.ListWaitingRoomsForSubDomainContext(ctx, "www.example.com", map[string]string{"page": "2", "pageSize": "50"})
			},
			deprecated: func(api *API) (any, error) {
				return api.ListWaitingRoomsForSubDomain("www.example.com", map[string]string{"page": "2", "pageSize": "50"})
			},
			decodes: true, checked: true, emptyData: true,
		},
		{
			name:      "GetWaitingRoomContext",
			operation: "getWaitingRoom",
			route:     "GET /waiting-room/5",
			answer:    crudAnswer(waitingRoomCrudRow(crudModified, `, "content": "<html><body>Please wait</body></html>"`)),
			want:      waitingRoomCrudRoom(5, crudModified, waitingRoomCrudPage),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.GetWaitingRoomContext(ctx, 5)
			},
			deprecated: func(api *API) (any, error) {
				return api.GetWaitingRoom(5)
			},
			decodes: true, checked: true,
		},
		{
			name:      "CreateWaitingRoomContext",
			operation: "createWaitingRoom",
			route:     "POST /waiting-room",
			body:      `{` + created + `}`,
			answer:    crudCreatedAnswer(waitingRoomCrudRow(crudCreated, "")),
			want:      waitingRoomCrudRoom(5, crudCreated, ""),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateWaitingRoomContext(ctx, waitingRoomCrudRoom(0, "", waitingRoomCrudPage))
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateWaitingRoom(waitingRoomCrudRoom(0, "", waitingRoomCrudPage))
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateWaitingRoomContext",
			operation: "updateWaitingRoom",
			route:     "PUT /waiting-room/5",
			body:      `{"id": 5, "modified": "` + crudModified + `", ` + updated + `}`,
			answer:    crudAnswer(waitingRoomCrudRow(crudUpdated, "")),
			want:      waitingRoomCrudRoom(5, crudUpdated, ""),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateWaitingRoomContext(ctx, waitingRoomCrudRoom(5, crudModified, waitingRoomCrudPage))
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateWaitingRoom(waitingRoomCrudRoom(5, crudModified, waitingRoomCrudPage))
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteWaitingRoomContext",
			operation: "deleteWaitingRoom",
			route:     "DELETE /waiting-room/5",
			answer:    crudDeleted,
			want:      waitingRoomCrudRoom(5, crudModified, ""),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteWaitingRoomContext(ctx, waitingRoomCrudRoom(5, crudModified, ""))
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteWaitingRoom(waitingRoomCrudRoom(5, crudModified, ""))
			},
		},
	}
}

func TestWaitingRoomCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, waitingRoomCrudCases())
}

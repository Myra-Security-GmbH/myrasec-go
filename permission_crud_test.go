package myrasec

import (
	"context"
	"testing"
)

// permissionCrudCases holds the removal of a permission of a user and of a user group.
func permissionCrudCases() []crudCase {
	stored := func() *ObjectPermission {
		return &ObjectPermission{ID: 44, Action: "READ", ObjectType: "Domain", ObjectPermissionType: "ALL"}
	}

	return []crudCase{
		{
			name:      "RemoveUserPermissionContext",
			operation: "removeUserPermission",
			route:     "DELETE /user/12/permissions/44",
			answer:    crudDeleted,
			want:      stored(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.RemoveUserPermissionContext(ctx, stored(), 12)
			},
			deprecated: func(api *API) (any, error) {
				return api.RemoveUserPermission(stored(), 12)
			},
		},
		{
			name:      "RemoveUserGroupPermissionContext",
			operation: "removeUserGroupPermission",
			route:     "DELETE /user/group/3/permissions/44",
			answer:    crudDeleted,
			want:      stored(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.RemoveUserGroupPermissionContext(ctx, stored(), 3)
			},
			deprecated: func(api *API) (any, error) {
				return api.RemoveUserGroupPermission(stored(), 3)
			},
		},
	}
}

func TestPermissionCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, permissionCrudCases())
}

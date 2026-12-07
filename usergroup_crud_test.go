package myrasec

import (
	"context"
	"testing"
)

// userGroupCrudCases holds the delete of a user group and the removal of a user from one.
func userGroupCrudCases() []crudCase {
	group := func() *UserGroup {
		return &UserGroup{ID: 3, Name: "operations", Type: "custom"}
	}
	user := func() *User {
		return &User{ID: 12, Login: "user@example.com"}
	}

	return []crudCase{
		{
			name:      "DeleteUserGroupContext",
			operation: "deleteUserGroup",
			route:     "DELETE /user/groups/3",
			answer:    crudDeleted,
			want:      group(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteUserGroupContext(ctx, group())
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteUserGroup(group())
			},
		},
		{
			name:      "RemoveUserFromGroupContext",
			operation: "removeUserFromGroup",
			route:     "DELETE /user/group/3/users/12",
			answer:    crudDeleted,
			want:      user(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.RemoveUserFromGroupContext(ctx, user(), 3)
			},
			deprecated: func(api *API) (any, error) {
				return api.RemoveUserFromGroup(user(), 3)
			},
		},
	}
}

func TestUserGroupCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, userGroupCrudCases())
}

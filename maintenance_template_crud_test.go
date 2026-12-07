package myrasec

import (
	"context"
	"testing"
)

// maintenanceTemplateCrudAnswer is the template 9 the way the API answers a write that left
// the passed modified date.
func maintenanceTemplateCrudAnswer(modified string) string {
	return `{"id": 9, "created": "` + crudCreated + `", "modified": "` + modified + `", "name": "Back soon", "content": "<html><body>Back soon</body></html>"}`
}

// maintenanceTemplateCrudTemplate returns the template of maintenanceTemplateCrudAnswer.
// Without an ID it is the template before its create.
func maintenanceTemplateCrudTemplate(id int, modified string) *MaintenanceTemplate {
	template := &MaintenanceTemplate{Name: "Back soon", Content: "<html><body>Back soon</body></html>"}
	if id > 0 {
		template.ID = id
		template.Created = crudDate(crudCreated)
		template.Modified = crudDate(modified)
	}

	return template
}

// maintenanceTemplateCrudCases holds the create, the update and the delete of a
// maintenance template. An update finds the template by the ID of the body and answers with
// a new modified date.
func maintenanceTemplateCrudCases() []crudCase {
	written := `"name": "Back soon", "content": "<html><body>Back soon</body></html>"`

	return []crudCase{
		{
			name:      "CreateMaintenanceTemplateContext",
			operation: "createMaintenanceTemplate",
			route:     "POST /domain/1/maintenance-templates",
			body:      `{` + written + `}`,
			answer:    crudCreatedAnswer(maintenanceTemplateCrudAnswer(crudCreated)),
			want:      maintenanceTemplateCrudTemplate(9, crudCreated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateMaintenanceTemplateContext(ctx, maintenanceTemplateCrudTemplate(0, ""), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateMaintenanceTemplate(maintenanceTemplateCrudTemplate(0, ""), 1)
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateMaintenanceTemplateContext",
			operation: "updateMaintenanceTemplate",
			route:     "PUT /domain/1/maintenance-templates/9",
			body:      `{"id": 9, ` + written + `}`,
			answer:    crudAnswer(maintenanceTemplateCrudAnswer(crudUpdated)),
			want:      maintenanceTemplateCrudTemplate(9, crudUpdated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateMaintenanceTemplateContext(ctx, maintenanceTemplateCrudTemplate(9, crudModified), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateMaintenanceTemplate(maintenanceTemplateCrudTemplate(9, crudModified), 1)
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteMaintenanceTemplateContext",
			operation: "deleteMaintenanceTemplate",
			route:     "DELETE /domain/1/maintenance-templates/9",
			answer:    crudDeleted,
			want:      maintenanceTemplateCrudTemplate(9, crudModified),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteMaintenanceTemplateContext(ctx, maintenanceTemplateCrudTemplate(9, crudModified), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteMaintenanceTemplate(maintenanceTemplateCrudTemplate(9, crudModified), 1)
			},
		},
	}
}

func TestMaintenanceTemplateCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, maintenanceTemplateCrudCases())
}

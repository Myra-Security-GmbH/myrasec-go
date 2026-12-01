package myrasec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// Values of CustomConfiguration.Type.
const (
	CustomConfigurationTypeFeature   = "feature"
	CustomConfigurationTypeHeader    = "header"
	CustomConfigurationTypeSSLCipher = "ssl_cipher"
)

// getCustomConfigurationMethods returns custom configuration related API calls
func getCustomConfigurationMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"listCustomConfigurations": {
			Name:   "listCustomConfigurations",
			Action: "domain/%d/custom-configurations",
			Method: http.MethodGet,
			Result: []CustomConfiguration{},
		},
		"getCustomConfiguration": {
			Name:               "getCustomConfiguration",
			Action:             "domain/%d/custom-configurations/%d",
			Method:             http.MethodGet,
			Result:             CustomConfiguration{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
	}
}

// CustomConfiguration describes a non-standard setting that Myra has applied to a domain or
// to one of its subdomains. The entries are managed by Myra and can only be read.
type CustomConfiguration struct {
	// ID is the unique identifier of the entry.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier of the entry. Read-only."`

	// Created indicates when the entry was created, in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Read-only."`

	// Modified records the last update time in ISO 8601 format.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Read-only."`

	// Type is the kind of setting the entry describes, one of the CustomConfigurationType
	// constants.
	Type string `json:"type,omitempty" jsonschema:"The kind of setting. Possible values: 'feature', 'header', 'ssl_cipher'. Read-only."`

	// Name is the name of the setting.
	Name string `json:"name,omitempty" jsonschema:"The name of the setting. Read-only."`

	// Value is the value of the setting. It is free text, its content depends on Type.
	Value string `json:"value,omitempty" jsonschema:"The value of the setting. Free text, the content depends on the type. Read-only."`

	// Description is a free text that describes the setting.
	Description string `json:"description,omitempty" jsonschema:"A free text that describes the setting. Read-only."`

	// TicketNumber is the number of the support ticket that belongs to the setting. It can
	// be empty.
	TicketNumber string `json:"ticketNumber,omitempty" jsonschema:"The number of the support ticket that belongs to the setting. Can be empty. Read-only."`
}

// ListCustomConfigurationsContext returns the custom configurations of a domain.
//
// Entries exist on two levels. Without params the list holds the entries of the domain
// itself. With the param "subDomainName" it holds the entries of that subdomain instead.
// The API answers a subdomain the domain does not have with an error (status 403).
// The list is not paginated. It holds the entries of the requested level that Myra has made
// visible to the organization.
func (api *API) ListCustomConfigurationsContext(ctx context.Context, domainId int, params map[string]string) ([]CustomConfiguration, error) {
	if _, ok := api.methods["listCustomConfigurations"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listCustomConfigurations")
	}

	definition := api.methods["listCustomConfigurations"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]CustomConfiguration)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// GetCustomConfigurationContext returns the custom configuration with the given identifier.
// It can be an entry of the domain or of one of its subdomains. The API answers with an
// error (status 403) when the domain has no entry with this ID or when the entry is not
// visible to the organization.
func (api *API) GetCustomConfigurationContext(ctx context.Context, domainId int, id int) (*CustomConfiguration, error) {
	if _, ok := api.methods["getCustomConfiguration"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getCustomConfiguration")
	}

	definition := api.methods["getCustomConfiguration"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, id)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*CustomConfiguration)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

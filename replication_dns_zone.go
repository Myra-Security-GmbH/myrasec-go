package myrasec

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// Values of ReplicationDNSZone.ReplicationMethod: how Myra transfers the zone from the masters.
const (
	// ReplicationMethodAXFR transfers the whole zone on every change.
	ReplicationMethodAXFR = "AXFR"

	// ReplicationMethodIXFR transfers the changes only. The API uses it when a request
	// does not name a method.
	ReplicationMethodIXFR = "IXFR"

	// ReplicationMethodIXFRUDP transfers the changes only and uses UDP for it.
	ReplicationMethodIXFRUDP = "IXFR_UDP"
)

// Values of ReplicationDNSZone.TSIGKeyAlgorithm.
const (
	TSIGKeyAlgorithmHMACMD5    = "hmac-md5"
	TSIGKeyAlgorithmHMACSHA1   = "hmac-sha1"
	TSIGKeyAlgorithmHMACSHA224 = "hmac-sha224"
	TSIGKeyAlgorithmHMACSHA256 = "hmac-sha256"
	TSIGKeyAlgorithmHMACSHA384 = "hmac-sha384"
	TSIGKeyAlgorithmHMACSHA512 = "hmac-sha512"
)

// getReplicationDNSZoneMethods returns replication DNS zone related API calls
func getReplicationDNSZoneMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"getReplicationDNSZone": {
			Name:               "getReplicationDNSZone",
			Action:             "replication-dns/zones/%d",
			Method:             http.MethodGet,
			Result:             ReplicationDNSZone{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"listReplicationDNSZones": {
			Name:   "listReplicationDNSZones",
			Action: "replication-dns/zones",
			Method: http.MethodGet,
			Result: []ReplicationDNSZone{},
		},
		"createReplicationDNSZone": {
			Name:   "createReplicationDNSZone",
			Action: "replication-dns/zones",
			Method: http.MethodPost,
			Result: ReplicationDNSZone{},
		},
		"updateReplicationDNSZone": {
			Name:   "updateReplicationDNSZone",
			Action: "replication-dns/zones/%d",
			Method: http.MethodPut,
			Result: ReplicationDNSZone{},
		},
		"deleteReplicationDNSZone": {
			Name:   "deleteReplicationDNSZone",
			Action: "replication-dns/zones/%d",
			Method: http.MethodDelete,
			Result: ReplicationDNSZone{},
		},
	}
}

// ReplicationDNSZone is a DNS zone that Myra transfers from the primary name servers of the
// organization and serves as a secondary. It is not a domain: it has no DNS records, cache
// settings or other configuration at Myra.
//
// An update replaces the settings of the zone. Read the zone, change it and send it back,
// see UpdateReplicationDNSZoneContext.
type ReplicationDNSZone struct {
	// ID is the unique identifier of the zone.
	// This value is server-generated. It has to be unset on create and is required for
	// update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier of the zone. Server-generated; has to be unset on create, required for updates and deletes."`

	// Created indicates when the zone was created.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified records the last update time in ISO 8601 format.
	// This is a server-managed, read-only value. The API does not compare it on update.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Server-managed, read-only."`

	// Label is the display name of the zone, the same value as ZoneName. Read-only.
	Label string `json:"label,omitempty" jsonschema:"The display name of the zone, equal to the zone name. Read-only."`

	// ZoneName is the fully qualified name of the zone without a trailing dot, for example
	// "example.com". It needs at least two labels and holds up to 253 characters. The name
	// must not be in use by another replication DNS zone or by a domain, of any
	// organization. It is set on create and cannot be changed: an update still needs a
	// valid name, so send the stored one. A different name is ignored.
	ZoneName string `json:"zoneName" jsonschema:"The fully qualified name of the zone without a trailing dot (e.g. 'example.com'). Set on create, cannot be changed afterwards. An update needs the stored name."`

	// ReplicationMethod selects how the zone is transferred, one of the ReplicationMethod
	// constants. The API uses ReplicationMethodIXFR when it is empty, on update too: an
	// update without a method switches the zone to IXFR.
	ReplicationMethod string `json:"replicationMethod,omitempty" jsonschema:"How the zone is transferred from the masters. Possible values: 'AXFR', 'IXFR', 'IXFR_UDP'. Defaults to 'IXFR' when empty, on update too."`

	// Masters are the IPv4 or IPv6 addresses of the primary name servers the zone is
	// transferred from. At least one is required. An update replaces the stored list.
	Masters []string `json:"masters,omitempty" jsonschema:"The IPv4 or IPv6 addresses of the primary name servers. At least one is required. An update replaces the stored list."`

	// TSIGKeyName is the name of the TSIG key that signs the zone transfers. Empty for
	// transfers without TSIG. An update with an empty name removes the stored key,
	// algorithm and secret.
	TSIGKeyName string `json:"tsigKeyName,omitempty" jsonschema:"The name of the TSIG key that signs the zone transfers. Empty for transfers without TSIG; an update with an empty name removes the stored key."`

	// TSIGKeyAlgorithm is the algorithm of the TSIG key, one of the TSIGKeyAlgorithm
	// constants. Required when TSIGKeyName is set.
	TSIGKeyAlgorithm string `json:"tsigKeyAlgorithm,omitempty" jsonschema:"The algorithm of the TSIG key. Possible values: 'hmac-md5', 'hmac-sha1', 'hmac-sha224', 'hmac-sha256', 'hmac-sha384', 'hmac-sha512'. Required when a TSIG key name is set."`

	// TSIGKey is the secret of the TSIG key. It is write-only: the API accepts it and never
	// returns it. Required on create when TSIGKeyName is set. On update an empty value
	// keeps the stored secret.
	//
	// The API does not check on update that a secret exists. Set TSIGKey when an update adds
	// a TSIG key to a zone that had none: without it the zone is stored with a key name
	// and no secret. An update that only changes TSIGKeyName keeps the stored secret under
	// the new name.
	TSIGKey string `json:"tsigKey,omitempty" jsonschema:"The secret of the TSIG key. Write-only, never returned. Required on create when a TSIG key name is set; empty on update keeps the stored secret. Has to be set when an update adds a TSIG key to a zone without one."`

	// OverrideSOARefresh replaces the refresh interval of the SOA record of the zone, in
	// seconds. It is managed by Myra. The API returns it to some users only and ignores it
	// in the requests of the others. Do not change it: send back what a read returned.
	OverrideSOARefresh *int `json:"overrideSoaRefresh,omitempty" jsonschema:"Replaces the refresh interval of the SOA record of the zone, in seconds. Managed by Myra; send back the value a read returned."`
}

// GetReplicationDNSZoneContext returns the replication DNS zone with the given identifier.
func (api *API) GetReplicationDNSZoneContext(ctx context.Context, id int) (*ReplicationDNSZone, error) {
	if _, ok := api.methods["getReplicationDNSZone"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getReplicationDNSZone")
	}

	definition := api.methods["getReplicationDNSZone"]
	definition.Action = fmt.Sprintf(definition.Action, id)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	zone, ok := result.(*ReplicationDNSZone)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return zone, nil
}

// ListReplicationDNSZonesContext returns the replication DNS zones of the organization.
//
// The optional params are "search" (matches the zone name), "replicationMethod" (one of the
// ReplicationMethod constants), "sort" (for example "zoneName:desc", several entries separated
// by a comma), "page" and "pageSize".
// The API returns one page per request: the first 50 zones without paging params, all zones
// with a "pageSize" of "-1".
func (api *API) ListReplicationDNSZonesContext(ctx context.Context, params map[string]string) ([]ReplicationDNSZone, error) {
	if _, ok := api.methods["listReplicationDNSZones"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listReplicationDNSZones")
	}

	definition := api.methods["listReplicationDNSZones"]

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	zones, ok := result.(*[]ReplicationDNSZone)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return *zones, nil
}

// CreateReplicationDNSZoneContext creates a replication DNS zone and returns it as stored.
// The ID of the passed zone has to be unset. The returned zone never carries the TSIG secret.
func (api *API) CreateReplicationDNSZoneContext(ctx context.Context, zone *ReplicationDNSZone) (*ReplicationDNSZone, error) {
	if _, ok := api.methods["createReplicationDNSZone"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createReplicationDNSZone")
	}

	if zone == nil {
		return nil, errors.New("missing replication DNS zone to create")
	}

	definition := api.methods["createReplicationDNSZone"]

	result, err := api.call(ctx, definition, zone)
	if err != nil {
		return nil, err
	}

	created, ok := result.(*ReplicationDNSZone)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return created, nil
}

// UpdateReplicationDNSZoneContext updates the replication DNS zone with the ID of the
// passed zone and returns it as stored.
//
// The API replaces the settings with the passed ones, it does not merge them. An empty
// ReplicationMethod switches the zone to IXFR, an empty TSIGKeyName removes the TSIG key
// and Masters replaces the stored list. Only an empty TSIGKey keeps what is stored.
// ZoneName cannot be changed but has to hold the stored name: the API refuses an empty one.
// Read the zone, change it and pass it back.
func (api *API) UpdateReplicationDNSZoneContext(ctx context.Context, zone *ReplicationDNSZone) (*ReplicationDNSZone, error) {
	if _, ok := api.methods["updateReplicationDNSZone"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateReplicationDNSZone")
	}

	if zone == nil {
		return nil, errors.New("missing replication DNS zone to update")
	}

	definition := api.methods["updateReplicationDNSZone"]
	definition.Action = fmt.Sprintf(definition.Action, zone.ID)

	result, err := api.call(ctx, definition, zone)
	if err != nil {
		return nil, err
	}

	updated, ok := result.(*ReplicationDNSZone)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return updated, nil
}

// DeleteReplicationDNSZoneContext deletes the replication DNS zone with the ID of the
// passed zone and returns the passed zone. The zone is removed for good, its name can be
// used for a new zone afterwards.
func (api *API) DeleteReplicationDNSZoneContext(ctx context.Context, zone *ReplicationDNSZone) (*ReplicationDNSZone, error) {
	if _, ok := api.methods["deleteReplicationDNSZone"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteReplicationDNSZone")
	}

	if zone == nil {
		return nil, errors.New("missing replication DNS zone to delete")
	}

	definition := api.methods["deleteReplicationDNSZone"]
	definition.Action = fmt.Sprintf(definition.Action, zone.ID)

	// The request needs no body: the zone is not sent, so a TSIG secret in it stays local.
	_, err := api.call(ctx, definition, []byte{})
	if err != nil {
		return nil, err
	}

	return zone, nil
}

package myrasec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
)

// getCacheClearMethods returns cache clear related API calls
func getCacheClearMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"clearCache": {
			Name:               "clearCache",
			Action:             "domain/%d/cache-clear",
			Method:             http.MethodPut,
			Result:             []CacheClear{},
			ResponseDecodeFunc: decodeCacheClearResponse,
		},
	}
}

// CacheClear defines the parameters for invalidating cached content.
// It allows targeting specific resources or performing bulk purges based on
// domain and path patterns.
type CacheClear struct {
	// FQDN specifies the Fully Qualified Domain Name (e.g., "www.example.com").
	// If left empty, the purge operation applies to the entire domain scope.
	FQDN string `json:"fqdn,omitempty" jsonschema:"The Fully Qualified Domain Name (e.g., 'www.example.com'). If omitted, the entire domain cache is cleared."`

	// Resource indicates the relative path to invalidate.
	// It supports wildcard characters (e.g., "*") for pattern matching.
	Resource string `json:"resource" jsonschema:"The relative path or pattern to purge (e.g., '/images/*' or '/index.html'). Supports wildcards and is relative to the website root."`

	// Bulk holds up to 50 paths or patterns to clear with one request. When it is set, the
	// API clears these and ignores Resource. FQDN and Recursive apply to every entry. An
	// empty entry is read as "/*".
	//
	// The API does not report a result per entry, the returned objects name the last path.
	// With an FQDN the last entry decides whether the call fails: a failure of an earlier
	// entry goes unnoticed. Without an FQDN one failed entry makes the call fail, although
	// the other entries were cleared.
	Bulk []string `json:"bulk,omitempty" jsonschema:"Up to 50 paths or patterns to clear with one request. When set, 'resource' is ignored. The result is not reported per entry."`

	// Recursive determines whether the purge applies to sub-directories.
	// If true, the operation extends to all resources nested under the target path.
	Recursive bool `json:"recursive" jsonschema:"Enables recursive purging. If true, the operation clears the target resource and all nested sub-resources."`
}

// ClearCacheContext triggers a cache clear operation for the given domain.
func (api *API) ClearCacheContext(ctx context.Context, cacheClear *CacheClear, domainId int) (*[]CacheClear, error) {
	if _, ok := api.methods["clearCache"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "clearCache")
	}

	definition := api.methods["clearCache"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, cacheClear)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]CacheClear)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// ClearCache is equivalent to ClearCacheContext with context.Background().
//
// Deprecated: use ClearCacheContext.
func (api *API) ClearCache(cacheClear *CacheClear, domainId int) (*[]CacheClear, error) {
	return api.ClearCacheContext(context.Background(), cacheClear, domainId)
}

// decodeCacheClearResponse - custom decode function for cache clear responses
func decodeCacheClearResponse(resp *http.Response, definition APIMethod) (any, error) {
	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}
	result := res.Data

	tmp, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	if definition.Result == nil {
		return tmp, nil
	}

	decoder := json.NewDecoder(bytes.NewReader(tmp))
	retValue := reflect.New(reflect.TypeOf(definition.Result))
	returnResult := retValue.Interface()
	err = decoder.Decode(returnResult)

	return returnResult, err
}

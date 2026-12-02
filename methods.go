package myrasec

import (
	"maps"
	"net/http"
)

const (
	ParamPage     = "page"
	ParamPageSize = "pageSize"
	ParamSearch   = "search"
)

// APIMethod represents API call definitions used in the methods map
type APIMethod struct {
	BaseURL            string
	Name               string
	Action             string
	Method             string
	Result             any
	AdditionalHeaders  map[string]string
	ResponseDecodeFunc func(resp *http.Response, definition APIMethod) (any, error)

	// NoCache keeps a GET out of the response cache. With caching enabled, a call of such a
	// method is not answered from the cache and its response is not stored in it, so every
	// call reaches the API. Set it for a response that must not stay in memory or for a
	// request the API has to see every time. Requests other than GET are never cached,
	// with or without it.
	NoCache bool
}

// initializeMethods populates the methods registry with all available API method definitions.
func initializeMethods() map[string]APIMethod {
	methods := map[string]APIMethod{}

	for _, m := range []map[string]APIMethod{
		getAPIKeyMethods(),
		getAPITokenMethods(),
		getAuditLogMethods(),
		getCacheClearMethods(),
		getCacheSettingMethods(),
		getCustomConfigurationMethods(),
		getDNSRecordMethods(),
		getDomainMethods(),
		getDomainVerificationMethods(),
		getErrorPageMethods(),
		getIPFilterMethods(),
		getIPRangeMethods(),
		getMaintenanceMethods(),
		getMaintenanceTemplateMethods(),
		getPermissionMethods(),
		getRedirectMethods(),
		getReplicationDNSZoneMethods(),
		getSettingsMethods(),
		getSslConfigurationMethods(),
		getSSLMethods(),
		getSSLCertificateRequestMethods(),
		getSSLProviderCredentialsMethods(),
		getStatisticsMethods(),
		getTagCacheSettingMethods(),
		getTagSettingsMethods(),
		getTagWAFRuleMethods(),
		getTagMethods(),
		getUserGroupMethods(),
		getUserMethods(),
		getVHostMethods(),
		getWAFMethods(),
		getWaitingRoomMethods(),
		getTagInformationMethods(),
		getZoneConfigMethods(),
	} {
		maps.Copy(methods, m)
	}

	return methods
}

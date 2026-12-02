package myrasec

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
)

// CSPNoncePSKPattern is the grammar the MYRA API accepts for csp_nonce_psk.
// The whole value has to match: it is neither trimmed nor lowercased.
const CSPNoncePSKPattern = "^![a-z0-9_,-]{8,126}!$"

// ErrInvalidCSPNoncePSK is returned when a CSP nonce PSK does not match CSPNoncePSKPattern.
// The error never contains the PSK, so it can be logged.
var ErrInvalidCSPNoncePSK = errors.New(`invalid CSP nonce PSK: it must start and end with "!" and contain 8 to 126 lowercase letters, digits, "_", "," or "-" in between`)

// ErrInvalidCSPNoncePSKType is returned when the csp_nonce_psk value of a partial update is not encoded as a JSON string or null.
var ErrInvalidCSPNoncePSKType = errors.New("invalid CSP nonce PSK type: csp_nonce_psk must be sent as a string or nil")

var cspNoncePSKRegexp = regexp.MustCompile(CSPNoncePSKPattern)

// ValidateCSPNoncePSK checks whether the passed value can be stored as a CSP nonce PSK.
// It returns ErrInvalidCSPNoncePSK for every value that does not match CSPNoncePSKPattern.
// The empty string is not a PSK either, so it is refused here, although the MYRA API accepts it
// in an update as the removal of the PSK on that level. The update functions do not check it.
func ValidateCSPNoncePSK(psk string) error {
	if !cspNoncePSKRegexp.MatchString(psk) {
		return ErrInvalidCSPNoncePSK
	}
	return nil
}

func (s *Settings) validateCSPNoncePSK() error {
	if s == nil {
		return nil
	}
	return validateCSPNoncePSKValue(s.CSPNoncePSK)
}

func encodePartialSettings(settings map[string]any) ([]byte, error) {
	value, ok := settings["csp_nonce_psk"]
	if !ok {
		return json.Marshal(settings)
	}

	encodedPSK, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%w, got %T", ErrInvalidCSPNoncePSKType, value)
	}
	var psk *string
	if err := json.Unmarshal(encodedPSK, &psk); err != nil {
		return nil, fmt.Errorf("%w, got %T", ErrInvalidCSPNoncePSKType, value)
	}
	if err := validateCSPNoncePSKValue(psk); err != nil {
		return nil, err
	}

	checked := maps.Clone(settings)
	checked["csp_nonce_psk"] = json.RawMessage(encodedPSK)
	return json.Marshal(checked)
}

func validateCSPNoncePSKValue(psk *string) error {
	if psk == nil || *psk == "" {
		return nil
	}
	return ValidateCSPNoncePSK(*psk)
}

package myrasec

import (
	"errors"
	"reflect"
	"regexp"
)

// CSPNoncePSKPattern is the grammar the MYRA API accepts for csp_nonce_psk.
// The whole value has to match: it is neither trimmed nor lowercased.
const CSPNoncePSKPattern = "^![a-z0-9_,-]{8,126}!$"

// ErrInvalidCSPNoncePSK is returned when a CSP nonce PSK does not match CSPNoncePSKPattern.
// The error never contains the PSK, so it can be logged.
var ErrInvalidCSPNoncePSK = errors.New(`invalid CSP nonce PSK: it must start and end with "!" and contain 8 to 126 lowercase letters, digits, "_", "," or "-" in between`)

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

func validatePartialCSPNoncePSK(settings map[string]any) error {
	value, ok := settings["csp_nonce_psk"]
	if !ok || value == nil {
		return nil
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.String {
		return ErrInvalidCSPNoncePSK
	}

	psk := rv.String()
	return validateCSPNoncePSKValue(&psk)
}

func validateCSPNoncePSKValue(psk *string) error {
	if psk == nil || *psk == "" {
		return nil
	}
	return ValidateCSPNoncePSK(*psk)
}

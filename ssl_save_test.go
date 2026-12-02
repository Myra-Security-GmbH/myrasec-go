package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

const sslCertificateSavedBody = `{"error": false, "data": [
	{"id": 5, "subjectAlternatives": ["example.com"], "subject": "CN=example.com", "subdomains": ["example.com"]}
], "warningList": [
	{"propertyPath": "intermediates", "message": "The chain has no intermediate certificate.", "code": "CHAIN_INTERMEDIATE_MISSING",
	 "translations": {"en": "The chain has no intermediate certificate.", "de": "Der Kette fehlt das Zwischenzertifikat."}},
	{"propertyPath": "cert", "message": "The certificate expires in 10 days.", "code": "LEAF_EXPIRES_SOON",
	 "translations": {"en": "The certificate expires in 10 days.", "de": "Das Zertifikat läuft in 10 Tagen ab."}, "parameters": {"days": 10, "date": "2026-11-28"}}
]}`

const sslCertificateRejectedBody = `{"error": true, "data": [], "violationList": [
	{"propertyPath": "cert", "message": "The certificate has expired.", "code": "LEAF_EXPIRED",
	 "translations": {"en": "The certificate has expired.", "de": "Das Zertifikat ist abgelaufen."}, "parameters": {"date": "2026-01-01"}},
	{"propertyPath": "intermediates[0].cert", "message": "Intermediate certificate 1 was not issued with the expected key.", "code": "INTERMEDIATE_WRONG_KEY",
	 "translations": {"en": "Intermediate certificate 1 was not issued with the expected key.", "de": "Zwischenzertifikat 1 wurde nicht mit dem erwarteten Schlüssel ausgestellt."}, "parameters": {"index": 0}}
], "warningList": [
	{"propertyPath": "intermediates", "message": "The chain has no intermediate certificate.", "code": "CHAIN_INTERMEDIATE_MISSING"}
]}`

func newSSLCertificateFixture() *SSLCertificate {
	return &SSLCertificate{Certificate: &Certificate{ID: 5, Cert: "-----BEGIN CERTIFICATE-----"}, Key: "key"}
}

func assertSavedWarnings(t *testing.T, warnings []*Warning) {
	t.Helper()

	if len(warnings) != 2 {
		t.Fatalf("Expected [%d] warnings but got [%d]", 2, len(warnings))
	}

	if warnings[0].Code != "CHAIN_INTERMEDIATE_MISSING" || warnings[0].Path != "intermediates" {
		t.Errorf("Expected the missing intermediate on [intermediates] but got [%s] on [%s]", warnings[0].Code, warnings[0].Path)
	}

	if warnings[1].Translations["de"] != "Das Zertifikat läuft in 10 Tagen ab." {
		t.Errorf("Expected the German translation but got [%s]", warnings[1].Translations["de"])
	}

	if warnings[1].Parameters["days"] != float64(10) || warnings[1].Parameters["date"] != "2026-11-28" {
		t.Errorf("Expected the expiry parameters but got [%v]", warnings[1].Parameters)
	}

	if warnings[1].String() != "cert: The certificate expires in 10 days. [LEAF_EXPIRES_SOON]" {
		t.Errorf("Unexpected warning text [%s]", warnings[1].String())
	}
}

func TestCreateSSLCertificateWithWarningsKeepsTheWarnings(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/certificates": {Status: http.StatusOK, Body: sslCertificateSavedBody},
	})

	saved, warnings, err := api.CreateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if saved.ID != 5 || saved.Subject != "CN=example.com" {
		t.Errorf("Expected the saved certificate but got [%+v]", saved.Certificate)
	}

	assertSavedWarnings(t, warnings)
}

func TestUpdateSSLCertificateWithWarningsKeepsTheWarnings(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /domain/1/certificates/5": {Status: http.StatusOK, Body: sslCertificateSavedBody},
	})

	saved, warnings, err := api.UpdateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if saved.ID != 5 {
		t.Errorf("Expected the saved certificate [5] but got [%d]", saved.ID)
	}

	if requests.last(t).Method != http.MethodPut {
		t.Errorf("Expected a PUT but got [%s]", requests.last(t).Method)
	}

	assertSavedWarnings(t, warnings)
}

func TestPlainSaveMethodsReturnTheCertificateAndDropTheWarnings(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/certificates":  {Status: http.StatusOK, Body: sslCertificateSavedBody},
		"PUT /domain/1/certificates/5": {Status: http.StatusOK, Body: sslCertificateSavedBody},
	})

	created, err := api.CreateSSLCertificateContext(context.Background(), newSSLCertificateFixture(), 1)
	if err != nil || created.ID != 5 {
		t.Fatalf("Expected the created certificate [5] but got [%v] with error [%v]", created, err)
	}

	updated, err := api.UpdateSSLCertificate(newSSLCertificateFixture(), 1)
	if err != nil || updated.ID != 5 {
		t.Fatalf("Expected the updated certificate [5] but got [%v] with error [%v]", updated, err)
	}
}

func TestSaveSSLCertificateWithoutWarningsReturnsNoWarnings(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/certificates": {Status: http.StatusOK, Body: `{"error": false, "data": [{"id": 5, "subject": "CN=example.com"}]}`},
	})

	saved, warnings, err := api.CreateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if saved.ID != 5 {
		t.Errorf("Expected the saved certificate [5] but got [%d]", saved.ID)
	}

	if len(warnings) != 0 {
		t.Errorf("Expected no warnings but got [%v]", warnings)
	}
}

func TestCreateSSLCertificateRejectedKeepsCodeFieldAndParameters(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/certificates": {Status: http.StatusBadRequest, Body: sslCertificateRejectedBody},
	})

	saved, warnings, err := api.CreateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
	if saved != nil || warnings != nil {
		t.Errorf("Expected no certificate and no warnings but got [%v] and [%v]", saved, warnings)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError but got %T", err)
	}

	if len(apiErr.Violations) != 2 {
		t.Fatalf("Expected [%d] violations but got [%d]", 2, len(apiErr.Violations))
	}

	wrongKey := apiErr.Violations[1]
	if wrongKey.Code != "INTERMEDIATE_WRONG_KEY" || wrongKey.Path != "intermediates[0].cert" || wrongKey.Parameters["index"] != float64(0) {
		t.Errorf("Expected the wrong-key intermediate on [intermediates[0].cert] but got [%+v]", wrongKey)
	}

	if apiErr.Violations[0].Translations["de"] != "Das Zertifikat ist abgelaufen." {
		t.Errorf("Expected the German translation but got [%s]", apiErr.Violations[0].Translations["de"])
	}

	if len(apiErr.Warnings) != 1 || apiErr.Warnings[0].Code != "CHAIN_INTERMEDIATE_MISSING" || apiErr.Warnings[0].Path != "intermediates" {
		t.Errorf("Expected the missing intermediate warning next to the violations but got [%v]", apiErr.Warnings)
	}

	expected := "Bad Request (400):\ncert: The certificate has expired. [LEAF_EXPIRED]\n" +
		"intermediates[0].cert: Intermediate certificate 1 was not issued with the expected key. [INTERMEDIATE_WRONG_KEY]\n"
	if err.Error() != expected {
		t.Errorf("Expected error message [%s] but got [%s]", expected, err.Error())
	}
}

func TestUpdateSSLCertificateRejectedKeepsViolationsAndWarnings(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /domain/1/certificates/5": {Status: http.StatusBadRequest, Body: sslCertificateRejectedBody},
	})

	saved, warnings, err := api.UpdateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
	if saved != nil || warnings != nil {
		t.Errorf("Expected no certificate and no warnings but got [%v] and [%v]", saved, warnings)
	}

	if requests.last(t).Method != http.MethodPut {
		t.Errorf("Expected a PUT but got [%s]", requests.last(t).Method)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError but got %T", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest || len(apiErr.Violations) != 2 || len(apiErr.Warnings) != 1 {
		t.Fatalf("Expected status 400 with two violations and one warning but got [%+v]", apiErr)
	}

	if apiErr.Violations[0].Code != "LEAF_EXPIRED" || apiErr.Warnings[0].Code != "CHAIN_INTERMEDIATE_MISSING" {
		t.Errorf("Expected LEAF_EXPIRED and CHAIN_INTERMEDIATE_MISSING but got [%s] and [%s]", apiErr.Violations[0].Code, apiErr.Warnings[0].Code)
	}
}

func TestSaveSSLCertificateErrorEnvelopeWithSuccessStatus(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/certificates": {Status: http.StatusOK, Body: sslCertificateRejectedBody},
	})

	saved, warnings, err := api.CreateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
	if saved != nil || warnings != nil {
		t.Errorf("Expected no certificate and no warnings but got [%v] and [%v]", saved, warnings)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError but got %T", err)
	}

	if apiErr.StatusCode != http.StatusOK || len(apiErr.Violations) != 2 {
		t.Fatalf("Expected status 200 with two violations but got [%+v]", apiErr)
	}

	if apiErr.Violations[1].Parameters["index"] != float64(0) || apiErr.Violations[0].Translations["de"] != "Das Zertifikat ist abgelaufen." {
		t.Errorf("Expected the parameters and translations of the violations but got [%+v] and [%+v]", apiErr.Violations[1], apiErr.Violations[0])
	}

	if len(apiErr.Warnings) != 1 || apiErr.Warnings[0].Code != "CHAIN_INTERMEDIATE_MISSING" {
		t.Errorf("Expected the missing intermediate warning but got [%v]", apiErr.Warnings)
	}

	expected := "cert: The certificate has expired. [LEAF_EXPIRED]\n" +
		"intermediates[0].cert: Intermediate certificate 1 was not issued with the expected key. [INTERMEDIATE_WRONG_KEY]\n"
	if err.Error() != expected {
		t.Errorf("Expected error message [%s] but got [%s]", expected, err.Error())
	}
}

func TestSaveSSLCertificateUndecodableResponses(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		original func(error) bool
	}{
		{name: "malformed JSON", body: `{"error": false, "data": [{"id": 5`, original: func(err error) bool {
			_, ok := errors.AsType[*json.SyntaxError](err)
			return ok || errors.Is(err, io.ErrUnexpectedEOF)
		}},
		{name: "invalid certificate field type", body: `{"error": false, "data": [{"id": "five", "subject": "CN=example.com"}]}`, original: func(err error) bool {
			_, ok := errors.AsType[*json.UnmarshalTypeError](err)
			return ok
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domain/1/certificates": {Status: http.StatusOK, Body: tc.body},
			})

			saved, warnings, err := api.CreateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)
			if err == nil {
				t.Fatalf("Expected a decoding error but got the certificate [%v]", saved)
			}

			if !tc.original(err) {
				t.Errorf("Expected the original decoding error but got %T: %v", err, err)
			}

			if saved != nil || warnings != nil {
				t.Errorf("Expected no certificate and no warnings but got [%v] and [%v]", saved, warnings)
			}
		})
	}
}

func TestSaveSSLCertificateFindingsWithEmptyParametersArray(t *testing.T) {
	const body = `{"error": true, "data": [], "violationList": [
		{"propertyPath": "cert", "message": "The certificate has expired.", "code": "LEAF_EXPIRED", "parameters": []}
	], "warningList": [
		{"propertyPath": "intermediates", "message": "The chain has no intermediate certificate.", "code": "CHAIN_INTERMEDIATE_MISSING", "parameters": [ ]}
	]}`

	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/certificates": {Status: http.StatusBadRequest, Body: body},
	})

	_, _, err := api.CreateSSLCertificateWithWarningsContext(context.Background(), newSSLCertificateFixture(), 1)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError but got %T: %v", err, err)
	}

	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Parameters != nil || apiErr.Violations[0].Code != "LEAF_EXPIRED" {
		t.Errorf("Expected the violation without parameters but got [%+v]", apiErr.Violations)
	}

	if len(apiErr.Warnings) != 1 || apiErr.Warnings[0].Parameters != nil {
		t.Errorf("Expected the warning without parameters but got [%+v]", apiErr.Warnings)
	}
}

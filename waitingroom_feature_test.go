package myrasec

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// TestGetWaitingRoomFeature checks the route and that the answer is decoded although it
// comes without the envelope of the other routes.
func TestGetWaitingRoomFeature(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /waiting-rooms/feature": {Status: http.StatusOK, Body: `{"visible": true, "enabled": true, "limit": 5, "numberOfRooms": 2}`},
	})

	feature, err := api.GetWaitingRoomFeatureContext(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Method != http.MethodGet || request.Path != "/waiting-rooms/feature" {
		t.Errorf("Expected GET /waiting-rooms/feature, got %s %s", request.Method, request.Path)
	}
	if len(request.Query) != 0 {
		t.Errorf("Expected no parameters, got %v", request.Query)
	}

	want := WaitingRoomFeature{Visible: true, Enabled: true, Limit: 5, NumberOfRooms: 2}
	if *feature != want {
		t.Errorf("Expected the feature %+v, got %+v", want, *feature)
	}
}

// TestGetWaitingRoomFeatureDisabled covers an organization without the feature: the answer
// holds only false and 0 and is returned as it is, not mistaken for a missing answer.
func TestGetWaitingRoomFeatureDisabled(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /waiting-rooms/feature": {Status: http.StatusOK, Body: `{"visible": false, "enabled": false, "limit": 0, "numberOfRooms": 0}`},
	})

	feature, err := api.GetWaitingRoomFeatureContext(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if *feature != (WaitingRoomFeature{}) {
		t.Errorf("Expected a feature that is neither visible nor enabled, got %+v", *feature)
	}
}

// TestGetWaitingRoomFeatureVisibleNotEnabled covers an organization that has the product
// but not the active feature. The two flags differ here, so a decoder that mixes them up
// does not pass.
func TestGetWaitingRoomFeatureVisibleNotEnabled(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /waiting-rooms/feature": {Status: http.StatusOK, Body: `{"visible": true, "enabled": false, "limit": 0, "numberOfRooms": 1}`},
	})

	feature, err := api.GetWaitingRoomFeatureContext(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	want := WaitingRoomFeature{Visible: true, Enabled: false, Limit: 0, NumberOfRooms: 1}
	if *feature != want {
		t.Errorf("Expected the feature %+v, got %+v", want, *feature)
	}
}

// TestGetWaitingRoomFeatureUnexpectedBody covers answers that are not the expected object:
// each is reported as an error and not returned as a feature with zero values.
func TestGetWaitingRoomFeatureUnexpectedBody(t *testing.T) {
	bodies := map[string]string{
		"envelope":     `{"error": false, "violationList": [], "warningList": [], "data": [{"visible": true, "enabled": true, "limit": 5, "numberOfRooms": 2}]}`,
		"empty object": `{}`,
		"no JSON":      `<html></html>`,
	}

	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"GET /waiting-rooms/feature": {Status: http.StatusOK, Body: body},
			})

			feature, err := api.GetWaitingRoomFeatureContext(context.Background())
			if err == nil {
				t.Errorf("Expected an error, got the feature %+v", feature)
			}
		})
	}
}

// TestGetWaitingRoomFeatureDenied covers a refused request: the 403, which the API sends
// without a body, reaches the caller as an APIError.
func TestGetWaitingRoomFeatureDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /waiting-rooms/feature": {Status: http.StatusForbidden, Body: ""},
	})

	feature, err := api.GetWaitingRoomFeatureContext(context.Background())

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if feature != nil {
		t.Errorf("Expected no feature, got %+v", feature)
	}
}

// TestGetWaitingRoomFeatureMissingOperation covers a client whose method table lacks the
// operation: the call names the operation in its error and sends no request.
func TestGetWaitingRoomFeatureMissingOperation(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{})
	delete(api.methods, "getWaitingRoomFeature")

	feature, err := api.GetWaitingRoomFeatureContext(context.Background())

	want := "passed action [getWaitingRoomFeature] is not supported"
	if err == nil || err.Error() != want {
		t.Errorf("Expected the error %q, got %v", want, err)
	}
	if feature != nil {
		t.Errorf("Expected no feature, got %+v", feature)
	}
	if count := len(requests.all()); count != 0 {
		t.Errorf("Expected no request, got %d", count)
	}
}

// TestGetWaitingRoomFeatureUnexpectedResult covers a decoder that hands back a value of
// another type than the feature: it is reported as an error and not passed on.
func TestGetWaitingRoomFeatureUnexpectedResult(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /waiting-rooms/feature": {Status: http.StatusOK, Body: `{}`},
	})

	definition := api.methods["getWaitingRoomFeature"]
	definition.ResponseDecodeFunc = func(*http.Response, APIMethod) (any, error) {
		return 42, nil
	}
	api.methods["getWaitingRoomFeature"] = definition

	feature, err := api.GetWaitingRoomFeatureContext(context.Background())

	if want := "unexpected result type int"; err == nil || err.Error() != want {
		t.Errorf("Expected the error %q, got %v", want, err)
	}
	if feature != nil {
		t.Errorf("Expected no feature, got %+v", feature)
	}
	if count := len(requests.all()); count != 1 {
		t.Errorf("Expected the decoder to run for one request, got %d", count)
	}
}

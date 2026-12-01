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

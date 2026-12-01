package myrasec

import (
	"fmt"
	"testing"
)

// boolPtrStr formats a *bool for test error messages: "nil", "true", or "false".
// Without it, %v on a non-nil *bool prints the memory address.
func boolPtrStr(b *bool) string {
	if b == nil {
		return "nil"
	}
	return fmt.Sprintf("%t", *b)
}

func stringPtrStr(s *string) string {
	if s == nil {
		return "nil"
	}
	return fmt.Sprintf("%q", *s)
}

func TestIntInSlice(t *testing.T) {
	var result bool

	result = intInSlice(1, []int{1})
	if !result {
		t.Errorf("Expected to find the passed needle in the haystack")
	}

	result = intInSlice(1, []int{5})
	if result {
		t.Errorf("Expected not to find the passed needle in the haystack")
	}

	result = intInSlice(1, []int{1})
	if !result {
		t.Errorf("Expected to find the passed needle in the haystack")
	}

	result = intInSlice(200, []int{1, 2, 3, 4, 200, 201, 204, 403, 404, 500})
	if !result {
		t.Errorf("Expected to find the passed needle in the haystack")
	}

	result = intInSlice(200, []int{})
	if result {
		t.Errorf("Expected not to find the passed needle in the haystack")
	}

	result = intInSlice(0, []int{})
	if result {
		t.Errorf("Expected not to find the passed needle in the haystack")
	}

	result = intInSlice(0, []int{1})
	if result {
		t.Errorf("Expected not to find the passed needle in the haystack")
	}

	result = intInSlice(0, []int{0})
	if !result {
		t.Errorf("Expected to find the passed needle in the haystack")
	}
}

func TestBoolPtr(t *testing.T) {
	resultTrue := BoolPtr(true)
	if resultTrue == nil || *resultTrue != true {
		t.Errorf("Expected BoolPtr(true) to return pointer to true")
	}

	resultFalse := BoolPtr(false)
	if resultFalse == nil || *resultFalse != false {
		t.Errorf("Expected BoolPtr(false) to return pointer to false")
	}
}

func TestStringPtr(t *testing.T) {
	result := StringPtr("!my-placeholder-123!")
	if result == nil || *result != "!my-placeholder-123!" {
		t.Errorf("Expected StringPtr to return a pointer to the passed value")
	}

	empty := StringPtr("")
	if empty == nil || *empty != "" {
		t.Errorf("Expected StringPtr(\"\") to return a pointer to the empty string")
	}
}

func TestBuildSHA256(t *testing.T) {
	var result string

	result = BuildSHA256("")
	if result != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Errorf("Expected to get [%s] but got [%s]", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", result)
	}

	result = BuildSHA256("https://apiv2.myracloud.com/domains")
	if result != "b67371960a647a3638f99d28bfd15ba147c18196142efad47d9a2743f8a43515" {
		t.Errorf("Expected to get [%s] but got [%s]", "b67371960a647a3638f99d28bfd15ba147c18196142efad47d9a2743f8a43515", result)
	}
}

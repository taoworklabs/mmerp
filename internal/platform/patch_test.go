package platform

import (
	"errors"
	"testing"
)

func TestPresent(t *testing.T) {
	keys, err := Present([]byte(`{"phone":null,"email":"a@b.vn","version":3}`), "full_name")
	if err != nil {
		t.Fatal(err)
	}
	if !keys["phone"] || !keys["email"] || !keys["version"] || keys["address"] || len(keys) != 3 {
		t.Fatalf("keys %v", keys)
	}
	if _, err := Present([]byte(`[1]`)); err == nil {
		t.Fatal("an array is not a patch")
	}
	_, err = Present([]byte(`{"full_name": null, "phone": null}`), "full_name", "hire_date")
	if e, ok := errors.AsType[*Error](err); !ok || e.Status != 422 || len(e.Params["fields"].([]string)) != 1 {
		t.Fatalf("null for a required field: %v", err)
	}
}

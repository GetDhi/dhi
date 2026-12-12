package site

import (
	"net/http/httptest"
	"testing"
)

func TestPublicFormBasePreservesDevelopmentPort(t *testing.T) {
	request := httptest.NewRequest("GET", "http://127.0.0.1:8080/example/forms/contact", nil)
	if got := requestBase(request); got != "http://127.0.0.1:8080" {
		t.Fatalf("form origin lost its port: %s", got)
	}
	if got := requestHost(request); got != "127.0.0.1" {
		t.Fatalf("hostname lookup should omit port: %s", got)
	}
}

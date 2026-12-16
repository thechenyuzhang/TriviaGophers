package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminPage(t *testing.T) {
	response := httptest.NewRecorder()
	AdminHandler(response, httptest.NewRequest("GET", "/admin/", nil))
	if response.Code != 200 || !strings.Contains(strings.ToLower(response.Body.String()), "admin") {
		t.Fatal("admin template did not render")
	}
}

func TestCheckboxValue(t *testing.T) {
	if GetCheckboxValue(nil) != "" || GetCheckboxValue([]string{"first", "second"}) != "first" {
		t.Fatal("unexpected checkbox selection")
	}
}

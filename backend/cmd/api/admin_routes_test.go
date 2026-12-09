package main

import (
	"os"
	"strings"
	"testing"
)

func TestProfileTemplateRoutesUseAdminProtectionAndSharedRepository(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		`mux.Handle("GET /v1/admin/profile-templates", adminProtected(http.HandlerFunc(adminHandler.ListProfileTemplates)))`,
		`mux.Handle("POST /v1/admin/profile-templates", adminMutation(http.HandlerFunc(adminHandler.CreateProfileTemplate)))`,
		`mux.Handle("PATCH /v1/admin/profile-templates/{template_id}", adminMutation(http.HandlerFunc(adminHandler.UpdateProfileTemplate)))`,
		`WithProfileTemplates(profileRepository)`,
	} {
		if !strings.Contains(string(source), fragment) {
			t.Errorf("missing admin wiring: %s", fragment)
		}
	}
}

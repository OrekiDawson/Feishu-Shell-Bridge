package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRegistrationDeviceCodeStateMachine(t *testing.T) {
	polls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("action") == "begin" {
			if r.Form.Get("archetype") != "PersonalAgent" || r.Form.Get("auth_method") != "client_secret" {
				t.Fatalf("unexpected begin form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"device_code": "dev-1", "user_code": "ABCD-EFGH", "verification_uri_complete": "https://example.test/page/cli?user_code=ABCD-EFGH", "interval": 0, "expires_in": 5})
			return
		}
		polls++
		if polls == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "authorization_pending"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"client_id": "cli_test", "client_secret": "TEST_ONLY_PLACEHOLDER", "user_info": map[string]any{"open_id": "ou_owner", "tenant_brand": "feishu"}})
	}))
	defer server.Close()
	old := registrationBaseURL
	registrationBaseURL = func(string) string { return server.URL }
	defer func() { registrationBaseURL = old }()
	begin, err := beginRegistration(context.Background(), "feishu")
	if err != nil {
		t.Fatal(err)
	}
	if begin.UserCode != "ABCD-EFGH" || begin.VerificationURL == "" {
		t.Fatalf("bad begin: %#v", begin)
	}
	got, err := pollRegistration(context.Background(), "feishu", begin, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if got.AppID != "cli_test" || got.OwnerOpenID != "ou_owner" || got.AppSecret != "TEST_ONLY_PLACEHOLDER" {
		t.Fatalf("bad result: %#v", got)
	}
}

func TestRegistrationStateQueryRoundTrip(t *testing.T) {
	state := registrationState{DeviceCode: "d", UserCode: "u", VerificationURL: "https://example.test", Domain: "feishu", Interval: 1, ExpiresIn: 60, StartedAt: time.Now()}
	path := t.TempDir() + "/config.yaml"
	if err := saveRegistrationState(statePath(path), state); err != nil {
		t.Fatal(err)
	}
	got, ok := loadRegistrationState(statePath(path))
	if !ok || got.DeviceCode != state.DeviceCode || got.VerificationURL != state.VerificationURL {
		t.Fatalf("state mismatch: %#v %v", got, ok)
	}
}

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRestoreQuietInitOnlyDisablesDiagnostics(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		for _, status := range []int{204, 401} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if (r.Header.Get("X-Kuasar-Init-Timing") == "1") == quiet {
					t.Error("diagnostic header mode mismatch")
				}
				var body map[string]string
				if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&body) != nil || body["defaultUser"] != "user" {
					t.Error("initialization changed")
				}
				w.WriteHeader(status)
			}))
			err := initializeRestoredEnvdTransport(json.RawMessage(`{"defaultUser":"user"}`), srv.URL, "", quiet)
			srv.Close()
			if (err == nil) != (status == 204) {
				t.Fatalf("quiet=%t status=%d error=%v", quiet, status, err)
			}
		}
	}
}

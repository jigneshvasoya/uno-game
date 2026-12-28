package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestHealthCheckFailsUnlessTheServerIsHealthy(t *testing.T) {
	for status, wantErr := range map[int]bool{http.StatusOK: false, http.StatusServiceUnavailable: true} {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		err := checkHealth(ts.URL)
		ts.Close()
		if (err != nil) != wantErr {
			t.Errorf("status %d: err = %v, want error %v", status, err, wantErr)
		}
	}
	if err := checkHealth("http://127.0.0.1:1/healthz"); err == nil {
		t.Error("no server: want error")
	}
}

func TestServerDoesNotStartWithoutADatabaseAddress(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if err := run("0"); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("run = %v, want an error that names DATABASE_URL", err)
	}
}

func TestTrustedProxyListIgnoresSpacesAndEmptyEntries(t *testing.T) {
	got := splitList(" 10.0.0.1, ,172.16.0.0/12 ")
	if want := []string{"10.0.0.1", "172.16.0.0/12"}; !reflect.DeepEqual(got, want) {
		t.Errorf("splitList = %q, want %q", got, want)
	}
	if splitList("") != nil {
		t.Error("splitList(\"\") should be empty")
	}
}

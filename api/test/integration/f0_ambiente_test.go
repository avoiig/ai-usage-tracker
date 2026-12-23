//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
)

// F0: os três contêineres sobem, se enxergam e a tabela foi criada sozinha.

func TestF0_HealthAcessaODynamoDB(t *testing.T) {
	if status, body := do(t, http.MethodGet, apiURL+"/health", nil); status != http.StatusOK {
		t.Fatalf("status = %d, esperava 200; corpo: %s", status, body)
	}
}

func TestF0_FrontendServeOApp(t *testing.T) {
	status, body := do(t, http.MethodGet, frontendURL+"/", nil)
	if status != http.StatusOK || !strings.Contains(string(body), "<app-root") {
		t.Fatalf("status = %d, esperava 200 com <app-root>; corpo: %.200s", status, body)
	}
}

func TestF0_FrontendAlcancaAAPI(t *testing.T) {
	if status, body := do(t, http.MethodGet, frontendURL+"/api/health", nil); status != http.StatusOK {
		t.Fatalf("status = %d, esperava 200; corpo: %s", status, body)
	}
}

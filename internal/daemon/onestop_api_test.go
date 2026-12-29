package daemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"peaceclaude/internal/onestop"
	"peaceclaude/internal/policy"
)

func TestOneStopAPICSRFValidationAndConfigFlow(t *testing.T) {
	srv := newRouterTestServer(t)
	h := srv.controlHandler()

	// 1. Catalog returns all 4 AI products.
	reqCat := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/onestop/catalog", nil)
	rrCat := httptest.NewRecorder()
	h.ServeHTTP(rrCat, reqCat)
	if rrCat.Code != http.StatusOK {
		t.Fatalf("catalog expected 200, got %d: %s", rrCat.Code, rrCat.Body.String())
	}
	var catResp struct {
		OK       bool                  `json:"ok"`
		Products []onestop.CatalogItem `json:"products"`
	}
	if err := json.Unmarshal(rrCat.Body.Bytes(), &catResp); err != nil {
		t.Fatalf("decode catalog: %v", err)
	}
	if !catResp.OK || len(catResp.Products) != 4 {
		t.Fatalf("expected 4 catalog products, got %+v", catResp)
	}

	// 2. CSRF guard rejects cross-origin mutation.
	rrCross := doJSONPost(h, "/api/onestop/start", "https://evil.example", map[string]any{
		"products": []string{"claude"},
	})
	if rrCross.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-origin start, got %d", rrCross.Code)
	}

	// 3. Invalid product returns 400.
	rrBad := doJSONPost(h, "/api/onestop/start", "http://127.0.0.1:18899", map[string]any{
		"products": []string{"unknown-ai"},
	})
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid product, got %d: %s", rrBad.Code, rrBad.Body.String())
	}

	// 4. Config-only one-stop job enables openai & cursor packs, sets up isolation, applies privacy.
	rrStart := doJSONPost(h, "/api/onestop/start", "http://127.0.0.1:18899", map[string]any{
		"products": []string{"claude", "codex", "cursor"},
		"options": map[string]bool{
			"install_desktop":       false,
			"install_cli":           false,
			"enable_pack":           true,
			"setup_isolation":       true,
			"apply_privacy":         true,
			"enable_browser_router": false,
			"wire_workbenches":      false,
		},
	})
	if rrStart.Code != http.StatusOK {
		t.Fatalf("start expected 200, got %d: %s", rrStart.Code, rrStart.Body.String())
	}

	var finalJob onestop.JobSnapshot
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		reqSt := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18899/api/onestop/status", nil)
		rrSt := httptest.NewRecorder()
		h.ServeHTTP(rrSt, reqSt)
		var stResp struct {
			Job onestop.JobSnapshot `json:"job"`
		}
		_ = json.Unmarshal(rrSt.Body.Bytes(), &stResp)
		finalJob = stResp.Job
		if finalJob.Status != "running" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if finalJob.Status != "done" || finalJob.Percent != 100 {
		t.Fatalf("expected onestop job done/100, got %+v", finalJob)
	}
	cfg := srv.configSnapshot()
	packs := policy.EnabledPackSet(&cfg)
	if !packs["openai"] || !packs["cursor"] {
		t.Fatalf("expected openai and cursor packs enabled, got %+v", packs)
	}
}

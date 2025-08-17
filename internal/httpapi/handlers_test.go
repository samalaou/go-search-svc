package httpapi_test

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/you/go-search-svc/internal/httpapi"
	"github.com/you/go-search-svc/internal/search"
	"github.com/you/go-search-svc/internal/storage"
	"go.uber.org/zap"
)

func TestSearchEndpoint(t *testing.T) {
	store := storage.NewMemoryStore([]search.Item{{ID:"1", Title:"Seed", Tags:[]string{"plant"}}})
	svc := search.NewService(store)
	log, _ := zap.NewDevelopment()

	s := httpapi.NewServer(svc, log)
	req := httptest.NewRequest("GET", "/search?q="+url.QueryEscape("seed"), nil)
	w := httptest.NewRecorder()
	s.Router().ServeHTTP(w, req)

	if w.Code != 200 { t.Fatalf("unexpected code %d", w.Code) }
	var items []search.Item
	_ = json.Unmarshal(w.Body.Bytes(), &items)
	if len(items) != 1 { t.Fatalf("expected 1 item, got %d", len(items)) }
}

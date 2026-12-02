package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"campuscore/internal/models"
)

func TestParsePageRequestValidatesBounds(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		wantLimit  int
		wantOffset int
		wantErr    bool
	}{
		{name: "defaults", target: "/records", wantLimit: models.DefaultPageLimit},
		{name: "custom page", target: "/records?limit=25&offset=50", wantLimit: 25, wantOffset: 50},
		{name: "limit too large", target: "/records?limit=101", wantErr: true},
		{name: "negative offset", target: "/records?offset=-1", wantErr: true},
		{name: "invalid integer", target: "/records?limit=abc", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.target, nil)
			page, err := parsePageRequest(request)
			if (err != nil) != test.wantErr {
				t.Fatalf("parsePageRequest() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && (page.Limit != test.wantLimit || page.Offset != test.wantOffset) {
				t.Fatalf("unexpected page request: %+v", page)
			}
		})
	}
}

func TestWritePagePreservesArrayResponseAndProvidesNavigation(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/notifications?limit=2&offset=2", nil)
	recorder := httptest.NewRecorder()
	page := models.PageResult[string]{
		Items:   []string{"third", "fourth"},
		Limit:   2,
		Offset:  2,
		HasMore: true,
	}

	if err := writePage(recorder, request, page); err != nil {
		t.Fatal(err)
	}
	var items []string
	if err := json.Unmarshal(recorder.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode array response: %v", err)
	}
	if len(items) != 2 || items[0] != "third" {
		t.Fatalf("unexpected page items: %v", items)
	}
	if recorder.Header().Get("X-Page-Has-More") != "true" {
		t.Fatal("response is missing has-more metadata")
	}
	if !strings.Contains(recorder.Header().Get("Link"), `rel="prev"`) ||
		!strings.Contains(recorder.Header().Get("Link"), `rel="next"`) {
		t.Fatalf("response is missing navigation links: %q", recorder.Header().Get("Link"))
	}
}

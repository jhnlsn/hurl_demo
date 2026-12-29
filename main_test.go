package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInvalidItem(t *testing.T) {
	handler := newHandler()
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"malformed", `{"name":`, http.StatusBadRequest},
		{"empty name", `{"name":""}`, http.StatusBadRequest},
		{"trailing JSON", `{"name":"pear"} {}`, http.StatusBadRequest},
		{"oversized", `{"name":"pear"}` + strings.Repeat(" ", maxItemBody), http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("got HTTP %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

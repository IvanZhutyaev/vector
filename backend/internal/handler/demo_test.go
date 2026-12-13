package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
)

func TestDemoScenarios(t *testing.T) {
	const one = `{"id":"sales","keywords":["продаж*"],"label":"A","operation":"B","problem":"C","title":"D","solution":"E","risk":"F","safeguard":"G","metric":"H","steps":["S"],"skills":["Python"],"volume":1200,"minutes":10,"reduction":60,"private":"not for the client"}`
	cases := []struct {
		name, body string
		status     int
	}{
		{"catalog", "[" + one + "]", 200},
		{"empty", "[]", 503},
		{"duplicate", "[" + one + "," + one + "]", 503},
		{"invalid target", "[" + strings.Replace(one, "60", "130", 1) + "]", 503},
		{"bad response", "not for the client", 503},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RequestURI() != "/internal/demo/scenarios" || r.Method != "GET" || r.Header.Get("Authorization") != "" {
					t.Error("unexpected upstream request")
				}
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			req := httptest.NewRequest("GET", "/api/v1/demo/scenarios", nil)
			req.Header.Set("Authorization", "Bearer example")
			w := httptest.NewRecorder()
			DemoScenarios(aiclient.New(server.URL))(w, req)
			if w.Code != tc.status || strings.Contains(w.Body.String(), "not for the client") {
				t.Fatalf("unexpected response %d %s", w.Code, w.Body.String())
			}
			if w.Code == 200 && (!strings.Contains(w.Body.String(), `"id":"sales"`) ||
				!strings.Contains(w.Body.String(), `"keywords":["продаж*"]`) || w.Header().Get("Cache-Control") == "") {
				t.Fatal("missing catalog or cache policy")
			}
		})
	}
}

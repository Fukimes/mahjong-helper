package tool

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleLiqi = `{"nested":{"lq":{"nested":{
    "Lobby":{"methods":{"login":{}}},
    "FastTest":{"methods":{"authGame":{}}},
    "ActionNewRound":{"fields":{"chang":{"type":"uint32","id":1},"sha256":{"id":19}}},
    "Extra":{"fields":{}}
}}}}`

func TestLiqiComparison(t *testing.T) {
	for _, tc := range []struct {
		name, old, replacement   string
		added, modified, removed int
		review                   bool
	}{
		{"same", `"type":"uint32","id":1`, ` "id":1, "type":"uint32" `, 0, 0, 0, false},
		{"field number", `"id":19`, `"id":20`, 0, 1, 0, false},
		{"new definition", `"Extra":`, `"New":{"fields":{}},"Extra":`, 1, 0, 0, false},
		{"rename", `"Extra"`, `"Other"`, 1, 0, 1, true},
		{"missing field", `,"sha256":{"id":19}`, "", 0, 1, 0, true},
		{"same RPC count", `"login"`, `"login2"`, 0, 1, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := strings.Replace(sampleLiqi, tc.old, tc.replacement, 1)
			d, err := compareLiqi([]byte(sampleLiqi), []byte(remote))
			if err != nil || d.LocalRPC != 2 || d.RemoteRPC != 2 || d.Added != tc.added || d.Modified != tc.modified || d.Removed != tc.removed || d.NeedsReview() != tc.review || d.Changed() != (tc.name != "same") {
				t.Fatalf("diff = %+v, err = %v", d, err)
			}
		})
	}
	for _, raw := range []string{"<html>", "{}", `{"nested":{"lq":{"nested":{}}}}`} {
		if _, err := compareLiqi([]byte(sampleLiqi), []byte(raw)); err == nil {
			t.Errorf("accepted invalid schema %s", raw)
		}
	}
}

func TestLiqiDownload(t *testing.T) {
	handler := http.NewServeMux()
	handler.HandleFunc("/1/version.json", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"version":"0.2.w"}`) })
	handler.HandleFunc("/1/resversion0.2.w.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"res":{"res/proto/liqi.json":{"prefix":"v0.1.w"}}}`)
	})
	handler.HandleFunc("/1/v0.1.w/res/proto/liqi.json", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, sampleLiqi) })
	handler.HandleFunc("/bad/version.json", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"version":"../bad"}`) })
	handler.HandleFunc("/missing/version.json", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"version":"1"}`) })
	handler.HandleFunc("/missing/resversion1.json", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"res":{}}`) })
	server := httptest.NewServer(handler)
	defer server.Close()
	ctx := context.Background()
	data, prefix, err := fetchLiqi(ctx, server.URL+"/1/")
	if err != nil || prefix != "v0.1.w" || string(data) != sampleLiqi {
		t.Fatalf("prefix=%s, err=%v", prefix, err)
	}
	for _, path := range []string{"/bad/", "/missing/", "/404/"} {
		if _, _, err := fetchLiqi(ctx, server.URL+path); err == nil {
			t.Errorf("accepted %s", path)
		}
	}
	if _, err := readAsset(ctx, server.URL+"/1/version.json", 4); err == nil {
		t.Error("ignored size limit")
	}
	expired, cancel := context.WithTimeout(ctx, -time.Second)
	defer cancel()
	if _, _, err := fetchLiqi(expired, server.URL+"/1/"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("deadline: %v", err)
	}
	if _, err := CheckLiqi(ctx, "invalid", sampleLiqi); err == nil {
		t.Error("unknown source accepted")
	}
}

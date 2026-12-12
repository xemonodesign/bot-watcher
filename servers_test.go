package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFloorTwoSignificant(t *testing.T) {
	cases := map[int]int{
		-3: 0, 0: 0, 7: 7, 45: 45, 99: 99, 100: 100, 987: 980,
		3000: 3000, 5678: 5600, 9999: 9900, 10000: 10000, 10234: 10000, 123456: 120000,
	}
	for in, want := range cases {
		if got := floorTwoSignificant(in); got != want {
			t.Errorf("floorTwoSignificant(%d) = %d, want %d", in, got, want)
		}
	}
}

func resetServerCounts() {
	serverCountsMutex.Lock()
	serverCounts = map[string]publicServerCount{}
	serverCountsMutex.Unlock()
}

func TestServersReturnsRoundedCountsAndKeepsLastGoodValue(t *testing.T) {
	resetServerCounts()
	at := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	rememberServerCounts([]BotStats{
		{BotID: "111", BotName: "chisei", ServerCount: 10234},
		{BotID: "222", BotName: "Unknown", ServerCount: 3456},
		{BotID: "333", BotName: "broken", Error: errors.New("boom")},
	}, at)
	// A later failure must not erase the value already held.
	rememberServerCounts([]BotStats{{BotID: "111", BotName: "chisei", Error: errors.New("boom")}}, at.Add(time.Hour))

	rec := httptest.NewRecorder()
	handleServers(rec, httptest.NewRequest(http.MethodGet, "/api/servers", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("CORS header = %q", got)
	}
	var got map[string]publicServerCount
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, rec.Body.String())
	}
	if len(got) != 2 {
		t.Fatalf("want 2 bots, got %v", got)
	}
	if got["111"].Servers != 10000 || got["111"].Name != "chisei" || got["111"].UpdatedAt != "2026-12-13T00:00:00Z" {
		t.Fatalf("unexpected 111: %+v", got["111"])
	}
	if got["222"].Servers != 3400 || got["222"].Name != "" {
		t.Fatalf("unexpected 222: %+v", got["222"])
	}
}

func TestServersEmptyIsAnEmptyObject(t *testing.T) {
	resetServerCounts()
	rec := httptest.NewRecorder()
	handleServers(rec, httptest.NewRequest(http.MethodGet, "/api/servers", nil))
	if body := rec.Body.String(); body != "{}\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestServersRejectsPostAndAnswersPreflight(t *testing.T) {
	rec := httptest.NewRecorder()
	handleServers(rec, httptest.NewRequest(http.MethodPost, "/api/servers", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handleServers(rec, httptest.NewRequest(http.MethodOptions, "/api/servers", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d", rec.Code)
	}
}

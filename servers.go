package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// Public server counts (/api/servers)
//
// Static sites (chisei_web, hibot_web, kashikorobotlab_web) read this to show
// "N サーバー以上". The counts are the ones the daily notification already
// fetches; this endpoint only serves the cached result, so a page view never
// triggers a call to Discord.
//
// The exact count is not exposed: it is rounded down to two significant
// digits (10234 -> 10000, 5678 -> 5600).
// ---------------------------------------------------------------------------

type publicServerCount struct {
	Name      string `json:"name"`
	Servers   int    `json:"servers"`
	UpdatedAt string `json:"updated_at"`
}

var (
	serverCounts      = map[string]publicServerCount{} // bot ID -> last successful count
	serverCountsMutex sync.RWMutex
)

// floorTwoSignificant rounds n down to two significant digits.
func floorTwoSignificant(n int) int {
	if n < 100 {
		if n < 0 {
			return 0
		}
		return n
	}
	unit := 1
	for n/unit >= 100 {
		unit *= 10
	}
	return n / unit * unit
}

// rememberServerCounts keeps the latest successful counts. A failed fetch
// keeps the previous value, so a temporary error does not blank the sites.
func rememberServerCounts(allStats []BotStats, now time.Time) {
	serverCountsMutex.Lock()
	defer serverCountsMutex.Unlock()
	for _, s := range allStats {
		if s.Error != nil || s.ServerCount <= 0 {
			continue
		}
		name := s.BotName
		if name == "Unknown" {
			name = ""
		}
		serverCounts[s.BotID] = publicServerCount{
			Name:      name,
			Servers:   floorTwoSignificant(s.ServerCount),
			UpdatedAt: now.UTC().Format(time.RFC3339),
		}
	}
}

func handleServers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("Access-Control-Max-Age", "86400")
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodGet, http.MethodHead:
	default:
		w.Header().Set("Allow", "GET, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	serverCountsMutex.RLock()
	out := make(map[string]publicServerCount, len(serverCounts))
	for id, c := range serverCounts {
		out[id] = c
	}
	serverCountsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// Counts change once a day; let browsers and the CDN hold them for a while.
	w.Header().Set("Cache-Control", "public, max-age=600")
	json.NewEncoder(w).Encode(out)
}

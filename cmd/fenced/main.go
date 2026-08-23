package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/LYH2263/go-fenceguard"
)

func main() {
	addr := flag.String("addr", ":8225", "listen address")
	node := flag.String("node", "local", "node id")
	cluster := flag.String("cluster", "default", "cluster id")
	ttl := flag.Duration("ttl", 30*time.Second, "default lock ttl")
	flag.Parse()

	guard, err := fenceguard.New(fenceguard.Options{
		ClusterID:  *cluster,
		NodeID:     *node,
		DefaultTTL: *ttl,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer guard.Close()

	web := "web"
	if _, err := os.Stat(web); err != nil {
		web = filepath.Join("..", "..", "web")
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(web, "index.html"))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, guard.Health())
	})
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, guard.Stats())
	})
	mux.HandleFunc("/api/locks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, guard.ListLocks())
	})
	mux.HandleFunc("/api/acquire", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Resource string `json:"resource"`
			Holder   string `json:"holder"`
			TTL      int64  `json:"ttl_sec"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		d := time.Duration(req.TTL) * time.Second
		grant, err := guard.Acquire(r.Context(), req.Resource, req.Holder, d)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, grant)
	})
	mux.HandleFunc("/api/release", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Resource string                  `json:"resource"`
			Holder   string                  `json:"holder"`
			Token    fenceguard.FencingToken `json:"token"`
		}
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if err := guard.Release(r.Context(), req.Resource, req.Holder, req.Token); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/renew", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Resource string                  `json:"resource"`
			Holder   string                  `json:"holder"`
			Token    fenceguard.FencingToken `json:"token"`
			TTL      int64                   `json:"ttl_sec"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		d := time.Duration(req.TTL) * time.Second
		grant, err := guard.Renew(r.Context(), req.Resource, req.Holder, req.Token, d)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, grant)
	})
	mux.HandleFunc("/api/check", func(w http.ResponseWriter, r *http.Request) {
		resource := r.URL.Query().Get("resource")
		holder := r.URL.Query().Get("holder")
		var tok fenceguard.FencingToken
		tok.Resource = resource
		if err := json.Unmarshal([]byte(r.URL.Query().Get("token")), &tok); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, guard.CheckWrite(resource, tok, holder))
	})
	mux.HandleFunc("/api/stale", func(w http.ResponseWriter, r *http.Request) {
		resource := r.URL.Query().Get("resource")
		holder := r.URL.Query().Get("holder")
		var tok fenceguard.FencingToken
		tok.Resource = resource
		_ = json.Unmarshal([]byte(r.URL.Query().Get("token")), &tok)
		writeJSON(w, guard.DetectStale(resource, holder, tok))
	})

	log.Printf("栅栏令牌守护 node=%s on %s", *node, *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

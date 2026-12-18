package main

import ("encoding/json"; "net/http")
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", "text/html; charset=utf-8"); w.Write([]byte(Pagina)) })
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "agente": "ara1596", "porta": 15960}) })
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(Search(DemoQuery)) })
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		var q Query; json.NewDecoder(r.Body).Decode(&q); json.NewEncoder(w).Encode(Search(q)) })
	return mux
}

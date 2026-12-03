package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gomodule/redigo/redis"
)

type App struct {
	pool        *redis.Pool
	client      *http.Client
	screamerURL string
	ttl         int
}

type Result struct {
	Text   string `json:"text"`
	Result string `json:"result"`
}

func main() {
	ttl, err := strconv.Atoi(os.Getenv("CACHE_TTL"))
	upstream, urlErr := url.Parse(os.Getenv("SCREAMER_URL"))
	if err != nil || ttl < 1 || os.Getenv("REDIS_ADDR") == "" || urlErr != nil || upstream.Host == "" || upstream.Scheme != "http" {
		log.Fatal("set REDIS_ADDR, SCREAMER_URL=http://host:port and positive CACHE_TTL")
	}
	pool := &redis.Pool{MaxIdle: 4, Dial: func() (redis.Conn, error) {
		return redis.Dial("tcp", os.Getenv("REDIS_ADDR"), redis.DialConnectTimeout(time.Second), redis.DialReadTimeout(time.Second), redis.DialWriteTimeout(time.Second))
	}}
	defer pool.Close()
	app := &App{pool: pool, client: &http.Client{Timeout: 2 * time.Second}, screamerURL: strings.TrimRight(upstream.String(), "/"), ttl: ttl}
	server := &http.Server{Addr: ":8080", Handler: app.routes(), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	log.Println("Go API listening on :8080")
	log.Fatal(server.ListenAndServe())
}

func (app *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "ok\n") })
	mux.HandleFunc("GET /api/uppercase", app.uppercase)
	return mux
}

func (app *App) uppercase(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("text")
	if len(text) == 0 || len(text) > 4096 {
		http.Error(w, "text must contain 1..4096 bytes", http.StatusBadRequest)
		return
	}
	key := fmt.Sprintf("uppercase:%x", sha256.Sum256([]byte(text)))
	conn := app.pool.Get()
	defer conn.Close()
	data, err := redis.Bytes(conn.Do("GET", key))
	if err == nil {
		writeResult(w, "HIT", data)
		return
	}
	if !errors.Is(err, redis.ErrNil) {
		http.Error(w, "Redis unavailable", http.StatusServiceUnavailable)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, app.screamerURL+"/uppercase", strings.NewReader(text))
	if err != nil {
		http.Error(w, "invalid upstream URL", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "text/plain")
	resp, err := app.client.Do(req)
	if err != nil {
		http.Error(w, "screamer unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	result, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || resp.StatusCode != http.StatusOK || len(result) > 4096 {
		http.Error(w, "screamer error", http.StatusBadGateway)
		return
	}
	data, err = json.Marshal(Result{Text: text, Result: string(result)})
	if err != nil {
		http.Error(w, "encoding error", http.StatusInternalServerError)
		return
	}
	if _, err = conn.Do("SET", key, data, "EX", app.ttl); err != nil {
		http.Error(w, "Redis unavailable", http.StatusServiceUnavailable)
		return
	}
	writeResult(w, "MISS", data)
}

func writeResult(w http.ResponseWriter, status string, data []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Cache", status)
	log.Printf("GET /api/uppercase cache=%s", status)
	_, _ = w.Write(data)
}

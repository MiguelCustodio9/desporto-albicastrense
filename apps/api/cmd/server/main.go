package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type municipality struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type modality struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type club struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Slug         string       `json:"slug"`
	Municipality *municipality `json:"municipality"`
	FoundedYear  *int         `json:"founded_year"`
	WebsiteURL   *string      `json:"website_url"`
	CrestURL     *string      `json:"crest_url"`
}

type pagination struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("carregar configuração .env: %v", err)
	}

	port := env("PORT", "8080")
	databaseURL := env("DATABASE_URL", "postgres://desporto:desporto_dev@localhost:5432/desporto_albicastrense?sslmode=disable")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("configurar PostgreSQL: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "database": "disconnected"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "connected"})
	})
	mux.HandleFunc("GET /api/v1", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"name": "Desporto Albicastrense API", "version": "0.3.0"})
	})
	mux.HandleFunc("GET /api/v1/municipalities", listMunicipalities(db))
	mux.HandleFunc("GET /api/v1/modalities", listModalities(db))
	mux.HandleFunc("GET /api/v1/clubs", listClubs(db))

	auth := authHandler{db: db}
	mux.HandleFunc("POST /api/v1/auth/register", auth.register)
	mux.HandleFunc("POST /api/v1/auth/verify-email", auth.verifyEmail)
	mux.HandleFunc("POST /api/v1/auth/login", auth.login)
	mux.HandleFunc("POST /api/v1/auth/logout", auth.logout)
	mux.HandleFunc("GET /api/v1/auth/me", auth.me)
	mux.HandleFunc("POST /api/v1/submissions", auth.createSubmission)
	mux.HandleFunc("GET /api/v1/submissions/mine", auth.mySubmissions)
	mux.HandleFunc("GET /api/v1/admin/submissions", auth.adminSubmissions)
	mux.HandleFunc("PATCH /api/v1/admin/submissions/{id}", auth.reviewSubmission)

	if err := bootstrapAdmin(db); err != nil {
		log.Fatalf("configurar administrador inicial: %v", err)
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           cors(mux, env("ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API do Desporto Albicastrense disponível em http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}

func listMunicipalities(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		rows, err := db.Query(ctx, "SELECT id::text, name, slug FROM municipalities ORDER BY name")
		if err != nil {
			writeDatabaseError(w, err)
			return
		}
		defer rows.Close()

		items := make([]municipality, 0)
		for rows.Next() {
			var item municipality
			if err := rows.Scan(&item.ID, &item.Name, &item.Slug); err != nil {
				writeDatabaseError(w, err)
				return
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			writeDatabaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": items})
	}
}

func listModalities(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		rows, err := db.Query(ctx, "SELECT id::text, name FROM modalities ORDER BY name")
		if err != nil {
			writeDatabaseError(w, err)
			return
		}
		defer rows.Close()

		items := make([]modality, 0)
		for rows.Next() {
			var item modality
			if err := rows.Scan(&item.ID, &item.Name); err != nil {
				writeDatabaseError(w, err)
				return
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			writeDatabaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": items})
	}
}

func listClubs(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset, err := parsePagination(r)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		municipalitySlug := strings.TrimSpace(r.URL.Query().Get("municipality"))
		search := strings.TrimSpace(r.URL.Query().Get("q"))
		if len(search) > 100 || len(municipalitySlug) > 100 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parâmetro de pesquisa demasiado longo"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		const filter = `FROM clubs c
			LEFT JOIN municipalities m ON m.id = c.municipality_id
			WHERE c.status = 'verified'
			AND ($1 = '' OR m.slug = $1)
			AND ($2 = '' OR c.name ILIKE '%' || $2 || '%')`

		var total int64
		if err := db.QueryRow(ctx, "SELECT count(*) "+filter, municipalitySlug, search).Scan(&total); err != nil {
			writeDatabaseError(w, err)
			return
		}

		rows, err := db.Query(ctx, `SELECT c.id::text, c.name, c.slug,
			m.id::text, m.name, m.slug, c.founded_year, c.website_url, c.crest_url
			`+filter+` ORDER BY c.name LIMIT $3 OFFSET $4`, municipalitySlug, search, limit, offset)
		if err != nil {
			writeDatabaseError(w, err)
			return
		}
		defer rows.Close()

		items := make([]club, 0)
		for rows.Next() {
			var item club
			var municipalityID, municipalityName, municipalitySlug *string
			if err := rows.Scan(
				&item.ID, &item.Name, &item.Slug,
				&municipalityID, &municipalityName, &municipalitySlug,
				&item.FoundedYear, &item.WebsiteURL, &item.CrestURL,
			); err != nil {
				writeDatabaseError(w, err)
				return
			}
			if municipalityID != nil && municipalityName != nil && municipalitySlug != nil {
				item.Municipality = &municipality{ID: *municipalityID, Name: *municipalityName, Slug: *municipalitySlug}
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			writeDatabaseError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"data": items,
			"pagination": pagination{Limit: limit, Offset: offset, Total: total},
		})
	}
}

func parsePagination(r *http.Request) (int, int, error) {
	limit := 20
	offset := 0

	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			return 0, 0, errors.New("limit deve ser um número entre 1 e 100")
		}
		limit = value
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return 0, 0, errors.New("offset deve ser um número igual ou superior a 0")
		}
		offset = value
	}
	return limit, offset, nil
}

func writeDatabaseError(w http.ResponseWriter, err error) {
	log.Printf("erro de base de dados: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "não foi possível consultar a base de dados"})
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func cors(next http.Handler, allowedOrigins string) http.Handler {
	allowed := make(map[string]bool)
	for _, origin := range strings.Split(allowedOrigins, ",") {
		allowed[strings.TrimSpace(origin)] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/argon2"
)

const sessionCookieName = "da_session"
const sessionLifetime = 30 * 24 * time.Hour

type authHandler struct {
	db *pgxpool.Pool
}

type registerRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type verifyRequest struct {
	Token string `json:"token"`
}

type submissionRequest struct {
	ContentType string `json:"content_type"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	ClubID      *string `json:"club_id"`
	SourceURL   string `json:"source_url"`
	Payload     map[string]any `json:"payload"`
}

type reviewRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (h authHandler) register(w http.ResponseWriter, r *http.Request) {
	var input registerRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if _, err := mail.ParseAddress(input.Email); err != nil || len(input.Email) > 254 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "indica um endereço de email válido"})
		return
	}
	if utf8.RuneCountInString(input.DisplayName) < 2 || utf8.RuneCountInString(input.DisplayName) > 80 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "o nome deve ter entre 2 e 80 caracteres"})
		return
	}
	if len(input.Password) < 10 || len(input.Password) > 128 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "a palavra-passe deve ter entre 10 e 128 caracteres"})
		return
	}
	if env("SMTP_HOST", "") == "" || env("SMTP_FROM", "") == "" || env("PUBLIC_APP_URL", "") == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "o registo ainda não está disponível: falta configurar o serviço de email"})
		return
	}

	passwordHash := hashPassword(input.Password)
	rawToken, tokenHash, err := newToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "não foi possível iniciar o registo"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		writeDatabaseError(w, err)
		return
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `INSERT INTO users (email, display_name, password_hash, role, status)
		VALUES ($1, $2, $3, 'user', 'pending') RETURNING id::text`,
		input.Email, input.DisplayName, passwordHash).Scan(&userID)
	if err != nil {
		if isUniqueViolation(err) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "já existe uma conta com este email"})
			return
		}
		writeDatabaseError(w, err)
		return
	}
	_, err = tx.Exec(ctx, `INSERT INTO email_verification_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, now() + interval '24 hours')`, userID, tokenHash)
	if err != nil {
		writeDatabaseError(w, err)
		return
	}

	verifyURL := strings.TrimRight(env("PUBLIC_APP_URL", ""), "/") + "/verificar-email?token=" + url.QueryEscape(rawToken)
	if err := sendVerificationEmail(input.Email, input.DisplayName, verifyURL); err != nil {
		log.Printf("enviar email de verificação: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "não foi possível enviar o email de verificação. Tenta novamente mais tarde."})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDatabaseError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message": "Conta criada. Consulta o teu email para confirmares o endereço."})
}

func (h authHandler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var input verifyRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	if len(input.Token) < 32 || len(input.Token) > 256 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "link de verificação inválido ou expirado"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		writeDatabaseError(w, err)
		return
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `UPDATE email_verification_tokens
		SET used_at = now()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING user_id::text`, hashToken(input.Token)).Scan(&userID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "link de verificação inválido ou expirado"})
		return
	}
	_, err = tx.Exec(ctx, "UPDATE users SET status = 'active', email_verified_at = now(), updated_at = now() WHERE id = $1 AND status = 'pending'", userID)
	if err != nil {
		writeDatabaseError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDatabaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Email confirmado. Já podes iniciar sessão."})
}

func (h authHandler) login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) > 254 || len(input.Password) > 128 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "email ou palavra-passe incorretos"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var userID, passwordHash, status string
	err := h.db.QueryRow(ctx, "SELECT id::text, password_hash, status FROM users WHERE email = $1", email).Scan(&userID, &passwordHash, &status)
	if err != nil || status != "active" || !verifyPassword(input.Password, passwordHash) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "email ou palavra-passe incorretos, ou conta ainda não verificada"})
		return
	}
	rawToken, tokenHash, err := newToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "não foi possível iniciar sessão"})
		return
	}
	_, err = h.db.Exec(ctx, `INSERT INTO user_sessions (user_id, token_hash, expires_at, user_agent, ip_address)
		VALUES ($1, $2, now() + interval '30 days', $3, NULLIF($4, '')::inet)`,
		userID, tokenHash, truncate(r.UserAgent(), 300), clientIP(r))
	if err != nil {
		writeDatabaseError(w, err)
		return
	}
	setSessionCookie(w, rawToken)
	_, _ = h.db.Exec(ctx, "UPDATE users SET last_login_at = now() WHERE id = $1", userID)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Sessão iniciada."})
}

func (h authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		_, _ = h.db.Exec(ctx, "UPDATE user_sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL", hashToken(cookie.Value))
	}
	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Sessão terminada."})
}

func (h authHandler) me(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

type sessionUser struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

func (h authHandler) currentUser(w http.ResponseWriter, r *http.Request) (sessionUser, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || len(cookie.Value) < 32 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "inicia sessão para continuar"})
		return sessionUser{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	var user sessionUser
	err = h.db.QueryRow(ctx, `SELECT u.id::text, u.email, u.display_name, u.role
		FROM user_sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now() AND u.status = 'active'`,
		hashToken(cookie.Value)).Scan(&user.ID, &user.Email, &user.DisplayName, &user.Role)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sessão inválida ou expirada"})
		return sessionUser{}, false
	}
	return user, true
}

func (h authHandler) createSubmission(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	var input submissionRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	allowed := map[string]bool{"club": true, "team": true, "player": true, "staff": true, "competition": true, "match": true, "news": true, "photo": true}
	input.ContentType = strings.TrimSpace(input.ContentType)
	input.Summary = strings.TrimSpace(input.Summary)
	input.Description = strings.TrimSpace(input.Description)
	input.SourceURL = strings.TrimSpace(input.SourceURL)
	if !allowed[input.ContentType] {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tipo de sugestão inválido"})
		return
	}
	if utf8.RuneCountInString(input.Summary) < 5 || utf8.RuneCountInString(input.Summary) > 180 ||
		utf8.RuneCountInString(input.Description) < 10 || utf8.RuneCountInString(input.Description) > 5000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "preenche um resumo (5–180 caracteres) e uma descrição (10–5000 caracteres)"})
		return
	}
	if len(input.SourceURL) > 2048 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "o endereço da fonte é demasiado longo"})
		return
	}
	if input.SourceURL != "" {
		parsed, err := url.ParseRequestURI(input.SourceURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "indica um endereço de fonte válido (http ou https)"})
			return
		}
	}
	if input.Payload == nil { input.Payload = map[string]any{} }
	payload, err := json.Marshal(input.Payload)
	if err != nil || len(payload) > 32768 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "dados adicionais inválidos ou demasiado extensos"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var id string
	err = h.db.QueryRow(ctx, `INSERT INTO content_submissions
		(submitted_by, club_id, content_type, summary, description, payload, source_url)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, NULLIF($7, ''))
		RETURNING id::text`, user.ID, input.ClubID, input.ContentType, input.Summary, input.Description, payload, input.SourceURL).Scan(&id)
	if err != nil {
		writeDatabaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "status": "pending", "message": "Sugestão enviada para análise."})
}

func (h authHandler) mySubmissions(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.Query(ctx, `SELECT id::text, content_type, summary, status, submitted_at, reviewed_at, review_note
		FROM content_submissions WHERE submitted_by = $1 ORDER BY submitted_at DESC LIMIT 100`, user.ID)
	if err != nil {
		writeDatabaseError(w, err)
		return
	}
	defer rows.Close()
	type item struct {
		ID string `json:"id"`
		ContentType string `json:"content_type"`
		Summary string `json:"summary"`
		Status string `json:"status"`
		SubmittedAt time.Time `json:"submitted_at"`
		ReviewedAt *time.Time `json:"reviewed_at"`
		ReviewNote *string `json:"review_note"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var value item
		if err := rows.Scan(&value.ID, &value.ContentType, &value.Summary, &value.Status, &value.SubmittedAt, &value.ReviewedAt, &value.ReviewNote); err != nil {
			writeDatabaseError(w, err)
			return
		}
		items = append(items, value)
	}
	if err := rows.Err(); err != nil {
		writeDatabaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h authHandler) adminSubmissions(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(w, r)
	if !ok { return }
	if user.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "acesso reservado à administração"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.db.Query(ctx, `SELECT s.id::text, s.content_type, s.summary, s.description, s.payload, s.source_url,
		s.status, s.submitted_at, u.id::text, u.display_name, u.email
		FROM content_submissions s JOIN users u ON u.id = s.submitted_by
		WHERE ($1 = '' OR s.status = $1) ORDER BY s.submitted_at ASC LIMIT 200`, r.URL.Query().Get("status"))
	if err != nil { writeDatabaseError(w, err); return }
	defer rows.Close()
	type item struct {
		ID string `json:"id"`; ContentType string `json:"content_type"`; Summary string `json:"summary"`
		Description string `json:"description"`; Payload json.RawMessage `json:"payload"`; SourceURL *string `json:"source_url"`
		Status string `json:"status"`; SubmittedAt time.Time `json:"submitted_at"`
		UserID string `json:"user_id"`; UserName string `json:"user_name"`; UserEmail string `json:"user_email"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var value item
		if err := rows.Scan(&value.ID, &value.ContentType, &value.Summary, &value.Description, &value.Payload, &value.SourceURL,
			&value.Status, &value.SubmittedAt, &value.UserID, &value.UserName, &value.UserEmail); err != nil {
			writeDatabaseError(w, err); return
		}
		items = append(items, value)
	}
	if err := rows.Err(); err != nil { writeDatabaseError(w, err); return }
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h authHandler) reviewSubmission(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(w, r)
	if !ok { return }
	if user.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "acesso reservado à administração"})
		return
	}
	var input reviewRequest
	if !decodeJSON(w, r, &input) { return }
	if input.Status != "approved" && input.Status != "rejected" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "decisão inválida"})
		return
	}
	if len(input.Note) > 2000 { writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nota demasiado longa"}); return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tag, err := h.db.Exec(ctx, `UPDATE content_submissions SET status = $1, reviewed_at = now(), reviewed_by = $2, review_note = NULLIF($3, '')
		WHERE id = $4 AND status = 'pending'`, input.Status, user.ID, strings.TrimSpace(input.Note), r.PathValue("id"))
	if err != nil { writeDatabaseError(w, err); return }
	if tag.RowsAffected() == 0 { writeJSON(w, http.StatusNotFound, map[string]string{"error": "sugestão não encontrada ou já analisada"}); return }
	_, _ = h.db.Exec(ctx, `INSERT INTO admin_audit_log (actor_user_id, action, entity_type, entity_id, details)
		VALUES ($1, $2, 'content_submission', $3, jsonb_build_object('note', $4))`, user.ID, input.Status, r.PathValue("id"), strings.TrimSpace(input.Note))
	writeJSON(w, http.StatusOK, map[string]string{"message": "Decisão registada.", "status": input.Status})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "corpo do pedido inválido"})
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "o pedido deve conter apenas um objeto JSON"})
		return false
	}
	return true
}

func hashPassword(password string) string {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil { panic(err) }
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", encodeBase64(salt), encodeBase64(hash))
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" { return false }
	var memory, iterations, parallelism uint32
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil { return false }
	if memory < 8*1024 || memory > 256*1024 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 8 { return false }
	salt, err1 := decodeBase64(parts[4]); expected, err2 := decodeBase64(parts[5])
	if err1 != nil || err2 != nil || len(salt) < 8 || len(salt) > 64 || len(expected) < 16 || len(expected) > 64 { return false }
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, uint8(parallelism), uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func newToken() (string, string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil { return "", "", err }
	token := encodeBase64(bytes)
	return token, hashToken(token), nil
}
func hashToken(token string) string { sum := sha256.Sum256([]byte(token)); return hex.EncodeToString(sum[:]) }
func encodeBase64(value []byte) string { return base64.RawURLEncoding.EncodeToString(value) }
func decodeBase64(value string) ([]byte, error) { return decodeBase64Raw(value) }

// Small wrappers keep token encoding URL-safe without padding.
func decodeBase64Raw(value string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(value) }

func setSessionCookie(w http.ResponseWriter, token string) {
	secure := strings.EqualFold(env("COOKIE_SECURE", "false"), "true")
	sameSite := http.SameSiteLaxMode
	if secure { sameSite = http.SameSiteNoneMode }
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: token, Path: "/", HttpOnly: true, Secure: secure, SameSite: sameSite, MaxAge: int(sessionLifetime.Seconds())})
}
func clearSessionCookie(w http.ResponseWriter) {
	secure := strings.EqualFold(env("COOKIE_SECURE", "false"), "true")
	sameSite := http.SameSiteLaxMode
	if secure { sameSite = http.SameSiteNoneMode }
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true, Secure: secure, SameSite: sameSite, MaxAge: -1})
}
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil { return "" }
	if net.ParseIP(host) == nil { return "" }
	return host
}
func truncate(value string, max int) string { if len(value) > max { return value[:max] }; return value }

func sendVerificationEmail(to, name, verifyURL string) error {
	host := env("SMTP_HOST", "")
	port := env("SMTP_PORT", "587")
	from := env("SMTP_FROM", "")
	username := env("SMTP_USERNAME", "")
	password := env("SMTP_PASSWORD", "")
	address := net.JoinHostPort(host, port)
	headers := "From: " + from + "\r\nTo: " + to + "\r\nSubject: Confirma o teu email — Desporto Albicastrense\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n"
	body := fmt.Sprintf("Olá %s,\r\n\r\nPara confirmares o teu endereço de email, abre este link (válido durante 24 horas):\r\n%s\r\n\r\nSe não criaste esta conta, ignora esta mensagem.\r\n\r\nDesporto Albicastrense", name, verifyURL)
	message := []byte(headers + "\r\n" + body)
	var auth smtp.Auth
	if username != "" { auth = smtp.PlainAuth("", username, password, host) }
	return smtp.SendMail(address, auth, from, []string{to}, message)
}

func isUniqueViolation(err error) bool {\n\tvar pgErr *pgconn.PgError\n\treturn errors.As(err, &pgErr) && pgErr.Code == "23505"\n}

func bootstrapAdmin(db *pgxpool.Pool) error {
	email := strings.ToLower(strings.TrimSpace(env("BOOTSTRAP_ADMIN_EMAIL", "")))
	password := os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	name := strings.TrimSpace(env("BOOTSTRAP_ADMIN_NAME", "Administrador"))
	if email == "" && password == "" { return nil }
	if _, err := mail.ParseAddress(email); err != nil || len(password) < 16 {
		return errors.New("BOOTSTRAP_ADMIN_EMAIL válido e BOOTSTRAP_ADMIN_PASSWORD com pelo menos 16 caracteres são obrigatórios")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := db.Exec(ctx, `INSERT INTO users (email, display_name, password_hash, role, status, email_verified_at)
		VALUES ($1, $2, $3, 'admin', 'active', now()) ON CONFLICT (email) DO NOTHING`, email, name, hashPassword(password))
	return err
}


package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/CMR0649/MSM/internal/config"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/argon2"
)

const (
	CookieSession = "msm_session"
	CookieCSRF    = "msm_csrf"

	SessionTTL = 12 * time.Hour
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrRateLimited  = errors.New("too many attempts")
	ErrInitialized  = errors.New("already initialized")
	ErrNotLoopback  = errors.New("setup is only allowed from localhost")
)

type State struct {
	Mode          string `json:"mode"`
	Required      bool   `json:"required"`
	Authenticated bool   `json:"authenticated"`
	Local         bool   `json:"local"`
	NeedsSetup    bool   `json:"needsSetup"`
	SetupAllowed  bool   `json:"setupAllowed"`
}

type session struct {
	expires time.Time
	local   bool
}

type attempt struct {
	count int
	reset time.Time
}

type Manager struct {
	mu          sync.Mutex
	cfg         *config.Config
	path        string
	sessions    map[string]*session
	pendingTOTP string
	usedSteps   map[int64]time.Time
	attempts    map[string]*attempt
}

func NewManager(cfg *config.Config, path string) *Manager {
	return &Manager{
		cfg:       cfg,
		path:      path,
		sessions:  make(map[string]*session),
		usedSteps: make(map[int64]time.Time),
		attempts:  make(map[string]*attempt),
	}
}

func IsLoopback(r *http.Request) bool {
	if !isLoopbackHost(r.RemoteAddr) {
		return false
	}
	// A reverse proxy or tunnel can connect from loopback while forwarding a
	// remote client. Require the public Host and forwarded client address to
	// also be loopback before treating the request as the local UI.
	if host := requestHost(r.Host); host != "" && !isLoopbackName(host) {
		return false
	}
	for _, header := range []string{"X-Forwarded-For", "X-Real-IP", "CF-Connecting-IP"} {
		value := strings.TrimSpace(r.Header.Get(header))
		if value == "" {
			continue
		}
		client := strings.TrimSpace(strings.Split(value, ",")[0])
		if client != "" && !isLoopbackName(client) {
			return false
		}
	}
	return true
}

func requestHost(value string) string {
	if host, _, err := net.SplitHostPort(value); err == nil {
		return host
	}
	return strings.Trim(value, "[]")
}

func isLoopbackHost(value string) bool {
	host := requestHost(value)
	if host == "" {
		return false
	}
	return isLoopbackName(host)
}

func isLoopbackName(host string) bool {
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (m *Manager) State(r *http.Request) State {
	m.mu.Lock()
	defer m.mu.Unlock()
	mode := m.cfg.Auth.Mode
	local := IsLoopback(r)
	st := State{
		Mode:         mode,
		Required:     mode != config.ModeNone && !local,
		NeedsSetup:   mode == config.ModeUnset,
		SetupAllowed: mode == config.ModeUnset && local,
		Local:        local,
	}
	st.Authenticated = m.authLocked(r)
	return st
}

func (m *Manager) Require(r *http.Request) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.requireLocked(r)
}

func (m *Manager) requireLocked(r *http.Request) error {
	if m.cfg.Auth.Mode == config.ModeNone {
		return nil
	}
	if m.isLocalLocked(r) {
		return nil
	}
	if _, ok := m.sessionLocked(r); ok {
		return nil
	}
	return ErrUnauthorized
}

func (m *Manager) authLocked(r *http.Request) bool {
	if m.cfg.Auth.Mode == config.ModeNone {
		return true
	}
	if m.isLocalLocked(r) {
		return true
	}
	_, ok := m.sessionLocked(r)
	return ok
}

func (m *Manager) sessionLocked(r *http.Request) (*session, bool) {
	c, err := r.Cookie(CookieSession)
	if err != nil || c.Value == "" {
		return nil, false
	}
	s, ok := m.sessions[c.Value]
	if !ok {
		return nil, false
	}
	if time.Now().After(s.expires) {
		delete(m.sessions, c.Value)
		return nil, false
	}
	if s.local && !IsLoopback(r) {
		return nil, false
	}
	return s, true
}

func (m *Manager) isLocalLocked(r *http.Request) bool {
	// Any request from the loopback interface is the local UI. This includes
	// browsers opened on the same machine and avoids a login prompt there.
	return IsLoopback(r)
}

func (m *Manager) IsLocal(r *http.Request) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.isLocalLocked(r)
}

func (m *Manager) CreateSession(local bool) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for id, s := range m.sessions {
		if now.After(s.expires) {
			delete(m.sessions, id)
		}
	}
	id := randomToken(32)
	m.sessions[id] = &session{expires: now.Add(SessionTTL), local: local}
	return id
}

func (m *Manager) DeleteSession(id string) {
	m.mu.Lock()
	delete(m.sessions, id)
	m.mu.Unlock()
}

func (m *Manager) Reset() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg.Auth = config.Auth{}
	m.pendingTOTP = ""
	m.usedSteps = make(map[int64]time.Time)
	if err := m.cfg.Save(m.path); err != nil {
		return err
	}
	m.clearRemoteSessionsLocked()
	return nil
}

func (m *Manager) ClearSessions() {
	m.mu.Lock()
	m.clearRemoteSessionsLocked()
	m.mu.Unlock()
}

// clearRemoteSessionsLocked keeps local (desktop window) sessions alive: the
// local UI has no login form, so changing Web credentials must not lock it out.
func (m *Manager) clearRemoteSessionsLocked() {
	for id, s := range m.sessions {
		if !s.local {
			delete(m.sessions, id)
		}
	}
}

func (m *Manager) Allow(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	a := m.attempts[ip]
	if a == nil || now.After(a.reset) {
		a = &attempt{reset: now.Add(time.Minute)}
		m.attempts[ip] = a
	}
	if a.count >= 5 {
		return false
	}
	a.count++
	return true
}

func (m *Manager) ResetAttempts(ip string) {
	m.mu.Lock()
	delete(m.attempts, ip)
	m.mu.Unlock()
}

func (m *Manager) VerifyLogin(password, code string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch m.cfg.Auth.Mode {
	case config.ModeNone:
		return true
	case config.ModePassword:
		return verifyPassword(m.cfg.Auth.PasswordHash, password)
	case config.ModeTOTP:
		return m.verifyTOTPLocked(code, true)
	default:
		return false
	}
}

func (m *Manager) BeginTOTP() (secret, url string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "MSM",
		AccountName: "admin",
	})
	if err != nil {
		return "", "", err
	}
	u := key.URL()
	m.mu.Lock()
	m.pendingTOTP = key.Secret()
	m.mu.Unlock()
	return key.Secret(), u, nil
}

func (m *Manager) Setup(mode, password, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cfg.Auth.Mode != config.ModeUnset {
		return ErrInitialized
	}
	switch mode {
	case config.ModeNone:
		m.cfg.Auth.Mode = config.ModeNone
	case config.ModePassword:
		if len(password) < 8 {
			return fmt.Errorf("password must be at least 8 characters")
		}
		h, err := hashPassword(password)
		if err != nil {
			return err
		}
		m.cfg.Auth.PasswordHash = h
		m.cfg.Auth.Mode = config.ModePassword
	case config.ModeTOTP:
		if m.pendingTOTP == "" {
			return fmt.Errorf("totp secret not generated")
		}
		if !m.verifyTOTPLocked(code, false) {
			return fmt.Errorf("invalid verification code")
		}
		m.cfg.Auth.TOTPSecret = m.pendingTOTP
		m.cfg.Auth.Mode = config.ModeTOTP
		m.pendingTOTP = ""
	default:
		return fmt.Errorf("unknown mode %q", mode)
	}
	return m.cfg.Save(m.path)
}

func (m *Manager) Configure(mode, currentPassword, currentCode, newPassword, totpCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.verifyCurrentLocked(currentPassword, currentCode) {
		return ErrUnauthorized
	}
	switch mode {
	case config.ModeNone:
		m.cfg.Auth.Mode = config.ModeNone
		m.cfg.Auth.PasswordHash = ""
		m.cfg.Auth.TOTPSecret = ""
	case config.ModePassword:
		if len(newPassword) < 8 {
			return fmt.Errorf("password must be at least 8 characters")
		}
		h, err := hashPassword(newPassword)
		if err != nil {
			return err
		}
		m.cfg.Auth.PasswordHash = h
		m.cfg.Auth.TOTPSecret = ""
		m.cfg.Auth.Mode = config.ModePassword
	case config.ModeTOTP:
		if m.pendingTOTP == "" {
			return fmt.Errorf("totp secret not generated")
		}
		if !validateTOTPCode(m.pendingTOTP, totpCode) {
			return fmt.Errorf("invalid verification code")
		}
		m.cfg.Auth.TOTPSecret = m.pendingTOTP
		m.cfg.Auth.PasswordHash = ""
		m.cfg.Auth.Mode = config.ModeTOTP
		m.pendingTOTP = ""
	default:
		return fmt.Errorf("unknown mode %q", mode)
	}
	if err := m.cfg.Save(m.path); err != nil {
		return err
	}
	m.clearRemoteSessionsLocked()
	return nil
}

func (m *Manager) verifyCurrentLocked(password, code string) bool {
	switch m.cfg.Auth.Mode {
	case config.ModeUnset, config.ModeNone:
		return true
	case config.ModePassword:
		return verifyPassword(m.cfg.Auth.PasswordHash, password)
	case config.ModeTOTP:
		return m.verifyTOTPLocked(code, false)
	default:
		return false
	}
}

func (m *Manager) verifyTOTPLocked(code string, markUsed bool) bool {
	if m.cfg.Auth.TOTPSecret == "" && m.pendingTOTP == "" {
		return false
	}
	secret := m.cfg.Auth.TOTPSecret
	if secret == "" {
		secret = m.pendingTOTP
	}
	code = strings.TrimSpace(code)
	now := time.Now().UTC()
	if !validateTOTPCode(secret, code) {
		return false
	}
	if markUsed {
		step := now.Unix() / 30
		for s, t := range m.usedSteps {
			if now.Sub(t) > 5*time.Minute {
				delete(m.usedSteps, s)
			}
		}
		if _, used := m.usedSteps[step]; used {
			return false
		}
		m.usedSteps[step] = now
	}
	return true
}

func validateTOTPCode(secret, code string) bool {
	code = strings.TrimSpace(code)
	ok, err := totp.ValidateCustom(code, secret, time.Now().UTC(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	return err == nil && ok
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s",
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash)), nil
}

func verifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func SessionCookie(id string, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieSession,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(SessionTTL.Seconds()),
	}
}

func ClearSessionCookie() *http.Cookie {
	return &http.Cookie{
		Name:     CookieSession,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	}
}

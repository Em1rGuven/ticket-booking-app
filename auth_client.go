package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type authClient struct {
	httpClient *http.Client
}

func newAuthClient() *authClient {
	return &authClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type jwtClaims struct {
	UserID  int   `json:"user_id"`
	IsAdmin bool  `json:"is_admin"`
	Exp     int64 `json:"exp"`
}

func (c *authClient) authenticate(ctx context.Context, baseURL, path, username, password string) (string, jwtClaims, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return "", jwtClaims{}, errors.New("kullanıcı adı ve şifre boş bırakılamaz")
	}

	url := strings.TrimRight(strings.TrimSpace(baseURL), "/") + path
	body, err := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})
	if err != nil {
		return "", jwtClaims{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", jwtClaims{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", jwtClaims{}, fmt.Errorf("kullanıcı servisine ulaşılamadı: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", jwtClaims{}, err
	}

	if resp.StatusCode != http.StatusOK {
		var errPayload struct {
			Err string `json:"err"`
		}
		_ = json.Unmarshal(raw, &errPayload)
		return "", jwtClaims{}, mapAuthError(resp.StatusCode, errPayload.Err)
	}

	var okPayload struct {
		JWT string `json:"jwt"`
	}
	if err := json.Unmarshal(raw, &okPayload); err != nil || okPayload.JWT == "" {
		return "", jwtClaims{}, errors.New("sunucudan geçersiz giriş yanıtı alındı")
	}

	claims, err := parseJWTClaims(okPayload.JWT)
	if err != nil {
		return "", jwtClaims{}, err
	}
	return okPayload.JWT, claims, nil
}

func parseJWTClaims(token string) (jwtClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return jwtClaims{}, errors.New("geçersiz JWT biçimi")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return jwtClaims{}, errors.New("JWT çözümlenemedi")
	}
	var claims jwtClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return jwtClaims{}, errors.New("JWT içeriği okunamadı")
	}
	return claims, nil
}

func mapAuthError(status int, serverErr string) error {
	lower := strings.ToLower(serverErr)
	switch {
	case strings.Contains(lower, "user already exist"):
		return errors.New("bu kullanıcı adı zaten alınmış")
	case strings.Contains(lower, "invalid login") || strings.Contains(lower, "no rows") || status == http.StatusUnauthorized:
		return errors.New("kullanıcı adı veya şifre hatalı")
	case strings.Contains(lower, "invalid input"):
		return errors.New("lütfen kullanıcı adı ve şifre alanlarını doldurun")
	case serverErr != "":
		return fmt.Errorf("işlem başarısız (%d): %s", status, serverErr)
	default:
		return fmt.Errorf("işlem başarısız (HTTP %d)", status)
	}
}

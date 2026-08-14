package bungie

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"html/template"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/cullenbass/shader-scout/internal/config"
)

// generateState generates a cryptographically secure random state string for
// CSRF protection during the OAuth flow.
func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate random state: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// buildAuthorizeURL constructs the Bungie OAuth authorize URL with the given
// client ID, CSRF state token, and redirect URI.
func buildAuthorizeURL(clientID uint, state, redirectURI string) string {
	params := url.Values{}
	params.Set("client_id", fmt.Sprintf("%d", clientID))
	params.Set("response_type", "code")
	params.Set("state", state)
	params.Set("redirect_uri", redirectURI)
	return OAuthAuthorizeURL + "?" + params.Encode()
}

// openBrowser opens the system default web browser for the given URL.
// It uses "open" on macOS, "start" on Windows, and "xdg-open" as a fallback
// for Linux and other Unix-like systems. If the command fails, it returns an
// error containing the URL so the caller can print it for manual copy.
func openBrowser(url string) error {
	var cmdArgs []string
	switch runtime.GOOS {
	case "darwin":
		cmdArgs = []string{"open", url}
	case "windows":
		cmdArgs = []string{"cmd", "/c", "start", url}
	default:
		cmdArgs = []string{"xdg-open", url}
	}

	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to open browser (%s %v): %w — please visit %s manually", cmdArgs[0], cmdArgs[1:], err, url)
	}

	return nil
}

// ensureCert generates a self-signed TLS certificate and key at the given
// paths if they do not already exist. The certificate is valid for
// localhost/127.0.0.1 and expires in 10 years.
func ensureCert(certPath, keyPath string) error {
	// Check if cert and key already exist.
	if _, err := os.Stat(certPath); err == nil {
		if _, err := os.Stat(keyPath); err == nil {
			return nil
		}
	}

	// Generate an ECDSA P-256 key pair.
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("generate ed25519 key: %w", err)
	}

	// Build the certificate template.
	notBefore := time.Now()
	notAfter := notBefore.Add(10 * 365 * 24 * time.Hour) // 10 years

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return fmt.Errorf("generate serial number: %w", err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"shader-scout"},
			CommonName:   "localhost",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}

	// Self-sign the certificate.
	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return fmt.Errorf("create certificate: %w", err)
	}

	// Write the certificate.
	certOut, err := os.OpenFile(certPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("create cert file: %w", err)
	}
	defer certOut.Close()
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		return fmt.Errorf("encode cert PEM: %w", err)
	}

	// Marshal and write the private key.
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return fmt.Errorf("marshal private key: %w", err)
	}

	keyOut, err := os.OpenFile(keyPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("create key file: %w", err)
	}
	defer keyOut.Close()

	if err := pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes}); err != nil {
		return fmt.Errorf("encode key PEM: %w", err)
	}

	return nil
}

// startCallbackServer spins up a temporary HTTPS server on localhost to receive
// the OAuth callback. It handles GET /, validates the state parameter against
// expectedState, and returns the authorization code via a channel.
//
// The server listens on 127.0.0.1:<port> with TLS and returns the actual
// listening address (e.g., "127.0.0.1:54321") so the caller can use it as the
// redirect URI. After a successful callback, the server shuts itself down.
func startCallbackServer(expectedState string, port int, certPath, keyPath string) (string, chan string, error) {
	// Ensure a self-signed cert exists.
	if err := ensureCert(certPath, keyPath); err != nil {
		return "", nil, fmt.Errorf("ensure TLS cert: %w", err)
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", nil, fmt.Errorf("listen on 127.0.0.1:%d: %w", port, err)
	}

	codeCh := make(chan string, 1)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		code := r.URL.Query().Get("code")
		state := r.URL.Query().Get("state")

		if state == "" || code == "" {
			http.Error(w, "Missing code or state parameter", http.StatusBadRequest)
			return
		}

		// Constant-time comparison to prevent timing attacks.
		if subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
			http.Error(w, "State mismatch", http.StatusBadRequest)
			return
		}

		codeCh <- code

		successHTML := `<html><body><h1>Success! You can close this tab.</h1></body></html>`
		tmpl := template.Must(template.New("success").Parse(successHTML))
		if err := tmpl.Execute(w, nil); err != nil {
			fmt.Fprintf(w, "<p>Error rendering page: %v</p>", err)
		}

		// Shut down the server after handling this request.
		go func() {
			time.Sleep(100 * time.Millisecond)
			_ = listener.Close()
		}()
	})

	server := &http.Server{}

	go func() {
		if err := server.ServeTLS(listener, certPath, keyPath); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "callback server error: %v\n", err)
		}
	}()

	addr := listener.Addr().String()
	return addr, codeCh, nil
}

// exchangeCode exchanges an authorization code for access/refresh tokens from
// Bungie's token endpoint.
//
// It POSTs to https://www.bungie.net/Platform/App/OAuth/token/ with
// grant_type=authorization_code and Basic auth (client_id:client_secret).
func exchangeCode(c *Client, code string) (*config.OAuthTokenResponse, error) {
	basicAuth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d:%s", c.clientID, c.clientSecret)))

	formData := url.Values{
		"grant_type": {"authorization_code"},
		"code":       {code},
	}

	req, err := http.NewRequest(http.MethodPost, OAuthTokenURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create token exchange request: %w", err)
	}
	req.Header.Set("Authorization", "Basic "+basicAuth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exchange code request: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp config.OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}

	if tokenResp.Error != "" {
		return nil, fmt.Errorf("bungie token error %s: %s", tokenResp.Error, tokenResp.ErrorDescription)
	}

	return &tokenResp, nil
}

// refreshToken refreshes an expired access token using the stored refresh token.
//
// It POSTs to https://www.bungie.net/Platform/App/OAuth/token/ with
// grant_type=refresh_token and Basic auth (client_id:client_secret).
func refreshToken(c *Client) (*config.OAuthTokenResponse, error) {
	basicAuth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%d:%s", c.clientID, c.clientSecret)))

	formData := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {c.refreshToken},
	}

	req, err := http.NewRequest(http.MethodPost, OAuthTokenURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create token refresh request: %w", err)
	}
	req.Header.Set("Authorization", "Basic "+basicAuth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("refresh token request: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp config.OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("decode refresh response: %w", err)
	}

	if tokenResp.Error != "" {
		return nil, fmt.Errorf("bungie refresh error %s: %s", tokenResp.Error, tokenResp.ErrorDescription)
	}

	return &tokenResp, nil
}

// isTokenExpired reports whether the token at expiresAt is expired or will
// expire within bufferSeconds.
func isTokenExpired(expiresAt int64, bufferSeconds int) bool {
	return time.Now().Unix()+int64(bufferSeconds) >= expiresAt
}

// EnsureValidToken checks if the token is expired (with a 5-minute buffer)
// and refreshes it if necessary. It updates the client's access token and
// refresh token from the response, and returns the new expiry timestamp
// (unix seconds) so the caller can persist it.
func EnsureValidToken(c *Client, expiresAt int64) (int64, error) {
	if !isTokenExpired(expiresAt, 300) {
		return expiresAt, nil
	}

	tokenResp, err := refreshToken(c)
	if err != nil {
		return expiresAt, fmt.Errorf("refresh token: %w", err)
	}

	c.SetOAuthTokens(tokenResp.AccessToken, tokenResp.RefreshToken)
	newExpiry := time.Now().Unix() + int64(tokenResp.ExpiresIn)
	return newExpiry, nil
}

// Authorize runs the full OAuth authorization flow: generates a CSRF state,
// starts a local callback server to receive the redirect, opens the browser
// to Bungie's authorize URL, exchanges the authorization code for tokens, and
// returns the token response.
// The port parameter specifies the port for the local callback server.
// certPath and keyPath specify the TLS certificate and key for the server.
func Authorize(c *Client, port int, certPath, keyPath string) (*config.OAuthTokenResponse, error) {
	// Generate CSRF state.
	state, err := generateState()
	if err != nil {
		return nil, fmt.Errorf("generate state: %w", err)
	}

	// Start the callback server first so we know the redirect URI.
	addr, codeCh, err := startCallbackServer(state, port, certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("start callback server: %w", err)
	}

	// Build the authorize URL with the callback server's address as redirect_uri.
	redirectURI := "https://" + addr
	authorizeURL := buildAuthorizeURL(c.clientID, state, redirectURI)

	// Open the browser.
	if err := openBrowser(authorizeURL); err != nil {
		fmt.Fprintf(os.Stderr, "Browser open failed: %v\n", err)
		fmt.Fprintf(os.Stderr, "Visit this URL manually: %s\n", authorizeURL)
	}
	fmt.Fprintf(os.Stderr, "Waiting for authorization at https://%s ...\n", addr)

	// Wait for the callback to return the auth code.
	code := <-codeCh

	// Exchange the code for tokens.
	tokenResp, err := exchangeCode(c, code)
	if err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Authorization successful!\n")
	return tokenResp, nil
}

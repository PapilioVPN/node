// Package enroll provisions the connector's credentials through Core API.
package enroll

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type Settings struct {
	URL         string
	TokenFile   string
	APICA       string
	Destination string
}

type credentials struct {
	Certificate string `json:"certificate"`
	WorkerCA    string `json:"worker_ca"`
	Port        int    `json:"port"`
}

func Run(ctx context.Context, settings Settings) error {
	endpoint, err := url.Parse(settings.URL)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" ||
		endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return errors.New("provide an HTTPS Core API URL")
	}
	if !filepath.IsAbs(settings.Destination) {
		return errors.New("provide an absolute connector directory")
	}
	if _, err := os.Lstat(settings.Destination); err == nil {
		return errors.New("connector directory already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	token, err := readToken(settings.TokenFile)
	if err != nil {
		return err
	}
	client, err := httpClient(settings.APICA)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return err
	}
	csr := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})
	payload, err := json.Marshal(struct {
		CSR string `json:"csr"`
	}{CSR: string(csr)})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.JoinPath("node", "enrollments").String(), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("enrollment returned HTTP %d", res.StatusCode)
	}
	var result credentials
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&result); err != nil {
		return err
	}
	return installCredentials(settings.Destination, key, result)
}

func readToken(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 128 {
		return "", errors.New("enrollment token must be in a private regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, 128))
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(data))
	if len(token) != 43 {
		return "", errors.New("invalid enrollment token")
	}
	return token, nil
}

func httpClient(caPath string) (*http.Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if caPath != "" {
		roots, err := x509.SystemCertPool()
		if err != nil {
			return nil, err
		}
		bundle, err := os.ReadFile(caPath)
		if err != nil {
			return nil, err
		}
		if !roots.AppendCertsFromPEM(bundle) {
			return nil, errors.New("Core API CA bundle contains no certificates")
		}
		transport.TLSClientConfig.RootCAs = roots
	}
	return &http.Client{
		Transport: transport, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

func installCredentials(destination string, key *ecdsa.PrivateKey, result credentials) error {
	if result.Port < 1 || result.Port > 65535 ||
		!x509.NewCertPool().AppendCertsFromPEM([]byte(result.WorkerCA)) {
		return errors.New("Core API returned invalid connector settings")
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	privateKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	if _, err := tls.X509KeyPair([]byte(result.Certificate), privateKey); err != nil {
		return fmt.Errorf("verify enrollment certificate: %w", err)
	}
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".connector-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for name, data := range map[string][]byte{
		"server.pem": []byte(result.Certificate), "server.key": privateKey,
		"worker-ca.pem": []byte(result.WorkerCA),
		"listen.env":    []byte("PAPILIOVPN_CONNECTOR_LISTEN=" + net.JoinHostPort("", strconv.Itoa(result.Port)) + "\n"),
	} {
		if err := os.WriteFile(filepath.Join(stage, name), data, 0600); err != nil {
			return err
		}
	}
	return unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, destination, unix.RENAME_NOREPLACE)
}

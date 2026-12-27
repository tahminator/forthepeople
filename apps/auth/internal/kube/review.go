package kube

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	Audience        = "auth"
	serviceAccount  = "/var/run/secrets/kubernetes.io/serviceaccount/"
	reviewPath      = "/apis/authentication.k8s.io/v1/tokenreviews"
	reviewTimeout   = 10 * time.Second
	reviewBodyLimit = 64 << 10
	devPrefix       = "dev:"
)

var ErrNotAuthenticated = errors.New("the identity token was not accepted")

type TokenReviewer struct {
	apiURL    string
	tokenFile string
	client    *http.Client
}

func NewInCluster() (*TokenReviewer, error) {
	host, port := os.Getenv("KUBERNETES_SERVICE_HOST"), os.Getenv("KUBERNETES_SERVICE_PORT")
	if host == "" || port == "" {
		return nil, errors.New("not running in Kubernetes")
	}

	ca, err := os.ReadFile(serviceAccount + "ca.crt")
	if err != nil {
		return nil, fmt.Errorf("read cluster CA: %w", err)
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, errors.New("cluster CA has no certificates")
	}

	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}

	return NewTokenReviewer("https://"+net.JoinHostPort(host, port), serviceAccount+"token", &http.Client{Timeout: reviewTimeout, Transport: transport}), nil
}

func NewTokenReviewer(apiURL, tokenFile string, client *http.Client) *TokenReviewer {
	return &TokenReviewer{apiURL: apiURL, tokenFile: tokenFile, client: client}
}

type reviewSpec struct {
	Token     string   `json:"token"`
	Audiences []string `json:"audiences"`
}

type reviewRequest struct {
	APIVersion string     `json:"apiVersion"`
	Kind       string     `json:"kind"`
	Spec       reviewSpec `json:"spec"`
}

type reviewResponse struct {
	Status struct {
		Authenticated bool     `json:"authenticated"`
		Audiences     []string `json:"audiences"`
		Error         string   `json:"error"`
		User          struct {
			Username string `json:"username"`
		} `json:"user"`
	} `json:"status"`
}

func (r *TokenReviewer) Review(ctx context.Context, token string) (string, error) {
	if token == "" {
		return "", ErrNotAuthenticated
	}

	own, err := os.ReadFile(r.tokenFile)
	if err != nil {
		return "", fmt.Errorf("read auth's own service account token: %w", err)
	}

	body, err := json.Marshal(reviewRequest{
		APIVersion: "authentication.k8s.io/v1",
		Kind:       "TokenReview",
		Spec:       reviewSpec{Token: token, Audiences: []string{Audience}},
	})
	if err != nil {
		return "", fmt.Errorf("encode token review: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.apiURL+reviewPath, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build token review: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(own)))

	resp, err := r.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("token review: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, reviewBodyLimit))
	if err != nil {
		return "", fmt.Errorf("read token review: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token review answered %d", resp.StatusCode)
	}

	var review reviewResponse
	if err := json.Unmarshal(raw, &review); err != nil {
		return "", fmt.Errorf("decode token review: %w", err)
	}

	if !review.Status.Authenticated || !slices.Contains(review.Status.Audiences, Audience) {
		return "", ErrNotAuthenticated
	}

	return review.Status.User.Username, nil
}

type Reviewer struct {
	cluster   *TokenReviewer
	namespace string
	dev       bool
}

func NewReviewer(cluster *TokenReviewer, namespace string, dev bool) Reviewer {
	return Reviewer{cluster: cluster, namespace: namespace, dev: dev}
}

func ServiceAccount(namespace, app string) string {
	return "system:serviceaccount:" + namespace + ":" + app
}

func (r Reviewer) Review(ctx context.Context, token string) (string, error) {
	if app, ok := strings.CutPrefix(token, devPrefix); ok {
		if !r.dev {
			return "", ErrNotAuthenticated
		}

		return ServiceAccount(r.namespace, app), nil
	}

	if r.cluster == nil {
		return "", errors.New("app identity needs Kubernetes, or SSO_DEV_IDENTITIES=true in development")
	}

	return r.cluster.Review(ctx, token)
}

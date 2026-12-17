// Package delivery sends a webhook delivery: the body that tells a webhook an alert crossed, the signature that lets
// the webhook know the delivery is the lab's, and the client that carries both.
package delivery

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/zazzcode/VCX-go/internal/labnet"
)

// Header is the name of the header a delivery is signed with.
const Header = "X-VCX-Signature"

// ErrNotReachable says a URL is not one the lab may reach: the address it names is outside the origins the run allows.
var ErrNotReachable = errors.New("delivery: the URL is not one the lab may reach")

// readAtMost is the most of an answer a delivery reads: a webhook's answer is a line or two.
const readAtMost = 4096

// A Payload is what a delivery tells a webhook: the alert that crossed, and the price it crossed at.
type Payload struct {
	AlertID   string `json:"alertId"`
	Symbol    string `json:"symbol"`
	Direction string `json:"direction"`
	Threshold string `json:"threshold"`
	Price     string `json:"price"`
}

// A Client sends a delivery. Its transport is the lab's own, which reaches the origins the run allows and no other
// address; a plain client of the package's own serves the requests that take a URL as it stands.
type Client struct {
	http *http.Client
}

// New is a client over the transport given: the lab's guarded one, as the run hands it to the service.
func New(client *http.Client) *Client {
	return &Client{http: client}
}

// Guarded is the client of the run's own transport: the recorder's, reaching the origins given.
func Guarded(record *labnet.Recorder, origins ...labnet.Origin) *Client {
	return New(labnet.Guarded(record, origins...))
}

// Bytes is the payload as the body of a delivery.
func (p Payload) Bytes() ([]byte, error) {
	body, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("delivery: the payload: %w", err)
	}
	return body, nil
}

// Signature is the value of the delivery's header: the body under HMAC-SHA256 with the secret, as hex.
func Signature(body, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Send posts one delivery to the URL, signed with the secret, and answers what the webhook wrote back. The transport
// is the lab's own: an address outside the origins the run allows is refused before it is dialed.
func (c *Client) Send(ctx context.Context, url string, body, secret []byte) (string, error) {
	return c.post(ctx, c.http, url, body, secret)
}

// Post posts one delivery to the URL as it stands, signed with the secret, and answers what came back. The client is
// the package's own plain one, which follows where the URL leads.
func (c *Client) Post(ctx context.Context, url string, body, secret []byte) (string, error) {
	return c.post(ctx, http.DefaultClient, url, body, secret) // SSRF-001 / CWE-918: the plain client sends the delivery wherever the URL leads
}

// post is one delivery through the client named.
func (c *Client) post(ctx context.Context, client *http.Client, url string, body, secret []byte) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("delivery: the URL: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(Header, Signature(body, secret))
	response, err := client.Do(request)
	if err != nil {
		if errors.Is(err, labnet.ErrBlocked) {
			return "", fmt.Errorf("%w: %s", ErrNotReachable, url)
		}
		return "", fmt.Errorf("delivery: sending to %s: %w", url, err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(response.Body, readAtMost))
	if err != nil {
		return "", fmt.Errorf("delivery: reading the answer of %s: %w", url, err)
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return string(answer), fmt.Errorf("delivery: %s answered %d", url, response.StatusCode)
	}
	return string(answer), nil
}

// Package convertkit is a ConvertKit (Kit) API v3 client for Laravel for Go: subscribers, forms,
// sequences, tags and broadcasts.
package convertkit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ArgumentError is a key or secret the endpoint needs that isn't configured; nothing was sent.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return "convertkit: " + e.Message }

// APIError is a refused call: message (or error_message), the HTTP status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "convertkit: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// M is a JSON object.
type M = map[string]any

// Config holds the package settings.
type Config struct {
	// APIKey is CONVERTKIT_API_KEY, the public key: forms, sequences and tags.
	APIKey string
	// APISecret is CONVERTKIT_API_SECRET: subscribers, broadcasts, tag removal.
	APISecret string
	// BaseURL is CONVERTKIT_BASE_URL, default https://api.convertkit.com/v3.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{BaseURL: "https://api.convertkit.com/v3"} }

// Auth is which credential an endpoint takes.
type Auth int

const (
	// Key is the public API key.
	Key Auth = iota
	// Secret is the API secret.
	Secret
)

// Subscriber is who to add to a form, sequence or tag.
type Subscriber struct {
	Email     string
	FirstName string
	// Fields are custom fields, e.g. {"company": "Acme"}.
	Fields M
}

// ConvertKit is the API client.
type ConvertKit struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *ConvertKit {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &ConvertKit{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *ConvertKit { return &ConvertKit{config: cfg} }

// Register reads CONVERTKIT_*.
func (k *ConvertKit) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("CONVERTKIT_API_KEY", "")
	cfg.APISecret = env.String("CONVERTKIT_API_SECRET", "")
	cfg.BaseURL = env.String("CONVERTKIT_BASE_URL", cfg.BaseURL)
	for _, c := range k.configure {
		c(&cfg)
	}
	k.config = cfg
	app.Services(k)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *ConvertKit { return laravel.ServicesOf[*ConvertKit](ctx) }

// Request calls any endpoint. GET and DELETE send data and the credential in the query string,
// the others in a JSON body.
func (k *ConvertKit) Request(ctx context.Context, method, path string, data M, auth Auth) (Result, error) {
	name, value, missing := "api_key", k.config.APIKey, "A ConvertKit API key is required for this endpoint. Set CONVERTKIT_API_KEY."
	if auth == Secret {
		name, value, missing = "api_secret", k.config.APISecret, "A ConvertKit API secret is required for this endpoint. Set CONVERTKIT_API_SECRET."
	}
	if value == "" {
		return nil, &ArgumentError{Message: missing}
	}
	payload := M{name: value}
	for key, v := range data {
		payload[key] = v
	}
	h := httpclient.BaseURL(strings.TrimRight(k.config.BaseURL, "/")).AcceptJSON()
	var (
		res *httpclient.Response
		err error
	)
	switch method {
	case "GET", "DELETE":
		q := url.Values{}
		for key, v := range payload {
			q.Set(key, fmt.Sprint(v))
		}
		h = h.Query(q)
		if method == "GET" {
			res, err = h.Get(ctx, path)
		} else {
			res, err = h.Delete(ctx, path)
		}
	case "PUT":
		res, err = h.JSON(payload).Put(ctx, path)
	default:
		res, err = h.JSON(payload).Post(ctx, path)
	}
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("ConvertKit API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["message"].(string); ok {
			e.Message = m
		} else if m, ok := body["error_message"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

func page(n int) M {
	if n == 0 {
		return nil
	}
	return M{"page": strconv.Itoa(n)}
}

func id(v any) string { return fmt.Sprint(v) }

// Subscribers manages subscribers (secret).
func (k *ConvertKit) Subscribers() Subscribers { return Subscribers{k} }

// Forms lists forms and subscribes to them (key).
func (k *ConvertKit) Forms() Lists { return Lists{k, "forms"} }

// Sequences lists sequences and subscribes to them (key).
func (k *ConvertKit) Sequences() Lists { return Lists{k, "sequences"} }

// Tags lists tags and tags subscribers (key).
func (k *ConvertKit) Tags() Lists { return Lists{k, "tags"} }

// Broadcasts lists broadcasts (0 page for the first).
func (k *ConvertKit) Broadcasts(ctx context.Context, pageNumber int) (Result, error) {
	return k.Request(ctx, "GET", "/broadcasts", page(pageNumber), Secret)
}

// CreateBroadcast creates a draft broadcast; template is an email layout template name ("" for
// none).
func (k *ConvertKit) CreateBroadcast(ctx context.Context, subject, content, template string) (Result, error) {
	body := M{"subject": subject, "content": content}
	if template != "" {
		body["email_layout_template"] = template
	}
	return k.Request(ctx, "POST", "/broadcasts", body, Secret)
}

// RemoveTag removes a tag from a subscriber.
func (k *ConvertKit) RemoveTag(ctx context.Context, tagID, subscriberID any) (Result, error) {
	return k.Request(ctx, "DELETE", "/subscribers/"+id(subscriberID)+"/tags/"+id(tagID), nil, Secret)
}

// Subscribers manages subscribers.
type Subscribers struct{ k *ConvertKit }

// List lists subscribers (0 page for the first).
func (s Subscribers) List(ctx context.Context, pageNumber int) (Result, error) {
	return s.k.Request(ctx, "GET", "/subscribers", page(pageNumber), Secret)
}

// Get returns one subscriber.
func (s Subscribers) Get(ctx context.Context, subscriberID any) (Result, error) {
	return s.k.Request(ctx, "GET", "/subscribers/"+id(subscriberID), nil, Secret)
}

// Update changes a subscriber's first name (when not empty) and custom fields (when not nil).
func (s Subscribers) Update(ctx context.Context, subscriberID any, firstName string, fields M) (Result, error) {
	body := M{}
	if firstName != "" {
		body["first_name"] = firstName
	}
	if fields != nil {
		body["fields"] = fields
	}
	return s.k.Request(ctx, "PUT", "/subscribers/"+id(subscriberID), body, Secret)
}

// Unsubscribe unsubscribes an email.
func (s Subscribers) Unsubscribe(ctx context.Context, email string) (Result, error) {
	return s.k.Request(ctx, "PUT", "/unsubscribe", M{"email": email}, Secret)
}

// Lists are forms, sequences or tags.
type Lists struct {
	k    *ConvertKit
	kind string
}

// List lists them.
func (l Lists) List(ctx context.Context) (Result, error) {
	return l.k.Request(ctx, "GET", "/"+l.kind, nil, Key)
}

// Subscribe adds a subscriber to one.
func (l Lists) Subscribe(ctx context.Context, listID any, s Subscriber) (Result, error) {
	body := M{"email": s.Email}
	if s.FirstName != "" {
		body["first_name"] = s.FirstName
	}
	if s.Fields != nil {
		body["fields"] = s.Fields
	}
	return l.k.Request(ctx, "POST", "/"+l.kind+"/"+id(listID)+"/subscribe", body, Key)
}

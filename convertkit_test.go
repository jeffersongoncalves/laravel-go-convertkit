package convertkit_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-convertkit"
)

func newApp(t *testing.T, secret string) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{convertkit.New()}}, laraveltest.Env(map[string]string{
		"CONVERTKIT_API_KEY":    "pub",
		"CONVERTKIT_API_SECRET": secret,
	}))
	return client, httpclienttest.New(client)
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestUsesKeyOrSecret(t *testing.T) {
	client, fake := newApp(t, "sec")
	fake.Respond("*", httpclienttest.JSON(map[string]any{"subscription": map[string]any{"id": 1}}))
	ctx := client.Context()
	k := convertkit.From(ctx)
	if _, err := k.Tags().Subscribe(ctx, 7, convertkit.Subscriber{Email: "ann@acme.com", FirstName: "Ann"}); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Subscribers().List(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RemoveTag(ctx, 7, 42); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.convertkit.com/v3/tags/7/subscribe" || !sameJSON(sent[0].Body, `{"email":"ann@acme.com","first_name":"Ann","api_key":"pub"}`) {
		t.Errorf("subscribe = %s %s", sent[0].URL, sent[0].Body)
	}
	if sent[1].URL != "https://api.convertkit.com/v3/subscribers?api_secret=sec&page=2" {
		t.Errorf("list = %s", sent[1].URL)
	}
	if sent[2].Method != "DELETE" || sent[2].URL != "https://api.convertkit.com/v3/subscribers/42/tags/7?api_secret=sec" {
		t.Errorf("remove = %s %s", sent[2].Method, sent[2].URL)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t, "")
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": "Authorization Failed", "message": "API Key not valid"}).WithStatus(401))
	ctx := client.Context()
	k := convertkit.From(ctx)
	var arg *convertkit.ArgumentError
	if _, err := k.Subscribers().List(ctx, 0); !errors.As(err, &arg) {
		t.Errorf("no secret = %v", err)
	}
	var apiErr *convertkit.APIError
	if _, err := k.Forms().List(ctx); !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Message != "API Key not valid" {
		t.Errorf("forms = %v", err)
	}
	if len(fake.Sent()) != 1 {
		t.Errorf("sent %d requests, want 1", len(fake.Sent()))
	}
}

![Laravel Go ConvertKit](banners/laravel-go-convertkit.png)

# Laravel Go ConvertKit

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-convertkit?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-convertkit/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-convertkit/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-convertkit/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-convertkit?style=flat-square)](LICENSE.md)

ConvertKit (Kit) API v3 client for [Laravel for Go](https://go.laravel.com): subscribers, forms, sequences, tags and broadcasts.

Go port of [jeffersongoncalves/laravel-convertkit](https://github.com/jeffersongoncalves/laravel-convertkit). A refused call is a `*convertkit.APIError` (the body's `message` or `error_message`, the status and the whole body); calling an endpoint whose key or secret isn't configured is a `*convertkit.ArgumentError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-convertkit
```

```go
import "github.com/jeffersongoncalves/laravel-go-convertkit"

laravel.Options{
	Packages: []laravel.Package{convertkit.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `CONVERTKIT_API_KEY` | | Public key: forms, sequences and tags |
| `CONVERTKIT_API_SECRET` | | Secret: subscribers, broadcasts, tag removal |
| `CONVERTKIT_BASE_URL` | `https://api.convertkit.com/v3` | API base URL |

## Usage

```go
k := convertkit.From(r)

ann := convertkit.Subscriber{Email: "ann@acme.com", FirstName: "Ann", Fields: convertkit.M{"company": "Acme"}}
k.Forms().Subscribe(r, 12, ann)
k.Sequences().Subscribe(r, 3, ann)
k.Tags().Subscribe(r, 7, ann)
k.Tags().List(r)

k.Subscribers().List(r, 2)
k.Subscribers().Update(r, 42, "Annie", nil)
k.Subscribers().Unsubscribe(r, "ann@acme.com")
k.RemoveTag(r, 7, 42)

k.CreateBroadcast(r, "December news", "<p>...</p>", "")
k.Broadcasts(r, 0)

// Anything else
result, err := k.Request(r, "GET", "/custom_fields", nil, convertkit.Key)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).

package config

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/lesomnus/oras-get/addr"
	"github.com/lesomnus/oras-get/og/upstream"
	"github.com/lesomnus/otx"
	"github.com/lesomnus/otx/otxhttp"
	"github.com/lesomnus/z"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
)

type RegistryConfig struct {
	Addr     addr.Http
	Redirect bool
	// TLS Verify?
	// Prefix?
	// Auth?
	// Forwarded Headers?
}

func (u *RegistryConfig) Evaluate() error {
	return errors.Join(
		z.CatErr(".addr", u.Addr.Evaluate()),
	)
}

func (u *RegistryConfig) Build(ctx context.Context) (upstream.Upstream, error) {
	domain := u.Addr.HostPort()
	reg, err := remote.NewRegistry(domain)
	if err != nil {
		return upstream.Upstream{}, z.Err(err, "create repository client")
	}

	scheme := u.Addr.Scheme()
	switch scheme {
	case "":
		scheme = "https"
	case "http":
		reg.PlainHTTP = true
	case "https":
		reg.PlainHTTP = false
	case "unix":
		if u.Redirect {
			return upstream.Upstream{}, errors.New("redirect not supported for unix socket")
		}
	default:
		return upstream.Upstream{}, fmt.Errorf("unsupported scheme: %q", scheme)
	}

	// TODO: from options
	// The auth client answers the token challenge that registries such as
	// ghcr.io issue even for public repositories.
	reg.Client = &auth.Client{
		Client: &http.Client{
			Transport: otxhttp.NewTransport(otx.From(ctx), http.DefaultTransport),
		},
		Cache: auth.NewCache(),
	}

	return upstream.Upstream{
		Scheme:   scheme,
		Domain:   domain,
		Registry: reg,
		Redirect: u.Redirect,
	}, nil
}

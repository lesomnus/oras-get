package config

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lesomnus/oras-get/addr"
	"github.com/opencontainers/go-digest"
	oci "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/require"
)

func TestRegistryBuild(t *testing.T) {
	t.Run("answers bearer challenge with anonymous token", func(t *testing.T) {
		const token = "anonymous-token"
		manifest := []byte(`{"schemaVersion":2}`)

		// Registry that requires a token even for an anonymous pull, as
		// ghcr.io and Docker Hub do for public repositories.
		var s *httptest.Server
		s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/token":
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"token":%q}`, token)

			case "/v2/foo/manifests/bar":
				if r.Header.Get("Authorization") != "Bearer "+token {
					w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="%s/token",service="test",scope="repository:foo:pull"`, s.URL))
					w.WriteHeader(http.StatusUnauthorized)
					return
				}

				w.Header().Set("Content-Type", oci.MediaTypeImageManifest)
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(manifest)))
				w.Header().Set("Docker-Content-Digest", digest.FromBytes(manifest).String())
				w.Write(manifest)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer s.Close()

		x := require.New(t)
		c := RegistryConfig{Addr: addr.Http(s.URL)}
		x.NoError(c.Evaluate())

		u, err := c.Build(t.Context())
		x.NoError(err)

		repo, err := u.Registry.Repository(t.Context(), "foo")
		x.NoError(err)

		_, rc, err := repo.Manifests().FetchReference(t.Context(), "bar")
		x.NoError(err)
		defer rc.Close()

		data, err := io.ReadAll(rc)
		x.NoError(err)
		x.Equal(manifest, data)
	})
}

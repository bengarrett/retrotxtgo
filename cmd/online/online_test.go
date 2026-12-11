package online_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bengarrett/retrotxtgo/cmd/online"
	"github.com/nalgeon/be"
)

func TestErrors(t *testing.T) {
	t.Parallel()

	be.Equal(t, online.ErrJSON.Error(), "the response body syntax is not json")
	be.Equal(t, online.ErrMash.Error(), "cannot unmarshal the json response body")
	be.Equal(t, online.ErrNoResp.Error(), "the response is nil and unusable")
}

func TestReleaseAPI(t *testing.T) {
	t.Parallel()
	be.Equal(t, online.ReleaseAPI, "https://api.github.com/repos/bengarrett/retrotxtgo/releases/latest")
}

func TestPing(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/fail":
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ok, err := online.Ping(t.Context(), srv.URL+"/ok")
	be.Err(t, err, nil)
	be.Equal(t, ok, true)

	ok, err = online.Ping(t.Context(), srv.URL+"/fail")
	be.Err(t, err, nil)
	be.Equal(t, ok, false)

	// Unreachable server
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	ok, err = online.Ping(t.Context(), closed.URL)
	be.Equal(t, ok, false)
	be.True(t, err != nil)
}

func TestGet(t *testing.T) {
	t.Parallel()

	const wantETag = `W/"abc123"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == wantETag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", wantETag)
		_, _ = w.Write([]byte(`{"tag_name":"v1.2.3"}`))
	}))
	defer srv.Close()

	resp, body, err := online.Get(t.Context(), srv.URL, "")
	be.Err(t, err, nil)
	be.True(t, resp != nil)
	_ = resp.Body.Close()
	be.Equal(t, resp.StatusCode, http.StatusOK)
	be.Equal(t, string(body), `{"tag_name":"v1.2.3"}`)

	resp, _, err = online.Get(t.Context(), srv.URL, wantETag)
	be.Err(t, err, nil)
	be.True(t, resp != nil)
	_ = resp.Body.Close()
	be.Equal(t, resp.StatusCode, http.StatusNotModified)
}

func TestEndpoint(t *testing.T) {
	t.Parallel()

	const wantETag = `W/"abc123"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			if r.Header.Get("If-None-Match") == wantETag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", wantETag)
			_, _ = w.Write([]byte(`{"tag_name":"v1.2.3"}`))
		case "/badjson":
			_, _ = w.Write([]byte(`not json`))
		}
	}))
	defer srv.Close()

	// 200 OK with JSON and ETag
	matched, api, err := online.Endpoint(t.Context(), srv.URL+"/ok", "")
	be.Err(t, err, nil)
	be.Equal(t, matched, false)
	be.Equal(t, api["tag_name"], "v1.2.3")
	be.Equal(t, api["etag"], wantETag)

	// 304 Not Modified when ETag matches
	matched, api, err = online.Endpoint(t.Context(), srv.URL+"/ok", wantETag)
	be.Err(t, err, nil)
	be.Equal(t, matched, true)
	be.Equal(t, len(api), 0)

	// Invalid JSON response
	matched, _, err = online.Endpoint(t.Context(), srv.URL+"/badjson", "")
	be.Equal(t, matched, false)
	be.True(t, errors.Is(err, online.ErrJSON))
}

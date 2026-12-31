package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
)

func TestForbiddenCarriesServerMessage(t *testing.T) {
	const body = `{"error":"activate first","code":"LICENSE_LIMIT"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	res, err := NewDefaultClient().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(res.Body)
	if res.Status != "activate first" || string(got) != body {
		t.Fatalf("status %q body %q", res.Status, got)
	}
}

func TestRefusedCallSaysWhy(t *testing.T) {
	for _, c := range []struct {
		status     int
		body, want string
	}{
		{http.StatusBadRequest, `{"error":"Removing samples is not supported"}`, "400 Bad Request: Removing samples is not supported"},
		{http.StatusInternalServerError, `{"error":"Internal Server Error"}`, "500 Internal Server Error"},
		{http.StatusBadGateway, `<html>Bad Gateway</html>`, "502 Bad Gateway"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		defer srv.Close()
		cfg := tensorleapapi.NewConfiguration()
		cfg.HTTPClient = NewDefaultClient()
		cfg.Servers = tensorleapapi.ServerConfigurations{{URL: srv.URL}}
		params := tensorleapapi.NewUpdateEvaluateArtifactParams("v", "p", nil)
		_, res, err := tensorleapapi.NewAPIClient(cfg).DefaultAPI.UpdateEvaluateArtifact(t.Context()).UpdateEvaluateArtifactParams(*params).Execute()
		if err = CheckRes(res, err); err == nil || err.Error() != c.want {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
}

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v2/clerktest"
	"github.com/marsolab/servekit/authkit/oauthkit/clerk"
)

type clerkTransport func(*http.Request) (*http.Response, error)

func (f clerkTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSessionProfile(t *testing.T) {
	const origin = "https://app.example"
	token, key := clerktest.GenerateJWT(t, map[string]any{
		"iss": "https://clerk.example", "sub": "user_1", "sid": "sess_1", "azp": origin, "exp": time.Now().Add(time.Minute).Unix(),
	}, "test")
	keys := clerktest.ConvertToJWKS(t, key, "test")

	client, err := clerk.NewClient(clerk.Config{
		SecretKey: "sk_test_local", AuthorizedParties: []string{origin},
		HTTPClient: &http.Client{Transport: clerkTransport(func(r *http.Request) (*http.Response, error) {
			mock := clerktest.RoundTripper{T: t, Method: http.MethodGet}

			switch r.URL.Path {
			case "/v1/jwks":
				mock.Out = keys
			case "/v1/users/user_1":
				mock.Out = []byte(`{"id":"user_1","primary_email_address_id":"primary","email_addresses":[
                    {"id":"secondary","email_address":"other@example.org"},
                    {"id":"primary","email_address":"user@example.org"}]}`)
			default:
				t.Fatalf("unexpected Clerk request %s", r.URL.Path)
			}

			return mock.RoundTrip(r)
		})},
	})
	if err != nil {
		t.Fatal(err)
	}

	handler := authRoutes(client)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me", http.NoBody)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous request returned %d", w.Code)
	}

	req.Header.Set("Authorization", "Bearer "+token)

	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK || w.Body.String() != "{\"id\":\"user_1\",\"email\":\"user@example.org\",\"firstName\":\"\",\"lastName\":\"\"}\n" {
		t.Fatalf("unexpected profile response %d %s", w.Code, w.Body)
	}
}

package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/marsolab/servekit/authkit/oauthkit/clerk"
	"github.com/marsolab/servekit/httpkit"
)

func authRoutes(client *clerk.Client) http.Handler {
	router := chi.NewRouter()
	router.Use(client.AuthMiddleware())
	router.Get("/me", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")

		user, err := client.Users.Get(r.Context(), client.Subject(r.Context()))
		if err != nil {
			httpkit.Status(w, r, http.StatusBadGateway)
			return
		}

		profile := struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
		}{ID: user.ID}

		if user.FirstName != nil {
			profile.FirstName = *user.FirstName
		}

		if user.LastName != nil {
			profile.LastName = *user.LastName
		}

		for _, address := range user.EmailAddresses {
			if address != nil && user.PrimaryEmailAddressID != nil && address.ID == *user.PrimaryEmailAddressID {
				profile.Email = address.EmailAddress
				break
			}
		}

		httpkit.JSON(w, r, profile)
	})

	return router
}

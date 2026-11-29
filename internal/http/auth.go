package httpapi

import (
	"net/http"
)

type loginResponse struct {
	Token string  `json:"token"`
	User  userDTO `json:"user"`
}

func (h *Handler) login(r *http.Request) (any, error) {
	in, err := decode[struct {
		IDToken string `json:"idToken"`
	}](r)
	if err != nil {
		return nil, err
	}
	token, user, err := h.auth.Login(r.Context(), in.IDToken)
	return loginResponse{token, toUser(user)}, err
}

func (h *Handler) devLogin(r *http.Request) (any, error) {
	in, err := decode[struct {
		Name string `json:"name"`
	}](r)
	if err != nil {
		return nil, err
	}
	token, user, err := h.auth.DevLogin(r.Context(), in.Name)
	return loginResponse{token, toUser(user)}, err
}

func (h *Handler) logout(r *http.Request) error {
	return h.auth.Logout(r.Context(), bearer(r))
}

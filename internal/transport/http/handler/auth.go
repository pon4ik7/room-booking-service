package handler

import (
	"net/http"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

type AuthHandler struct {
	tokens *auth.TokenManager
}

func NewAuthHandler(tokens *auth.TokenManager) *AuthHandler {
	return &AuthHandler{tokens: tokens}
}

func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.DummyLoginRequest
	if err := respond.DecodeJSON(r, &req); err != nil {
		respond.Error(w, err)
		return
	}

	if err := dto.ValidateRole(req.Role); err != nil {
		respond.Error(w, err)
		return
	}

	userID, err := auth.FixedUserIDByRole(req.Role)
	if err != nil {
		respond.Error(w, apierror.InvalidRequest("role must be one of: admin, user"))
		return
	}

	token, err := h.tokens.Generate(userID, req.Role)
	if err != nil {
		respond.Error(w, apierror.Internal("failed to generate token"))
		return
	}

	respond.JSON(w, http.StatusOK, dto.Token{Token: token})
}

package handler

import (
	"errors"
	"net/http"
	"time"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
	"test-backend-1-pon4ik7/internal/user"
)

type AuthHandler struct {
	tokens *auth.TokenManager
	users  *user.Service
}

func NewAuthHandler(tokens *auth.TokenManager, users ...*user.Service) *AuthHandler {
	var usersService *user.Service
	if len(users) > 0 {
		usersService = users[0]
	}

	return &AuthHandler{
		tokens: tokens,
		users:  usersService,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		respond.Error(w, apierror.Internal("register service is not configured"))
		return
	}

	var req dto.RegisterRequest
	if err := respond.DecodeJSON(r, &req); err != nil {
		respond.Error(w, err)
		return
	}

	if err := dto.ValidateEmail(req.Email); err != nil {
		respond.Error(w, err)
		return
	}
	if err := dto.ValidatePassword(req.Password); err != nil {
		respond.Error(w, err)
		return
	}
	if err := dto.ValidateRole(req.Role); err != nil {
		respond.Error(w, err)
		return
	}

	created, err := h.users.Register(r.Context(), user.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		switch {
		case errors.Is(err, user.ErrEmailAlreadyUsed):
			respond.Error(w, apierror.InvalidRequest("email is already used"))
		default:
			respond.Error(w, apierror.Internal("failed to register user"))
		}
		return
	}

	createdAt := created.CreatedAt.UTC().Format(time.RFC3339)
	respond.JSON(w, http.StatusCreated, dto.RegisterResponse{
		User: dto.User{
			ID:        created.ID,
			Email:     created.Email,
			Role:      created.Role,
			CreatedAt: &createdAt,
		},
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if h.users == nil {
		respond.Error(w, apierror.Internal("login service is not configured"))
		return
	}

	var req dto.LoginRequest
	if err := respond.DecodeJSON(r, &req); err != nil {
		respond.Error(w, err)
		return
	}

	if err := dto.ValidateEmail(req.Email); err != nil {
		respond.Error(w, err)
		return
	}
	if err := dto.ValidatePassword(req.Password); err != nil {
		respond.Error(w, err)
		return
	}

	found, err := h.users.Login(r.Context(), user.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, user.ErrInvalidCredentials):
			respond.Error(w, apierror.Unauthorized("invalid email or password"))
		default:
			respond.Error(w, apierror.Internal("failed to login user"))
		}
		return
	}

	token, err := h.tokens.Generate(found.ID, found.Role)
	if err != nil {
		respond.Error(w, apierror.Internal("failed to generate token"))
		return
	}

	respond.JSON(w, http.StatusOK, dto.Token{Token: token})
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

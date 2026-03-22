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

// Register godoc
// @Summary Register user
// @Description Registers a user by email/password and role (bonus endpoint).
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration payload"
// @Success 201 {object} dto.RegisterResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /register [post]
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

// Login godoc
// @Summary Login user
// @Description Authenticates user by email/password and returns JWT (bonus endpoint).
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login payload"
// @Success 200 {object} dto.Token
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /login [post]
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

// DummyLogin godoc
// @Summary Get dummy JWT by role
// @Description Returns a test JWT for role admin or user with fixed user IDs.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.DummyLoginRequest true "Role payload"
// @Success 200 {object} dto.Token
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /dummyLogin [post]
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

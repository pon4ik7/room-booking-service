package user

import (
	"context"
	"errors"
	"testing"
)

type repoStub struct {
	createFn     func(ctx context.Context, input CreateInput) (User, error)
	getByEmailFn func(ctx context.Context, email string) (User, error)
}

func (r *repoStub) Create(ctx context.Context, input CreateInput) (User, error) {
	return r.createFn(ctx, input)
}

func (r *repoStub) GetByEmail(ctx context.Context, email string) (User, error) {
	return r.getByEmailFn(ctx, email)
}

func TestServiceRegisterSuccess(t *testing.T) {
	repo := &repoStub{
		createFn: func(_ context.Context, input CreateInput) (User, error) {
			if input.Email != "test@example.com" {
				t.Fatalf("unexpected normalized email: %s", input.Email)
			}
			if input.Role != "user" {
				t.Fatalf("unexpected role: %s", input.Role)
			}
			if input.PasswordHash == "" {
				t.Fatal("expected password hash to be set")
			}
			if input.PasswordHash == "plain-password" {
				t.Fatal("password must be hashed")
			}

			return User{
				ID:           "u-1",
				Email:        input.Email,
				Role:         input.Role,
				PasswordHash: input.PasswordHash,
			}, nil
		},
		getByEmailFn: func(_ context.Context, _ string) (User, error) {
			return User{}, errors.New("unused in this test")
		},
	}

	service := NewService(repo)
	created, err := service.Register(context.Background(), RegisterInput{
		Email:    "  Test@Example.com ",
		Password: "plain-password",
		Role:     "user",
	})
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	if created.Email != "test@example.com" {
		t.Fatalf("unexpected email: %s", created.Email)
	}
}

func TestServiceRegisterRepositoryError(t *testing.T) {
	expectedErr := errors.New("db failed")
	repo := &repoStub{
		createFn: func(_ context.Context, _ CreateInput) (User, error) {
			return User{}, expectedErr
		},
		getByEmailFn: func(_ context.Context, _ string) (User, error) {
			return User{}, errors.New("unused in this test")
		},
	}

	service := NewService(repo)
	_, err := service.Register(context.Background(), RegisterInput{
		Email:    "test@example.com",
		Password: "plain-password",
		Role:     "user",
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got: %v", err)
	}
}

func TestServiceLoginSuccess(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &repoStub{
		createFn: func(_ context.Context, _ CreateInput) (User, error) {
			return User{}, errors.New("unused in this test")
		},
		getByEmailFn: func(_ context.Context, email string) (User, error) {
			if email != "user@example.com" {
				t.Fatalf("unexpected normalized email: %s", email)
			}
			return User{
				ID:           "u-1",
				Email:        email,
				Role:         "user",
				PasswordHash: hash,
			}, nil
		},
	}

	service := NewService(repo)
	loggedIn, err := service.Login(context.Background(), LoginInput{
		Email:    " User@Example.com ",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("login user: %v", err)
	}
	if loggedIn.Email != "user@example.com" {
		t.Fatalf("unexpected email: %s", loggedIn.Email)
	}
}

func TestServiceLoginWrongPassword(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &repoStub{
		createFn: func(_ context.Context, _ CreateInput) (User, error) {
			return User{}, errors.New("unused in this test")
		},
		getByEmailFn: func(_ context.Context, _ string) (User, error) {
			return User{
				ID:           "u-1",
				Email:        "user@example.com",
				Role:         "user",
				PasswordHash: hash,
			}, nil
		},
	}

	service := NewService(repo)
	_, err = service.Login(context.Background(), LoginInput{
		Email:    "user@example.com",
		Password: "wrong",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got: %v", err)
	}
}

func TestServiceLoginUserNotFound(t *testing.T) {
	repo := &repoStub{
		createFn: func(_ context.Context, _ CreateInput) (User, error) {
			return User{}, errors.New("unused in this test")
		},
		getByEmailFn: func(_ context.Context, _ string) (User, error) {
			return User{}, ErrUserNotFound
		},
	}

	service := NewService(repo)
	_, err := service.Login(context.Background(), LoginInput{
		Email:    "missing@example.com",
		Password: "secret",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got: %v", err)
	}
}

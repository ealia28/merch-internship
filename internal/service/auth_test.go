package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"github.com/ealia28/avito-merch2025internship/internal/domain"
	"github.com/ealia28/avito-merch2025internship/internal/service"
	"github.com/ealia28/avito-merch2025internship/internal/service/mocks"
)

const (
	username = "bob"
	password = "secret"
	token    = "test-token"
)

var errDB = errors.New("db error")

// hashMatches проверяет, что в Create передали bcrypt-хеш пароля, а не сам пароль.
var hashMatches = mock.MatchedBy(func(hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
})

func TestAuthService_Auth_PasswordTooLong(t *testing.T) {
	users := mocks.NewMockUserRepository(t)
	tokens := mocks.NewMockTokenGenerator(t)
	users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, domain.ErrUserNotFound).Once()
	svc := service.NewAuthService(users, tokens, bcrypt.MinCost)

	_, err := svc.Auth(context.Background(), username, strings.Repeat("a", 73))

	if !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Fatalf("Auth() error = %v, want %v", err, bcrypt.ErrPasswordTooLong)
	}
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return string(hash)
}

func TestAuthService_Auth(t *testing.T) {
	existing := &domain.User{ID: 1, Username: username, PasswordHash: mustHash(t, password), Balance: 1000}
	otherPwd := &domain.User{ID: 1, Username: username, PasswordHash: mustHash(t, "other-password"), Balance: 1000}
	tests := []struct {
		name      string
		setup     func(users *mocks.MockUserRepository, tokens *mocks.MockTokenGenerator)
		wantToken string
		wantErr   error
	}{
		{
			name: "new user is registered",
			setup: func(users *mocks.MockUserRepository, tokens *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, domain.ErrUserNotFound).Once()
				users.EXPECT().Create(mock.Anything, username, hashMatches).Return(domain.User{ID: 1, Username: username, Balance: 1000}, nil).Once()
				tokens.EXPECT().Generate(int64(1)).Return(token, nil).Once()
			},
			wantToken: token,
		},
		{
			name: "existing user with correct password",
			setup: func(users *mocks.MockUserRepository, tokens *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(existing, nil).Once()
				tokens.EXPECT().Generate(int64(1)).Return(token, nil).Once()
			},
			wantToken: token,
		},
		{
			name: "existing user with wrong password",
			setup: func(users *mocks.MockUserRepository, _ *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(otherPwd, nil).Once()
			},
			wantErr: service.ErrInvalidCredentials,
		},
		{
			name: "get user fails",
			setup: func(users *mocks.MockUserRepository, _ *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, errDB).Once()
			},
			wantErr: errDB,
		},
		{
			name: "create fails",
			setup: func(users *mocks.MockUserRepository, _ *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, domain.ErrUserNotFound).Once()
				users.EXPECT().Create(mock.Anything, username, hashMatches).Return(domain.User{}, errDB).Once()
			},
			wantErr: errDB,
		},
		{
			name: "registration race",
			setup: func(users *mocks.MockUserRepository, tokens *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, domain.ErrUserNotFound).Once()
				users.EXPECT().Create(mock.Anything, username, hashMatches).Return(domain.User{}, domain.ErrUserExists).Once()
				users.EXPECT().GetByUsername(mock.Anything, username).Return(existing, nil).Once()
				tokens.EXPECT().Generate(int64(1)).Return(token, nil).Once()
			},
			wantToken: token,
		},
		{
			name: "registration race with wrong password",
			setup: func(users *mocks.MockUserRepository, _ *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, domain.ErrUserNotFound).Once()
				users.EXPECT().Create(mock.Anything, username, hashMatches).Return(domain.User{}, domain.ErrUserExists).Once()
				users.EXPECT().GetByUsername(mock.Anything, username).Return(otherPwd, nil).Once()
			},
			wantErr: service.ErrInvalidCredentials,
		},
		{
			name: "get user fails after registration race",
			setup: func(users *mocks.MockUserRepository, _ *mocks.MockTokenGenerator) {
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, domain.ErrUserNotFound).Once()
				users.EXPECT().Create(mock.Anything, username, hashMatches).Return(domain.User{}, domain.ErrUserExists).Once()
				users.EXPECT().GetByUsername(mock.Anything, username).Return(nil, errDB).Once()
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := mocks.NewMockUserRepository(t)
			tokens := mocks.NewMockTokenGenerator(t)
			tt.setup(users, tokens)
			svc := service.NewAuthService(users, tokens, bcrypt.MinCost)

			got, err := svc.Auth(context.Background(), username, password)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Auth() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.wantToken {
				t.Errorf("Auth() token = %q, want %q", got, tt.wantToken)
			}
		})
	}
}

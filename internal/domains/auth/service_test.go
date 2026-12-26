//go:build integration

package auth_test

import (
	"context"
	"database/sql"
	"go-web-template/config"
	"go-web-template/internal/apperr"
	"go-web-template/internal/database"
	"go-web-template/internal/domains/auth"
	"go-web-template/internal/store/seeders"
	"go-web-template/tests/integration"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

type AuthServiceTestSuite struct {
	integration.ServiceIntegrationSuite
}

func TestIntegrationAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}

func (s *AuthServiceTestSuite) tokenFrom(link string) string {
	u, err := url.Parse(link)
	s.Require().NoError(err)
	token := u.Query().Get("token")
	s.Require().NotEmpty(token, "expected a token in link %q", link)
	return token
}

func (s *AuthServiceTestSuite) TestRegister_UnconfirmedUserCannotLogin() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	err := svc.Register(ctx, "Jane", "jane@example.com", "supersecret")
	s.Require().NoError(err)

	link, err := url.Parse(s.TC.Mailer.ConfirmationLink)
	s.Require().NoError(err)
	s.Equal("localhost:5173", link.Host)

	// Unconfirmed account: login is blocked.
	_, err = svc.ValidateCredentials(ctx, "jane@example.com", "supersecret")
	s.ErrorIs(err, auth.ErrEmailNotConfirmed)
}

func (s *AuthServiceTestSuite) TestRegister_SignupOff() {
	svc := auth.NewAuthService(s.TC.Queries, nil, s.TC.Mailer, &config.Config{})
	ctx := context.Background()

	s.False(svc.SignupAllowed())
	err := svc.Register(ctx, "Jane", "jane@example.com", "supersecret")

	var appErr *apperr.Error
	s.Require().ErrorAs(err, &appErr)
	s.Equal(apperr.KindForbidden, appErr.Kind)
	s.Empty(s.TC.Mailer.ConfirmationLink)

	var users int
	s.Require().NoError(s.TC.DB.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&users))
	s.Zero(users)
}

func (s *AuthServiceTestSuite) TestConfirmEmail_UnlocksLogin() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))

	token := s.tokenFrom(s.TC.Mailer.ConfirmationLink)
	s.Require().NoError(svc.ConfirmEmail(ctx, token))

	u, err := svc.ValidateCredentials(ctx, "jane@example.com", "supersecret")
	s.Require().NoError(err)
	s.Equal("jane@example.com", u.Email)
}

func (s *AuthServiceTestSuite) TestConfirmEmail_TokenIsSingleUse() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))
	token := s.tokenFrom(s.TC.Mailer.ConfirmationLink)

	s.Require().NoError(svc.ConfirmEmail(ctx, token))
	s.Error(svc.ConfirmEmail(ctx, token))
}

func (s *AuthServiceTestSuite) TestResendConfirmation() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))
	s.TC.Mailer.ConfirmationLink = "" // clear the register email

	// Unconfirmed user: a fresh link is issued.
	s.Require().NoError(svc.ResendConfirmation(ctx, "jane@example.com"))
	s.Require().NotEmpty(s.TC.Mailer.ConfirmationLink)
	confirmToken := s.tokenFrom(s.TC.Mailer.ConfirmationLink)

	// Unknown email: swallowed, no link.
	s.TC.Mailer.ConfirmationLink = ""
	s.Require().NoError(svc.ResendConfirmation(ctx, "nobody@example.com"))
	s.Empty(s.TC.Mailer.ConfirmationLink)

	// Once confirmed, resend is swallowed (no new link).
	s.Require().NoError(svc.ConfirmEmail(ctx, confirmToken))
	s.TC.Mailer.ConfirmationLink = ""
	s.Require().NoError(svc.ResendConfirmation(ctx, "jane@example.com"))
	s.Empty(s.TC.Mailer.ConfirmationLink)
}

func (s *AuthServiceTestSuite) TestRequestPasswordReset_UnknownEmailSwallowed() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.RequestPasswordReset(ctx, "nobody@example.com"))
	s.Empty(s.TC.Mailer.ResetLink)
}

func (s *AuthServiceTestSuite) TestResetPassword_ChangesPasswordAndReturnsUserID() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	// Register + confirm so the account can log in.
	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "oldsecret1"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))

	confirmed, err := svc.ValidateCredentials(ctx, "jane@example.com", "oldsecret1")
	s.Require().NoError(err)

	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	resetToken := s.tokenFrom(s.TC.Mailer.ResetLink)

	userID, err := svc.ResetPassword(ctx, resetToken, "newsecret1", "newsecret1")
	s.Require().NoError(err)
	s.Equal(confirmed.ID, userID)

	// Old password no longer works, new one does.
	_, err = svc.ValidateCredentials(ctx, "jane@example.com", "oldsecret1")
	s.Require().Error(err)

	u, err := svc.ValidateCredentials(ctx, "jane@example.com", "newsecret1")
	s.Require().NoError(err)
	s.Equal(confirmed.ID, u.ID)
}

func (s *AuthServiceTestSuite) TestResetPassword_Rejections() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "oldsecret1"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))
	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	resetToken := s.tokenFrom(s.TC.Mailer.ResetLink)

	// Mismatched confirmation is rejected without consuming the token.
	_, err := svc.ResetPassword(ctx, resetToken, "newsecret1", "different1")
	s.Require().Error(err)

	// Too-weak password is rejected.
	_, err = svc.ResetPassword(ctx, resetToken, "short", "short")
	s.Require().Error(err)

	// Unknown token is rejected.
	_, err = svc.ResetPassword(ctx, "bogus-token", "newsecret1", "newsecret1")
	s.Require().Error(err)
}

func (s *AuthServiceTestSuite) TestValidateCredentials_WrongPassword() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))

	_, err := svc.ValidateCredentials(ctx, "jane@example.com", "wrongpassword")
	s.Require().Error(err)
	s.Equal("invalid credentials", err.Error())
}

func (s *AuthServiceTestSuite) TestRegister_NormalizesNameAndEmail() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "  Jane ", " Jane@Example.COM ", "supersecret"))

	u, err := s.TC.Queries.GetUserByEmail(ctx, "jane@example.com")
	s.Require().NoError(err)
	s.Equal("jane@example.com", u.Email)
	s.Equal("Jane", u.DisplayName)
}

func (s *AuthServiceTestSuite) TestRegister_Rejections() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()
	s.seedUser("Old@Example.com")
	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))

	const (
		badEmail = "please enter a valid email address"
		taken    = "an account with this email already exists"
	)
	cases := []struct {
		label       string
		displayName string
		email       string
		password    string
		wantStatus  int
		wantMessage string
	}{
		{"empty name", "  ", "a@example.com", "supersecret", http.StatusBadRequest, "the display name is required"},
		{"long name", strings.Repeat("a", 256), "a@example.com", "supersecret", http.StatusBadRequest, "the display name must have at most 255 characters"},
		{"empty email", "Jane", " ", "supersecret", http.StatusBadRequest, badEmail},
		{"no domain", "Jane", "jane", "supersecret", http.StatusBadRequest, badEmail},
		{"email with a name", "Jane", "Jane <a@example.com>", "supersecret", http.StatusBadRequest, badEmail},
		{"long email", "Jane", strings.Repeat("a", 250) + "@example.com", "supersecret", http.StatusBadRequest, badEmail},
		{"73 byte password", "Jane", "a@example.com", strings.Repeat("a", 73), http.StatusBadRequest, "password must be at most 72 bytes"},
		{"duplicate", "Jane", "jane@example.com", "supersecret", http.StatusConflict, taken},
		{"duplicate in other case", "Jane", "JANE@example.com", "supersecret", http.StatusConflict, taken},
		{"duplicate of an old account with capitals", "Jane", "old@example.com", "supersecret", http.StatusConflict, taken},
	}
	for _, tc := range cases {
		status, msg := apperr.Resolve(svc.Register(ctx, tc.displayName, tc.email, tc.password))
		s.Equal(tc.wantStatus, status, tc.label)
		s.Equal(tc.wantMessage, msg, tc.label)
	}
}

func (s *AuthServiceTestSuite) TestCreateUser_DuplicateEmail() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()
	_, err := svc.CreateUser(ctx, "Jane", "jane@example.com", "supersecret")
	s.Require().NoError(err)

	_, err = svc.CreateUser(ctx, "Jane", "jane@example.com", "supersecret")

	status, _ := apperr.Resolve(err)
	s.Equal(http.StatusConflict, status)
}

func (s *AuthServiceTestSuite) TestCreateUser_KeepsRoleError() {
	ctx := context.Background()
	tx, err := s.TC.DB.BeginTx(ctx, nil)
	s.Require().NoError(err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, `UPDATE roles SET is_default = false`)
	s.Require().NoError(err)
	svc := auth.NewAuthService(s.TC.Queries.WithTx(tx), nil, s.TC.Mailer, &config.Config{})

	_, err = svc.CreateUser(ctx, "Jane", "jane@example.com", "supersecret")

	s.Require().ErrorIs(err, sql.ErrNoRows)
	status, msg := apperr.Resolve(err)
	s.Equal(http.StatusInternalServerError, status)
	s.Equal("something went wrong", msg)
}

func (s *AuthServiceTestSuite) TestEmailCaseIsIgnored() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	for _, stored := range []string{"jane@example.com", "Old@Example.com"} {
		userID := s.seedUser(stored)
		typed := " " + strings.ToUpper(stored) + " "

		s.TC.Mailer.ConfirmationLink = ""
		s.Require().NoError(svc.ResendConfirmation(ctx, typed))
		s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))

		s.TC.Mailer.ResetLink = ""
		s.Require().NoError(svc.RequestPasswordReset(ctx, typed))
		_, err := svc.ResetPassword(ctx, s.tokenFrom(s.TC.Mailer.ResetLink), "newsecret1", "newsecret1")
		s.Require().NoError(err)

		u, err := svc.ValidateCredentials(ctx, typed, "newsecret1")
		s.Require().NoError(err)
		s.Equal(userID, u.ID)
	}
}

func (s *AuthServiceTestSuite) TestEmailCase_ExactMatchFirst() {
	ctx := context.Background()
	for _, email := range []string{"jane@example.com", "Jane@example.com"} {
		s.seedUser(email)
	}

	for _, email := range []string{"jane@example.com", "Jane@example.com"} {
		u, err := s.TC.Queries.GetUserByEmail(ctx, email)
		s.Require().NoError(err)
		s.Equal(email, u.Email)
	}
}

func (s *AuthServiceTestSuite) TestSeedRootUser_IgnoresEmailCase() {
	ctx := context.Background()
	cfg := &config.Config{}
	cfg.Seed.RootPassword = "supersecret"

	for _, email := range []string{" Root@Example.com ", "root@example.com", "ROOT@example.com"} {
		cfg.Seed.RootUser = email
		s.Require().NoError(seeders.SeedRootUser(ctx, s.TC.Queries, zap.NewNop(), cfg))
	}

	var emails string
	s.Require().NoError(s.TC.DB.QueryRowContext(ctx, `SELECT string_agg(email, ',') FROM users`).Scan(&emails))
	s.Equal("root@example.com", emails)
}

func (s *AuthServiceTestSuite) TestResetPassword_CancelsOtherLinks() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()
	s.seedUser("jane@example.com")

	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	older := s.tokenFrom(s.TC.Mailer.ResetLink)
	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	newer := s.tokenFrom(s.TC.Mailer.ResetLink)

	_, err := svc.ResetPassword(ctx, newer, "newsecret1", "newsecret1")
	s.Require().NoError(err)

	_, err = svc.ResetPassword(ctx, older, "newsecret2", "newsecret2")
	status, msg := apperr.Resolve(err)
	s.Equal(http.StatusBadRequest, status)
	s.Equal("invalid or expired token", msg)
}

func (s *AuthServiceTestSuite) TestResetPassword_LongPasswordKeepsToken() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()
	s.seedUser("jane@example.com")
	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	token := s.tokenFrom(s.TC.Mailer.ResetLink)

	tooLong := strings.Repeat("a", 73)
	_, err := svc.ResetPassword(ctx, token, tooLong, tooLong)
	status, _ := apperr.Resolve(err)
	s.Equal(http.StatusBadRequest, status)

	longest := strings.Repeat("a", 72)
	_, err = svc.ResetPassword(ctx, token, longest, longest)
	s.NoError(err)
}

func (s *AuthServiceTestSuite) seedUser(email string) int64 {
	role, err := s.TC.Queries.GetDefaultRole(context.Background())
	s.Require().NoError(err)

	u, err := s.TC.Queries.CreateUser(context.Background(), database.CreateUserParams{
		Email:       email,
		Password:    "hashed",
		DisplayName: "Jane",
		RoleID:      role.ID,
	})
	s.Require().NoError(err)
	return u.ID
}

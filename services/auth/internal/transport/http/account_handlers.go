package httptransport

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
)

// VerifyEmail implements POST /auth/verify-email (FR-103).
func (s *Server) VerifyEmail(ctx context.Context, req gen.VerifyEmailRequestObject) (gen.VerifyEmailResponseObject, error) {
	if err := s.svc.VerifyEmail(ctx, req.Body.Token); err != nil {
		return nil, mapErr(err)
	}
	return gen.VerifyEmail200JSONResponse(ok("Email verified successfully")), nil
}

// ResendVerification implements POST /auth/resend-verification (FR-103).
func (s *Server) ResendVerification(ctx context.Context, _ gen.ResendVerificationRequestObject) (gen.ResendVerificationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.ResendVerification(ctx, a, metaFrom(ctx).locale); err != nil {
		return nil, mapErr(err)
	}
	return gen.ResendVerification200JSONResponse(ok("Verification email sent")), nil
}

// ForgotPassword implements POST /auth/forgot-password (FR-111). The answer
// is the same whether or not the email exists.
func (s *Server) ForgotPassword(ctx context.Context, req gen.ForgotPasswordRequestObject) (gen.ForgotPasswordResponseObject, error) {
	if err := s.svc.ForgotPassword(ctx, string(req.Body.Email), metaFrom(ctx).locale); err != nil {
		return nil, mapErr(err)
	}
	return gen.ForgotPassword200JSONResponse(ok("If the email exists, a reset link has been sent")), nil
}

// ResetPassword implements POST /auth/reset-password (FR-112).
func (s *Server) ResetPassword(ctx context.Context, req gen.ResetPasswordRequestObject) (gen.ResetPasswordResponseObject, error) {
	if err := s.svc.ResetPassword(ctx, req.Body.Token, req.Body.Password); err != nil {
		return nil, mapErr(err)
	}
	return gen.ResetPassword200JSONResponse(ok("Password reset successfully")), nil
}

// ChangePassword implements POST /auth/change-password (FR-113).
func (s *Server) ChangePassword(ctx context.Context, req gen.ChangePasswordRequestObject) (gen.ChangePasswordResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.ChangePassword(ctx, a, req.Body.CurrentPassword, req.Body.NewPassword); err != nil {
		if errors.Is(err, domain.ErrPasswordTooWeak) || errors.Is(err, domain.ErrPasswordTooLong) {
			return nil, passwordErr(err, "new_password")
		}
		return nil, mapErr(err)
	}
	return gen.ChangePassword200JSONResponse(ok("Password changed successfully")), nil
}

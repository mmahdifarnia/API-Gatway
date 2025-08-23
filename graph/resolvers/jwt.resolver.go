package resolvers

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/guard"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
)

func (r *mutationResolver) SignIn(ctx context.Context, input models.SignInInput) (*models.SignInOutput, error) {
	signInOutput, err := r.AAAMicroStub.SignIn(ctx, &aaa_pb.SignInInputPB{
		Email:    input.Email,
		Password: input.Password,
	})
	if err != nil {
		return nil, err
	}

	accessToken := signInOutput.GetToken().GetAccessToken()
	refreshToken := signInOutput.GetToken().GetRefreshToken()

	// Set JWT tokens as HTTP-only cookies
	if c := ctx.Value("fiber"); c != nil {

		if fiberCtx, ok := c.(*fiber.Ctx); ok {
			fiberCtx.Cookie(&fiber.Cookie{
				Name:     "access_token",
				Value:    accessToken,
				HTTPOnly: true,
				Secure:   false,
				Path:     "/",
				SameSite: "lax",
			})
			fiberCtx.Cookie(&fiber.Cookie{
				Name:     "refresh_token",
				Value:    refreshToken,
				HTTPOnly: true,
				Secure:   false,
				Path:     "/",
				SameSite: "lax",
			})
		}
	}

	return &models.SignInOutput{
		User: &models.User{
			ID:        signInOutput.GetUser().GetId(),
			FirstName: signInOutput.GetUser().GetFirstName(),
			LastName:  signInOutput.GetUser().GetLastName(),
			Email:     signInOutput.GetUser().GetEmail(),
		},
		Token: &models.JWTToken{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}, nil
}

func (r *mutationResolver) SignUp(ctx context.Context, input models.SignUpInput) (*models.SignUpOutput, error) {
	signUpOutput, err := r.AAAMicroStub.SignUp(ctx, &aaa_pb.SignUpInputPB{
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Password:  input.Password,
	})
	if err != nil {
		return nil, err
	}

	accessToken := signUpOutput.GetToken().GetAccessToken()
	refreshToken := signUpOutput.GetToken().GetRefreshToken()

	// Set JWT tokens as HTTP-only cookies
	if c := ctx.Value("fiber"); c != nil {
		if fiberCtx, ok := c.(*fiber.Ctx); ok {
			fiberCtx.Cookie(&fiber.Cookie{
				Name:     "access_token",
				Value:    accessToken,
				HTTPOnly: true,
				Secure:   true,
				SameSite: "Strict",
			})
			fiberCtx.Cookie(&fiber.Cookie{
				Name:     "refresh_token",
				Value:    refreshToken,
				HTTPOnly: true,
				Secure:   true,
				SameSite: "Strict",
			})
		}
	}

	return &models.SignUpOutput{
		User: &models.User{
			ID:        signUpOutput.GetUser().GetId(),
			FirstName: signUpOutput.GetUser().GetFirstName(),
			LastName:  signUpOutput.GetUser().GetLastName(),
			Email:     signUpOutput.GetUser().GetEmail(),
		},
		Token: &models.JWTToken{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}, nil
}

func (r *mutationResolver) RefreshToken(ctx context.Context, input models.RefreshTokenInput) (*models.JWTToken, error) {
	_, err := guard.RequireAuth(ctx)
	if err != nil {
		return nil, err
	}

	refreshTokenOutput, err := r.AAAMicroStub.RefreshToken(ctx, &aaa_pb.RefreshTokenInputPB{
		RefreshToken: input.RefreshToken,
	})

	if err != nil {
		return nil, err
	}

	accessToken := refreshTokenOutput.GetAccessToken()
	refreshToken := refreshTokenOutput.GetRefreshToken()

	// Set JWT tokens as HTTP-only cookies
	if c := ctx.Value("fiber"); c != nil {
		if fiberCtx, ok := c.(*fiber.Ctx); ok {
			fiberCtx.Cookie(&fiber.Cookie{
				Name:     "access_token",
				Value:    accessToken,
				HTTPOnly: true,
				Secure:   true,
				SameSite: "Strict",
			})
			fiberCtx.Cookie(&fiber.Cookie{
				Name:     "refresh_token",
				Value:    refreshToken,
				HTTPOnly: true,
				Secure:   true,
				SameSite: "Strict",
			})
		}
	}

	return &models.JWTToken{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (r *mutationResolver) SignOut(ctx context.Context) (bool, error) {
	_, err := guard.RequireAuth(ctx)
	if err != nil {
		return false, err
	}

	if c := ctx.Value("fiber"); c != nil {
		if fiberCtx, ok := c.(*fiber.Ctx); ok {
			fiberCtx.ClearCookie("access_token")
			fiberCtx.ClearCookie("refresh_token")
		}
	}
	return true, nil
}

func (r *mutationResolver) ForgetPassword(ctx context.Context, input models.ForgetPasswordInput) (bool, error) {
	res, err := r.AAAMicroStub.ForgetPassword(ctx, &aaa_pb.ForgetPasswordInputPB{
		Email: input.Email,
	})
	if err != nil {
		return false, err
	}
	return res.Success, nil
}

func (r *mutationResolver) ResetPassword(ctx context.Context, input models.ResetPasswordInput) (bool, error) {
	fmt.Println("input", input)
	res, err := r.AAAMicroStub.ResetPassword(ctx, &aaa_pb.ResetPasswordInputPB{
		Password: input.Password,
		Token:    input.Token,
	})
	if err != nil {
		return false, err
	}
	return res.Success, nil
}

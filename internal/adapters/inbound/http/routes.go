package http

import (
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(
	e *echo.Echo,
	authHandler *AuthHandler,
	registrationHandler *RegistrationHandler,
	passwordResetHandler *PasswordResetHandler,
	accountHandler *AccountHandler,
	userProfileHandler *UserProfileHandler,
	paymentHandler *PaymentHandler,
	jwtSecret string,
) {
	api := e.Group("/api/v1")

	// Public authentication routes
	auth := api.Group("/auth")
	auth.POST("/register", registrationHandler.StartRegistration)
	auth.POST("/verify-registration-otp", registrationHandler.VerifyRegistrationOTP)
	auth.POST("/login", authHandler.Login)

	// Public password reset routes
	auth.POST("/forgot-password", passwordResetHandler.RequestOTP)
	auth.POST("/verify-reset-otp", passwordResetHandler.VerifyOTP)
	auth.POST("/reset-password", passwordResetHandler.ResetPassword)

	// Protected routes require a valid JWT
	protected := api.Group("")
	protected.Use(JWTMiddleware(jwtSecret))

	// User profile routes
	users := protected.Group("/users")
	users.GET("/me", userProfileHandler.GetProfile)

	// Account routes
	accounts := protected.Group("/accounts")
	accounts.POST("", accountHandler.CreateAccount)
	accounts.GET("/me", accountHandler.GetMyAccount)
	accounts.GET("/balance", accountHandler.GetBalance)
	accounts.GET("/resolve/:upiID", accountHandler.ResolveUPIID)

	// Payment routes
	payments := protected.Group("/payments")
	payments.POST("/send", paymentHandler.SendPayment)
	payments.POST("/top-up", paymentHandler.TopUpWallet)
	payments.GET("/history", paymentHandler.GetPaymentHistory)
	payments.GET("/:id", paymentHandler.GetPayment)
	payments.POST("/:id/reverse", paymentHandler.ReversePayment)
}

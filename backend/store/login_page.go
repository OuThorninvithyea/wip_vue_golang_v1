package store

import "backend/models/loginPage"

var LoginPageData = loginpage.LoginPage{
	Page:                "login",
	Title:               "Login",
	LoginTitle:          "Welcome back",
	MagicLinkLabel:      "Get magic link via email",
	TelegramLabel:       "Sign in with Telegram",
	OrDivider:           "or",
	EmailPlaceholder:    "Email",
	PasswordPlaceholder: "Password",
	SignInEmailLabel:    "Sign in with email",
	ForgotPassword:      "Forgot your password?",
}

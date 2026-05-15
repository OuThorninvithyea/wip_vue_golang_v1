package loginpage

type LoginPage struct {
	Page                string `json:"page"`
	Title               string `json:"title"`
	LoginTitle          string `json:"loginTitle"`
	MagicLinkLabel      string `json:"magicLinkLabel"`
	TelegramLabel       string `json:"telegramLabel"`
	OrDivider           string `json:"orDivider"`
	EmailPlaceholder    string `json:"emailPlaceholder"`
	PasswordPlaceholder string `json:"passwordPlaceholder"`
	SignInEmailLabel    string `json:"signInEmailLabel"`
	ForgotPassword      string `json:"forgotPassword"`
}

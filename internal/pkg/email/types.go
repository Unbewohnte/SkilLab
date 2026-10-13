package email

// Config holds email configuration
type Config struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	FromName     string
	FromAddress  string
}

// Email represents an email message
type Email struct {
	To       string
	Subject  string
	Body     string
	HTMLBody string
}

// EmailType represents different types of emails we can send
type EmailType string

const (
	EmailVerification EmailType = "verification"
	PasswordReset     EmailType = "password_reset"
)

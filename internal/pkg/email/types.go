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
	To          string
	Subject     string
	Body        string
	HTMLBody    string
	Attachments []string
}

// EmailType represents different types of emails we can send
type EmailType string

const (
	EmailVerification EmailType = "verification"
	PasswordReset     EmailType = "password_reset"
	EmailChange       EmailType = "email_change"
	Welcome           EmailType = "welcome"
	CourseInvite      EmailType = "course_invite"
	AdminNotification EmailType = "admin_notification"
)

package email

import (
	"fmt"
	"html/template"
	"strings"
)

// TemplateData holds data for email templates
type TemplateData struct {
	Subject  string
	TextBody string
	HTMLBody string
}

// getTemplate returns the appropriate template based on email type
func getTemplate(emailType EmailType, data map[string]interface{}) (TemplateData, error) {
	switch emailType {
	case EmailVerification:
		return verificationEmail(data)
	case PasswordReset:
		return passwordResetEmail(data)
	default:
		return TemplateData{}, fmt.Errorf("unknown email type: %s", emailType)
	}
}

// getBaseURL returns the public origin of the deployment. Every link in an
// outgoing email is built from it, so a missing value is an error rather than
// a silently generated localhost link.
func getBaseURL(data map[string]interface{}) (string, error) {
	baseURL := strings.TrimRight(getString(data, "baseURL", ""), "/")
	if baseURL == "" {
		return "", fmt.Errorf("email template data is missing \"baseURL\"")
	}
	return baseURL, nil
}

// verificationEmail generates a verification email
func verificationEmail(data map[string]interface{}) (TemplateData, error) {
	username := getString(data, "username", "User")
	token := getString(data, "token", "")
	appName := getString(data, "appName", "SkilLab")

	baseURL, err := getBaseURL(data)
	if err != nil {
		return TemplateData{}, err
	}

	verificationURL := fmt.Sprintf("%s/api/v1/verify-email?token=%s", baseURL, token)
	subject := fmt.Sprintf("Verify your %s account", appName)

	textBody := fmt.Sprintf(`
Hello %s,

Welcome to %s! Please verify your email address by clicking the link below:

%s

This link will expire in 24 hours.

Or use this token to verify your account:

%s

If you didn't create an account with us, please ignore this email.

Thanks,
The %s Team
`, username, appName, verificationURL, token, appName)

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .button { display: inline-block; padding: 12px 24px; background-color: #0d6efd;
                 color: white; text-decoration: none; border-radius: 4px; }
        .footer { margin-top: 20px; padding-top: 20px; border-top: 1px solid #eee;
                 color: #777; font-size: 14px; }
    </style>
</head>
<body>
    <p>Hello %s,</p>
    <p>Welcome to %s! Please verify your email address by clicking the button below:</p>
    <p><a href="%s" class="button">Verify Email Address</a></p>
    <p>Or copy and paste this link into your browser:<br>%s</p>
    <p>This link will expire in 24 hours.</p>
    <p>You can also copy this token directly: <br>%s</p>
    <p>If you didn't create an account with us, please ignore this email.</p>
    <div class="footer">
        <p>Thanks,<br>The %s Team</p>
    </div>
</body>
</html>
`, username, appName, template.HTMLEscapeString(verificationURL),
		template.HTMLEscapeString(verificationURL), template.HTMLEscapeString(token), appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

// passwordResetEmail generates a password reset email
func passwordResetEmail(data map[string]interface{}) (TemplateData, error) {
	username := getString(data, "username", "User")
	token := getString(data, "token", "")
	appName := getString(data, "appName", "SkilLab")

	baseURL, err := getBaseURL(data)
	if err != nil {
		return TemplateData{}, err
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", baseURL, token)
	subject := fmt.Sprintf("Reset your %s password", appName)

	textBody := fmt.Sprintf(`
Hello %s,

We received a request to reset your password for your %s account.

Click the link below to reset your password:

%s

This link will expire in 1 hour.

If you didn't request a password reset, please ignore this email.

Thanks,
The %s Team
`, username, appName, resetURL, appName)

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .button { display: inline-block; padding: 12px 24px; background-color: #dc3545;
                 color: white; text-decoration: none; border-radius: 4px; }
        .footer { margin-top: 20px; padding-top: 20px; border-top: 1px solid #eee;
                 color: #777; font-size: 14px; }
    </style>
</head>
<body>
    <p>Hello %s,</p>
    <p>We received a request to reset your password for your %s account.</p>
    <p>Click the button below to reset your password:</p>
    <p><a href="%s" class="button">Reset Password</a></p>
    <p>Or copy and paste this link into your browser:<br>%s</p>
    <p>This link will expire in 1 hour.</p>
    <p>If you didn't request a password reset, please ignore this email.</p>
    <div class="footer">
        <p>Thanks,<br>The %s Team</p>
    </div>
</body>
</html>
`, username, appName, template.HTMLEscapeString(resetURL), template.HTMLEscapeString(resetURL), appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

func getString(data map[string]interface{}, key, defaultValue string) string {
	if value, ok := data[key].(string); ok && value != "" {
		return value
	}
	return defaultValue
}

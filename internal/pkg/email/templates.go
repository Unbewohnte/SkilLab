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
	case EmailChange:
		return emailChangeEmail(data)
	case Welcome:
		return welcomeEmail(data)
	case CourseInvite:
		return courseInviteEmail(data)
	case AdminNotification:
		return adminNotificationEmail(data)
	default:
		return TemplateData{}, fmt.Errorf("unknown email type: %s", emailType)
	}
}

// verificationEmail generates a verification email
func verificationEmail(data map[string]interface{}) (TemplateData, error) {
	username := getString(data, "username", "User")
	token := getString(data, "token", "")
	appName := getString(data, "appName", "SkilLab")
	baseURL := getString(data, "baseURL", "http://localhost:8080/api/v1")

	verificationURL := fmt.Sprintf("%s/verify-email?token=%s", baseURL, token)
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
`, username, appName, verificationURL, verificationURL, token, appName)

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
	baseURL := getString(data, "baseURL", "http://localhost:8080")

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
`, username, appName, resetURL, resetURL, appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

// emailChangeEmail generates an email change confirmation email
func emailChangeEmail(data map[string]interface{}) (TemplateData, error) {
	username := getString(data, "username", "User")
	token := getString(data, "token", "")
	newEmail := getString(data, "newEmail", "")
	appName := getString(data, "appName", "SkilLab")
	baseURL := getString(data, "baseURL", "http://localhost:8080")

	confirmURL := fmt.Sprintf("%s/confirm-email-change?token=%s", baseURL, token)
	subject := fmt.Sprintf("Confirm your email address change for %s", appName)

	textBody := fmt.Sprintf(`
Hello %s,

You've requested to change your email address to %s.

Click the link below to confirm this change:

%s

This link will expire in 1 hour.

If you didn't request this change, please contact our support team immediately.

Thanks,
The %s Team
`, username, newEmail, confirmURL, appName)

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .button { display: inline-block; padding: 12px 24px; background-color: #0dcaf0; 
                 color: white; text-decoration: none; border-radius: 4px; }
        .footer { margin-top: 20px; padding-top: 20px; border-top: 1px solid #eee; 
                 color: #777; font-size: 14px; }
    </style>
</head>
<body>
    <p>Hello %s,</p>
    <p>You've requested to change your email address to <strong>%s</strong>.</p>
    <p>Click the button below to confirm this change:</p>
    <p><a href="%s" class="button">Confirm Email Change</a></p>
    <p>Or copy and paste this link into your browser:<br>%s</p>
    <p>This link will expire in 1 hour.</p>
    <p>If you didn't request this change, please contact our support team immediately.</p>
    <div class="footer">
        <p>Thanks,<br>The %s Team</p>
    </div>
</body>
</html>
`, username, newEmail, confirmURL, confirmURL, appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

// welcomeEmail generates a welcome email
func welcomeEmail(data map[string]interface{}) (TemplateData, error) {
	username := getString(data, "username", "User")
	appName := getString(data, "appName", "SkilLab")
	loginURL := getString(data, "loginURL", "http://localhost:8080/login")

	subject := fmt.Sprintf("Welcome to %s!", appName)

	textBody := fmt.Sprintf(`
Hello %s,

Welcome to %s! We're excited to have you on board.

With %s, you can:
- Create and share courses
- Learn from expert instructors
- Track your progress

Get started by exploring our course catalog or creating your first course.

If you have any questions, feel free to reply to this email or visit our help center.

Happy learning!

The %s Team
`, username, appName, appName, appName)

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
        ul { padding-left: 20px; }
        li { margin-bottom: 8px; }
    </style>
</head>
<body>
    <p>Hello %s,</p>
    <p>Welcome to <strong>%s</strong>! We're excited to have you on board.</p>
    
    <p>With %s, you can:</p>
    <ul>
        <li>Create and share courses</li>
        <li>Learn from expert instructors</li>
        <li>Track your progress</li>
    </ul>
    
    <p>Get started by exploring our course catalog or creating your first course.</p>
    <p><a href="%s" class="button">Get Started</a></p>
    
    <p>If you have any questions, feel free to reply to this email or visit our help center.</p>
    
    <div class="footer">
        <p>Happy learning!<br>The %s Team</p>
    </div>
</body>
</html>
`, username, appName, appName, loginURL, appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

// courseInviteEmail generates a course invitation email
func courseInviteEmail(data map[string]interface{}) (TemplateData, error) {
	username := getString(data, "username", "User")
	inviter := getString(data, "inviter", "A course instructor")
	courseName := getString(data, "courseName", "a course")
	courseURL := getString(data, "courseURL", "http://localhost:8080/courses")
	appName := getString(data, "appName", "SkilLab")

	subject := fmt.Sprintf("You've been invited to %s", courseName)

	textBody := fmt.Sprintf(`
Hello %s,

%s has invited you to join "%s" on %s.

Click the link below to view the course:

%s

You may need to create an account if you don't already have one.

We hope to see you in the course!

The %s Team
`, username, inviter, courseName, appName, courseURL, appName)

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .button { display: inline-block; padding: 12px 24px; background-color: #198754; 
                 color: white; text-decoration: none; border-radius: 4px; }
        .footer { margin-top: 20px; padding-top: 20px; border-top: 1px solid #eee; 
                 color: #777; font-size: 14px; }
    </style>
</head>
<body>
    <p>Hello %s,</p>
    <p><strong>%s</strong> has invited you to join <strong>"%s"</strong> on %s.</p>
    
    <p>Click the button below to view the course:</p>
    <p><a href="%s" class="button">View Course</a></p>
    <p>Or copy and paste this link into your browser:<br>%s</p>
    
    <p>You may need to create an account if you don't already have one.</p>
    <p>We hope to see you in the course!</p>
    
    <div class="footer">
        <p>The %s Team</p>
    </div>
</body>
</html>
`, username, inviter, courseName, appName, courseURL, courseURL, appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

// adminNotificationEmail generates an admin notification email
func adminNotificationEmail(data map[string]interface{}) (TemplateData, error) {
	subject := getString(data, "subject", "Admin Notification")
	message := getString(data, "message", "")
	appName := getString(data, "appName", "SkilLab")

	textBody := fmt.Sprintf(`
Admin Notification from %s:

%s

Please review this notification in the admin dashboard.
`, appName, message)

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .notification { background-color: #f8f9fa; padding: 15px; border-left: 4px solid #0dcaf0; }
        .footer { margin-top: 20px; padding-top: 20px; border-top: 1px solid #eee; 
                 color: #777; font-size: 14px; }
    </style>
</head>
<body>
    <h2>Admin Notification from %s</h2>
    
    <div class="notification">
        %s
    </div>
    
    <p>Please review this notification in the admin dashboard.</p>
    
    <div class="footer">
        <p>This is an automated message from %s</p>
    </div>
</body>
</html>
`, appName, template.HTMLEscapeString(message), appName)

	return TemplateData{
		Subject:  subject,
		TextBody: strings.TrimSpace(textBody),
		HTMLBody: strings.TrimSpace(htmlBody),
	}, nil
}

// getString safely gets a string from the data map
func getString(data map[string]interface{}, key, defaultValue string) string {
	if value, ok := data[key].(string); ok {
		return value
	}
	return defaultValue
}

package validator

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrEmailRequired       = errors.New("email is required")
	ErrEmailInvalid        = errors.New("invalid email format")
	ErrPasswordRequired    = errors.New("password is required")
	ErrPasswordTooShort    = errors.New("password must be at least 8 characters")
	ErrPasswordNoLetter    = errors.New("password must contain at least one letter")
	ErrPasswordNoNumber    = errors.New("password must contain at least one number")
	ErrPasswordSameAsEmail = errors.New("password cannot be the same as email")
	ErrTokenRequired       = errors.New("token is required")
	ErrDeviceIDRequired    = errors.New("device_id is required")
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type Validator struct {
	minPasswordLength int
}

func NewValidator(minPasswordLength int) *Validator {
	if minPasswordLength < 8 {
		minPasswordLength = 8
	}
	return &Validator{
		minPasswordLength: minPasswordLength,
	}
}

func (v *Validator) ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return ErrEmailRequired
	}

	if !emailRegex.MatchString(email) {
		return ErrEmailInvalid
	}

	return nil
}

func (v *Validator) ValidatePassword(password string) error {
	if password == "" {
		return ErrPasswordRequired
	}

	if len(password) < v.minPasswordLength {
		return ErrPasswordTooShort
	}

	hasLetter := false
	hasNumber := false

	for _, char := range password {
		if unicode.IsLetter(char) {
			hasLetter = true
		}
		if unicode.IsDigit(char) {
			hasNumber = true
		}
		if hasLetter && hasNumber {
			break
		}
	}

	if !hasLetter {
		return ErrPasswordNoLetter
	}

	if !hasNumber {
		return ErrPasswordNoNumber
	}

	return nil
}

func (v *Validator) ValidatePasswordWithEmail(password, email string) error {
	if err := v.ValidatePassword(password); err != nil {
		return err
	}

	if strings.EqualFold(password, email) {
		return ErrPasswordSameAsEmail
	}

	return nil
}

func (v *Validator) ValidateToken(token string) error {
	if strings.TrimSpace(token) == "" {
		return ErrTokenRequired
	}
	return nil
}

func (v *Validator) ValidateDeviceID(deviceID string) error {
	if strings.TrimSpace(deviceID) == "" {
		return ErrDeviceIDRequired
	}
	return nil
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, e := range ve {
		if i > 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(e.Field)
		sb.WriteString(": ")
		sb.WriteString(e.Message)
	}
	return sb.String()
}

func (ve ValidationErrors) HasErrors() bool {
	return len(ve) > 0
}

func (ve *ValidationErrors) Add(field, message string) {
	*ve = append(*ve, ValidationError{Field: field, Message: message})
}

type RegisterInput struct {
	Email    string
	Password string
}

func (v *Validator) ValidateRegisterInput(input RegisterInput) ValidationErrors {
	var errs ValidationErrors

	if err := v.ValidateEmail(input.Email); err != nil {
		errs.Add("email", err.Error())
	}

	if err := v.ValidatePasswordWithEmail(input.Password, input.Email); err != nil {
		errs.Add("password", err.Error())
	}

	return errs
}

type LoginInput struct {
	Email    string
	Password string
	DeviceID string
}

func (v *Validator) ValidateLoginInput(input LoginInput) ValidationErrors {
	var errs ValidationErrors

	if err := v.ValidateEmail(input.Email); err != nil {
		errs.Add("email", err.Error())
	}

	if input.Password == "" {
		errs.Add("password", ErrPasswordRequired.Error())
	}

	return errs
}

type RefreshInput struct {
	RefreshToken string
}

func (v *Validator) ValidateRefreshInput(input RefreshInput) ValidationErrors {
	var errs ValidationErrors

	if err := v.ValidateToken(input.RefreshToken); err != nil {
		errs.Add("refresh_token", err.Error())
	}

	return errs
}

type ResetPasswordInput struct {
	Token       string
	NewPassword string
}

func (v *Validator) ValidateResetPasswordInput(input ResetPasswordInput) ValidationErrors {
	var errs ValidationErrors

	if err := v.ValidateToken(input.Token); err != nil {
		errs.Add("token", err.Error())
	}

	if err := v.ValidatePassword(input.NewPassword); err != nil {
		errs.Add("new_password", err.Error())
	}

	return errs
}

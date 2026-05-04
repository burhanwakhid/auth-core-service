package validator_test

import (
	"testing"

	"github.com/burhon94/auth-core-service/pkg/validator"
)

func TestValidator_ValidateEmail(t *testing.T) {
	v := validator.NewValidator(8)

	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{"valid email", "test@example.com", false},
		{"valid email with subdomain", "test@mail.example.com", false},
		{"valid email with plus", "test+tag@example.com", false},
		{"valid email with dots", "test.user@example.com", false},
		{"empty email", "", true},
		{"no at symbol", "testexample.com", true},
		{"no domain", "test@", true},
		{"no local part", "@example.com", true},
		{"spaces", "test @example.com", true},
		{"double at", "test@@example.com", true},
		{"no tld", "test@example", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateEmail(tt.email)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_ValidatePassword(t *testing.T) {
	v := validator.NewValidator(8)

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid password", "Password1", false},
		{"valid complex password", "P@ssw0rd!", false},
		{"empty password", "", true},
		{"too short", "Pass1", true},
		{"no number", "Password", true},
		{"no letter", "12345678", true},
		{"only spaces", "        ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_ValidateRegisterInput(t *testing.T) {
	v := validator.NewValidator(8)

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{"valid input", "test@example.com", "Password1", false},
		{"invalid email", "invalid", "Password1", true},
		{"invalid password", "test@example.com", "short", true},
		{"both invalid", "invalid", "short", true},
		{"password same as email", "test@example.com", "test@example.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validator.RegisterInput{
				Email:    tt.email,
				Password: tt.password,
			}
			errs := v.ValidateRegisterInput(input)
			if errs.HasErrors() != tt.wantErr {
				t.Errorf("ValidateRegisterInput() hasErrors = %v, wantErr %v", errs.HasErrors(), tt.wantErr)
			}
		})
	}
}

func TestValidator_ValidateLoginInput(t *testing.T) {
	v := validator.NewValidator(8)

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{"valid input", "test@example.com", "anypassword", false},
		{"invalid email", "invalid", "anypassword", true},
		{"empty password", "test@example.com", "", true},
		{"empty both", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validator.LoginInput{
				Email:    tt.email,
				Password: tt.password,
			}
			errs := v.ValidateLoginInput(input)
			if errs.HasErrors() != tt.wantErr {
				t.Errorf("ValidateLoginInput() hasErrors = %v, wantErr %v", errs.HasErrors(), tt.wantErr)
			}
		})
	}
}

func TestValidator_ValidateResetPasswordInput(t *testing.T) {
	v := validator.NewValidator(8)

	tests := []struct {
		name        string
		token       string
		newPassword string
		wantErr     bool
	}{
		{"valid input", "some-token", "NewPass1", false},
		{"empty token", "", "NewPass1", true},
		{"invalid password", "some-token", "short", true},
		{"both invalid", "", "short", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validator.ResetPasswordInput{
				Token:       tt.token,
				NewPassword: tt.newPassword,
			}
			errs := v.ValidateResetPasswordInput(input)
			if errs.HasErrors() != tt.wantErr {
				t.Errorf("ValidateResetPasswordInput() hasErrors = %v, wantErr %v", errs.HasErrors(), tt.wantErr)
			}
		})
	}
}

func TestValidator_CustomMinLength(t *testing.T) {
	v := validator.NewValidator(12)

	err := v.ValidatePassword("Password1")
	if err == nil {
		t.Error("Password with 9 chars should fail with minLength 12")
	}

	err = v.ValidatePassword("Password1234")
	if err != nil {
		t.Errorf("Password with 12 chars should pass, got error: %v", err)
	}
}

func TestValidator_MinLengthEnforced(t *testing.T) {
	v := validator.NewValidator(5)

	err := v.ValidatePassword("Pass1234")
	if err != nil {
		t.Errorf("Password with 8 chars should pass when minLength is set below 8, got error: %v", err)
	}

	v2 := validator.NewValidator(0)
	err = v2.ValidatePassword("Pass1234")
	if err != nil {
		t.Errorf("Password with 8 chars should pass when minLength is 0, got error: %v", err)
	}
}

func TestValidationErrors(t *testing.T) {
	v := validator.NewValidator(8)

	input := validator.RegisterInput{
		Email:    "invalid",
		Password: "short",
	}
	errs := v.ValidateRegisterInput(input)

	if !errs.HasErrors() {
		t.Error("Should have errors")
	}

	errStr := errs.Error()
	if errStr == "" {
		t.Error("Error string should not be empty")
	}
}

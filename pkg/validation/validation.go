package validation

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go-web-app/pkg/errors"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground validator
type Validator struct {
	validate *validator.Validate
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	validate := validator.New()

	// Register custom validators
	registerCustomValidators(validate)

	// Use JSON tag names for field names
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	return &Validator{
		validate: validate,
	}
}

// ValidateStruct validates a struct and returns validation errors
func (v *Validator) ValidateStruct(s interface{}) error {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	var validationErrors []errors.ValidationError

	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		tag := err.Tag()
		param := err.Param()
		value := err.Value()

		message := getErrorMessage(tag, field, param, value)
		validationErrors = append(validationErrors, errors.ValidationError{
			Field:   field,
			Message: message,
			Value:   value,
		})
	}

	return errors.NewValidationErrors(validationErrors...)
}

// ValidateVar validates a single variable
func (v *Validator) ValidateVar(field interface{}, tag string) error {
	return v.validate.Var(field, tag)
}

// RegisterValidation registers a custom validation function
func (v *Validator) RegisterValidation(tag string, fn validator.Func) error {
	return v.validate.RegisterValidation(tag, fn)
}

// registerCustomValidators registers custom validation functions
func registerCustomValidators(validate *validator.Validate) {
	// Password strength validator
	validate.RegisterValidation("password", validatePassword)

	// Phone number validator
	validate.RegisterValidation("phone", validatePhone)

	// Username validator
	validate.RegisterValidation("username", validateUsername)

	// Date format validator
	validate.RegisterValidation("date", validateDate)

	// UUID validator
	validate.RegisterValidation("uuid", validateUUID)

	// Slug validator
	validate.RegisterValidation("slug", validateSlug)

	// Color hex validator
	validate.RegisterValidation("color", validateColor)

	// JSON validator
	validate.RegisterValidation("json", validateJSON)

	// Base64 validator
	validate.RegisterValidation("base64", validateBase64)

	// Credit card validator
	validate.RegisterValidation("creditcard", validateCreditCard)
}

// Custom validation functions

// validatePassword validates password strength
func validatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	// Minimum 8 characters
	if len(password) < 8 {
		return false
	}

	// Must contain at least one uppercase letter
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	if !hasUpper {
		return false
	}

	// Must contain at least one lowercase letter
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	if !hasLower {
		return false
	}

	// Must contain at least one digit
	hasDigit := regexp.MustCompile(`\d`).MatchString(password)
	if !hasDigit {
		return false
	}

	// Must contain at least one special character
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)
	if !hasSpecial {
		return false
	}

	return true
}

// validatePhone validates phone number format
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()

	// Remove all non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(phone, "")

	// Check if it's a valid length (10-15 digits)
	return len(digits) >= 10 && len(digits) <= 15
}

// validateUsername validates username format
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()

	// Username must be 3-30 characters, alphanumeric and underscores only
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]{3,30}$`, username)
	return matched
}

// validateDate validates date format
func validateDate(fl validator.FieldLevel) bool {
	date := fl.Field().String()
	param := fl.Param()

	layout := "2006-01-02" // Default layout
	if param != "" {
		layout = param
	}

	_, err := time.Parse(layout, date)
	return err == nil
}

// validateUUID validates UUID format
func validateUUID(fl validator.FieldLevel) bool {
	uuid := fl.Field().String()

	// UUID v4 pattern
	pattern := `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`
	matched, _ := regexp.MatchString(pattern, uuid)
	return matched
}

// validateSlug validates URL slug format
func validateSlug(fl validator.FieldLevel) bool {
	slug := fl.Field().String()

	// Slug pattern: lowercase letters, numbers, and hyphens
	pattern := `^[a-z0-9]+(?:-[a-z0-9]+)*$`
	matched, _ := regexp.MatchString(pattern, slug)
	return matched
}

// validateColor validates hex color format
func validateColor(fl validator.FieldLevel) bool {
	color := fl.Field().String()

	// Hex color pattern
	pattern := `^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$`
	matched, _ := regexp.MatchString(pattern, color)
	return matched
}

// validateJSON validates JSON format
func validateJSON(fl validator.FieldLevel) bool {
	jsonStr := fl.Field().String()

	// Try to parse as JSON
	var js interface{}
	return json.Unmarshal([]byte(jsonStr), &js) == nil
}

// validateBase64 validates base64 format
func validateBase64(fl validator.FieldLevel) bool {
	str := fl.Field().String()

	// Base64 pattern
	pattern := `^[A-Za-z0-9+/]*={0,2}$`
	matched, _ := regexp.MatchString(pattern, str)
	return matched && len(str)%4 == 0
}

// validateCreditCard validates credit card number using Luhn algorithm
func validateCreditCard(fl validator.FieldLevel) bool {
	cardNumber := fl.Field().String()

	// Remove spaces and hyphens
	cardNumber = regexp.MustCompile(`[\s-]`).ReplaceAllString(cardNumber, "")

	// Check if all characters are digits
	if !regexp.MustCompile(`^\d+$`).MatchString(cardNumber) {
		return false
	}

	// Check length (13-19 digits)
	if len(cardNumber) < 13 || len(cardNumber) > 19 {
		return false
	}

	// Luhn algorithm
	return luhnCheck(cardNumber)
}

// luhnCheck implements the Luhn algorithm for credit card validation
func luhnCheck(cardNumber string) bool {
	var sum int
	alternate := false

	// Process digits from right to left
	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(cardNumber[i]))

		if alternate {
			digit *= 2
			if digit > 9 {
				digit = (digit % 10) + 1
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// getErrorMessage returns a human-readable error message for validation errors
func getErrorMessage(tag, field, param string, value interface{}) string {
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", field, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", field, param)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "uri":
		return fmt.Sprintf("%s must be a valid URI", field)
	case "alpha":
		return fmt.Sprintf("%s must contain only alphabetic characters", field)
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", field)
	case "numeric":
		return fmt.Sprintf("%s must be a valid number", field)
	case "hexadecimal":
		return fmt.Sprintf("%s must be a valid hexadecimal", field)
	case "hexcolor":
		return fmt.Sprintf("%s must be a valid hex color", field)
	case "rgb":
		return fmt.Sprintf("%s must be a valid RGB color", field)
	case "rgba":
		return fmt.Sprintf("%s must be a valid RGBA color", field)
	case "hsl":
		return fmt.Sprintf("%s must be a valid HSL color", field)
	case "hsla":
		return fmt.Sprintf("%s must be a valid HSLA color", field)
	case "json":
		return fmt.Sprintf("%s must be valid JSON", field)
	case "jwt":
		return fmt.Sprintf("%s must be a valid JWT token", field)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "uuid3":
		return fmt.Sprintf("%s must be a valid UUID v3", field)
	case "uuid4":
		return fmt.Sprintf("%s must be a valid UUID v4", field)
	case "uuid5":
		return fmt.Sprintf("%s must be a valid UUID v5", field)
	case "ascii":
		return fmt.Sprintf("%s must contain only ASCII characters", field)
	case "printascii":
		return fmt.Sprintf("%s must contain only printable ASCII characters", field)
	case "multibyte":
		return fmt.Sprintf("%s must contain multibyte characters", field)
	case "datauri":
		return fmt.Sprintf("%s must be a valid data URI", field)
	case "latitude":
		return fmt.Sprintf("%s must be a valid latitude", field)
	case "longitude":
		return fmt.Sprintf("%s must be a valid longitude", field)
	case "ssn":
		return fmt.Sprintf("%s must be a valid SSN", field)
	case "ipv4":
		return fmt.Sprintf("%s must be a valid IPv4 address", field)
	case "ipv6":
		return fmt.Sprintf("%s must be a valid IPv6 address", field)
	case "ip":
		return fmt.Sprintf("%s must be a valid IP address", field)
	case "cidr":
		return fmt.Sprintf("%s must be a valid CIDR", field)
	case "cidrv4":
		return fmt.Sprintf("%s must be a valid CIDR v4", field)
	case "cidrv6":
		return fmt.Sprintf("%s must be a valid CIDR v6", field)
	case "tcp_addr":
		return fmt.Sprintf("%s must be a valid TCP address", field)
	case "tcp4_addr":
		return fmt.Sprintf("%s must be a valid TCP v4 address", field)
	case "tcp6_addr":
		return fmt.Sprintf("%s must be a valid TCP v6 address", field)
	case "udp_addr":
		return fmt.Sprintf("%s must be a valid UDP address", field)
	case "udp4_addr":
		return fmt.Sprintf("%s must be a valid UDP v4 address", field)
	case "udp6_addr":
		return fmt.Sprintf("%s must be a valid UDP v6 address", field)
	case "ip_addr":
		return fmt.Sprintf("%s must be a valid IP address", field)
	case "ip4_addr":
		return fmt.Sprintf("%s must be a valid IPv4 address", field)
	case "ip6_addr":
		return fmt.Sprintf("%s must be a valid IPv6 address", field)
	case "unix_addr":
		return fmt.Sprintf("%s must be a valid Unix address", field)
	case "mac":
		return fmt.Sprintf("%s must be a valid MAC address", field)
	case "hostname":
		return fmt.Sprintf("%s must be a valid hostname", field)
	case "hostname_rfc1123":
		return fmt.Sprintf("%s must be a valid hostname (RFC 1123)", field)
	case "fqdn":
		return fmt.Sprintf("%s must be a valid FQDN", field)
	case "password":
		return fmt.Sprintf("%s must be at least 8 characters long and contain uppercase, lowercase, digit, and special character", field)
	case "phone":
		return fmt.Sprintf("%s must be a valid phone number", field)
	case "username":
		return fmt.Sprintf("%s must be 3-30 characters long and contain only letters, numbers, and underscores", field)
	case "date":
		if param != "" {
			return fmt.Sprintf("%s must be a valid date in format %s", field, param)
		}
		return fmt.Sprintf("%s must be a valid date in format YYYY-MM-DD", field)
	case "slug":
		return fmt.Sprintf("%s must be a valid URL slug", field)
	case "color":
		return fmt.Sprintf("%s must be a valid hex color", field)
	case "base64":
		return fmt.Sprintf("%s must be valid base64", field)
	case "creditcard":
		return fmt.Sprintf("%s must be a valid credit card number", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// Common validation rules

// Rules contains common validation rule sets
var Rules = struct {
	Email    string
	Password string
	Phone    string
	Username string
	Name     string
	URL      string
	UUID     string
	Date     string
	Slug     string
	Color    string
}{
	Email:    "required,email",
	Password: "required,password",
	Phone:    "required,phone",
	Username: "required,username",
	Name:     "required,min=2,max=50",
	URL:      "required,url",
	UUID:     "required,uuid",
	Date:     "required,date",
	Slug:     "required,slug",
	Color:    "required,color",
}

// Utility functions

// IsEmail checks if a string is a valid email
func IsEmail(email string) bool {
	validator := NewValidator()
	return validator.ValidateVar(email, "email") == nil
}

// IsPhone checks if a string is a valid phone number
func IsPhone(phone string) bool {
	validator := NewValidator()
	return validator.ValidateVar(phone, "phone") == nil
}

// IsURL checks if a string is a valid URL
func IsURL(url string) bool {
	validator := NewValidator()
	return validator.ValidateVar(url, "url") == nil
}

// IsUUID checks if a string is a valid UUID
func IsUUID(uuid string) bool {
	validator := NewValidator()
	return validator.ValidateVar(uuid, "uuid") == nil
}

// IsJSON checks if a string is valid JSON
func IsJSON(jsonStr string) bool {
	validator := NewValidator()
	return validator.ValidateVar(jsonStr, "json") == nil
}

package domain

import (
	"errors"
	"net/mail"
	"regexp"
	"time"

	"github.com/google/uuid"
)

type UserType int

const (
	UserTypeDonor UserType = iota + 1
	UserTypeReceiver
	UserTypeAdmin
)

var userTypeNames = map[UserType]string{
	UserTypeDonor:    "donor",
	UserTypeReceiver: "receiver",
	UserTypeAdmin:    "admin",
}

var userTypeValues = map[string]UserType{
	"donor":    UserTypeDonor,
	"receiver": UserTypeReceiver,
	"admin":    UserTypeAdmin,
}

var (
	ErrEmailRequired    = errors.New("email is required")
	ErrInvalidEmail     = errors.New("invalid email format")
	ErrPasswordRequired = errors.New("password is required")
	ErrWeakPassword     = errors.New("password must be at least 8 characters with uppercase, lowercase, number, and special character")
	ErrNameRequired     = errors.New("name is required")
	ErrPhoneRequired    = errors.New("phone is required")
	ErrInvalidPhone     = errors.New("phone number must be exactly 11 digits")
	ErrInvalidUserType  = errors.New("user type must be donor, receiver, or admin")
)

const (
	MinPasswordLength = 8
	PhoneNumberLength = 11
)

var (
	uppercaseRegex = regexp.MustCompile(`[A-Z]`)
	lowercaseRegex = regexp.MustCompile(`[a-z]`)
	digitRegex     = regexp.MustCompile(`\d`)
	specialRegex   = regexp.MustCompile(`[\W_]`)
	phoneRegex     = regexp.MustCompile(`^[0-9]{11}$`)
)

type Location struct {
	Latitude  float64 `json:"latitude" gorm:"default:0"`
	Longitude float64 `json:"longitude" gorm:"default:0"`
	Address   string  `json:"address" gorm:"not null"`
}

type User struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null"`
	Password  string    `json:"password" gorm:"not null"`
	Name      string    `json:"name" gorm:"not null"`
	Phone     string    `json:"phone" gorm:"not null"`
	Location  Location  `json:"location" gorm:"embedded;embeddedPrefix:location_"`
	Verified  bool      `json:"verified" gorm:"default:false"`
	Rating    float64   `json:"rating" gorm:"default:0"`
	UserType  UserType  `json:"type" gorm:"type:user_type;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (u *User) Validate() error {
	if err := u.validateEmail(); err != nil {
		return err
	}
	if err := u.validatePassword(); err != nil {
		return err
	}
	if err := u.validateName(); err != nil {
		return err
	}
	if err := u.validatePhone(); err != nil {
		return err
	}
	return u.validateUserType()
}

func (u *User) validateEmail() error {
	if u.Email == "" {
		return ErrEmailRequired
	}
	if _, err := mail.ParseAddress(u.Email); err != nil {
		return ErrInvalidEmail
	}
	return nil
}

func (u *User) validatePassword() error {
	if u.Password == "" {
		return ErrPasswordRequired
	}

	if len(u.Password) < MinPasswordLength {
		return ErrWeakPassword
	}

	if !uppercaseRegex.MatchString(u.Password) ||
		!lowercaseRegex.MatchString(u.Password) ||
		!digitRegex.MatchString(u.Password) ||
		!specialRegex.MatchString(u.Password) {
		return ErrWeakPassword
	}

	return nil
}

func (u *User) validateName() error {
	if u.Name == "" {
		return ErrNameRequired
	}
	return nil
}

func (u *User) validatePhone() error {
	if u.Phone == "" {
		return ErrPhoneRequired
	}
	if !phoneRegex.MatchString(u.Phone) {
		return ErrInvalidPhone
	}
	return nil
}

func (u *User) validateUserType() error {
	if !u.UserType.IsValid() {
		return ErrInvalidUserType
	}
	return nil
}

func (ut UserType) IsValid() bool {
	_, exists := userTypeNames[ut]
	return exists
}

func (ut UserType) String() string {
	if name, exists := userTypeNames[ut]; exists {
		return name
	}
	return ""
}

func ParseUserType(value string) (UserType, error) {
	if userType, exists := userTypeValues[value]; exists {
		return userType, nil
	}
	return 0, ErrInvalidUserType
}

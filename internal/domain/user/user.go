package user

import (
	"fmt"
	"time"
)

// UserID представляє унікальний ідентифікатор користувача
type UserID string

// TelegramID є Value Object для Telegram ID користувача
type TelegramID struct {
	value int64
}

// NewTelegramID створює новий TelegramID з валідацією
func NewTelegramID(id int64) (*TelegramID, error) {
	if id <= 0 {
		return nil, fmt.Errorf("telegram ID must be positive")
	}
	return &TelegramID{value: id}, nil
}

// Value повертає значення TelegramID
func (t *TelegramID) Value() int64 {
	return t.value
}

// String повертає рядкове представлення TelegramID
func (t *TelegramID) String() string {
	return fmt.Sprintf("%d", t.value)
}

// Timezone є Value Object для налаштування часового поясу
type Timezone struct {
	value string
}

// NewTimezone створює новий Timezone з валідацією
func NewTimezone(name string) (*Timezone, error) {
	if name == "" {
		return nil, fmt.Errorf("timezone name cannot be empty")
	}
	// Перевірка існування часового поясу
	_, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone: %w", err)
	}

	// Зберігаємо назву, а не об'єкт локації
	return &Timezone{value: name}, nil
}

// Value повертає значення Timezone
func (t *Timezone) Value() string {
	return t.value
}

// LoadLocation повертає об'єкт Location для використання в коді
func (t *Timezone) LoadLocation() (*time.Location, error) {
	return time.LoadLocation(t.value)
}

// Language є Value Object для мови користувача
type Language struct {
	value string
}

// NewLanguage створює новий Language з валідацією
func NewLanguage(lang string) (*Language, error) {
	if lang == "" || len(lang) < 2 {
		return nil, fmt.Errorf("language must be at least 2 characters")
	}
	return &Language{value: lang}, nil
}

// Value повертає значення Language
func (l *Language) Value() string {
	return l.value
}

// OnboardingStatus є переліком станів онбордингу
type OnboardingStatus int

const (
	OnboardingNotStarted OnboardingStatus = iota
	OnboardingWelcomeSent
	OnboardingCommandsExplained
	OnboardingCompleted
)

// String повертає рядкове представлення статусу онбордингу
func (s OnboardingStatus) String() string {
	statuses := map[OnboardingStatus]string{
		OnboardingNotStarted:        "not_started",
		OnboardingWelcomeSent:       "welcome_sent",
		OnboardingCommandsExplained: "commands_explained",
		OnboardingCompleted:         "completed",
	}

	if status, ok := statuses[s]; ok {
		return status
	}
	return fmt.Sprintf("unknown_%d", s)
}

// User є сутністю користувача з приватними полями
type User struct {
	id         UserID
	telegramID *TelegramID
	name       string
	language   *Language
	timezone   *Timezone
	onboarding OnboardingStatus
	createdAt  time.Time
	updatedAt  time.Time
}

// NewUser створює нового користувача з валідацією даних
func NewUser(id UserID, telegramID int64, name string) (*User, error) {
	if id == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	tid, err := NewTelegramID(telegramID)
	if err != nil {
		return nil, fmt.Errorf("invalid telegram ID: %w", err)
	}

	now := time.Now()

	user := &User{
		id:         id,
		telegramID: tid,
		name:       name,
		onboarding: OnboardingNotStarted,
		createdAt:  now,
		updatedAt:  now,
	}

	return user, nil
}

// ID повертає ідентифікатор користувача
func (u *User) ID() UserID {
	return u.id
}

// TelegramID повертає Telegram ID користувача
func (u *User) TelegramID() *TelegramID {
	return u.telegramID
}

// Name повертає ім'я користувача
func (u *User) Name() string {
	return u.name
}

// Language повертає мову користувача
func (u *User) Language() *Language {
	return u.language
}

// Timezone повертає часовий пояс користувача
func (u *User) Timezone() *Timezone {
	return u.timezone
}

// OnboardingStatus повертає статус онбордингу
func (u *User) OnboardingStatus() OnboardingStatus {
	return u.onboarding
}

// CreatedAt повертає дату створення користувача
func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

// UpdatedAt повертає дату останнього оновлення користувача
func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// SetLanguage встановлює мову користувача з валідацією
func (u *User) SetLanguage(lang string) error {
	language, err := NewLanguage(lang)
	if err != nil {
		return fmt.Errorf("invalid language: %w", err)
	}

	u.language = language
	u.updatedAt = time.Now()
	return nil
}

// SetTimezone встановлює часовий пояс користувача з валідацією
func (u *User) SetTimezone(name string) error {
	timezone, err := NewTimezone(name)
	if err != nil {
		return fmt.Errorf("invalid timezone: %w", err)
	}

	u.timezone = timezone
	u.updatedAt = time.Now()
	return nil
}

// AdvanceOnboarding переходить до наступної стадії онбордингу
func (u *User) AdvanceOnboarding() error {
	switch u.onboarding {
	case OnboardingNotStarted:
		u.onboarding = OnboardingWelcomeSent
	case OnboardingWelcomeSent:
		u.onboarding = OnboardingCommandsExplained
	case OnboardingCommandsExplained:
		u.onboarding = OnboardingCompleted
	default:
		return fmt.Errorf("cannot advance from status %s", u.onboarding)
	}

	u.updatedAt = time.Now()
	return nil
}

// SetOnboardingStatus встановує конкретний статус онбордингу
func (u *User) SetOnboardingStatus(status OnboardingStatus) error {
	if status < OnboardingNotStarted || status > OnboardingCompleted {
		return fmt.Errorf("invalid onboarding status: %d", status)
	}

	u.onboarding = status
	u.updatedAt = time.Now()
	return nil
}

// IsOnboardingCompleted повертає true, якщо онбординг завершено
func (u *User) IsOnboardingCompleted() bool {
	return u.onboarding == OnboardingCompleted
}

// CanAdvanceOnboarding повертає true, якщо користувач може перейти до наступної стадії
func (u *User) CanAdvanceOnboarding() bool {
	switch u.onboarding {
	case OnboardingNotStarted, OnboardingWelcomeSent, OnboardingCommandsExplained:
		return true
	default:
		return false
	}
}

// UpdateName оновлює ім'я користувача
func (u *User) UpdateName(name string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}

	u.name = name
	u.updatedAt = time.Now()
	return nil
}

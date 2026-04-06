package user

import "context"

// Repository визначає контракт для доступу до даних користувачів
type Repository interface {
	// Save зберігає або оновлює користувача
	Save(ctx context.Context, user *User) error

	// FindByID знаходить користувача за ідентифікатором
	FindByID(ctx context.Context, id UserID) (*User, error)

	// FindByTelegramID знаходить користувача за Telegram ID
	FindByTelegramID(ctx context.Context, telegramID int64) (*User, error)

	// ListAll повертає всіх користувачів
	ListAll(ctx context.Context) ([]*User, error)

	// Exists перевиряє існування користувача за ідентифікатором
	Exists(ctx context.Context, id UserID) (bool, error)

	// Delete видаляє користувача за ідентифікатором
	Delete(ctx context.Context, id UserID) error

	// UpdateOnboardingStatus оновлює статус онбордингу
	UpdateOnboardingStatus(ctx context.Context, id UserID, status OnboardingStatus) error
}

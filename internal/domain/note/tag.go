package note

import (
	"context"
	"fmt"
	"strings"
)

// TagName є Value Object для назви тегу
type TagName struct {
	value string
}

// NewTag створює новий Tag з валідацією
func NewTag(name string) (*TagName, error) {
	if name == "" {
		return nil, fmt.Errorf("tag name cannot be empty")
	}

	cleaned := strings.TrimSpace(name)
	if len(cleaned) < 1 || len(cleaned) > 50 {
		return nil, fmt.Errorf("tag name must be between 1 and 50 characters")
	}

	// Перевірка на допустимі символи (лише літери, цифри, дефіси та підкреслення)
	for _, r := range name {
		isValid := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-'
		if !isValid {
			return nil, fmt.Errorf("tag name contains invalid characters: %c", r)
		}
	}

	return &TagName{value: strings.ToLower(cleaned)}, nil
}

// Value повертає значення TagName
func (t *TagName) Value() string {
	return t.value
}

// String повертає рядкове представлення TagName
func (t *TagName) String() string {
	return t.value
}

// Equal перевіряє рівність двох тегів (без урахування регістру)
func (t *TagName) Equal(other *TagName) bool {
	if other == nil {
		return false
	}
	return strings.EqualFold(t.value, other.value)
}

// Tag є Value Object для представлення тегу в нотатці
type Tag struct {
	name *TagName
	id   string // Унікальний ідентифікатор тега (генерується при збереженні)
}

// NewTag створює новий об'єкт Tag
func NewTagWithName(name string) (*Tag, error) {
	tagName, err := NewTag(name)
	if err != nil {
		return nil, fmt.Errorf("invalid tag name: %w", err)
	}

	return &Tag{
		name: tagName,
		id:   "", // ID буде встановлено при збереженні
	}, nil
}

// NewTagWithID створює новий об'єкт Tag з ідентифікатором
func NewTagWithID(id string, name string) (*Tag, error) {
	tagName, err := NewTag(name)
	if err != nil {
		return nil, fmt.Errorf("invalid tag name: %w", err)
	}

	return &Tag{
		name: tagName,
		id:   id,
	}, nil
}

// Name повертає назву тегу
func (t *Tag) Name() *TagName {
	if t == nil {
		return nil
	}
	return t.name
}

// ID повертає ідентифікатор тегу
func (t *Tag) ID() string {
	if t == nil {
		return ""
	}
	return t.id
}

// SetID встановлює ідентифікатор тегу
func (t *Tag) SetID(id string) {
	if t != nil {
		t.id = id
	}
}

// IsNew повертає true, якщо тег ще не збережений у базі даних
func (t *Tag) IsNew() bool {
	return t == nil || t.id == ""
}

// Tags є колекцією тегів для нотатки
type Tags []*Tag

// NewTags створює нову колекцію тегів з валідацією
func NewTags(names []string) (Tags, error) {
	tags := make(Tags, 0, len(names))

	for _, name := range names {
		tag, err := NewTagWithName(name)
		if err != nil {
			return nil, fmt.Errorf("invalid tag '%s': %w", name, err)
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

// FindByName знаходить тег за назвою (без урахування регістру)
func (t Tags) FindByName(name string) *Tag {
	for _, tag := range t {
		if tag.name != nil && strings.EqualFold(tag.name.value, name) {
			return tag
		}
	}
	return nil
}

// Has перевіряє наявність тегу в колекції за назвою
func (t Tags) Has(name string) bool {
	return t.FindByName(name) != nil
}

// Unique повертає унікальні теги з колекції
func (t Tags) Unique() Tags {
	seen := make(map[string]bool)
	result := make(Tags, 0, len(t))

	for _, tag := range t {
		if tag.name == nil {
			continue
		}
		key := strings.ToLower(tag.name.value)
		if !seen[key] {
			seen[key] = true
			result = append(result, tag)
		}
	}

	return result
}

// Count повертає кількість тегів в колекції
func (t Tags) Count() int {
	count := 0
	for _, tag := range t {
		if tag != nil && tag.name != nil {
			count++
		}
	}
	return count
}

// Names повертає список назв тегів як рядків
func (t Tags) Names() []string {
	result := make([]string, 0, t.Count())
	for _, tag := range t {
		if tag != nil && tag.name != nil {
			result = append(result, tag.name.value)
		}
	}
	return result
}

// TagRepository є інтерфейсом для роботи з тегами
type TagRepository interface {
	// Save зберігає або оновлює тег
	Save(ctx context.Context, tag *Tag) error

	// FindByID знаходить тег за ідентифікатором
	FindByID(ctx context.Context, id string) (*Tag, error)

	// FindByName знаходить тег за назвою (case-insensitive)
	FindByName(ctx context.Context, name string) (*Tag, error)

	// ListAll повертає всі теги
	ListAll(ctx context.Context) ([]*Tag, error)

	// Delete видаляє тег за ідентифікатором
	Delete(ctx context.Context, id string) error

	// Exists перевіряє існування тегу
	Exists(ctx context.Context, id string) (bool, error)
}

package user

import (
	"strings"
	"testing"
	"time"
)

func TestNewTelegramID(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		wantErr bool
	}{
		{"valid id", 12345, false},
		{"minimum valid id", 1, false},
		{"zero id", 0, true},
		{"negative id", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTelegramID(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTelegramID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Value() != tt.id {
				t.Errorf("Value() = %v, want %v", got.Value(), tt.id)
			}
		})
	}
}

func TestTelegramID_String(t *testing.T) {
	tid, _ := NewTelegramID(12345)
	if tid.String() != "12345" {
		t.Errorf("String() = %v, want 12345", tid.String())
	}
}

func TestNewTimezone(t *testing.T) {
	tests := []struct {
		name    string
		tz      string
		wantErr bool
	}{
		{"valid timezone", "Europe/Kyiv", false},
		{"valid UTC", "UTC", false},
		{"valid US timezone", "America/New_York", false},
		{"valid Asia timezone", "Asia/Tokyo", false},
		{"empty timezone", "", true},
		{"invalid timezone", "Invalid/Zone", true},
		{"random string", "foo", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTimezone(tt.tz)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTimezone() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Value() != tt.tz {
				t.Errorf("Value() = %v, want %v", got.Value(), tt.tz)
			}
		})
	}
}

func TestTimezone_LoadLocation(t *testing.T) {
	tz, _ := NewTimezone("UTC")
	loc, err := tz.LoadLocation()
	if err != nil {
		t.Fatalf("LoadLocation() error = %v", err)
	}
	if loc == nil {
		t.Error("LoadLocation() returned nil")
	}
	if loc.String() != "UTC" {
		t.Errorf("LoadLocation().String() = %v, want UTC", loc.String())
	}
}

func TestNewLanguage(t *testing.T) {
	tests := []struct {
		name    string
		lang    string
		wantErr bool
	}{
		{"valid language", "en", false},
		{"valid ukrainian", "uk", false},
		{"valid three chars", "eng", false},
		{"empty language", "", true},
		{"single char", "e", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewLanguage(tt.lang)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewLanguage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Value() != tt.lang {
				t.Errorf("Value() = %v, want %v", got.Value(), tt.lang)
			}
		})
	}
}

func TestOnboardingStatus_String(t *testing.T) {
	statuses := map[OnboardingStatus]string{
		OnboardingNotStarted:        "not_started",
		OnboardingWelcomeSent:       "welcome_sent",
		OnboardingCommandsExplained: "commands_explained",
		OnboardingCompleted:         "completed",
	}

	for s, want := range statuses {
		if got := s.String(); got != want {
			t.Errorf("OnboardingStatus(%d).String() = %v, want %v", s, got, want)
		}
	}

	unknown := OnboardingStatus(99)
	got := unknown.String()
	if got != "unknown_99" {
		t.Errorf("Unknown status String() = %v, want unknown_99", got)
	}

	negative := OnboardingStatus(-1)
	got = negative.String()
	if got != "unknown_-1" {
		t.Errorf("Negative status String() = %v, want unknown_-1", got)
	}
}

func TestNewUser(t *testing.T) {
	tests := []struct {
		name       string
		id         UserID
		telegramID int64
		username   string
		wantErr    bool
	}{
		{"valid user", "u1", 12345, "testuser", false},
		{"empty id", "", 12345, "testuser", true},
		{"invalid telegram id", "u1", -1, "testuser", true},
		{"zero telegram id", "u1", 0, "testuser", true},
		{"empty name", "u1", 12345, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewUser(tt.id, tt.telegramID, tt.username)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.ID() != tt.id {
					t.Errorf("ID() = %v, want %v", got.ID(), tt.id)
				}
				if got.TelegramID().Value() != tt.telegramID {
					t.Errorf("TelegramID() = %v, want %v", got.TelegramID().Value(), tt.telegramID)
				}
				if got.Name() != tt.username {
					t.Errorf("Name() = %v, want %v", got.Name(), tt.username)
				}
				if got.OnboardingStatus() != OnboardingNotStarted {
					t.Errorf("OnboardingStatus() = %v, want not_started", got.OnboardingStatus())
				}
				if got.Language() != nil {
					t.Error("Language() should be nil initially")
				}
				if got.Timezone() != nil {
					t.Error("Timezone() should be nil initially")
				}
				if !got.CanAdvanceOnboarding() {
					t.Error("New user should be able to advance onboarding")
				}
				if got.IsOnboardingCompleted() {
					t.Error("New user onboarding should not be completed")
				}
			}
		})
	}
}

func TestUser_SetLanguage(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")

	err := u.SetLanguage("en")
	if err != nil {
		t.Fatalf("SetLanguage() error = %v", err)
	}
	if u.Language().Value() != "en" {
		t.Errorf("Language() = %v, want en", u.Language().Value())
	}

	err = u.SetLanguage("")
	if err == nil {
		t.Error("SetLanguage() with empty string should fail")
	}
	if !strings.Contains(err.Error(), "invalid language") {
		t.Errorf("Error should contain 'invalid language', got: %v", err)
	}
}

func TestUser_SetLanguage_UpdatesTimestamp(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")
	before := u.UpdatedAt()

	time.Sleep(time.Millisecond)
	_ = u.SetLanguage("uk")

	if !u.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after SetLanguage")
	}
}

func TestUser_SetTimezone(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")

	err := u.SetTimezone("Europe/Kyiv")
	if err != nil {
		t.Fatalf("SetTimezone() error = %v", err)
	}
	if u.Timezone().Value() != "Europe/Kyiv" {
		t.Errorf("Timezone() = %v, want Europe/Kyiv", u.Timezone().Value())
	}

	err = u.SetTimezone("Invalid/Zone")
	if err == nil {
		t.Error("SetTimezone() with invalid timezone should fail")
	}
	if !strings.Contains(err.Error(), "invalid timezone") {
		t.Errorf("Error should contain 'invalid timezone', got: %v", err)
	}
}

func TestUser_SetTimezone_UpdatesTimestamp(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")
	before := u.UpdatedAt()

	time.Sleep(time.Millisecond)
	_ = u.SetTimezone("America/New_York")

	if !u.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after SetTimezone")
	}
}

func TestUser_AdvanceOnboarding(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")

	if !u.CanAdvanceOnboarding() {
		t.Error("Should be able to advance from NotStarted")
	}

	steps := []OnboardingStatus{OnboardingWelcomeSent, OnboardingCommandsExplained, OnboardingCompleted}
	for _, want := range steps {
		before := u.UpdatedAt()
		time.Sleep(time.Millisecond)

		err := u.AdvanceOnboarding()
		if err != nil {
			t.Fatalf("AdvanceOnboarding() error = %v", err)
		}
		if u.OnboardingStatus() != want {
			t.Errorf("OnboardingStatus() = %v, want %v", u.OnboardingStatus(), want)
		}
		if !u.UpdatedAt().After(before) {
			t.Error("UpdatedAt should change after AdvanceOnboarding")
		}
	}

	err := u.AdvanceOnboarding()
	if err == nil {
		t.Error("AdvanceOnboarding() should fail when already completed")
	}
	if !strings.Contains(err.Error(), "cannot advance") {
		t.Errorf("Error should contain 'cannot advance', got: %v", err)
	}
	if u.CanAdvanceOnboarding() {
		t.Error("Should not be able to advance when completed")
	}
}

func TestUser_CanAdvanceOnboarding_EachStatus(t *testing.T) {
	tests := []struct {
		name   string
		status OnboardingStatus
		want   bool
	}{
		{"not_started", OnboardingNotStarted, true},
		{"welcome_sent", OnboardingWelcomeSent, true},
		{"commands_explained", OnboardingCommandsExplained, true},
		{"completed", OnboardingCompleted, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _ := NewUser("u1", 12345, "test")
			_ = u.SetOnboardingStatus(tt.status)

			got := u.CanAdvanceOnboarding()
			if got != tt.want {
				t.Errorf("CanAdvanceOnboarding() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_SetOnboardingStatus(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")

	err := u.SetOnboardingStatus(OnboardingCompleted)
	if err != nil {
		t.Fatalf("SetOnboardingStatus() error = %v", err)
	}
	if !u.IsOnboardingCompleted() {
		t.Error("IsOnboardingCompleted() should return true")
	}

	err = u.SetOnboardingStatus(OnboardingStatus(99))
	if err == nil {
		t.Error("SetOnboardingStatus() with invalid status should fail")
	}

	err = u.SetOnboardingStatus(OnboardingStatus(-1))
	if err == nil {
		t.Error("SetOnboardingStatus() with negative status should fail")
	}
}

func TestUser_SetOnboardingStatus_UpdatesTimestamp(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")
	before := u.UpdatedAt()

	time.Sleep(time.Millisecond)
	_ = u.SetOnboardingStatus(OnboardingWelcomeSent)

	if !u.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after SetOnboardingStatus")
	}
}

func TestUser_IsOnboardingCompleted(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")

	if u.IsOnboardingCompleted() {
		t.Error("New user onboarding should not be completed")
	}

	_ = u.SetOnboardingStatus(OnboardingCompleted)
	if !u.IsOnboardingCompleted() {
		t.Error("Onboarding should be completed after setting status")
	}
}

func TestUser_UpdateName(t *testing.T) {
	u, _ := NewUser("u1", 12345, "old")

	err := u.UpdateName("new")
	if err != nil {
		t.Fatalf("UpdateName() error = %v", err)
	}
	if u.Name() != "new" {
		t.Errorf("Name() = %v, want new", u.Name())
	}

	err = u.UpdateName("")
	if err == nil {
		t.Error("UpdateName() with empty string should fail")
	}
	if !strings.Contains(err.Error(), "name cannot be empty") {
		t.Errorf("Error should contain 'name cannot be empty', got: %v", err)
	}
}

func TestUser_UpdateName_UpdatesTimestamp(t *testing.T) {
	u, _ := NewUser("u1", 12345, "old")
	before := u.UpdatedAt()

	time.Sleep(time.Millisecond)
	_ = u.UpdateName("new")

	if !u.UpdatedAt().After(before) {
		t.Error("UpdatedAt should change after UpdateName")
	}
}

func TestUser_Timestamps(t *testing.T) {
	before := time.Now()
	u, _ := NewUser("u1", 12345, "test")
	after := time.Now()

	if u.CreatedAt().Before(before) || u.CreatedAt().After(after) {
		t.Error("CreatedAt should be within test execution time")
	}
	if u.UpdatedAt().Before(before) || u.UpdatedAt().After(after) {
		t.Error("UpdatedAt should be within test execution time")
	}
}

func TestUser_CreatedAtEqualsUpdatedAt(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")

	if !u.CreatedAt().Equal(u.UpdatedAt()) {
		t.Error("CreatedAt and UpdatedAt should be equal for new user")
	}
}

func TestUser_SetLanguage_ChangesExisting(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")
	_ = u.SetLanguage("en")

	_ = u.SetLanguage("uk")
	if u.Language().Value() != "uk" {
		t.Errorf("Language() = %v, want uk", u.Language().Value())
	}
}

func TestUser_SetTimezone_ChangesExisting(t *testing.T) {
	u, _ := NewUser("u1", 12345, "test")
	_ = u.SetTimezone("UTC")

	_ = u.SetTimezone("Europe/Kyiv")
	if u.Timezone().Value() != "Europe/Kyiv" {
		t.Errorf("Timezone() = %v, want Europe/Kyiv", u.Timezone().Value())
	}
}

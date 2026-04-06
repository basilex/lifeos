package note

import (
	"testing"
)

func TestNewTag(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid lowercase", "work", false},
		{"valid uppercase", "WORK", false},
		{"valid mixed case", "WoRk", false},
		{"valid with numbers", "work2024", false},
		{"valid with hyphen", "my-tag", false},
		{"valid with underscore", "my_tag", false},
		{"valid single char", "a", false},
		{"valid single digit", "1", false},
		{"empty tag", "", true},
		{"with space", "my tag", true},
		{"with special char", "my@tag", true},
		{"with slash", "my/tag", true},
		{"with dot", "my.tag", true},
		{"too long", "this-is-a-very-long-tag-name-that-exceeds-fifty-characters-limit", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTag(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTag() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Value() == "" {
					t.Error("Tag value should not be empty")
				}
			}
		})
	}
}

func TestTagName_ValueAndString(t *testing.T) {
	tag, _ := NewTag("Work")
	if tag.Value() != "work" {
		t.Errorf("Value() = %v, want 'work' (lowercase)", tag.Value())
	}
	if tag.String() != "work" {
		t.Errorf("String() = %v, want 'work'", tag.String())
	}
}

func TestTagName_Equal(t *testing.T) {
	tag1, _ := NewTag("work")
	tag2, _ := NewTag("WORK")
	tag3, _ := NewTag("personal")

	if !tag1.Equal(tag2) {
		t.Error("Tags should be equal case-insensitively")
	}
	if tag1.Equal(tag3) {
		t.Error("Different tags should not be equal")
	}
	if tag1.Equal(nil) {
		t.Error("Tag should not equal nil")
	}
}

func TestNewTagWithName(t *testing.T) {
	tag, err := NewTagWithName("work")
	if err != nil {
		t.Fatalf("NewTagWithName() error = %v", err)
	}
	if tag.Name().Value() != "work" {
		t.Errorf("Name().Value() = %v, want 'work'", tag.Name().Value())
	}
	if tag.ID() != "" {
		t.Error("New tag ID should be empty")
	}

	_, err = NewTagWithName("")
	if err == nil {
		t.Error("NewTagWithName() with empty name should fail")
	}
}

func TestNewTagWithID(t *testing.T) {
	tag, err := NewTagWithID("tag_1", "work")
	if err != nil {
		t.Fatalf("NewTagWithID() error = %v", err)
	}
	if tag.ID() != "tag_1" {
		t.Errorf("ID() = %v, want 'tag_1'", tag.ID())
	}
	if tag.Name().Value() != "work" {
		t.Errorf("Name().Value() = %v, want 'work'", tag.Name().Value())
	}
}

func TestTag_SetID(t *testing.T) {
	tag, _ := NewTagWithName("work")
	tag.SetID("tag_1")
	if tag.ID() != "tag_1" {
		t.Errorf("ID() = %v, want 'tag_1'", tag.ID())
	}
}

func TestTag_IsNew(t *testing.T) {
	tag, _ := NewTagWithName("work")
	if !tag.IsNew() {
		t.Error("Tag should be new (no ID)")
	}

	tag.SetID("tag_1")
	if tag.IsNew() {
		t.Error("Tag should not be new after setting ID")
	}
}

func TestNilTag_Methods(t *testing.T) {
	var nilTag *Tag
	if nilTag.Name() != nil {
		t.Error("Nil tag Name() should return nil")
	}
	if nilTag.ID() != "" {
		t.Error("Nil tag ID() should return empty string")
	}
	if !nilTag.IsNew() {
		t.Error("Nil tag IsNew() should return true")
	}

	nilTag.SetID("test")
}

func TestNewTags(t *testing.T) {
	tags, err := NewTags([]string{"work", "urgent"})
	if err != nil {
		t.Fatalf("NewTags() error = %v", err)
	}
	if len(tags) != 2 {
		t.Errorf("len(tags) = %v, want 2", len(tags))
	}

	_, err = NewTags([]string{"valid", ""})
	if err == nil {
		t.Error("NewTags() with invalid tag should fail")
	}
}

func TestTags_FindByName(t *testing.T) {
	tags, _ := NewTags([]string{"work", "personal", "urgent"})

	found := tags.FindByName("work")
	if found == nil {
		t.Fatal("FindByName('work') returned nil")
	}
	if found.Name().Value() != "work" {
		t.Errorf("Found tag name = %v, want 'work'", found.Name().Value())
	}

	foundCase := tags.FindByName("WORK")
	if foundCase == nil {
		t.Fatal("FindByName('WORK') should find tag case-insensitively")
	}

	notFound := tags.FindByName("nonexistent")
	if notFound != nil {
		t.Error("FindByName('nonexistent') should return nil")
	}
}

func TestTags_Has(t *testing.T) {
	tags, _ := NewTags([]string{"work", "personal"})

	if !tags.Has("work") {
		t.Error("Tags should have 'work'")
	}
	if !tags.Has("WORK") {
		t.Error("Tags.Has should be case-insensitive")
	}
	if tags.Has("nonexistent") {
		t.Error("Tags should not have 'nonexistent'")
	}
}

func TestTags_Unique(t *testing.T) {
	t1, _ := NewTag("work")
	t2, _ := NewTag("WORK")
	t3, _ := NewTag("personal")
	tags := Tags{&Tag{name: t1}, &Tag{name: t2}, &Tag{name: t3}}

	unique := tags.Unique()
	if len(unique) != 2 {
		t.Errorf("Unique() length = %v, want 2", len(unique))
	}
}

func TestTags_Count(t *testing.T) {
	t1, _ := NewTag("work")
	t2, _ := NewTag("personal")
	tags := Tags{&Tag{name: t1}, &Tag{name: t2}}

	if tags.Count() != 2 {
		t.Errorf("Count() = %v, want 2", tags.Count())
	}

	emptyTags := Tags{}
	if emptyTags.Count() != 0 {
		t.Errorf("Empty tags Count() = %v, want 0", emptyTags.Count())
	}
}

func TestTags_Names(t *testing.T) {
	t1, _ := NewTag("work")
	t2, _ := NewTag("personal")
	tags := Tags{&Tag{name: t1}, &Tag{name: t2}}

	names := tags.Names()
	if len(names) != 2 {
		t.Fatalf("Names() length = %v, want 2", len(names))
	}
	if names[0] != "work" || names[1] != "personal" {
		t.Errorf("Names() = %v, want [work, personal]", names)
	}
}

func TestTags_NamesWithNilTags(t *testing.T) {
	tags := Tags{nil, &Tag{name: nil}}

	names := tags.Names()
	if len(names) != 0 {
		t.Errorf("Names() with nil tags should return empty, got %d items", len(names))
	}
}

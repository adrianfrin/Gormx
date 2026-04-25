package gormx

import "testing"

type auditFields struct {
	CreateAt int64 `gorm:"column:create_at;autoCreateTime"`
	UpdateAt int64 `gorm:"column:update_at;autoUpdateTime"`
}

type repoTestModel struct {
	auditFields
	ID   uint64 `gorm:"column:user_id;primaryKey"`
	Name string
}

type repoIDFallbackModel struct {
	ID   uint64
	Name string
}

func TestNewBaseRepoParsesPrimaryKey(t *testing.T) {
	t.Parallel()

	repo := NewBaseRepo[repoTestModel](nil)
	if repo.StructName != "repoTestModel" {
		t.Fatalf("StructName = %q, want %q", repo.StructName, "repoTestModel")
	}
	if repo.PrimaryKey != "user_id" {
		t.Fatalf("PrimaryKey = %q, want %q", repo.PrimaryKey, "user_id")
	}
}

func TestNewBaseRepoSupportsPointerModel(t *testing.T) {
	t.Parallel()

	repo := NewBaseRepo[*repoIDFallbackModel](nil)
	if repo.StructName != "repoIDFallbackModel" {
		t.Fatalf("StructName = %q, want %q", repo.StructName, "repoIDFallbackModel")
	}
	if repo.PrimaryKey != "id" {
		t.Fatalf("PrimaryKey = %q, want %q", repo.PrimaryKey, "id")
	}
}

func TestDeleteAutoTimeRemovesStructAndColumnKeys(t *testing.T) {
	t.Parallel()

	repo := NewBaseRepo[repoTestModel](nil)
	updateData := map[string]any{
		"CreateAt":  "by struct field",
		"create_at": "by column",
		"UpdateAt":  "by struct field",
		"update_at": "by column",
		"Name":      "kept",
	}

	repo.deleteAutoTime(updateData)

	for _, key := range []string{"CreateAt", "create_at", "UpdateAt", "update_at"} {
		if _, ok := updateData[key]; ok {
			t.Fatalf("updateData still has auto time key %q", key)
		}
	}
	if got := updateData["Name"]; got != "kept" {
		t.Fatalf("Name = %v, want %q", got, "kept")
	}
}

func TestInt64ToInt32(t *testing.T) {
	t.Parallel()

	got, err := int64ToInt32(100)
	if err != nil {
		t.Fatalf("int64ToInt32 returned error: %v", err)
	}
	if got != 100 {
		t.Fatalf("int64ToInt32 = %d, want 100", got)
	}

	if _, err := int64ToInt32(1 << 31); err == nil {
		t.Fatal("int64ToInt32 overflow returned nil error")
	}
}

package gen

import (
	"path/filepath"
	"testing"
)

func TestPackageLoadsAreCached(t *testing.T) {
	t.Run("named type", func(t *testing.T) {
		first := loadNamedType("", "gorm.io/gorm", "Valuer")
		if first == nil {
			t.Fatalf("failed to load gorm.io/gorm.Valuer")
		}
		if second := loadNamedType("", "gorm.io/gorm", "Valuer"); second != first {
			t.Errorf("expected the second lookup to reuse the loaded package, got a fresh load")
		}
	})

	t.Run("named struct type", func(t *testing.T) {
		modRoot, err := filepath.Abs("../../examples")
		if err != nil {
			t.Fatalf("failed to get absolute path: %v", err)
		}
		first, err := loadNamedStructType(modRoot, "gorm.io/cli/gorm/examples/models", "BaseModel")
		if err != nil {
			t.Fatalf("failed to load models.BaseModel: %v", err)
		}
		second, err := loadNamedStructType(modRoot, "gorm.io/cli/gorm/examples/models", "BaseModel")
		if err != nil {
			t.Fatalf("failed to load models.BaseModel again: %v", err)
		}
		if second != first {
			t.Errorf("expected the second lookup to reuse the loaded package, got a fresh load")
		}
	})
}

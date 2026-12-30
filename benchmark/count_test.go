package benchmark

import (
	"context"
	"testing"

	"github.com/lontten/ldb/v2"
	"gorm.io/gorm"
)

func setupTest_BenchmarkCount(b *testing.B) {
	InsertUsers(listRows, b)

	b.Cleanup(func() {
		CleanUsers(b)
	})
}

func BenchmarkCount_ldb(b *testing.B) {
	setupTest_BenchmarkCount(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		n, err := ldb.Count[User](DB, ldb.W().Eq("age", listAge))
		if err != nil {
			b.Fatalf("count failed: %v", err)
		}
		if n != listRows {
			b.Fatalf("count failed: got %d", n)
		}
	}
}

func BenchmarkCount_gorm(b *testing.B) {
	setupTest_BenchmarkCount(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var n int64
		err := GDB.Model(&User{}).Where("age = ?", listAge).Count(&n).Error
		if err != nil {
			b.Fatalf("count failed: %v", err)
		}
		if n != listRows {
			b.Fatalf("count failed: got %d", n)
		}
	}
}

func BenchmarkCount_gormT(b *testing.B) {
	ctx := context.Background()
	setupTest_BenchmarkCount(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		n, err := gorm.G[User](GDB).Where("age = ?", listAge).Count(ctx, "*")
		if err != nil {
			b.Fatalf("count failed: %v", err)
		}
		if n != listRows {
			b.Fatalf("count failed: got %d", n)
		}
	}
}

func BenchmarkCount_xorm(b *testing.B) {
	setupTest_BenchmarkCount(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		n, err := XDB.NoAutoCondition().Where("age = ?", listAge).Count(&User{})
		if err != nil {
			b.Fatalf("count failed: %v", err)
		}
		if n != listRows {
			b.Fatalf("count failed: got %d", n)
		}
	}
}

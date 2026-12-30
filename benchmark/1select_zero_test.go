package benchmark

import (
	"context"
	"testing"

	"github.com/lontten/ldb/v2"
	"gorm.io/gorm"
)

func setupTest_BenchmarkSelect(b *testing.B) {
	InsertUsersZero(listRows, b)

	b.Cleanup(func() {
		CleanUsers(b)
	})
}

func BenchmarkSelect_ldb(b *testing.B) {
	setupTest_BenchmarkSelect(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		users, err := ldb.List[UserZero](DB, ldb.W().Eq("age", listAge), ldb.E().OrderBy("id").Limit(listLimit))
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
		if len(users) != listLimit {
			b.Fatalf("select failed: got %d rows", len(users))
		}
	}
}

func BenchmarkSelect_gorm(b *testing.B) {
	setupTest_BenchmarkSelect(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var users []UserZero
		err := GDB.Where("age = ?", listAge).Order("id ASC").Limit(listLimit).Find(&users).Error
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
		if len(users) != listLimit {
			b.Fatalf("select failed: got %d rows", len(users))
		}
	}
}

func BenchmarkSelect_gormT(b *testing.B) {
	ctx := context.Background()
	setupTest_BenchmarkSelect(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		users, err := gorm.G[UserZero](GDB).Where("age = ?", listAge).Order("id ASC").Limit(listLimit).Find(ctx)
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
		if len(users) != listLimit {
			b.Fatalf("select failed: got %d rows", len(users))
		}
	}
}

func BenchmarkSelect_xorm(b *testing.B) {
	setupTest_BenchmarkSelect(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var users []UserZero
		err := XDB.Where("age = ?", listAge).OrderBy("id ASC").Limit(listLimit).Find(&users)
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
		if len(users) != listLimit {
			b.Fatalf("select failed: got %d rows", len(users))
		}
	}
}

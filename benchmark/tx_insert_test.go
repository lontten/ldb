package benchmark

import (
	"context"
	"testing"

	"github.com/lontten/ldb/v2"
	"gorm.io/gorm"
)

func setupTest_BenchmarkTxInsert(b *testing.B) {
	CleanUsers(b)

	b.Cleanup(func() {
		CleanUsers(b)
	})
}

func BenchmarkTxInsert10_ldb(b *testing.B)  { benchTxInsertLdb(b, 10) }
func BenchmarkTxInsert100_ldb(b *testing.B) { benchTxInsertLdb(b, 100) }

func benchTxInsertLdb(b *testing.B, n int) {
	setupTest_BenchmarkTxInsert(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tx, err := DB.Begin()
		if err != nil {
			b.Fatalf("begin failed: %v", err)
		}
		for j := 0; j < n; j++ {
			user := User{Name: "tom", Age: 12}
			if _, err := ldb.Insert(tx, &user); err != nil {
				_ = tx.Rollback()
				b.Fatalf("insert failed: %v", err)
			}
		}
		if err := tx.Commit(); err != nil {
			b.Fatalf("commit failed: %v", err)
		}
	}
}

func BenchmarkTxInsert10_gorm(b *testing.B)  { benchTxInsertGorm(b, 10) }
func BenchmarkTxInsert100_gorm(b *testing.B) { benchTxInsertGorm(b, 100) }

func benchTxInsertGorm(b *testing.B, n int) {
	setupTest_BenchmarkTxInsert(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tx := GDB.Begin()
		if tx.Error != nil {
			b.Fatalf("begin failed: %v", tx.Error)
		}
		for j := 0; j < n; j++ {
			user := User{Name: "tom", Age: 12}
			if err := tx.Create(&user).Error; err != nil {
				_ = tx.Rollback()
				b.Fatalf("insert failed: %v", err)
			}
		}
		if err := tx.Commit().Error; err != nil {
			b.Fatalf("commit failed: %v", err)
		}
	}
}

func BenchmarkTxInsert10_gormT(b *testing.B)  { benchTxInsertGormT(b, 10) }
func BenchmarkTxInsert100_gormT(b *testing.B) { benchTxInsertGormT(b, 100) }

func benchTxInsertGormT(b *testing.B, n int) {
	ctx := context.Background()
	setupTest_BenchmarkTxInsert(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tx := GDB.Begin()
		if tx.Error != nil {
			b.Fatalf("begin failed: %v", tx.Error)
		}
		for j := 0; j < n; j++ {
			user := User{Name: "tom", Age: 12}
			if err := gorm.G[User](tx).Create(ctx, &user); err != nil {
				_ = tx.Rollback()
				b.Fatalf("insert failed: %v", err)
			}
		}
		if err := tx.Commit().Error; err != nil {
			b.Fatalf("commit failed: %v", err)
		}
	}
}

func BenchmarkTxInsert10_xorm(b *testing.B)  { benchTxInsertXorm(b, 10) }
func BenchmarkTxInsert100_xorm(b *testing.B) { benchTxInsertXorm(b, 100) }

func benchTxInsertXorm(b *testing.B, n int) {
	setupTest_BenchmarkTxInsert(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		session := XDB.NewSession()
		if err := session.Begin(); err != nil {
			_ = session.Close()
			b.Fatalf("begin failed: %v", err)
		}
		for j := 0; j < n; j++ {
			user := User{Name: "tom", Age: 12}
			if _, err := session.Insert(&user); err != nil {
				_ = session.Rollback()
				_ = session.Close()
				b.Fatalf("insert failed: %v", err)
			}
		}
		if err := session.Commit(); err != nil {
			_ = session.Close()
			b.Fatalf("commit failed: %v", err)
		}
		_ = session.Close()
	}
}

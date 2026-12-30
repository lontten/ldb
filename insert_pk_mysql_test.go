package ldb

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type insertPkRow struct {
	Id   int64
	Name string
}

func (insertPkRow) TableConf() *TableConfContext {
	return TableConf("t_insert_pk").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

type insertPkPtrRow struct {
	Id   *int64
	Name string
}

func (insertPkPtrRow) TableConf() *TableConfContext {
	return TableConf("t_insert_pk").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

type insertPkChild struct {
	Id       int64
	ParentId int64
	Name     string
}

func (insertPkChild) TableConf() *TableConfContext {
	return TableConf("t_insert_pk_child").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

var insertPkNameSeq atomic.Int64

func uniqueInsertPkName() string {
	return fmt.Sprintf("n%d", insertPkNameSeq.Add(1))
}

func mysqlInsertPKConf() (MysqlConf, bool) {
	host := os.Getenv("LDB_MYSQL_HOST")
	port := os.Getenv("LDB_MYSQL_PORT")
	dbName := os.Getenv("LDB_MYSQL_DB")
	user := os.Getenv("LDB_MYSQL_USER")
	if host == "" || port == "" || dbName == "" || user == "" {
		return MysqlConf{}, false
	}
	return MysqlConf{
		Host:     host,
		Port:     port,
		DbName:   dbName,
		User:     user,
		Password: os.Getenv("LDB_MYSQL_PWD"),
	}, true
}

func connectMysqlInsertPK(t *testing.T, pc *PoolConf) Engine {
	t.Helper()
	conf, ok := mysqlInsertPKConf()
	if !ok {
		t.Skip("LDB_MYSQL_* not set")
	}
	db, err := Connect(conf, pc)
	if err != nil {
		if os.Getenv("GITHUB_ACTIONS") != "" {
			t.Fatalf("mysql connect: %v", err)
		}
		t.Skipf("mysql connect: %v", err)
	}
	mustCreateInsertPkTables(t, db)
	return db
}

func mustCreateInsertPkTables(t *testing.T, db Engine) {
	t.Helper()
	_, err := Exec(db, `CREATE TABLE IF NOT EXISTS t_insert_pk (
		id BIGINT NOT NULL AUTO_INCREMENT,
		name VARCHAR(64) NOT NULL,
		PRIMARY KEY (id),
		UNIQUE KEY uk_name (name)
	)`)
	require.NoError(t, err)
	_, err = Exec(db, `CREATE TABLE IF NOT EXISTS t_insert_pk_child (
		id BIGINT NOT NULL AUTO_INCREMENT,
		parent_id BIGINT NOT NULL,
		name VARCHAR(64) NOT NULL,
		PRIMARY KEY (id),
		UNIQUE KEY uk_child_name (name)
	)`)
	require.NoError(t, err)
}

func cleanupInsertPkByName(t *testing.T, db Engine, names ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, name := range names {
			_, _ = Delete[insertPkRow](db, W().Eq("name", name))
			_, _ = Delete[insertPkChild](db, W().Eq("name", name))
		}
	})
}

func assertFilledEqualsDB(t *testing.T, db Engine, name string, filled int64) {
	t.Helper()
	require.Greater(t, filled, int64(0))

	byName, err := First[insertPkRow](db, W().Eq("name", name))
	require.NoError(t, err)
	require.NotNil(t, byName)
	require.Equal(t, filled, byName.Id)

	byId, err := First[insertPkRow](db, W().Eq("id", filled))
	require.NoError(t, err)
	require.NotNil(t, byId)
	require.Equal(t, name, byId.Name)
}

func TestMysqlInsertPK_single(t *testing.T) {
	db := connectMysqlInsertPK(t, nil)
	name := uniqueInsertPkName()
	cleanupInsertPkByName(t, db, name)

	row := insertPkRow{Name: name}
	num, err := Insert(db, &row)
	require.NoError(t, err)
	require.Equal(t, int64(1), num)
	assertFilledEqualsDB(t, db, name, row.Id)
}

func TestMysqlInsertPK_sameTxParentChild(t *testing.T) {
	db := connectMysqlInsertPK(t, nil)
	parentName := uniqueInsertPkName()
	childName := uniqueInsertPkName()
	cleanupInsertPkByName(t, db, parentName, childName)

	tx, err := db.Begin()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	parent := insertPkRow{Name: parentName}
	_, err = Insert(tx, &parent)
	require.NoError(t, err)
	require.Greater(t, parent.Id, int64(0))

	child := insertPkChild{ParentId: parent.Id, Name: childName}
	_, err = Insert(tx, &child)
	require.NoError(t, err)

	assertFilledEqualsDB(t, tx, parentName, parent.Id)

	gotChild, err := First[insertPkChild](tx, W().Eq("name", childName))
	require.NoError(t, err)
	require.NotNil(t, gotChild)
	require.Equal(t, parent.Id, gotChild.ParentId)

	require.NoError(t, tx.Commit())
	assertFilledEqualsDB(t, db, parentName, parent.Id)

	gotChild, err = First[insertPkChild](db, W().Eq("name", childName))
	require.NoError(t, err)
	require.NotNil(t, gotChild)
	require.Equal(t, parent.Id, gotChild.ParentId)
}

func TestMysqlInsertPK_sequential20(t *testing.T) {
	db := connectMysqlInsertPK(t, nil)
	const n = 20
	names := make([]string, n)
	for i := 0; i < n; i++ {
		names[i] = uniqueInsertPkName()
	}
	cleanupInsertPkByName(t, db, names...)

	seen := map[int64]struct{}{}
	for i := 0; i < n; i++ {
		row := insertPkRow{Name: names[i]}
		_, err := Insert(db, &row)
		require.NoError(t, err)
		assertFilledEqualsDB(t, db, names[i], row.Id)
		_, dup := seen[row.Id]
		require.False(t, dup, "duplicate filled id %d", row.Id)
		seen[row.Id] = struct{}{}
	}
	require.Len(t, seen, n)
}

func TestMysqlInsertPK_poolConcurrent(t *testing.T) {
	db := connectMysqlInsertPK(t, &PoolConf{MaxOpen: 4, MaxIdleCount: 4})
	const n = 20
	names := make([]string, n)
	for i := 0; i < n; i++ {
		names[i] = uniqueInsertPkName()
	}
	cleanupInsertPkByName(t, db, names...)

	type item struct {
		name string
		id   int64
		err  error
	}
	out := make([]item, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			row := insertPkRow{Name: names[i]}
			_, err := Insert(db, &row)
			out[i] = item{name: names[i], id: row.Id, err: err}
		}()
	}
	wg.Wait()

	seen := map[int64]struct{}{}
	for i := 0; i < n; i++ {
		require.NoError(t, out[i].err)
		assertFilledEqualsDB(t, db, out[i].name, out[i].id)
		_, dup := seen[out[i].id]
		require.False(t, dup, "duplicate filled id %d", out[i].id)
		seen[out[i].id] = struct{}{}
	}
	require.Len(t, seen, n)
}

func TestMysqlInsertPK_ptrInt64(t *testing.T) {
	db := connectMysqlInsertPK(t, nil)
	name := uniqueInsertPkName()
	cleanupInsertPkByName(t, db, name)

	row := insertPkPtrRow{Name: name}
	_, err := Insert(db, &row)
	require.NoError(t, err)
	require.NotNil(t, row.Id)
	require.Greater(t, *row.Id, int64(0))
	assertFilledEqualsDB(t, db, name, *row.Id)
}

func TestMysqlInsertPK_duplicateNameKeepsOldId(t *testing.T) {
	db := connectMysqlInsertPK(t, nil)
	name := uniqueInsertPkName()
	cleanupInsertPkByName(t, db, name)

	first := insertPkRow{Name: name}
	_, err := Insert(db, &first)
	require.NoError(t, err)
	assertFilledEqualsDB(t, db, name, first.Id)
	old := first.Id

	second := insertPkRow{Name: name}
	_, err = Insert(db, &second)
	require.Error(t, err)
	require.Equal(t, int64(0), second.Id)
	require.Equal(t, old, first.Id)
	assertFilledEqualsDB(t, db, name, old)
}

func TestMysqlInsertPK_rollback(t *testing.T) {
	as := assert.New(t)
	db := connectMysqlInsertPK(t, nil)
	name := uniqueInsertPkName()
	cleanupInsertPkByName(t, db, name)

	tx, err := db.Begin()
	require.NoError(t, err)

	row := insertPkRow{Name: name}
	_, err = Insert(tx, &row)
	require.NoError(t, err)
	require.Greater(t, row.Id, int64(0))
	filled := row.Id

	require.NoError(t, tx.Rollback())

	got, err := First[insertPkRow](db, W().Eq("name", name))
	require.NoError(t, err)
	as.Nil(got)
	as.Equal(filled, row.Id)
}

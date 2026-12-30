package ldb

import (
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

type insertPkPtrUser struct {
	Id   *int64
	Name string
}

func (insertPkPtrUser) TableConf() *TableConfContext {
	return TableConf("t_user").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

func TestInsertLastInsertId_ptrInt64(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnResult(sqlmock.NewResult(10, 1))

	var u = insertPkPtrUser{Name: "tom"}
	num, err := Insert(engine, &u, E().ShowSql())
	as.Nil(err)
	as.Equal(int64(1), num)
	as.NotNil(u.Id)
	as.Equal(int64(10), *u.Id)
}

func TestInsertLastInsertId_nonPointerDest(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnResult(sqlmock.NewResult(10, 1))

	var u = User{
		Id:   0,
		Name: "tom",
	}
	num, err := Insert(engine, u, E().ShowSql())
	as.Nil(err)
	as.Equal(int64(1), num)
	as.Equal(int64(0), u.Id)
}

func TestInsertLastInsertId_zeroSkipped(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnResult(sqlmock.NewResult(0, 1))

	var u = User{
		Id:   0,
		Name: "tom",
	}
	num, err := Insert(engine, &u, E().ShowSql())
	as.Nil(err)
	as.Equal(int64(1), num)
	as.Equal(int64(0), u.Id)
}

func TestInsertLastInsertId_execError(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnError(errors.New("exec failed"))

	var u = User{
		Id:   0,
		Name: "tom",
	}
	num, err := Insert(engine, &u, E().ShowSql())
	as.Error(err)
	as.Equal(int64(0), num)
	as.Equal(int64(0), u.Id)
}

func TestInsertLastInsertId_lastInsertIdError(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnResult(sqlmock.NewErrorResult(errors.New("last insert id failed")))

	var u = User{
		Id:   0,
		Name: "tom",
	}
	num, err := Insert(engine, &u, E().ShowSql())
	as.Error(err)
	as.Equal(int64(0), num)
	as.Equal(int64(0), u.Id)
}

func TestInsertLastInsertId_sequentialNotMixed(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnResult(sqlmock.NewResult(11, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("jerry").
		WillReturnResult(sqlmock.NewResult(22, 1))

	var a = User{Name: "tom"}
	num, err := Insert(engine, &a, E().ShowSql())
	as.Nil(err)
	as.Equal(int64(1), num)
	as.Equal(int64(11), a.Id)

	var b = User{Name: "jerry"}
	num, err = Insert(engine, &b, E().ShowSql())
	as.Nil(err)
	as.Equal(int64(1), num)
	as.Equal(int64(11), a.Id)
	as.Equal(int64(22), b.Id)
}

func TestInsertLastInsertId_trustsDriverValue(t *testing.T) {
	as := assert.New(t)
	db, mock, err := sqlmock.New()
	as.Nil(err, fmt.Sprintf("failed to open sqlmock database: %s", err))
	engine := MustConnectMock(db, &MysqlConf{})

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO t_user (name) VALUES (?);")).
		WithArgs("tom").
		WillReturnResult(sqlmock.NewResult(999, 1))

	var u = User{Name: "tom"}
	num, err := Insert(engine, &u, E().ShowSql())
	as.Nil(err)
	as.Equal(int64(1), num)
	as.Equal(int64(999), u.Id)
}

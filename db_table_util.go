//  Copyright 2025 lontten lontten@163.com
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.

package ldb

import (
	"strconv"
	"time"

	"github.com/lontten/ldb/v2/field"
	"github.com/pkg/errors"
)

//------------------------gen-sql---------------------------

// 根据 columnValues 生成的 VALUES sql
// INSERT INTO table_name (列1, 列2,...) VALUES (值1, 值2,....)
func (ctx *ormContext) genInsertValuesSqlBycolumnValues() {
	columns := ctx.columns
	values := ctx.columnValues
	var query = ctx.query

	for i, v := range values {
		if i > 0 {
			query.WriteString(", ")
		}
		switch v.Type {
		case field.None:
		case field.Null:
			query.WriteString("NULL")
		case field.Now:
			query.WriteString("NOW()")
		case field.UnixSecond:
			query.WriteString(strconv.Itoa(time.Now().Second()))
		case field.UnixMilli:
			query.WriteString(strconv.FormatInt(time.Now().UnixMilli(), 10))
		case field.UnixNano:
			query.WriteString(strconv.FormatInt(time.Now().UnixNano(), 10))
		case field.Val:
			query.WriteString("?")
			ctx.originalArgs = append(ctx.originalArgs, v.Value)
		case field.Increment:
			query.WriteString(columns[i] + "+ ?")
			ctx.originalArgs = append(ctx.originalArgs, v.Value)
		case field.Expression:
			query.WriteString(v.Value.(string))
		case field.ID:
			if len(ctx.primaryKeyColumnNames) != 1 {
				ctx.err = errors.New("软删除标记为主键id，需要单主键")
				return
			}
			query.WriteString(ctx.primaryKeyColumnNames[0])
		}
	}
}

// 根据 columnValues 生成的set sql
// SET ...
// column1 = value1, column2 = value2, ...
func (ctx *ormContext) genSetSqlBycolumnValues(fn escapeFun) {
	columns := ctx.columns
	values := ctx.columnValues
	var query = ctx.query

	for i, v := range values {
		column := columns[i]
		column = fn(column)
		if i > 0 {
			query.WriteString(", ")
		}
		switch v.Type {
		case field.None:
		case field.Null:
			query.WriteString(column)
			query.WriteString(" = NULL")
		case field.Now:
			query.WriteString(column)
			query.WriteString(" = NOW()")
		case field.UnixSecond:
			query.WriteString(column)
			query.WriteString(" = ")
			query.WriteString(strconv.Itoa(time.Now().Second()))
		case field.UnixMilli:
			query.WriteString(column)
			query.WriteString(" = ")
			query.WriteString(strconv.FormatInt(time.Now().UnixMilli(), 10))
		case field.UnixNano:
			query.WriteString(column)
			query.WriteString(" = ")
			query.WriteString(strconv.FormatInt(time.Now().UnixNano(), 10))
		case field.Val:
			query.WriteString(column)
			query.WriteString(" = ? ")
			ctx.originalArgs = append(ctx.originalArgs, v.Value)
		case field.Increment:
			query.WriteString(column)
			query.WriteString(" = ")
			query.WriteString(column + " + ? ")
			ctx.originalArgs = append(ctx.originalArgs, v.Value)
		case field.Expression:
			query.WriteString(column)
			query.WriteString(" = ")
			query.WriteString(v.Value.(string))
		case field.ID:
			if len(ctx.primaryKeyColumnNames) != 1 {
				ctx.err = errors.New("软删除标记为主键id，需要单主键")
				return
			}
			query.WriteString(column)
			query.WriteString(" = ")
			query.WriteString(ctx.primaryKeyColumnNames[0])
		default:
			ctx.err = errors.New("genSetSqlBycolumnValues not support type")
		}

	}
}

package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	sqlutil "github.com/tx7do/go-utils/sqlutil"
)

// isWriteStatement 按语句首关键字判定写型语句。
// ent 在支持 RETURNING 的方言（postgres/sqlite 等）上把 INSERT 等写语句
// 经驱动 Query 通道执行（RETURNING 取回自增 ID），该通道的语句不能一律
// 按读型记录——否则数据访问审计里写操作被误标为读。
func isWriteStatement(query string) bool {
	q := strings.TrimLeft(query, " \t\r\n(")
	w := q
	if i := strings.IndexAny(q, " \t\r\n("); i >= 0 {
		w = q[:i]
	}
	switch strings.ToUpper(w) {
	case "INSERT", "UPDATE", "DELETE", "REPLACE", "MERGE":
		return true
	}
	return false
}

// Driver 包装 ent 的 dialect.Driver，在 Exec/Query 前后把每条 SQL 采集进
// ctx 累加器（AccumulatorKey），由传输层中间件 post-handler 落库。
// 照 dialect.DebugDriver/DebugTx（entgo.io/ent/dialect）范式：内嵌 Driver
// 转发未覆盖方法，覆盖 Tx 返回包装后的 Tx。构造：ent.Driver(audit.NewDriver(drv))。
type Driver struct {
	dialect.Driver
}

// NewDriver 包装底层驱动为审计驱动。
func NewDriver(drv dialect.Driver) *Driver {
	return &Driver{Driver: drv}
}

// Tx 包装 dialect.Tx，在事务内 Exec/Query 前后采集 SQL 事件。
type Tx struct {
	dialect.Tx
}

// collect 从 ctx 取 accumulator，append 一条事件。无 accumulator（后台任务、
// 迁移期）或落库中（IsSinking）则静默跳过。
func collect(ctx context.Context, ev AuditEvent) {
	if IsSinking(ctx) {
		return
	}
	acc, ok := FromContext(ctx)
	if !ok || acc == nil {
		return
	}
	*acc = append(*acc, ev)
}

// collectMasked 对 SQL 做字面量脱敏后采集事件。sql_text 存脱敏文本；
// sql_digest 基于脱敏文本计算——同构不同参的 SQL 指纹一致，便于按语句分组。
func collectMasked(ctx context.Context, query string, latency int64, dialectName string, isWrite bool, rows int64) {
	masked := sqlutil.MaskSQL(query)
	collect(ctx, AuditEvent{
		SqlText:      masked,
		SqlDigest:    digest(masked),
		Latency:      latency,
		Dialect:      dialectName,
		IsWrite:      isWrite,
		AffectedRows: rows,
		DataMasked:   true,
		MaskingRules: sqlutil.MaskingRules,
	})
}

func (d *Driver) Exec(ctx context.Context, query string, args, v any) error {
	start := time.Now()
	err := d.Driver.Exec(ctx, query, args, v)
	collectMasked(ctx, query, time.Since(start).Milliseconds(), d.Driver.Dialect(), true, affectedRows(v))
	return err
}

func (d *Driver) Query(ctx context.Context, query string, args, v any) error {
	start := time.Now()
	err := d.Driver.Query(ctx, query, args, v)
	collectMasked(ctx, query, time.Since(start).Milliseconds(), d.Driver.Dialect(), isWriteStatement(query), -1)
	return err
}

func (d *Driver) ExecContext(ctx context.Context, query string, args ...any) (entsql.Result, error) {
	start := time.Now()
	res, err := d.Driver.(interface {
		ExecContext(context.Context, string, ...any) (entsql.Result, error)
	}).ExecContext(ctx, query, args...)
	collectMasked(ctx, query, time.Since(start).Milliseconds(), d.Driver.Dialect(), true, -1)
	return res, err
}

func (d *Driver) QueryContext(ctx context.Context, query string, args ...any) (*entsql.Rows, error) {
	start := time.Now()
	rows, err := d.Driver.(interface {
		QueryContext(context.Context, string, ...any) (*entsql.Rows, error)
	}).QueryContext(ctx, query, args...)
	collectMasked(ctx, query, time.Since(start).Milliseconds(), d.Driver.Dialect(), isWriteStatement(query), -1)
	return rows, err
}

func (d *Driver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := d.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &Tx{tx}, nil
}

func (d *Tx) Exec(ctx context.Context, query string, args, v any) error {
	start := time.Now()
	err := d.Tx.Exec(ctx, query, args, v)
	collectMasked(ctx, query, time.Since(start).Milliseconds(), "tx", true, affectedRows(v))
	return err
}

func (d *Tx) Query(ctx context.Context, query string, args, v any) error {
	start := time.Now()
	err := d.Tx.Query(ctx, query, args, v)
	collectMasked(ctx, query, time.Since(start).Milliseconds(), "tx", isWriteStatement(query), -1)
	return err
}

// digest 返回 SQL 文本的 SHA256 摘要（十六进制），用于 sql_digest 字段。
func digest(query string) string {
	h := sha256.Sum256([]byte(query))
	return hex.EncodeToString(h[:])
}

// affectedRows 尝试从 ent 传入的结果载体取 RowsAffected，取不到返回 -1。
func affectedRows(v any) int64 {
	if v == nil {
		return -1
	}
	type rowsAffected interface {
		RowsAffected() (int64, error)
	}
	if r, ok := v.(rowsAffected); ok {
		n, err := r.RowsAffected()
		if err != nil {
			return -1
		}
		return n
	}
	return -1
}

// _ 确保 Driver 实现 dialect.Driver 接口。
var _ dialect.Driver = (*Driver)(nil)

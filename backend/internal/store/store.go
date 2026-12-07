// Package store 定义持久化接口。具体实现放在子包里（当前是 filestore）。
// 这样 service 不关心「记录存在 JSON 还是 SQLite」。
package store

import (
	"errors"

	"tense-trainer/backend/internal/model"
)

// ErrNotFound 表示目标不存在。
var ErrNotFound = errors.New("store: not found")

// Store 提供整库读写。数据量小（单用户练习记录），
// 用「读全量 + 改 + 写全量」换实现简单、事务天然一致。
type Store interface {
	// View 在只读快照上执行 fn，期间持有读锁。
	View(fn func(*model.DB) error) error
	// Update 在可写副本上执行 fn，fn 返回 nil 才落盘；落盘失败则内存回滚。
	Update(fn func(*model.DB) error) error
}

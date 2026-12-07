// Package filestore 用单个 JSON 文件保存练习记录。
//
// 选择它的理由：单用户、写入频率低（一轮一次）、数据量小（几万条以内），
// 换来零依赖、可肉眼查看、可随手 cp 备份。写入用「临时文件 + rename」保证原子性，
// 中途断电不会留下半截 JSON。
//
// 需要换 SQLite 时，只要另写一个实现 store.Store 的包，cmd/main 换一行构造即可。
package filestore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"tense-trainer/backend/internal/model"
)

const schemaVersion = 1

// Store 是 store.Store 的文件实现，并发安全。
type Store struct {
	path string
	mu   sync.RWMutex
	db   *model.DB
}

// Open 打开（或初始化）数据文件。文件不存在不算错误。
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	db, err := load(path)
	if err != nil {
		return nil, err
	}
	s.db = db
	return s, nil
}

// Path 返回数据文件路径，供日志用。
func (s *Store) Path() string { return s.path }

// View 在副本上只读，防止调用方意外改到共享状态。
func (s *Store) View(fn func(*model.DB) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return fn(clone(s.db))
}

// Update 在副本上修改，落盘成功后才生效。
func (s *Store) Update(fn func(*model.DB) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := clone(s.db)
	if err := fn(next); err != nil {
		return err
	}
	if next.Wrongs == nil {
		next.Wrongs = map[string]model.WrongEntry{}
	}
	next.Version = schemaVersion
	if err := save(s.path, next); err != nil {
		return err
	}
	s.db = next
	return nil
}

func load(path string) (*model.DB, error) {
	db := &model.DB{Version: schemaVersion, Wrongs: map[string]model.WrongEntry{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return db, nil
		}
		return nil, fmt.Errorf("读取数据文件失败: %w", err)
	}
	if len(raw) == 0 {
		return db, nil
	}
	if err := json.Unmarshal(raw, db); err != nil {
		return nil, fmt.Errorf("数据文件 %s 不是合法 JSON: %w", path, err)
	}
	if db.Wrongs == nil {
		db.Wrongs = map[string]model.WrongEntry{}
	}
	return db, nil
}

func save(path string, db *model.DB) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建数据目录失败: %w", err)
	}

	raw, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".practice-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // rename 成功后会失败，忽略即可

	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("写入临时文件失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("刷盘失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("替换数据文件失败: %w", err)
	}

	// 目录项也刷一次，尽量降低断电丢文件的概率；Windows 上会返回错误，忽略。
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

func clone(db *model.DB) *model.DB {
	raw, err := json.Marshal(db)
	if err != nil {
		// 结构里只有基本类型，这里的失败不可能发生；真发生了也不该静默吞掉。
		panic("filestore: 深拷贝失败: " + err.Error())
	}
	out := &model.DB{}
	if err := json.Unmarshal(raw, out); err != nil {
		panic("filestore: 深拷贝失败: " + err.Error())
	}
	if out.Wrongs == nil {
		out.Wrongs = map[string]model.WrongEntry{}
	}
	return out
}

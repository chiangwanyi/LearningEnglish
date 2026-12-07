// Package model 定义练习记录与错题本的领域类型。
//
// 这里只放数据形状和与存储无关的判定，不放 HTTP、文件 IO，
// 便于 service 层做纯逻辑测试。
package model

import "time"

// 训练模式：整句拼词 vs 12 格结构指认。
const (
	ModeSentence = "sentence"
	ModeDrill    = "drill"
)

// 题目粒度：一道句子题、一个格子题。
// 错题本按 Kind + Key 归并，两种题目的 Key 不会撞。
const (
	KindSentence = "sentence"
	KindCell     = "cell"
)

// Session 是一轮练习。一轮 = 用户从「开始训练」到「查看结果」。
// Correct / Wrong / Total 由后端从 Attempts 重算，不采信客户端上报的统计值。
type Session struct {
	ID         string    `json:"id"`
	Mode       string    `json:"mode"`
	Config     Config    `json:"config"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	DurationMS int64     `json:"duration_ms"`
	Total      int       `json:"total"`
	Correct    int       `json:"correct"`
	Wrong      int       `json:"wrong"`
	Accuracy   float64   `json:"accuracy"`
	Completed  bool      `json:"completed"` // false = 中途退出，只留痕不计入趋势
	Attempts   []Attempt `json:"attempts,omitempty"`
}

// Config 记录这一轮的出题条件，用于回顾时还原「什么难度下答成什么样」。
type Config struct {
	Cells     []string `json:"cells,omitempty"`     // 造句模式选中的 时间.体
	Count     int      `json:"count,omitempty"`     // 计划题数
	Distract  int      `json:"distract,omitempty"`  // 干扰词数量
	Direction string   `json:"direction,omitempty"` // 结构训练：zh2en / en2zh / mix
	Scope     string   `json:"scope,omitempty"`     // 结构训练：all / past / present / future
}

// Attempt 是单次作答。重做同一题会产生多条，这是特性不是冗余：
// 能看出「同一句第一次错、第二次对」，比只存最终结果有用。
//
// Zh/En 是题目的中英对照（句子题 = 原句；格子题 = 「过去 · 完成体」/「had done」），
// 与 Prompt/Answer 分开存：方向会翻转（看结构选名字时题面是英文），
// 但错题本永远按 zh → en 展示。
type Attempt struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	Kind      string    `json:"kind"`
	Key       string    `json:"key"` // 句子题 = 中文原句；格子题 = past.perfect
	Time      string    `json:"time"`
	Aspect    string    `json:"aspect"`
	Zh        string    `json:"zh,omitempty"`
	En        string    `json:"en,omitempty"`
	Prompt    string    `json:"prompt"` // 实际显示给用户的题面
	Answer    string    `json:"answer"` // 标准答案
	Given     string    `json:"given"`  // 用户实际拼出/选中的
	OK        bool      `json:"ok"`
	Hinted    bool      `json:"hinted"` // 用过「提示首词」就算不干净的正确
	At        time.Time `json:"at"`
}

// WrongEntry 是错题本的一行：按题目归并的累计状态。
// CorrectStreak >= MasteryStreak 时自动判定掌握，不需要用户手动整理。
type WrongEntry struct {
	Kind          string    `json:"kind"`
	Key           string    `json:"key"`
	Time          string    `json:"time"`
	Aspect        string    `json:"aspect"`
	Zh            string    `json:"zh,omitempty"`
	En            string    `json:"en,omitempty"`
	Total         int       `json:"total"`
	WrongCount    int       `json:"wrong_count"`
	CorrectStreak int       `json:"correct_streak"`
	Mastered      bool      `json:"mastered"`
	FirstWrongAt  time.Time `json:"first_wrong_at"`
	LastWrongAt   time.Time `json:"last_wrong_at"`
	LastSeenAt    time.Time `json:"last_seen_at"`
}

// Ref 是错题本的主键，kind + key。
func (w WrongEntry) Ref() string { return Ref(w.Kind, w.Key) }

// Ref 拼接归并键。key 里可能出现 ":"，所以只按第一个分隔符切分。
func Ref(kind, key string) string { return kind + ":" + key }

// MasteryStreak 连续答对几次算掌握。
const MasteryStreak = 2

// DB 是落盘的整体结构。单用户、数据量小，整文件读写足够，
// 换来的是零依赖和可直接用编辑器查看/备份。
type DB struct {
	Version   int                   `json:"version"`
	UpdatedAt time.Time             `json:"updated_at"`
	Sessions  []Session             `json:"sessions"`
	Attempts  []Attempt             `json:"attempts"`
	Wrongs    map[string]WrongEntry `json:"wrongs"`
}

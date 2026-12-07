// Package service 是业务核心：落记录、维护错题本、算统计。
//
// 所有判定都从原始 Attempt 重算，客户端上报的 correct/wrong 只当提示不采信——
// 前端算错了也不会污染历史数据。
package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"tense-trainer/backend/internal/model"
	"tense-trainer/backend/internal/store"
)

// 输入上限，防止一个畸形请求把数据文件撑爆。
const (
	maxAttemptsPerSession = 500
	maxStoredAttempts     = 20000 // 超出后丢最旧的作答明细；错题本不受影响
	maxKeyRunes           = 300
	maxTextRunes          = 1000
)

// ErrInvalid 表示请求内容不合法，调用方应回 400。
var ErrInvalid = errors.New("invalid input")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

// Practice 是练习记录服务。
type Practice struct {
	store store.Store
	now   func() time.Time
}

// NewPractice 构造服务。默认使用本地时区切分「天」。
func NewPractice(s store.Store) *Practice {
	return &Practice{store: s, now: time.Now}
}

// SessionInput 是前端提交的一轮练习。
type SessionInput struct {
	Mode       string         `json:"mode"`
	Config     model.Config   `json:"config"`
	StartedAt  time.Time      `json:"started_at"`
	FinishedAt time.Time      `json:"finished_at"`
	DurationMS int64          `json:"duration_ms"`
	Completed  *bool          `json:"completed"` // 缺省视为 true
	Attempts   []AttemptInput `json:"attempts"`
}

// AttemptInput 是单次作答的入参。
type AttemptInput struct {
	Kind   string    `json:"kind"`
	Key    string    `json:"key"`
	Time   string    `json:"time"`
	Aspect string    `json:"aspect"`
	Zh     string    `json:"zh"`
	En     string    `json:"en"`
	Prompt string    `json:"prompt"`
	Answer string    `json:"answer"`
	Given  string    `json:"given"`
	OK     bool      `json:"ok"`
	Hinted bool      `json:"hinted"`
	At     time.Time `json:"at"`
}

// RecordSession 校验并保存一轮练习，同时更新错题本。
func (p *Practice) RecordSession(in SessionInput) (model.Session, error) {
	if err := validate(in); err != nil {
		return model.Session{}, err
	}

	now := p.now()
	started := in.StartedAt
	finished := in.FinishedAt
	if started.IsZero() {
		started = now
	}
	if finished.IsZero() {
		finished = now
	}
	if finished.Before(started) {
		finished = started
	}
	completed := true
	if in.Completed != nil {
		completed = *in.Completed
	}

	sess := model.Session{
		ID:         newID(),
		Mode:       in.Mode,
		Config:     in.Config,
		StartedAt:  started.UTC(),
		FinishedAt: finished.UTC(),
		DurationMS: in.DurationMS,
		Completed:  completed,
	}
	if sess.DurationMS < 0 {
		sess.DurationMS = 0
	}

	attempts := make([]model.Attempt, 0, len(in.Attempts))
	for _, a := range in.Attempts {
		at := a.At
		if at.IsZero() {
			at = finished
		}
		attempt := model.Attempt{
			ID:        newID(),
			SessionID: sess.ID,
			Kind:      a.Kind,
			Key:       strings.TrimSpace(a.Key),
			Time:      strings.TrimSpace(a.Time),
			Aspect:    strings.TrimSpace(a.Aspect),
			Zh:        strings.TrimSpace(a.Zh),
			En:        strings.TrimSpace(a.En),
			Prompt:    strings.TrimSpace(a.Prompt),
			Answer:    strings.TrimSpace(a.Answer),
			Given:     strings.TrimSpace(a.Given),
			OK:        a.OK,
			Hinted:    a.Hinted,
			At:        at.UTC(),
		}
		// 题面/答案缺失时用 Zh/En 兜底，保证错题本不会出现空白行。
		if attempt.Prompt == "" {
			attempt.Prompt = attempt.Zh
		}
		if attempt.Answer == "" {
			attempt.Answer = attempt.En
		}
		if attempt.Zh == "" && attempt.Kind == model.KindSentence {
			attempt.Zh = attempt.Prompt
		}
		if attempt.En == "" && attempt.Kind == model.KindSentence {
			attempt.En = attempt.Answer
		}
		attempts = append(attempts, attempt)

		if attempt.OK {
			sess.Correct++
		} else {
			sess.Wrong++
		}
	}
	sess.Total = len(attempts)
	if sess.Total > 0 {
		sess.Accuracy = round1(float64(sess.Correct) / float64(sess.Total) * 100)
	}

	err := p.store.Update(func(db *model.DB) error {
		db.Sessions = append(db.Sessions, sess)
		db.Attempts = append(db.Attempts, attempts...)
		if len(db.Attempts) > maxStoredAttempts {
			db.Attempts = append([]model.Attempt(nil), db.Attempts[len(db.Attempts)-maxStoredAttempts:]...)
		}
		applyWrongs(db, attempts)
		db.UpdatedAt = now.UTC()
		return nil
	})
	if err != nil {
		return model.Session{}, err
	}

	out := sess
	out.Attempts = attempts
	return out, nil
}

// applyWrongs 用本轮的作答更新错题本。
// 连续答对 MasteryStreak 次自动标记掌握；答错则清零并重新打开。
func applyWrongs(db *model.DB, attempts []model.Attempt) {
	if db.Wrongs == nil {
		db.Wrongs = map[string]model.WrongEntry{}
	}
	for _, a := range attempts {
		ref := model.Ref(a.Kind, a.Key)
		e, ok := db.Wrongs[ref]
		// 一次没错过的题不进错题本，否则「错题」列表里会混进全对的新题。
		// 已在册的仍要更新连击，否则永远无法自动掌握。
		if !ok && a.OK {
			continue
		}
		if !ok {
			e = model.WrongEntry{
				Kind:   a.Kind,
				Key:    a.Key,
				Time:   a.Time,
				Aspect: a.Aspect,
			}
		}
		e.Total++
		e.LastSeenAt = a.At
		if a.Time != "" {
			e.Time = a.Time
		}
		if a.Aspect != "" {
			e.Aspect = a.Aspect
		}
		if a.Zh != "" {
			e.Zh = a.Zh
		}
		if a.En != "" {
			e.En = a.En
		}

		if a.OK {
			e.CorrectStreak++
			if e.CorrectStreak >= model.MasteryStreak {
				e.Mastered = true
			}
		} else {
			if e.FirstWrongAt.IsZero() {
				e.FirstWrongAt = a.At
			}
			e.LastWrongAt = a.At
			e.WrongCount++
			e.CorrectStreak = 0
			e.Mastered = false
		}
		db.Wrongs[ref] = e
	}
}

// SessionFilter 是历史列表的筛选条件。
type SessionFilter struct {
	Mode  string
	Limit int
}

// Sessions 返回倒序的历史轮次（不带明细，避免响应过大）。
func (p *Practice) Sessions(f SessionFilter) ([]model.Session, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 30
	}
	var out []model.Session
	err := p.store.View(func(db *model.DB) error {
		rows := make([]model.Session, 0, len(db.Sessions))
		for _, s := range db.Sessions {
			if f.Mode != "" && s.Mode != f.Mode {
				continue
			}
			s.Attempts = nil
			rows = append(rows, s)
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].FinishedAt.After(rows[j].FinishedAt) })
		if len(rows) > f.Limit {
			rows = rows[:f.Limit]
		}
		out = rows
		return nil
	})
	return out, err
}

// DayStat 是按天的练习量。
type DayStat struct {
	Date      string  `json:"date"`
	Sessions  int     `json:"sessions"`
	Questions int     `json:"questions"`
	Correct   int     `json:"correct"`
	Accuracy  float64 `json:"accuracy"`
}

// CellStat 是单个 时间.体 格子的表现，用来找薄弱环节。
type CellStat struct {
	Time       string  `json:"time"`
	Aspect     string  `json:"aspect"`
	Questions  int     `json:"questions"`
	Correct    int     `json:"correct"`
	Accuracy   float64 `json:"accuracy"`
	WrongCount int     `json:"wrong_count"`
	OpenWrongs int     `json:"open_wrongs"` // 未掌握的题目数
}

// Overview 是回顾页顶部需要的全部聚合数据。
type Overview struct {
	Sessions          int                `json:"sessions"`
	CompletedSessions int                `json:"completed_sessions"`
	Questions         int                `json:"questions"`
	Correct           int                `json:"correct"`
	Wrong             int                `json:"wrong"`
	Accuracy          float64            `json:"accuracy"`
	TodayQuestions    int                `json:"today_questions"`
	TodayCorrect      int                `json:"today_correct"`
	TodayAccuracy     float64            `json:"today_accuracy"`
	StreakDays        int                `json:"streak_days"`
	WrongOpen         int                `json:"wrong_open"`
	WrongTotal        int                `json:"wrong_total"`
	MasteredTotal     int                `json:"mastered_total"`
	FirstRecordedAt   string             `json:"first_recorded_at,omitempty"`
	LastRecordedAt    string             `json:"last_recorded_at,omitempty"`
	ByDay             []DayStat          `json:"by_day"`
	ByCell            []CellStat         `json:"by_cell"`
	TopWrong          []model.WrongEntry `json:"top_wrong"`
}

// Overview 计算总览。days 控制按天曲线的长度（默认 14）。
func (p *Practice) Overview(days int) (Overview, error) {
	if days <= 0 || days > 365 {
		days = 14
	}
	now := p.now()
	var out Overview

	err := p.store.View(func(db *model.DB) error {
		loc := now.Location()
		today := now.Format("2006-01-02")

		dayMap := map[string]*DayStat{}
		var first, last time.Time

		for _, a := range db.Attempts {
			out.Questions++
			if a.OK {
				out.Correct++
			} else {
				out.Wrong++
			}
			// 注意用本地时区切天：At 存的是 UTC，直接 Format 会把
			// 早上 8 点前的练习算到前一天。
			if a.At.In(loc).Format("2006-01-02") == today {
				out.TodayQuestions++
				if a.OK {
					out.TodayCorrect++
				}
			}
			if first.IsZero() || a.At.Before(first) {
				first = a.At
			}
			if a.At.After(last) {
				last = a.At
			}

			d := a.At.In(loc).Format("2006-01-02")
			ds := dayMap[d]
			if ds == nil {
				ds = &DayStat{Date: d}
				dayMap[d] = ds
			}
			ds.Questions++
			if a.OK {
				ds.Correct++
			}
		}

		for _, s := range db.Sessions {
			out.Sessions++
			if s.Completed {
				out.CompletedSessions++
			}
		}

		out.ByCell = buildCellStats(db)

		for _, w := range db.Wrongs {
			out.WrongTotal++
			if w.Mastered {
				out.MasteredTotal++
			} else {
				out.WrongOpen++
			}
		}

		out.TopWrong = openWrongs(db.Wrongs, 8)

		for i := days - 1; i >= 0; i-- {
			d := now.AddDate(0, 0, -i).Format("2006-01-02")
			ds := dayMap[d]
			if ds == nil {
				out.ByDay = append(out.ByDay, DayStat{Date: d})
				continue
			}
			ds.Sessions = countSessionsOn(db.Sessions, d, loc)
			if ds.Questions > 0 {
				ds.Accuracy = round1(float64(ds.Correct) / float64(ds.Questions) * 100)
			}
			out.ByDay = append(out.ByDay, *ds)
		}

		if out.Questions > 0 {
			out.Accuracy = round1(float64(out.Correct) / float64(out.Questions) * 100)
		}
		if out.TodayQuestions > 0 {
			out.TodayAccuracy = round1(float64(out.TodayCorrect) / float64(out.TodayQuestions) * 100)
		}
		out.StreakDays = streak(dayMap, now)
		if !first.IsZero() {
			out.FirstRecordedAt = first.In(loc).Format(time.RFC3339)
		}
		if !last.IsZero() {
			out.LastRecordedAt = last.In(loc).Format(time.RFC3339)
		}
		return nil
	})
	return out, err
}

// buildCellStats 按格子聚合，正确率升序——最差的排最前，直接就是「该练什么」。
func buildCellStats(db *model.DB) []CellStat {
	type agg struct {
		q, c int
	}
	m := map[string]*agg{}
	for _, a := range db.Attempts {
		if a.Time == "" || a.Aspect == "" {
			continue
		}
		k := a.Time + "." + a.Aspect
		v := m[k]
		if v == nil {
			v = &agg{}
			m[k] = v
		}
		v.q++
		if a.OK {
			v.c++
		}
	}

	open := map[string]int{}
	wrongCnt := map[string]int{}
	for _, w := range db.Wrongs {
		if w.Time == "" || w.Aspect == "" {
			continue
		}
		k := w.Time + "." + w.Aspect
		wrongCnt[k] += w.WrongCount
		if !w.Mastered {
			open[k]++
		}
	}

	out := make([]CellStat, 0, len(m))
	for k, v := range m {
		parts := strings.SplitN(k, ".", 2)
		cs := CellStat{Time: parts[0], Aspect: parts[1], Questions: v.q, Correct: v.c,
			WrongCount: wrongCnt[k], OpenWrongs: open[k]}
		if v.q > 0 {
			cs.Accuracy = round1(float64(v.c) / float64(v.q) * 100)
		}
		out = append(out, cs)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Accuracy != out[j].Accuracy {
			return out[i].Accuracy < out[j].Accuracy
		}
		if out[i].WrongCount != out[j].WrongCount {
			return out[i].WrongCount > out[j].WrongCount
		}
		return out[i].Time+out[i].Aspect < out[j].Time+out[j].Aspect
	})
	return out
}

func openWrongs(wrongs map[string]model.WrongEntry, limit int) []model.WrongEntry {
	out := make([]model.WrongEntry, 0, len(wrongs))
	for _, w := range wrongs {
		if w.Mastered {
			continue
		}
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].WrongCount != out[j].WrongCount {
			return out[i].WrongCount > out[j].WrongCount
		}
		return out[i].LastWrongAt.After(out[j].LastWrongAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func countSessionsOn(sessions []model.Session, day string, loc *time.Location) int {
	n := 0
	for _, s := range sessions {
		if s.FinishedAt.In(loc).Format("2006-01-02") == day {
			n++
		}
	}
	return n
}

// streak 从今天往前数连续有练习的天数；今天还没练则从昨天开始算，避免早上显示 0。
func streak(dayMap map[string]*DayStat, now time.Time) int {
	has := func(offset int) bool {
		d := now.AddDate(0, 0, -offset).Format("2006-01-02")
		ds, ok := dayMap[d]
		return ok && ds.Questions > 0
	}
	start := 0
	if !has(0) {
		if !has(1) {
			return 0
		}
		start = 1
	}
	n := 0
	for i := start; has(i); i++ {
		n++
	}
	return n
}

// WrongFilter 是错题本查询条件。
type WrongFilter struct {
	Kind      string // 空 = 不限
	OnlyOpen  bool
	Limit     int
	SortByDue bool // 预留：按遗忘曲线排序
}

// Wrongs 返回错题本。未掌握的排前面，按错误次数降序。
func (p *Practice) Wrongs(f WrongFilter) ([]model.WrongEntry, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 200
	}
	var out []model.WrongEntry
	err := p.store.View(func(db *model.DB) error {
		rows := make([]model.WrongEntry, 0, len(db.Wrongs))
		for _, w := range db.Wrongs {
			if f.Kind != "" && w.Kind != f.Kind {
				continue
			}
			if f.OnlyOpen && w.Mastered {
				continue
			}
			rows = append(rows, w)
		}
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].Mastered != rows[j].Mastered {
				return !rows[i].Mastered
			}
			if rows[i].WrongCount != rows[j].WrongCount {
				return rows[i].WrongCount > rows[j].WrongCount
			}
			return rows[i].LastSeenAt.After(rows[j].LastSeenAt)
		})
		if len(rows) > f.Limit {
			rows = rows[:f.Limit]
		}
		out = rows
		return nil
	})
	return out, err
}

// SetMastered 手动改掌握状态。标成未掌握会清零连击，让它重新进复习队列。
func (p *Practice) SetMastered(kind, key string, mastered bool) (model.WrongEntry, error) {
	kind = strings.TrimSpace(kind)
	key = strings.TrimSpace(key)
	if kind == "" || key == "" {
		return model.WrongEntry{}, invalid("kind 和 key 都不能为空")
	}
	var out model.WrongEntry
	err := p.store.Update(func(db *model.DB) error {
		ref := model.Ref(kind, key)
		e, ok := db.Wrongs[ref]
		if !ok {
			return store.ErrNotFound
		}
		e.Mastered = mastered
		if !mastered {
			e.CorrectStreak = 0
		}
		db.Wrongs[ref] = e
		out = e
		return nil
	})
	return out, err
}

func validate(in SessionInput) error {
	if in.Mode != model.ModeSentence && in.Mode != model.ModeDrill {
		return invalid("mode 只能是 sentence 或 drill，收到 %q", in.Mode)
	}
	if len(in.Attempts) == 0 {
		return invalid("attempts 不能为空")
	}
	if len(in.Attempts) > maxAttemptsPerSession {
		return invalid("单轮作答条数 %d 超过上限 %d", len(in.Attempts), maxAttemptsPerSession)
	}
	for i, a := range in.Attempts {
		if a.Kind != model.KindSentence && a.Kind != model.KindCell {
			return invalid("第 %d 题 kind 只能是 sentence 或 cell，收到 %q", i+1, a.Kind)
		}
		if strings.TrimSpace(a.Key) == "" {
			return invalid("第 %d 题缺 key", i+1)
		}
		if utf8.RuneCountInString(a.Key) > maxKeyRunes {
			return invalid("第 %d 题 key 超过 %d 字符", i+1, maxKeyRunes)
		}
		for name, v := range map[string]string{
			"zh": a.Zh, "en": a.En, "prompt": a.Prompt, "answer": a.Answer, "given": a.Given,
		} {
			if utf8.RuneCountInString(v) > maxTextRunes {
				return invalid("第 %d 题 %s 超过 %d 字符", i+1, name, maxTextRunes)
			}
		}
	}
	return nil
}

func round1(v float64) float64 {
	if v == 0 {
		return 0
	}
	return float64(int64(v*10+0.5)) / 10
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand 失败是系统级故障；用时间戳兜底只为不 panic。
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

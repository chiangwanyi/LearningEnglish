package service

import (
	"errors"
	"sync"
	"testing"
	"time"

	"tense-trainer/backend/internal/model"
	"tense-trainer/backend/internal/store"
)

// memStore 是测试用的内存实现，行为与 filestore 一致（失败不落盘）。
type memStore struct {
	mu sync.Mutex
	db *model.DB
}

func newMemStore() *memStore {
	return &memStore{db: &model.DB{Version: 1, Wrongs: map[string]model.WrongEntry{}}}
}

func (m *memStore) View(fn func(*model.DB) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn(m.db)
}

func (m *memStore) Update(fn func(*model.DB) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := fn(m.db); err != nil {
		return err
	}
	return nil
}

func fixedNow(t time.Time) *Practice {
	p := NewPractice(newMemStore())
	p.now = func() time.Time { return t }
	return p
}

func attempt(key string, ok bool, at time.Time) AttemptInput {
	return AttemptInput{
		Kind: model.KindSentence, Key: key, Time: "past", Aspect: "perfect",
		Zh: key, En: "had done " + key, Prompt: key, Answer: "had done " + key,
		Given: "did " + key, OK: ok, At: at,
	}
}

func session(in ...AttemptInput) SessionInput {
	return SessionInput{Mode: model.ModeSentence, Attempts: in}
}

// 统计必须以作答明细为准，客户端传来的数字不算数。
func TestRecordSessionDerivesStats(t *testing.T) {
	p := fixedNow(time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local))
	sess, err := p.RecordSession(session(
		attempt("句子A", true, time.Time{}),
		attempt("句子B", false, time.Time{}),
		attempt("句子A", true, time.Time{}),
	))
	if err != nil {
		t.Fatalf("RecordSession: %v", err)
	}
	if sess.Total != 3 || sess.Correct != 2 || sess.Wrong != 1 {
		t.Fatalf("统计错误: total=%d correct=%d wrong=%d", sess.Total, sess.Correct, sess.Wrong)
	}
	if sess.Accuracy != 66.7 {
		t.Fatalf("正确率应为 66.7，实际 %v", sess.Accuracy)
	}
	if len(sess.Attempts) != 3 {
		t.Fatalf("应回传 3 条明细，实际 %d", len(sess.Attempts))
	}
	if sess.Attempts[0].SessionID != sess.ID {
		t.Fatal("明细没有绑定 session_id")
	}
}

// 错题本：错一次进本，连续两次答对后自动掌握，再错又打开。
func TestWrongBookMasteryLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	p := fixedNow(now)

	if _, err := p.RecordSession(session(attempt("句子C", false, now))); err != nil {
		t.Fatal(err)
	}
	rows, _ := p.Wrongs(WrongFilter{OnlyOpen: true})
	if len(rows) != 1 || rows[0].WrongCount != 1 || rows[0].Mastered {
		t.Fatalf("首次答错应进错题本: %+v", rows)
	}

	for i := 0; i < model.MasteryStreak; i++ {
		if _, err := p.RecordSession(session(attempt("句子C", true, now))); err != nil {
			t.Fatal(err)
		}
	}
	rows, _ = p.Wrongs(WrongFilter{OnlyOpen: true})
	if len(rows) != 0 {
		t.Fatalf("连续答对 %d 次应自动掌握，仍剩 %d 条", model.MasteryStreak, len(rows))
	}

	all, _ := p.Wrongs(WrongFilter{OnlyOpen: false})
	if len(all) != 1 || !all[0].Mastered {
		t.Fatalf("错题记录不该被删除，只是标记掌握: %+v", all)
	}

	// 再错：重新打开
	if _, err := p.RecordSession(session(attempt("句子C", false, now))); err != nil {
		t.Fatal(err)
	}
	rows, _ = p.Wrongs(WrongFilter{OnlyOpen: true})
	if len(rows) != 1 || rows[0].WrongCount != 2 || rows[0].CorrectStreak != 0 {
		t.Fatalf("重新答错应清零连击并累加错误次数: %+v", rows)
	}
}

func TestOverviewAndCellStats(t *testing.T) {
	day1 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	day2 := time.Date(2026, 12, 2, 9, 0, 0, 0, time.Local)
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	p := fixedNow(now)

	if _, err := p.RecordSession(session(attempt("句子D", false, day1))); err != nil {
		t.Fatal(err)
	}
	if _, err := p.RecordSession(session(attempt("句子D", true, day2))); err != nil {
		t.Fatal(err)
	}
	if _, err := p.RecordSession(session(attempt("句子E", true, now))); err != nil {
		t.Fatal(err)
	}

	ov, err := p.Overview(7)
	if err != nil {
		t.Fatal(err)
	}
	if ov.Sessions != 3 || ov.Questions != 3 || ov.Correct != 2 || ov.Wrong != 1 {
		t.Fatalf("总览数字不对: %+v", ov)
	}
	if ov.Accuracy != 66.7 {
		t.Fatalf("总正确率应为 66.7，实际 %v", ov.Accuracy)
	}
	if ov.TodayQuestions != 1 || ov.StreakDays != 3 {
		t.Fatalf("今日/连续天数不对: today=%d streak=%d", ov.TodayQuestions, ov.StreakDays)
	}
	if len(ov.ByDay) != 7 {
		t.Fatalf("按天曲线应铺满 7 天，实际 %d", len(ov.ByDay))
	}
	if len(ov.ByCell) != 1 || ov.ByCell[0].Time != "past" || ov.ByCell[0].Aspect != "perfect" {
		t.Fatalf("格子聚合不对: %+v", ov.ByCell)
	}
	if ov.ByCell[0].Questions != 3 || ov.ByCell[0].Correct != 2 {
		t.Fatalf("格子统计不对: %+v", ov.ByCell[0])
	}
	if len(ov.TopWrong) != 1 || ov.TopWrong[0].Key != "句子D" {
		t.Fatalf("薄弱项应为句子D: %+v", ov.TopWrong)
	}
}

func TestValidation(t *testing.T) {
	p := fixedNow(time.Now())

	cases := map[string]SessionInput{
		"mode 非法": {Mode: "guess", Attempts: []AttemptInput{attempt("x", true, time.Time{})}},
		"没有作答":    {Mode: model.ModeSentence},
		"kind 非法": {Mode: model.ModeSentence, Attempts: []AttemptInput{{
			Kind: "video", Key: "x",
		}}},
		"key 为空": {Mode: model.ModeSentence, Attempts: []AttemptInput{{
			Kind: model.KindCell, Key: "  ",
		}}},
	}
	for name, in := range cases {
		if _, err := p.RecordSession(in); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%s: 期望 ErrInvalid，实际 %v", name, err)
		}
	}
}

func TestSetMasteredNotFound(t *testing.T) {
	p := fixedNow(time.Now())
	if _, err := p.SetMastered(model.KindCell, "past.simple", true); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("期望 ErrNotFound，实际 %v", err)
	}
}

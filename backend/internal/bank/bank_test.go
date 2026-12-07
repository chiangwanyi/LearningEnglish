package bank

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var testTimes = []Label{
	{Key: "past", Zh: "过去", En: "Past"},
	{Key: "present", Zh: "现在", En: "Present"},
	{Key: "future", Zh: "将来", En: "Future"},
}

var testAspects = []Label{
	{Key: "simple", Zh: "一般体", En: "Simple"},
	{Key: "continuous", Zh: "进行体", En: "Continuous"},
	{Key: "perfect", Zh: "完成体", En: "Perfect"},
	{Key: "perfcont", Zh: "完成进行体", En: "Perfect Continuous"},
}

func testCells() []Cell {
	out := make([]Cell, 0, 12)
	for _, t := range testTimes {
		for _, a := range testAspects {
			key := t.Key + "." + a.Key
			out = append(out, Cell{
				Time:    t.Key,
				Aspect:  a.Key,
				Formula: "formula-" + key,
				Tag:     "tag-" + key,
				Note:    "note-" + key,
			})
		}
	}
	return out
}

type fixture struct {
	Dir string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return &fixture{Dir: t.TempDir()}
}

func (f *fixture) writeMeta(t *testing.T, mut func(*metaFile)) {
	t.Helper()
	mf := metaFile{
		Meta:    Meta{Title: "测试", Version: "1"},
		CSV:     csvSpec{File: "sentences.csv", Columns: []string{"zh", "en", "tag"}, Key: "zh", TagSep: ";"},
		Times:   testTimes,
		Aspects: testAspects,
		Cells:   testCells(),
	}
	if mut != nil {
		mut(&mf)
	}
	raw, err := json.Marshal(mf)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.Dir, "meta.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) writeCSV(t *testing.T, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(f.Dir, "sentences.csv"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	f := newFixture(t)
	f.writeMeta(t, nil)
	f.writeCSV(t, "\ufeffzh,en,tag\n我吃饭。,I eat.,tag-present.simple;日常作息\n我昨天吃了。,I ate.,tag-past.simple；饮食\n")

	data, err := Load(f.Dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(data.Sentences) != 2 {
		t.Fatalf("句子数 = %d，想要 2", len(data.Sentences))
	}
	first := data.Sentences[0]
	if first.Time != "present" || first.Aspect != "simple" {
		t.Errorf("第一句归属 = %s.%s，想要 present.simple", first.Time, first.Aspect)
	}
	if len(first.Tags) != 2 || first.Tags[0] != "tag-present.simple" {
		t.Errorf("标签 = %v", first.Tags)
	}
	if got := data.Sentences[1]; got.Time != "past" || got.Aspect != "simple" {
		t.Errorf("第二句归属 = %s.%s，想要 past.simple", got.Time, got.Aspect)
	}
	if len(data.Cells) != 12 || data.Cells[0].Time != "past" {
		t.Errorf("cells 顺序不对：%+v", data.Cells)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := []struct {
		name  string
		meta  func(*metaFile)
		csv   string
		wants string
	}{
		{
			name:  "缺少语法标签",
			csv:   "zh,en,tag\n我吃饭。,I eat.,日常作息\n",
			wants: "没有语法标签",
		},
		{
			name:  "两个语法标签",
			csv:   "zh,en,tag\n我吃饭。,I eat.,tag-present.simple;tag-past.simple\n",
			wants: "多个语法标签",
		},
		{
			name:  "zh 重复",
			csv:   "zh,en,tag\n我吃饭。,I eat.,tag-present.simple\n我吃饭。,I eat too.,tag-past.simple\n",
			wants: "zh 重复",
		},
		{
			name:  "列数不对",
			csv:   "zh,en,tag\n我吃饭。,I eat.,tag-present.simple,多余\n",
			wants: "列数是 4",
		},
		{
			name:  "未知列",
			csv:   "zh,en,sourec\n我吃饭。,I eat.,tag-present.simple\n",
			wants: "未知列",
		},
		{
			name:  "空 tag",
			csv:   "zh,en,tag\n我吃饭。,I eat.,\n",
			wants: "有空值",
		},
		{
			name:  "格子里的语法标签重复",
			meta:  func(m *metaFile) { m.Cells[1].Tag = m.Cells[0].Tag },
			csv:   "zh,en,tag\n我吃饭。,I eat.,tag-present.simple\n",
			wants: "语法标签",
		},
		{
			name:  "formula 重复",
			meta:  func(m *metaFile) { m.Cells[1].Formula = m.Cells[0].Formula },
			csv:   "zh,en,tag\n我吃饭。,I eat.,tag-present.simple\n",
			wants: "formula",
		},
		{
			name:  "缺格子",
			meta:  func(m *metaFile) { m.Cells = m.Cells[:11] },
			csv:   "zh,en,tag\n我吃饭。,I eat.,tag-present.simple\n",
			wants: "缺格子",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.writeMeta(t, tc.meta)
			f.writeCSV(t, tc.csv)
			_, err := Load(f.Dir)
			if err == nil {
				t.Fatal("想要报错，实际通过")
			}
			if !strings.Contains(err.Error(), tc.wants) {
				t.Errorf("错误信息 %q 不含 %q", err.Error(), tc.wants)
			}
		})
	}
}

func TestSplitTags(t *testing.T) {
	got := splitTags(" 现在进行时 ；旅游问路;; 工作 ")
	want := []string{"现在进行时", "旅游问路", "工作"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v，want %v", got, want)
		}
	}
}

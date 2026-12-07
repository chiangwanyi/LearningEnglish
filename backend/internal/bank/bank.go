// Package bank 加载题库，供 /api/bank 一次性发给前端。
//
// 数据只有两个文件：
//
//	data/meta.json      元信息 + 3 个时间 + 4 个体 + 12 格（每格带一个语法标签）
//	data/sentences.csv  全部例句，列固定 zh,en,tag
//
// tag 列用分号分隔多个标签，其中恰好一个是语法标签（如「现在进行时」），
// 它决定这句话属于哪一格；其余都是主题标签（如「旅游问路」），不参与归属计算。
// 句子不再单独存 time/aspect，避免和标签重复写两遍。
package bank

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Meta 是题库的自述信息，前端只做展示。
type Meta struct {
	Title   string `json:"title"`
	Model   string `json:"model"`
	Version string `json:"version"`
	Note    string `json:"note"`
}

// Label 是时间/体的一个取值，key 用于拼接格子名（如 past.perfect）。
type Label struct {
	Key string `json:"key"`
	Zh  string `json:"zh"`
	En  string `json:"en"`
}

// Cell 是 12 格之一。Tag 是这一格的语法标签，CSV 里靠它归属。
type Cell struct {
	Time    string `json:"time"`
	Aspect  string `json:"aspect"`
	Formula string `json:"formula"`
	Note    string `json:"note"`
	Tag     string `json:"tag"`
}

// Sentence 是一条例句。Tags 保留原始标签顺序，第一个是语法标签。
type Sentence struct {
	Time   string   `json:"time"`
	Aspect string   `json:"aspect"`
	Zh     string   `json:"zh"`
	En     string   `json:"en"`
	Tags   []string `json:"tags"`
}

// Data 是 /api/bank 的响应体，也是前端的 BankData。
type Data struct {
	Meta      Meta       `json:"meta"`
	Times     []Label    `json:"times"`
	Aspects   []Label    `json:"aspects"`
	Cells     []Cell     `json:"cells"`
	Sentences []Sentence `json:"sentences"`
}

// csvSpec 是 meta.json 里对 CSV 的约定，缺省按 zh,en,tag / 分号分隔。
type csvSpec struct {
	File    string   `json:"file"`
	Columns []string `json:"columns"`
	Key     string   `json:"key"`
	TagSep  string   `json:"tag_sep"`
}

type metaFile struct {
	Meta    Meta    `json:"meta"`
	CSV     csvSpec `json:"csv"`
	Times   []Label `json:"times"`
	Aspects []Label `json:"aspects"`
	Cells   []Cell  `json:"cells"`
}

const (
	defaultFile   = "sentences.csv"
	defaultKey    = "zh"
	defaultTagSep = ";"
)

// Load 读取并校验题库。任何不一致都返回带行号的错误，宁可不启动也不带着坏数据跑。
func Load(dir string) (*Data, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err != nil {
		return nil, fmt.Errorf("读取 meta.json：%w", err)
	}
	var mf metaFile
	if err := json.Unmarshal(raw, &mf); err != nil {
		return nil, fmt.Errorf("meta.json 不是合法 JSON：%w", err)
	}

	var errs []string
	times, aspects, cells := validateMeta(mf, &errs)
	if len(errs) > 0 {
		return nil, errors.New("题库校验失败：\n  - " + strings.Join(errs, "\n  - "))
	}

	spec := mf.CSV
	if spec.File == "" {
		spec.File = defaultFile
	}
	if spec.Key == "" {
		spec.Key = defaultKey
	}
	if spec.TagSep == "" {
		spec.TagSep = defaultTagSep
	}
	cols := spec.Columns
	if len(cols) == 0 {
		cols = []string{"zh", "en", "tag"}
	}

	sentences, err := readSentences(filepath.Join(dir, spec.File), cols, spec.Key, cells)
	if err != nil {
		return nil, err
	}
	if len(sentences) == 0 {
		return nil, fmt.Errorf("%s 里没有例句", spec.File)
	}

	return &Data{
		Meta:      mf.Meta,
		Times:     times,
		Aspects:   aspects,
		Cells:     cells,
		Sentences: sentences,
	}, nil
}

func validateMeta(mf metaFile, errs *[]string) ([]Label, []Label, []Cell) {
	times := append([]Label(nil), mf.Times...)
	aspects := append([]Label(nil), mf.Aspects...)
	if len(times) != 3 {
		*errs = append(*errs, fmt.Sprintf("times 应该是 3 个，实际 %d 个", len(times)))
	}
	if len(aspects) != 4 {
		*errs = append(*errs, fmt.Sprintf("aspects 应该是 4 个，实际 %d 个", len(aspects)))
	}
	if len(uniqueKeys(times)) != len(times) {
		*errs = append(*errs, "times 的 key 有重复")
	}
	if len(uniqueKeys(aspects)) != len(aspects) {
		*errs = append(*errs, "aspects 的 key 有重复")
	}

	timeKeys := map[string]bool{}
	for _, t := range times {
		timeKeys[t.Key] = true
	}
	aspectKeys := map[string]bool{}
	for _, a := range aspects {
		aspectKeys[a.Key] = true
	}

	seenCell := map[string]bool{}
	seenFormula := map[string]string{}
	seenTag := map[string]string{}
	for _, c := range mf.Cells {
		if !timeKeys[c.Time] || !aspectKeys[c.Aspect] {
			*errs = append(*errs, fmt.Sprintf("cells 里出现未知组合 %s.%s", c.Time, c.Aspect))
			continue
		}
		key := c.Time + "." + c.Aspect
		if seenCell[key] {
			*errs = append(*errs, "cells 重复："+key)
		}
		seenCell[key] = true

		if strings.TrimSpace(c.Formula) == "" {
			*errs = append(*errs, "cells "+key+" 缺 formula")
		} else if prev, ok := seenFormula[c.Formula]; ok {
			*errs = append(*errs, fmt.Sprintf("formula %q 重复（%s 与 %s），结构训练会出现两个正确答案", c.Formula, prev, key))
		} else {
			seenFormula[c.Formula] = key
		}

		tag := strings.TrimSpace(c.Tag)
		if tag == "" {
			*errs = append(*errs, "cells "+key+" 缺 tag（语法标签，如「现在进行时」）")
		} else if prev, ok := seenTag[tag]; ok {
			*errs = append(*errs, fmt.Sprintf("语法标签 %q 重复（%s 与 %s）", tag, prev, key))
		} else {
			seenTag[tag] = key
		}
	}
	for _, t := range times {
		for _, a := range aspects {
			if !seenCell[t.Key+"."+a.Key] {
				*errs = append(*errs, fmt.Sprintf("cells 缺格子 %s.%s", t.Key, a.Key))
			}
		}
	}

	// 按 times/aspects 的声明顺序输出 cells，前端矩阵按这个顺序渲染。
	byKey := map[string]Cell{}
	for _, c := range mf.Cells {
		byKey[c.Time+"."+c.Aspect] = c
	}
	ordered := make([]Cell, 0, len(byKey))
	for _, t := range times {
		for _, a := range aspects {
			if c, ok := byKey[t.Key+"."+a.Key]; ok {
				ordered = append(ordered, c)
			}
		}
	}

	return times, aspects, ordered
}

func readSentences(path string, cols []string, key string, cells []Cell) ([]Sentence, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("读取 %s：%w", filepath.Base(path), err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // 自己校验列数，好给出「多逗号」的提示

	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s 不是合法 CSV：%w", filepath.Base(path), err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s 是空文件", filepath.Base(path))
	}

	header := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		header[i] = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))
	}
	if len(header) > len(cols) {
		return nil, fmt.Errorf("%s 表头多出列：%v（约定 %v）", filepath.Base(path), header, cols)
	}
	idx := map[string]int{}
	for i, h := range header {
		known := false
		for _, c := range cols {
			if h == c {
				known = true
				break
			}
		}
		if !known {
			return nil, fmt.Errorf("%s 有未知列 %q（约定 %v）", filepath.Base(path), h, cols)
		}
		if _, ok := idx[h]; ok {
			return nil, fmt.Errorf("%s 表头列名重复：%s", filepath.Base(path), h)
		}
		idx[h] = i
	}
	for _, c := range cols {
		if _, ok := idx[c]; !ok {
			return nil, fmt.Errorf("%s 缺列 %q（约定 %v）", filepath.Base(path), c, cols)
		}
	}

	tagCell := map[string]Cell{}
	for _, c := range cells {
		tagCell[strings.TrimSpace(c.Tag)] = c
	}

	var errs []string
	var out []Sentence
	seenKey := map[string]int{}
	for i, row := range rows[1:] {
		line := i + 2
		if isBlank(row) {
			continue
		}
		if len(row) != len(header) {
			errs = append(errs, fmt.Sprintf("第 %d 行列数是 %d，表头是 %d 列（多逗号？缺逗号？）", line, len(row), len(header)))
			continue
		}
		get := func(name string) string { return strings.TrimSpace(row[idx[name]]) }
		zh, en, tagText := get("zh"), get("en"), get("tag")
		if zh == "" || en == "" || tagText == "" {
			errs = append(errs, fmt.Sprintf("第 %d 行 zh/en/tag 有空值", line))
			continue
		}
		if prev, ok := seenKey[zh]; ok {
			errs = append(errs, fmt.Sprintf("第 %d 行与第 %d 行的 zh 重复（%s 必须唯一）：%s", prev, line, key, zh))
			continue
		}
		seenKey[zh] = line

		tags := splitTags(tagText)
		var grammar []string
		for _, tag := range tags {
			if _, ok := tagCell[tag]; ok {
				grammar = append(grammar, tag)
			}
		}
		switch len(grammar) {
		case 0:
			errs = append(errs, fmt.Sprintf("第 %d 行没有语法标签（%q 里没有一个对得上 meta.json 的 cells.tag）", line, tagText))
			continue
		case 1:
		default:
			errs = append(errs, fmt.Sprintf("第 %d 行有多个语法标签 %v，一句只能属于一格", line, grammar))
			continue
		}
		c := tagCell[grammar[0]]
		out = append(out, Sentence{
			Time:   c.Time,
			Aspect: c.Aspect,
			Zh:     zh,
			En:     en,
			Tags:   tags,
		})
	}
	if len(errs) > 0 {
		return nil, errors.New("题库校验失败：\n  - " + strings.Join(errs, "\n  - "))
	}
	return out, nil
}

// splitTags 同时接受英文分号和中文分号，顺手去掉空标签。
func splitTags(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '；' })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func isBlank(row []string) bool {
	for _, v := range row {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func uniqueKeys(labels []Label) map[string]bool {
	out := make(map[string]bool, len(labels))
	for _, l := range labels {
		out[l.Key] = true
	}
	return out
}

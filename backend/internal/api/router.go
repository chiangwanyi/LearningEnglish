// Package api 是 HTTP 层：解析请求、调 service、写响应。
// 不含业务判断，也直接访问 store——一切数据操作都经过 service。
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tense-trainer/backend/internal/bank"
	"tense-trainer/backend/internal/service"
	"tense-trainer/backend/internal/store"
)

// Handler 持有依赖。
type Handler struct {
	svc     *service.Practice
	log     *slog.Logger
	version string
	// bankJSON 是启动时序列化好的题库：只读、整份发、不随请求变化。
	bankJSON []byte
}

// New 构造 API 层的路由。webDir 为前端静态目录，data 是校验过的题库。
func New(svc *service.Practice, data *bank.Data, log *slog.Logger, version, webDir, allowedOrigin string) http.Handler {
	raw, err := json.Marshal(data)
	if err != nil {
		// 结构里全是基本类型，序列化失败只可能是内存耗尽；此时宁可起不来。
		panic("序列化题库失败: " + err.Error())
	}
	h := &Handler{svc: svc, log: log, version: version, bankJSON: raw}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/bank", h.bank)
	mux.HandleFunc("POST /api/sessions", h.createSession)
	mux.HandleFunc("GET /api/sessions", h.listSessions)
	mux.HandleFunc("GET /api/stats/overview", h.overview)
	mux.HandleFunc("GET /api/wrongs", h.listWrongs)
	mux.HandleFunc("POST /api/wrongs/master", h.masterWrong)

	mux.Handle("/", staticHandler(webDir, log))

	return chain(mux,
		recoverMW(log),
		corsMW(allowedOrigin),
		accessLogMW(log),
	)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "tense-trainer",
		"version": h.version,
		"time":    time.Now().Format(time.RFC3339),
	})
}

// bank 一次性把题库发给前端。题库在启动时读入，改 CSV 后重启进程即可生效。
func (h *Handler) bank(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(h.bankJSON)
}

func (h *Handler) createSession(w http.ResponseWriter, r *http.Request) {
	var in service.SessionInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sess, err := h.svc.RecordSession(in)
	if err != nil {
		h.fail(w, "记录练习", err)
		return
	}
	writeJSON(w, http.StatusCreated, sess)
}

func (h *Handler) listSessions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	rows, err := h.svc.Sessions(service.SessionFilter{Mode: q.Get("mode"), Limit: limit})
	if err != nil {
		h.fail(w, "读取历史", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": rows, "count": len(rows)})
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	ov, err := h.svc.Overview(days)
	if err != nil {
		h.fail(w, "统计总览", err)
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func (h *Handler) listWrongs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	// 默认只返回未掌握的：回顾页要的是「该练什么」，已掌握的不占版面。
	onlyOpen := q.Get("open") != "0"
	rows, err := h.svc.Wrongs(service.WrongFilter{Kind: q.Get("kind"), OnlyOpen: onlyOpen, Limit: limit})
	if err != nil {
		h.fail(w, "读取错题本", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"wrongs": rows, "count": len(rows)})
}

func (h *Handler) masterWrong(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind     string `json:"kind"`
		Key      string `json:"key"`
		Mastered *bool  `json:"mastered"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mastered := true
	if body.Mastered != nil {
		mastered = *body.Mastered
	}
	entry, err := h.svc.SetMastered(body.Kind, body.Key, mastered)
	if err != nil {
		h.fail(w, "更新掌握状态", err)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

// fail 统一错误出口：业务错误 400/404，其余 500 并打日志。
func (h *Handler) fail(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, service.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "没有找到这条错题记录")
	default:
		h.log.Error(action+"失败", "err", err)
		writeError(w, http.StatusInternalServerError, "服务端处理失败，请稍后再试")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.Contains(ct, "application/json") {
		return errors.New("Content-Type 必须是 application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB 足够一轮练习
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("请求体不是合法 JSON：" + err.Error())
	}
	return nil
}

package api

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
)

// indexFile 是这个项目的页面入口：Vue 工程构建产物 web/dist/index.html。
// 题库由 /api/bank 提供，页面必须和后端同源打开，file:// 双击已经不再支持。
var indexFiles = []string{"index.html"}

// staticHandler 提供前端页面。页面与 API 同源，
// 前端不用再操心跨域，也不用把题库打进包里。
func staticHandler(dir string, log *slog.Logger) http.Handler {
	fs := http.FileServer(http.Dir(dir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "" {
			var path string
			for _, name := range indexFiles {
				if p := filepath.Join(dir, name); fileExists(p) {
					path = p
					break
				}
			}
			if path == "" {
				log.Warn("找不到前端页面", "dir", dir, "want", indexFiles, "hint", "用 -web 指定目录")
				writeError(w, http.StatusNotFound, "找不到 index.html，请用 -web 指定前端构建目录（如 ../web/dist）")
				return
			}
			// 页面永远要最新，避免改完 HTML 刷新还是旧的。
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, path)
			return
		}
		if filepath.Ext(r.URL.Path) == ".html" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fs.ServeHTTP(w, r)
	})
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

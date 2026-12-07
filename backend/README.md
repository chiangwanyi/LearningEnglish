# 时态训练 · 后端

两个职责：把 `data/` 里的题库发给前端（`/api/bank`），以及存练习记录（每轮、每题、答了什么、错在哪一格）。

题库只有一份真源：`data/meta.json` + `data/sentences.csv`。后端启动时读入并校验，
前端不再打包题库，所以**页面必须连上后端才能练习**（静态托管 dist 会提示启动后端）。

零第三方依赖，只用 Go 标准库；记录存单个 JSON 文件。

## 跑起来

整个项目（含前端构建）一条命令：

```bash
bash start.sh                         # 需要时构建 web/dist + 编译后端 → http://127.0.0.1:8787
bash start.sh --rebuild --open         # 强制重建，起来后自动开浏览器
bash start.sh --share                  # 额外开个临时公网域名，把服务分享出去
```

`--share` 用 Cloudflare 快速隧道（`cloudflared`），域名形如 `https://xxx.trycloudflare.com`；
隧道固定走 http2（默认 QUIC 要 UDP 7844，常见被拦），分配域名偶发 429 会自动重试 5 次，
全部失败才退到 `localhost.run` 的 `*.app.lhr.life`（`--no-fallback` 禁用兜底，
`--tunnel ssh` 强制走兜底）。隧道不改后端的监听地址（仍连 `127.0.0.1`），
但 `/api/*` 从此对公网开放且没有鉴权，练手够用，别当生产部署。

只跑后端、前端已经构建好：

```bash
cd backend
go run ./cmd/server                   # http://127.0.0.1:8787
```

首页是 `web/dist/index.html`，没有就先构建：`bash run.sh build`（或直接 `bash start.sh`）。
然后在浏览器打开 <http://127.0.0.1:8787/>。

常用参数（都有对应环境变量）：

| 参数 | 默认 | 说明 |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8787` | 监听地址。手机同网访问用 `-addr :8787` |
| `-bank` | `../data` | 题库目录，里面是 `meta.json` 和 `sentences.csv` |
| `-data` | `var/practice.json` | 练习记录文件 |
| `-web` | `..` | 前端目录，实际用 `../web/dist`（Vite 构建产物） |
| `-cors` | `*` | 允许的 Origin。`file://` 页面 Origin 是 null，所以默认放开 |

```bash
go test ./...        # 题库解析 + 领域逻辑单测
go build ./...       # 编译
```

## 目录结构

```
backend/
├── cmd/server/            进程入口：解析参数、加载题库、起 HTTP、优雅退出
├── internal/
│   ├── bank/              题库：读 meta.json + sentences.csv，校验后整份发给前端
│   ├── config/            启动参数
│   ├── model/             领域类型（Session / Attempt / WrongEntry / DB）
│   ├── store/             持久化接口
│   │   └── filestore/     JSON 文件实现：原子写、并发安全
│   ├── service/           业务：记录、错题本、统计（含单测）
│   └── api/               路由、handler、中间件、静态托管
└── var/                   运行时数据（已 gitignore）
```

分层规矩：`api` 只做 HTTP 转换，`service` 只做业务，`store` 只管读写，`bank` 只管题库加载与校验。
换 SQLite 只需要新写一个实现 `store.Store` 的包，`cmd/server` 换一行构造，其余不动。

## 题库格式

`data/meta.json`：

- `meta`：标题、版本、说明
- `times`（3 个）/ `aspects`（4 个）：时间与体的取值
- `cells`（12 个）：每个 `时间.体` 的公式、说明，以及 `tag`（语法标签，如「现在进行时」）
- `csv`：CSV 约定 `{file, columns, key, tag_sep}`

`data/sentences.csv`：列固定 `zh,en,tag`，一行一句，`zh` 全局唯一。

```csv
zh,en,tag
昨天早上我8点吃了早餐。,I had breakfast at 8 yesterday morning.,一般过去时;日常作息;饮食
```

- `tag` 用分号分隔多个标签，中英文分号都认。
- **有且只有一个语法标签**，必须对得上某个 `cells[].tag`，它决定句子属于哪一格。
- 其余是主题标签（如「旅游问路」），不参与归属计算，前端作为小标记展示。
- 校验失败（缺语法标签 / 两个语法标签 / zh 重复 / 列名拼错 / 缺格子 / formula 重复等）会带行号报错并拒绝启动。
- 改完 CSV 重启后端即生效。

## 接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 探活 |
| GET | `/api/bank` | 题库：`{meta,times,aspects,cells,sentences}`，启动时序列化，之后只读 |
| POST | `/api/sessions` | 提交一轮完整练习（带全部作答明细） |
| GET | `/api/sessions?limit=8&mode=drill` | 历史轮次，倒序 |
| GET | `/api/stats/overview?days=14` | 总览：正确率、连续天数、按天、按格子、最薄弱 |
| GET | `/api/wrongs?open=0&kind=cell&limit=100` | 错题本，默认只返回未掌握 |
| POST | `/api/wrongs/master` | `{"kind":"cell","key":"past.perfect","mastered":true}` 手动改掌握状态 |

`/api/bank` 的句子带 `time/aspect`（由语法标签推导）和原始 `tags`：

```json
{
  "time": "past", "aspect": "simple",
  "zh": "昨天早上我8点吃了早餐。",
  "en": "I had breakfast at 8 yesterday morning.",
  "tags": ["一般过去时", "日常作息", "饮食"]
}
```

提交一轮的请求体：

```json
{
  "mode": "sentence",
  "config": { "cells": ["past.simple"], "count": 10, "distract": 3 },
  "started_at": "2026-12-03T21:00:00+08:00",
  "finished_at": "2026-12-03T21:03:00+08:00",
  "duration_ms": 180000,
  "completed": true,
  "attempts": [
    {
      "kind": "sentence",
      "key": "昨天早上我8点吃了早餐。",
      "time": "past", "aspect": "simple",
      "zh": "昨天早上我8点吃了早餐。",
      "en": "I had breakfast at 8 yesterday morning.",
      "prompt": "昨天早上我8点吃了早餐。",
      "answer": "I had breakfast at 8 yesterday morning.",
      "given": "i have breakfast at 8 yesterday morning",
      "ok": false, "hinted": false
    }
  ]
}
```

`kind` 两种：`sentence`（整句拼词，key = 中文原句）、`cell`（12 格指认，key = `past.perfect`）。
`given` 是用户实际拼出/选中的内容——「知道该用 had done 却写成 did」和「完全不会」是两种病，
只存对错就看不出来了。

## 两条判定规则

1. **统计不采信客户端**。`total/correct/wrong/accuracy` 全部由后端从 `attempts` 重算。
2. **错题本按题目归并**。同一题连续答对 `model.MasteryStreak`（=2）次自动标记掌握；
   再答错就清零重开。手动「已掌握」只是提前覆盖，不删记录。

## 数据文件

`var/practice.json`，结构：

```json
{ "version": 1, "updated_at": "...", "sessions": [], "attempts": [], "wrongs": {} }
```

写入走「临时文件 + fsync + rename」，断电不会留下半截 JSON。
作答明细超过 2 万条后丢最旧的，错题本不受影响（错题本是自己维护的聚合，不依赖明细）。
备份就是 `cp var/practice.json`。

## 前端怎么接的

- 页面启动先 `GET /api/bank`，拿到题库才挂载；拿不到就显示「先启动后端」的提示页。
- 每轮结束把「整轮」写进 `localStorage` 的 `tt.outbox` 再发请求：发不出去就留着，
  下次打开页面自动补传。一个请求 = 一轮完整记录，不会出现半轮脏数据。
- 回顾页读后端；请求失败时读 `tt.review.cache` 的上次快照，并标注缓存时间。
- `#review` 可以直接打开回顾页。

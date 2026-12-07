# 时态训练 · 前端

Vite + Vue 3 + TypeScript + Tailwind CSS v4 工程版。

题库不打包进前端：页面启动时向后端 `GET /api/bank` 要数据，拿到才挂载。
所以前端必须和后端一起跑（`bash start.sh`），单独静态托管 `dist` 只会看到「题库没有加载出来」的提示页。

## 跑起来

两个入口，分工固定：`start.sh` 负责「把整个项目跑起来」（构建 + 后端 + 托管页面），
`run.sh` 负责开发、构建、测试这些单项操作。

`run.sh` 会自己判断该在哪跑：`dev` / `build` 这些必须在 Linux 里
（`node_modules` 是 Linux 版，esbuild 带平台二进制），从 Windows 的 Git Bash 敲会自动转发进 WSL；
`test` 反过来留在 Windows，因为要开 Edge 连它的 CDP 端口，WSL 的 NAT 网络够不着。

```bash
bash start.sh              # 整个项目：需要时构建前端 + 编译后端 → http://127.0.0.1:8787
bash start.sh --rebuild    # 强制重建前后端后再起
bash start.sh --open       # 起来后自动开浏览器
bash start.sh --share      # 顺手开个临时公网域名（https://xxx.trycloudflare.com）
bash start.sh --share --tunnel ssh   # 同上，但走 localhost.run（CF 限流时手动指定）

bash run.sh dev            # 只开前端开发服务器 http://127.0.0.1:5174，/api 代理到 8787
bash run.sh build          # 类型检查 → dist/
bash run.sh preview        # 预览构建产物（4173，仍需后端提供题库）
bash run.sh test           # 冒烟测试（自动起后端 + 浏览器）
bash run.sh server-build   # 交叉编译 Windows 版后端（test 用）
bash run.sh typecheck      # 只做类型检查
bash run.sh install        # 只装依赖
```

`--share` 走 Cloudflare 快速隧道（`cloudflared`，不需要账号），拿到的 `trycloudflare.com` 域名
进程一停就失效、每次都不一样。固定 `--protocol http2`：默认的 QUIC 走 UDP 7844，很多网络直接拦。
分配域名时常随机回 429 限流，脚本会自动重试 5 次；全部失败才退到 `localhost.run`（`*.app.lhr.life`），
不想退就加 `--no-fallback`。隧道是明文暴露，`/api/*` 没有鉴权。
服务已经在跑时再敲一次 `--share`，只补隧道，不重启服务。

`bash run.sh dev` 只起前端，后端得另开一个 `bash start.sh`（默认 8787），
否则页面上的题库拿不到。首次运行会自动 `npm install`。
端口可用环境变量改：`PORT=5180 bash run.sh dev`、`API_PORT=8788 bash start.sh`。

不想用脚本也可以直接来（等价，只是不会自动切环境，得自己保证在 WSL 里）：

```bash
cd /mnt/c/Users/jiang/WorkBuddy/2026-12-03-17-17-10/web
npm run dev / npm run build / npm run preview
```

## 目录

```
web/                          前端工程（跑整个项目用仓库根的 start.sh，单项操作用 run.sh）
├── index.html                 Vite 入口（带着主题色、安全区那几个 meta）
├── vite.config.ts             @ 别名、Tailwind 插件、/api 代理
├── src/
│   ├── main.ts                先 initBank() 再挂载；失败显示提示页
│   ├── App.vue                按 screen 切页、键盘快捷键、beforeunload、#review
│   ├── style.css              @theme 设计令牌 + 触屏变体 + 两个 keyframes
│   ├── types.ts               题库与后端接口的类型（对齐 backend 的 JSON）
│   ├── lib/
│   │   ├── bank.ts            initBank()、FORMULA / CELLS / WORD_POOL / tokenize
│   │   ├── api.ts             apiBase、apiFetch、离线 outbox、回顾缓存
│   │   ├── recorder.ts        一轮练习的采集器（结束整轮提交）
│   │   └── format.ts          时间格式、正确率配色
│   ├── stores/
│   │   ├── app.ts             screen、toast
│   │   ├── sentence.ts        造句训练：选格、抽题、拼词、判题
│   │   ├── drill.ts           结构训练：出题、干扰项、判题
│   │   └── review.ts          回顾页：health、overview、错题本、补练
│   └── components/
│       ├── ui/                卡片、按钮、词块、分段控件、矩阵、迷你图、Toast
│       └── screens/           7 个屏幕（setup / quiz / result / drill ×3 / review）
└── tests/ui_smoke.mjs         真浏览器冒烟测试（Edge/Chrome + CDP，零依赖）
```

## 数据从哪来

唯一真源在仓库根的 `data/`：

- `data/meta.json`：3 个时间 × 4 个体、12 格的公式与语法标签
- `data/sentences.csv`：全部例句，列 `zh,en,tag`；`tag` 用分号分隔，其中一个必须是语法标签

Go 后端启动时读取并校验，通过 `/api/bank` 发给前端；前端只保留派生索引（格子的公式、词库、句数）。
改句子 → 改 CSV → 重启后端 → 刷新页面。没有构建步骤，也没有第二份 JSON 产物。

## 样式约定

- 设计令牌在 `src/style.css` 的 `@theme` 里：`bg-card` `text-ink` `border-line` `bg-primary-soft` ……
- 布局、间距、响应式断点一律用工具类写在模板里；只有「触屏 hover 残留」用自定义变体
  `touch:` / `desktop:`，两个 keyframes 用 `--animate-shake` / `--animate-pop`。
- 关键节点带 `data-role` / `data-screen` 锚点，测试脚本按它们定位，不依赖 Tailwind 类名和文案。

## 测试

```bash
bash run.sh test
```

会在 `127.0.0.1:8787` 起一份 Windows 版后端（`backend/bin/tt-server.exe`，没有就先跑
`bash run.sh server-build`），用无头 Edge/Chrome + CDP 走完「设置 → 造句 5 题 → 结果 →
结构训练 12 题 → 结果 → 回顾」，同时断言矩阵栅格列数、可点高度、吸底操作条、横向溢出、
资源加载失败与未捕获异常。每次跑都存两张移动端截图到 `tests/shot-*.png`（已 gitignore）。

也可以手动跑（脚本干的就是这个）：

```bash
bash start.sh &
cd web && node tests/ui_smoke.mjs http://127.0.0.1:8787
```

// 真浏览器冒烟测试：用 Edge/Chrome 的 CDP 驱动完整流程，既验证状态流转，也验证布局。
//   node tests/ui_smoke.mjs http://127.0.0.1:8787
// 前提：node >= 22（自带全局 WebSocket）、本机装了 Edge 或 Chrome。
// 断言锚点全部走 data-role / data-screen，不依赖 Tailwind 类名和按钮文案。
import { spawn } from 'node:child_process'
import { mkdtempSync, rmSync, existsSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const ORIGIN = process.argv[2] || 'http://127.0.0.1:8787'
// 题库由后端 /api/bank 提供，所以测试必须连着后端跑（run.sh test 会自动起一份）。
const PORT = 9333
const CANDIDATES = [
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  'C:/Program Files/Microsoft/Edge/Application/msedge.exe',
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  'C:/Program Files (x86)/Google/Chrome/Application/chrome.exe',
]
const BROWSER = CANDIDATES.find((p) => existsSync(p))
if (!BROWSER) {
  console.error('找不到 Edge / Chrome')
  process.exit(2)
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const results = []
function check(name, ok, actual) {
  results.push({ name, ok })
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}${actual === undefined ? '' : '  → ' + actual}`)
}

class CDP {
  constructor(ws) {
    this.ws = ws
    this.id = 0
    this.waiters = new Map()
    this.errors = []
    // 资源加载失败单独记（后端没起来时 /api/bank 会 404），别混进未捕获异常
    this.netErrors = []
    ws.onmessage = (e) => {
      const m = JSON.parse(e.data)
      if (m.id && this.waiters.has(m.id)) {
        const w = this.waiters.get(m.id)
        this.waiters.delete(m.id)
        w(m)
        return
      }
      if (m.method === 'Runtime.exceptionThrown') {
        this.errors.push(m.params.exceptionDetails.text + ' ' + (m.params.exceptionDetails.exception?.description || ''))
      }
      if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') {
        if (/Failed to load resource/.test(m.params.entry.text)) this.netErrors.push(m.params.entry.text)
        else this.errors.push(m.params.entry.text)
      }
    }
  }

  send(method, params = {}) {
    return new Promise((resolve, reject) => {
      const id = ++this.id
      this.waiters.set(id, (m) => (m.error ? reject(new Error(JSON.stringify(m.error))) : resolve(m.result)))
      this.ws.send(JSON.stringify({ id, method, params }))
    })
  }

  async eval(expression) {
    const r = await this.send('Runtime.evaluate', {
      expression,
      returnByValue: true,
      awaitPromise: true,
    })
    if (r.exceptionDetails) throw new Error('页面内异常: ' + (r.exceptionDetails.exception?.description || r.exceptionDetails.text))
    return r.result.value
  }

  async until(expression, timeout = 8000, label = expression) {
    const deadline = Date.now() + timeout
    while (Date.now() < deadline) {
      try {
        if (await this.eval(expression)) return true
      } catch {
        /* reload 期间执行上下文会短暂失效，重试即可 */
      }
      await sleep(100)
    }
    throw new Error('等待超时: ' + label)
  }

  async click(selector) {
    return this.eval(`(() => {
      const el = document.querySelector(${JSON.stringify(selector)});
      if (!el) throw new Error('找不到 ' + ${JSON.stringify(selector)});
      el.click();
      return true;
    })()`)
  }

  async screen() {
    return this.eval(`document.querySelector('[data-screen]')?.dataset.screen || ''`)
  }
}

function launch() {
  const profile = mkdtempSync(join(tmpdir(), 'tt-cdp-'))
  const proc = spawn(
    BROWSER,
    [
      '--headless=new',
      '--disable-gpu',
      '--hide-scrollbars',
      '--no-first-run',
      '--no-default-browser-check',
      `--remote-debugging-port=${PORT}`,
      `--user-data-dir=${profile}`,
      '--window-size=1280,900',
      ORIGIN,
    ],
    { stdio: 'ignore' },
  )
  return { proc, profile }
}

async function connect() {
  for (let i = 0; i < 100; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${PORT}/json/list`)).json()
      const target = list.find((t) => t.type === 'page' && t.url.startsWith(ORIGIN))
      if (target?.webSocketDebuggerUrl) {
        const ws = new WebSocket(target.webSocketDebuggerUrl)
        await new Promise((res, rej) => {
          ws.onopen = res
          ws.onerror = rej
        })
        return new CDP(ws)
      }
    } catch {
      /* 还没起来 */
    }
    await sleep(300)
  }
  throw new Error('连不上 CDP')
}

const { proc, profile } = launch()
let cdp
try {
  cdp = await connect()
  await cdp.send('Runtime.enable')
  await cdp.send('Page.enable')
  await cdp.send('Log.enable')
  await cdp.send('Emulation.setDeviceMetricsOverride', {
    width: 1280,
    height: 900,
    deviceScaleFactor: 1,
    mobile: false,
  })

  // 先等导航完成，否则 localStorage 会因为还在 about:blank 被拒
  await cdp.until(
    `location.href.startsWith(${JSON.stringify(ORIGIN)}) && document.readyState === 'complete'`,
    15000,
    '页面加载完成',
  )

  // 清掉上一次测试留下的本地队列，让起点干净
  await cdp.eval(`localStorage.clear(); true`)
  await cdp.send('Page.reload')

  // ---------- 设置页 ----------
  await cdp.until(`!!document.querySelector('[data-screen="setup"]')`, 15000, '设置页挂载')
  const setup = JSON.parse(
    await cdp.eval(`JSON.stringify({
      cells: document.querySelectorAll('[data-screen="setup"] [data-role="cell"]').length,
      pool: (document.body.innerText.match(/题库 (\\d+) 句/) || [])[1],
      startDisabled: document.querySelector('[data-role="start"]')?.disabled,
      overflow: document.documentElement.scrollWidth > window.innerWidth + 2,
    })`),
  )
  check('不再渲染时间×体矩阵', setup.cells === 0, setup.cells)
  check('题库句数 = 60', setup.pool === '60', setup.pool)
  check('开始按钮可用', setup.startDisabled === false)
  check('桌面端无横向溢出', setup.overflow === false)

  // 选 5 句，开始训练
  await cdp.eval(
    `[...document.querySelectorAll('[data-screen="setup"] button')].find(b => b.textContent.trim() === '5 句').click(); true`,
  )
  await cdp.click('[data-role="start"]')
  await cdp.until(`!!document.querySelector('[data-screen="quiz"]')`, 5000, '进入答题页')

  const quiz = JSON.parse(
    await cdp.eval(`JSON.stringify({
      tiles: document.querySelectorAll('[data-screen="quiz"] [data-role="word-pool"] [data-role="tile"]').length,
      placeholder: document.body.innerText.includes('点击下方的词块'),
      checkDisabled: document.querySelector('[data-role="check"]')?.disabled,
      counter: (document.body.innerText.match(/(\\d+) \\/ (\\d+) 词/) || []).slice(1).join('/'),
      index: (document.body.innerText.match(/(\\d+) \\/ 5/) || [])[1],
      tags: document.querySelectorAll('[data-screen="quiz"] [data-role="tag-list"]').length,
    })`),
  )
  check('词库有词块', quiz.tiles >= 3, quiz.tiles)
  check('答案区显示占位提示', quiz.placeholder === true)
  check('未选词时「检查」不可点', quiz.checkDisabled === true)
  check('题号显示第 1 / 5 题', quiz.index === '1', quiz.index)
  check('词数计数从 0 开始', quiz.counter.startsWith('0/'), quiz.counter)
  check('作答前不显示标签', quiz.tags === 0, quiz.tags)

  // 提示首词 → 答案区 1 块
  await cdp.click('[data-role="hint"]')
  const hinted = JSON.parse(
    await cdp.eval(`JSON.stringify({
      picked: document.querySelectorAll('[data-screen="quiz"] [data-role="answer-zone"] [data-role="tile"]').length,
      used: document.querySelectorAll('[data-screen="quiz"] [data-role="word-pool"] [data-role="tile"]:disabled').length,
      checkDisabled: document.querySelector('[data-role="check"]')?.disabled,
    })`),
  )
  check('提示后答案区有 1 块', hinted.picked === 1, hinted.picked)
  check('对应的词库块被标为已用', hinted.used === 1, hinted.used)
  check('有 1 块后「检查」可点', hinted.checkDisabled === false)

  // 清空
  await cdp.click('[data-role="clear"]')
  const cleared = await cdp.eval(
    `document.querySelectorAll('[data-screen="quiz"] [data-role="answer-zone"] [data-role="tile"]').length`,
  )
  check('清空后答案区为空', cleared === 0, cleared)

  // 故意答错：只放一个词
  await cdp.eval(
    `document.querySelector('[data-screen="quiz"] [data-role="word-pool"] [data-role="tile"]').click(); true`,
  )
  await cdp.click('[data-role="check"]')
  await cdp.until(`!!document.querySelector('[data-role="next"]')`, 3000, '判题完成')
  const wrong = JSON.parse(
    await cdp.eval(`JSON.stringify({
      shake: document.querySelector('[data-role="answer-zone"]').className.includes('animate-shake'),
      text: document.body.innerText.includes('顺序或选词有误'),
      retry: !!document.querySelector('[data-role="retry"]'),
      tags: document.querySelectorAll('[data-screen="quiz"] [data-role="tag-list"]').length,
      score: document.body.innerText.match(/错误 \\d+/g),
    })`),
  )
  check('答错后答案区抖动', wrong.shake === true)
  check('答错后有正确答案提示', wrong.text === true)
  check('答错后出现「再试一次」', wrong.retry === true)
  check('提交后才显示标签', wrong.tags > 0, wrong.tags)

  // 「再试一次」回到可作答状态
  await cdp.click('[data-role="retry"]')
  const retried = await cdp.eval(`!!document.querySelector('[data-role="check"]')`)
  check('再试一次回到作答态', retried === true)

  // 剩下几题一律故意答错：点第一个词 + 检查 + 下一题，直到进结果页
  for (let i = 0; i < 8; i++) {
    if (await cdp.eval(`!!document.querySelector('[data-screen="result"]')`)) break
    await cdp.eval(
      `document.querySelector('[data-screen="quiz"] [data-role="word-pool"] [data-role="tile"]').click(); true`,
    )
    await cdp.click('[data-role="check"]')
    await cdp.until(`!!document.querySelector('[data-role="next"]')`, 3000, `第 ${i + 2} 题判题`)
    await cdp.click('[data-role="next"]')
    await sleep(120)
  }
  await cdp.until(`!!document.querySelector('[data-screen="result"]')`, 5000, '进入结果页')
  const result = JSON.parse(
    await cdp.eval(`JSON.stringify({
      text: document.body.innerText,
    })`),
  )
  check('结果页显示正确率', result.text.includes('% 正确率'))
  check('结果页统计 5 题', result.text.includes('共 5 题'))
  check('结果页列出错题', /错题回顾 · \d+ 句/.test(result.text), (result.text.match(/错题回顾 · \d+ 句/) || [])[0])

  // 回到设置页
  await cdp.eval(
    `[...document.querySelectorAll('[data-screen="result"] button')].find(b => b.textContent.includes('调整设置')).click(); true`,
  )
  await cdp.until(`!!document.querySelector('[data-screen="setup"]')`, 4000, '回到设置页')
  check('可从结果页回到设置', true)

  // ---------- 结构训练 ----------
  await cdp.eval(
    `[...document.querySelectorAll('button')].find(b => b.textContent.trim() === '结构训练').click(); true`,
  )
  await cdp.until(`!!document.querySelector('[data-screen="drill"]')`, 4000, '进入结构训练设置')
  const drillSetup = JSON.parse(
    await cdp.eval(`JSON.stringify({
      cells: document.querySelectorAll('[data-screen="drill"] [data-role="cell"]').length,
      text: document.body.innerText.includes('全表速查'),
    })`),
  )
  check('结构训练速查表 12 格', drillSetup.cells === 12, drillSetup.cells)

  await cdp.click('[data-role="drill-start"]')
  await cdp.until(`!!document.querySelector('[data-screen="drill-quiz"]')`, 4000, '进入结构训练答题')
  const dq = JSON.parse(
    await cdp.eval(`JSON.stringify({
      opts: document.querySelectorAll('[data-role="opt"]').length,
      prompt: document.querySelector('[data-screen="drill-quiz"] .font-mono')?.textContent?.trim(),
      next: !!document.querySelector('[data-role="drill-next"]'),
    })`),
  )
  check('每题 4 个选项', dq.opts === 4, dq.opts)
  check('未作答时不显示「下一题」', dq.next === false)

  await cdp.eval(`document.querySelector('[data-role="opt"]').click(); true`)
  await cdp.until(`!!document.querySelector('[data-role="drill-next"]')`, 3000, '选项反馈')
  const dq2 = JSON.parse(
    await cdp.eval(`JSON.stringify({
      ok: document.querySelectorAll('[data-role="opt"].bg-ok-soft').length,
      bad: document.querySelectorAll('[data-role="opt"].bg-bad-soft').length,
      rest: document.querySelectorAll('[data-role="opt"]:not(.bg-ok-soft):not(.bg-bad-soft)').length,
      minimap: document.querySelectorAll('[data-role="minimap"] .bg-primary').length,
      example: document.body.innerText.includes('这个格子的例句'),
    })`),
  )
  check('选定后标出正确项或错选项', dq2.ok + dq2.bad >= 1, `ok=${dq2.ok} bad=${dq2.bad}`)
  check('未选项保持中性（没有全部标绿/标红）', dq2.rest >= 2, dq2.rest)
  check('迷你矩阵标出答案格', dq2.minimap >= 1, dq2.minimap)
  check('显示该格例句', dq2.example === true)

  // 走完 12 题
  for (let i = 0; i < 11; i++) {
    await cdp.eval(`document.querySelector('[data-role="opt"]').click(); true`)
    await cdp.until(`!!document.querySelector('[data-role="drill-next"]')`, 3000, `第 ${i + 2} 题`)
    await cdp.click('[data-role="drill-next"]')
    await sleep(100)
  }
  await cdp.eval(`document.querySelector('[data-role="opt"]').click(); true`)
  await sleep(150)
  await cdp.click('[data-role="drill-next"]')
  await cdp.until(`!!document.querySelector('[data-screen="drill-result"]')`, 5000, '结构训练结果页')
  const dres = await cdp.eval(`document.body.innerText`)
  check('结构训练结果页有正确率', dres.includes('% 正确率'))
  check('结构训练结果页统计 12 题', dres.includes('共 12 题'))

  // ---------- 回顾页 ----------
  await cdp.eval(
    `[...document.querySelectorAll('[data-screen="drill-result"] button')].find(b => b.textContent.includes('看错题本')).click(); true`,
  )
  await cdp.until(`!!document.querySelector('[data-screen="review"]')`, 6000, '进入回顾页')
  // 回顾页的卡片是异步拉的：等「总览」落地，否则读到的是半成品
  await cdp.until(`document.body.innerText.includes('总览')`, 10000, '回顾数据就绪')
  const review = JSON.parse(
    await cdp.eval(`JSON.stringify({
      text: document.body.innerText,
      input: document.querySelector('[data-screen="review"] input')?.value,
      overflow: document.documentElement.scrollWidth > window.innerWidth + 2,
    })`),
  )
  check('后端已连上，不再显示离线提示', !review.text.includes('后端未连接'))
  check('总览卡片出现', review.text.includes('总览'))
  const totalQ = Number((review.text.match(/· (\d+) 题/) || [])[1])
  check('总览统计到本轮题目', totalQ >= 12, `${totalQ} 题`)
  check('连续练习天数出现', /连续练习/.test(review.text))
  check('错题本有内容', /错题本/.test(review.text))
  const wrongRows = await cdp.eval(
    `[...document.querySelectorAll('[data-screen="review"] button')].filter(b => b.textContent.trim() === '重练').length`,
  )
  check('错题本每行都能重练', wrongRows >= 1, wrongRows)
  check('最近练习列出来了', review.text.includes('最近练习'))

  // ---------- 移动端布局 ----------
  await cdp.send('Emulation.setDeviceMetricsOverride', {
    width: 390,
    height: 844,
    deviceScaleFactor: 3,
    mobile: true,
  })
  await cdp.send('Page.reload')
  await cdp.until(`!!document.querySelector('[data-screen="setup"]')`, 8000, '移动端挂载')
  const mobile = JSON.parse(
    await cdp.eval(`JSON.stringify({
      overflow: document.documentElement.scrollWidth - window.innerWidth,
      startH: Math.round(document.querySelector('[data-role="start"]').getBoundingClientRect().height),
      bodyW: Math.round(document.body.getBoundingClientRect().width),
    })`),
  )
  check('移动端无横向溢出', mobile.overflow <= 2, mobile.overflow + 'px')
  check('移动端主按钮高度 ≥ 44px', mobile.startH >= 44, mobile.startH)

  // 移动端吸底操作条：答题页底部按钮固定在视口底
  await cdp.click('[data-role="start"]')
  await cdp.until(`!!document.querySelector('[data-screen="quiz"]')`, 4000, '移动端答题页')
  const sticky = JSON.parse(
    await cdp.eval(`(() => {
      const next = document.querySelector('[data-role="check"]');
      const bar = next.closest('div');
      const r = bar.getBoundingClientRect();
      return JSON.stringify({
        fixed: getComputedStyle(bar).position,
        atBottom: Math.abs(r.bottom - window.innerHeight) < 2,
        overflow: document.documentElement.scrollWidth - window.innerWidth,
      });
    })()`),
  )
  check('移动端操作条吸底', sticky.fixed === 'fixed' && sticky.atBottom === true, `${sticky.fixed} bottom=${sticky.atBottom}`)
  check('答题页无横向溢出', sticky.overflow <= 2, sticky.overflow + 'px')

  const shot = await cdp.send('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true })
  const { writeFileSync } = await import('node:fs')
  writeFileSync(join(process.cwd(), 'tests', 'shot-mobile-quiz.png'), Buffer.from(shot.data, 'base64'))

  check('运行期间无未捕获异常', cdp.errors.length === 0, cdp.errors.slice(0, 3).join(' | ') || '0')
  check('没有资源加载失败', cdp.netErrors.length === 0, cdp.netErrors.slice(0, 2).join(' | ') || '0')

  const failed = results.filter((r) => !r.ok)
  console.log(`\n${results.length - failed.length}/${results.length} 通过`)
  if (failed.length) {
    console.log('失败项：\n' + failed.map((f) => '  - ' + f.name).join('\n'))
    process.exitCode = 1
  }
} catch (e) {
  console.error('测试中断：', e.message)
  process.exitCode = 1
} finally {
  try {
    cdp?.ws.close()
  } catch {}
  proc.kill()
  await sleep(300)
  try {
    rmSync(profile, { recursive: true, force: true })
  } catch {}
}

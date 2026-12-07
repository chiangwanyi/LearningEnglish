import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import App from './App.vue'
import { initBank } from '@/lib/bank'

function escapeHtml(text: string): string {
  return text.replace(/[&<>"']/g, (ch) => {
    switch (ch) {
      case '&':
        return '&amp;'
      case '<':
        return '&lt;'
      case '>':
        return '&gt;'
      case '"':
        return '&quot;'
      default:
        return '&#39;'
    }
  })
}

/** 题库来自后端，拿不到就没法练：给一句能照着做的提示，不留白屏。 */
function showFatal(message: string): void {
  const el = document.getElementById('app')
  if (!el) return
  el.innerHTML = `
    <div style="min-height:100vh;display:flex;align-items:center;justify-content:center;padding:24px;background:#f5f6fa;color:#1b2030;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Microsoft YaHei',sans-serif">
      <div style="max-width:420px;width:100%;background:#fff;border:1px solid #e6e8f0;border-radius:16px;padding:24px">
        <h1 style="margin:0 0 8px;font-size:18px">题库没有加载出来</h1>
        <p style="margin:0 0 12px;color:#6b7280;font-size:14px;line-height:1.6">${escapeHtml(message)}</p>
        <p style="margin:0 0 8px;color:#6b7280;font-size:14px">题库由 Go 后端提供，先启动它再刷新：</p>
        <pre style="margin:0 0 16px;padding:10px 12px;background:#f5f6fa;border-radius:8px;font-size:13px;overflow:auto">bash start.sh</pre>
        <button id="bank-retry" style="border:0;border-radius:10px;background:#4f46e5;color:#fff;font-size:14px;padding:10px 16px;cursor:pointer">重新加载</button>
      </div>
    </div>`
  document.getElementById('bank-retry')?.addEventListener('click', () => location.reload())
}

async function bootstrap(): Promise<void> {
  const el = document.getElementById('app')
  if (el) {
    el.innerHTML =
      '<div style="min-height:100vh;display:flex;align-items:center;justify-content:center;color:#6b7280;font-family:-apple-system,BlinkMacSystemFont,sans-serif">正在加载题库…</div>'
  }
  try {
    await initBank()
  } catch (err) {
    showFatal(err instanceof Error ? err.message : String(err))
    return
  }
  createApp(App).use(createPinia()).mount('#app')
}

void bootstrap()

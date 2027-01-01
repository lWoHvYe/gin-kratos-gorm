<template>
  <div v-if="ai.available" class="ai-assistant">
    <button v-if="!ai.open" class="ai-fab" type="button" aria-label="打开购物助手" @click="ai.toggleGeneral">AI</button>
    <section v-else class="ai-panel" aria-label="购物助手">
      <header class="ai-head">
        <strong>购物助手</strong>
        <div class="ai-head-actions">
          <button type="button" class="ai-link" @click="togglePrefs">偏好</button>
          <button type="button" class="ai-close" aria-label="关闭" @click="ai.close()">×</button>
        </div>
      </header>
      <div v-if="ai.context" class="ai-context">
        <div class="ai-context-label">当前{{ ai.context.kind === 'order' ? '订单' : '售后单' }}：{{ ai.context.ref }}</div>
        <div class="ai-context-actions">
          <NuxtLink v-for="link in ai.links" :key="link.to" :to="link.to" class="ai-context-link">
            {{ link.label }}
          </NuxtLink>
          <button type="button" class="ai-link" @click="ai.clearContext()">退出上下文</button>
        </div>
      </div>
      <form v-if="prefsOpen" class="ai-prefs" @submit.prevent="savePrefs">
        <label>品类<input v-model="prefsForm.categories" placeholder="手机,耳机" /></label>
        <label>品牌<input v-model="prefsForm.brands" placeholder="云舟,声谷" /></label>
        <label>预算（元）<span class="ai-budget">
          <input v-model.number="prefsForm.minYuan" type="number" min="0" placeholder="最低" />
          <input v-model.number="prefsForm.maxYuan" type="number" min="0" placeholder="最高" />
        </span></label>
        <label>尺码<input v-model="prefsForm.sizes" placeholder="M,L" /></label>
        <div class="ai-prefs-actions">
          <button type="submit" :disabled="prefsSaving">{{ prefsSaving ? '保存中…' : '保存偏好' }}</button>
          <button type="button" :disabled="prefsSaving" @click="clearPrefs">清除</button>
        </div>
        <p class="ai-hint">仅用于推荐，可随时清除；不会推断敏感信息。</p>
      </form>
      <div ref="listEl" class="ai-messages">
        <p v-if="messages.length === 0" class="ai-hint">
          {{ ai.context ? '可以询问当前记录的状态、下一步或相关政策。' : '可以问我商品推荐、订单状态或退货政策。示例：“Widget 有什么”“我的订单”“退货政策”。' }}
        </p>
        <div v-for="(m, i) in messages" :key="i" :class="['ai-msg', m.role]">
          <span>{{ m.text }}</span>
          <ul v-if="m.tools && m.tools.length" class="ai-tools">
            <li v-for="(t, ti) in m.tools" :key="ti">
              {{ t.state === 'running' ? '调用工具' : (t.state === 'ok' ? '工具完成' : '工具失败') }}：{{ t.name }}
              <span v-if="t.summary"> — {{ t.summary }}{{ t.truncated ? '（已截断）' : '' }}</span>
            </li>
          </ul>
          <p v-if="m.usage" class="ai-usage">
            tokens {{ m.usage.totalTokens }}<span v-if="m.usage.costCents !== undefined"> · 约 {{ (m.usage.costCents / 100).toFixed(2) }} 元</span>
          </p>
          <div v-if="m.attribution && attributionText(m.attribution)" class="ai-attribution">
            <span>{{ attributionText(m.attribution) }}</span>
            <button type="button" class="ai-link" @click="togglePrefs">调整偏好</button>
          </div>
          <div v-if="m.draft" class="ai-draft">
            <strong>购物车草案</strong>
            <ul>
              <li v-for="item in m.draft.items" :key="item.sku_id">
                {{ item.name || ('SKU ' + item.sku_id) }} × {{ item.quantity }}
                <span>{{ (item.price_cent / 100).toFixed(2) }}</span>
              </li>
            </ul>
            <p>合计 {{ (m.draft.total_cent / 100).toFixed(2) }}</p>
            <button
              type="button"
              :disabled="(m.draftConfirmed && m.draftClosed) || m.draftSaving"
              @click="confirmDraft(m)"
            >
              {{ m.draftSaving ? '确认中…' : (m.draftConfirmed ? (m.draftClosed ? '已加入购物车' : '重试完成确认') : '确认加入购物车') }}
            </button>
          </div>
        </div>
        <div v-if="canRate" class="ai-feedback">
          <span>有帮助吗？</span>
          <button type="button" @click="rate(1)">👍</button>
          <button type="button" @click="rate(-1)">👎</button>
          <span v-if="rated">{{ rated === 1 ? '感谢反馈' : '已记录' }}</span>
        </div>
      </div>
      <form class="ai-input" @submit.prevent="send">
        <input
          v-model="input"
          :disabled="sending"
          maxlength="2000"
          :placeholder="ai.context ? '针对当前记录提问…' : '输入问题…'"
          aria-label="问题"
        />
        <button type="submit" :disabled="sending || !input.trim()">{{ sending ? '…' : '发送' }}</button>
      </form>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { isCBTerminal } from '@mall/api'
import { useApi } from '~/composables/useApi'
import { buildChatRequestBody } from '~/utils/ai-context'
import { parseSSEChunk, type SSEEvent } from '~/utils/sse'
import { applyCBEvent, type AssistantFragment, type ToolActivity, type UsageInfo } from '~/utils/aiEvents'
import { useAiAssistant } from '~/stores/aiAssistant'

interface DraftItem {
  sku_id: number
  name?: string
  price_cent: number
  quantity: number
  available: number
  stock_timestamp: number
}

interface CartDraft {
  draft_id: string
  items: DraftItem[]
  total_cent: number
  expires_at: number
}

interface PreferenceAttribution {
  brands?: string[]
  categories?: string[]
  budget_min_cent?: number
  budget_max_cent?: number
  sizes?: string[]
  source?: string
}

interface Message {
  role: 'user' | 'assistant'
  text: string
  attribution?: PreferenceAttribution
  draft?: CartDraft
  draftSaving?: boolean
  draftConfirmed?: boolean
  draftClosed?: boolean
  tools?: ToolActivity[]
  usage?: UsageInfo
  turnId?: string
}

const { token } = useApi()
const ai = useAiAssistant()
const input = ref('')
const sending = ref(false)
const prefsOpen = ref(false)
const prefsSaving = ref(false)
const prefsForm = ref({ categories: '', brands: '', minYuan: 0, maxYuan: 0, sizes: '' })
const messages = ref<Message[]>([])
const rated = ref(0)
const listEl = ref<HTMLElement | null>(null)
let chatAbort: AbortController | null = null

onMounted(async () => {
  await ai.ensureStatus()
  ai.ensureSession()
})

function resetEpisode(): void {
  chatAbort?.abort()
  chatAbort = null
  sending.value = false
  input.value = ''
  rated.value = 0
  messages.value = []
}

watch(() => ai.episode, resetEpisode)

const canRate = computed(() => {
  if (rated.value || sending.value || messages.value.length === 0) return false
  return messages.value[messages.value.length - 1]?.role === 'assistant'
    && Boolean(messages.value[messages.value.length - 1]?.text.trim())
})

async function rate(rating: 1 | -1): Promise<void> {
  if (!token.value) return
  ai.ensureSession()
  rated.value = rating
  try {
    await fetch('/api/v1/ai/feedback', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token.value}` },
      body: JSON.stringify({ session_id: ai.sessionId, rating }),
    })
  } catch {
    // Feedback is best-effort; never block the conversation on it.
  }
}

async function togglePrefs() {
  prefsOpen.value = !prefsOpen.value
  if (!prefsOpen.value || !token.value) return
  try {
    const response = await fetch('/api/v1/ai/preferences', {
      headers: { Authorization: `Bearer ${token.value}` },
    })
    if (!response.ok) return
    const body = await response.json() as {
      preferred_categories?: string[]
      preferred_brands?: string[]
      budget_min_cent?: number
      budget_max_cent?: number
      sizes?: string[]
    }
    prefsForm.value = {
      categories: (body.preferred_categories || []).join(','),
      brands: (body.preferred_brands || []).join(','),
      minYuan: (body.budget_min_cent || 0) / 100,
      maxYuan: (body.budget_max_cent || 0) / 100,
      sizes: (body.sizes || []).join(','),
    }
  } catch {
    // Preferences are optional; ignore load failures.
  }
}

function split(value: string): string[] {
  return value.split(/[,，]/).map(v => v.trim()).filter(Boolean)
}

// attributionText renders only the server-provided, user-scoped fields. The
// server omits empty profiles, so there is no placeholder when no preference
// was applied.
function attributionText(attribution: PreferenceAttribution): string {
  const parts: string[] = []
  if (attribution.brands?.length) parts.push(`品牌 ${attribution.brands.join('、')}`)
  if (attribution.categories?.length) parts.push(`品类 ${attribution.categories.join('、')}`)
  if (attribution.budget_min_cent || attribution.budget_max_cent) {
    const min = attribution.budget_min_cent ? (attribution.budget_min_cent / 100).toFixed(0) : '不限'
    const max = attribution.budget_max_cent ? (attribution.budget_max_cent / 100).toFixed(0) : '不限'
    parts.push(`预算 ¥${min}–${max}`)
  }
  if (attribution.sizes?.length) parts.push(`尺码 ${attribution.sizes.join('、')}`)
  return parts.length ? `本次回答参考了你的偏好：${parts.join(' · ')}` : ''
}

async function savePrefs() {
  if (!token.value || prefsSaving.value) return
  prefsSaving.value = true
  try {
    const response = await fetch('/api/v1/ai/preferences', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token.value}` },
      body: JSON.stringify({
        preferred_categories: split(prefsForm.value.categories),
        preferred_brands: split(prefsForm.value.brands),
        budget_min_cent: Math.max(0, Math.round((prefsForm.value.minYuan || 0) * 100)),
        budget_max_cent: Math.max(0, Math.round((prefsForm.value.maxYuan || 0) * 100)),
        sizes: split(prefsForm.value.sizes),
      }),
    })
    if (response.ok) prefsOpen.value = false
  } catch {
    // Keep the form open on failure.
  } finally {
    prefsSaving.value = false
  }
}

async function clearPrefs() {
  if (!token.value || prefsSaving.value) return
  prefsSaving.value = true
  try {
    const response = await fetch('/api/v1/ai/preferences', {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${token.value}` },
    })
    if (!response.ok) return
    prefsForm.value = { categories: '', brands: '', minYuan: 0, maxYuan: 0, sizes: '' }
  } finally {
    prefsSaving.value = false
  }
}

async function scrollToEnd() {
  await nextTick()
  if (listEl.value) listEl.value.scrollTop = listEl.value.scrollHeight
}

function applyEvent(index: number, ev: SSEEvent) {
  const message = messages.value[index]
  if (!message) return
  // v2 frames reduce through the pure helper (utils/aiEvents): unknown
  // vocabulary and bad payloads degrade per-frame, never break the turn.
  if (!message.tools) message.tools = []
  const frag: AssistantFragment = {
    text: message.text,
    draft: message.draft,
    attribution: message.attribution,
    tools: message.tools,
    usage: message.usage,
    turnId: message.turnId,
  }
  applyCBEvent(frag, ev)
  message.text = frag.errorText ?? frag.text
  if (frag.draft) message.draft = frag.draft as CartDraft
  if (frag.attribution) message.attribution = frag.attribution as PreferenceAttribution
  if (frag.usage) message.usage = frag.usage
  if (frag.turnId) message.turnId = frag.turnId
}

async function confirmDraft(message: Message): Promise<void> {
  if (!message.draft || !token.value || message.draftSaving) return
  if (message.draftConfirmed && message.draftClosed !== false) return
  message.draftSaving = true
  try {
    const response = await fetch('/api/v1/ai/cart-drafts/confirm', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token.value}` },
      body: JSON.stringify({ draft_id: message.draft.draft_id }),
    })
    const body = await response.json().catch(() => null) as { message?: string; draft_closed?: boolean } | null
    if (!response.ok) {
      message.text += `\n${body?.message || '草案已失效，请重新生成。'}`
      return
    }
    message.draftConfirmed = true
    message.draftClosed = body?.draft_closed !== false
    message.text += message.draftClosed ? '\n已确认加入购物车。' : '\n购物车已更新，但草案关闭失败；可点击“重试完成确认”。'
  } catch {
    message.text += '\n确认失败，请稍后重试。'
  } finally {
    message.draftSaving = false
  }
}

async function send() {
  const text = input.value.trim()
  if (!text || sending.value) return
  if (!token.value) {
    messages.value.push({ role: 'assistant', text: '请先登录后再使用购物助手。' })
    return
  }
  input.value = ''
  ai.ensureSession()
  sending.value = true
  rated.value = 0
  messages.value.push({ role: 'user', text })
  const assistant: Message = { role: 'assistant', text: '' }
  messages.value.push(assistant)
  const index = messages.value.length - 1
  await scrollToEnd()
  chatAbort?.abort()
  const controller = new AbortController()
  chatAbort = controller

  try {
    const response = await fetch('/api/v1/ai/chat', {
      method: 'POST',
      signal: controller.signal,
      headers: {
        'Content-Type': 'application/json',
        Accept: 'text/event-stream',
        Authorization: `Bearer ${token.value}`,
      },
      body: JSON.stringify(buildChatRequestBody(ai.sessionId, text, ai.context)),
    })
    if (chatAbort !== controller || controller.signal.aborted) return
    if (!response.ok) {
      const body = await response.json().catch(() => null) as { message?: string } | null
      if (ai.context && (response.status === 404 || response.status === 400)) {
        assistant.text = '当前记录上下文暂时不可用，请刷新页面后重试，或退出上下文后继续咨询。'
      } else {
        assistant.text = response.status === 429
          ? '提问有点频繁，请稍后再试。'
          : body?.message || '助手暂时不可用，请稍后再试。'
      }
      return
    }
    const reader = response.body?.getReader()
    if (!reader) {
      assistant.text = '助手暂时不可用，请稍后再试。'
      return
    }
    const decoder = new TextDecoder()
    let buffer = ''
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break
      if (chatAbort !== controller || controller.signal.aborted) return
      buffer += decoder.decode(value, { stream: true })
      const parsed = parseSSEChunk(buffer)
      buffer = parsed.rest
      for (const ev of parsed.events) {
        if (chatAbort !== controller || controller.signal.aborted) return
        applyEvent(index, ev)
        await scrollToEnd()
        if (isCBTerminal(ev)) return
      }
    }
  } catch (err) {
    if (chatAbort === controller && (err as { name?: string } | null)?.name !== 'AbortError') {
      assistant.text = '网络异常，助手暂时不可用。'
    }
  } finally {
    if (chatAbort === controller) {
      chatAbort = null
      sending.value = false
    }
  }
}
</script>

<style scoped>
.ai-assistant { position: fixed; right: 16px; bottom: 72px; z-index: 30; }
.ai-fab {
  width: 48px; height: 48px; border-radius: 50%; border: 0; cursor: pointer;
  background: var(--mall-primary, #2563eb); color: #fff; font-weight: 700;
  box-shadow: 0 6px 18px rgba(37, 99, 235, 0.35);
}
.ai-panel {
  width: min(360px, calc(100vw - 32px)); height: 460px; max-height: 70vh;
  display: flex; flex-direction: column; background: #fff; border-radius: 14px;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.22); overflow: hidden;
}
.ai-head { display: flex; justify-content: space-between; align-items: center; padding: 12px 14px; border-bottom: 1px solid #e5e7eb; }
.ai-close { border: 0; background: transparent; font-size: 20px; cursor: pointer; color: #6b7280; }
.ai-messages { flex: 1; overflow-y: auto; padding: 12px; background: #f8fafc; }
.ai-hint { color: #6b7280; font-size: 13px; line-height: 1.5; }
.ai-msg { max-width: 85%; margin: 8px 0; padding: 8px 10px; border-radius: 10px; font-size: 14px; line-height: 1.5; white-space: pre-wrap; }
.ai-msg.user { margin-left: auto; background: var(--mall-primary, #2563eb); color: #fff; }
.ai-msg.assistant { margin-right: auto; background: #fff; border: 1px solid #e5e7eb; }
.ai-input { display: flex; gap: 8px; padding: 10px; border-top: 1px solid #e5e7eb; }
.ai-input input { flex: 1; min-width: 0; padding: 8px 10px; border: 1px solid #d1d5db; border-radius: 8px; }
.ai-input button { padding: 8px 14px; border: 0; border-radius: 8px; background: var(--mall-primary, #2563eb); color: #fff; cursor: pointer; }
.ai-input button:disabled { opacity: 0.5; cursor: default; }
.ai-head-actions { display: flex; align-items: center; gap: 6px; }
.ai-link { border: 0; background: transparent; color: #2563eb; cursor: pointer; font-size: 12px; }
.ai-context {
  padding: 8px 12px;
  border-bottom: 1px solid #e5e7eb;
  background: #eff6ff;
  font-size: 12px;
  color: #334155;
}
.ai-context-label { font-weight: 600; margin-bottom: 5px; }
.ai-context-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.ai-context-link { color: #2563eb; text-decoration: none; }
.ai-context-link:hover { text-decoration: underline; }
.ai-prefs {
  display: flex; flex-direction: column; gap: 6px; padding: 10px 12px;
  border-bottom: 1px solid #e5e7eb; background: #f8fafc; font-size: 12px;
}
.ai-prefs label { display: flex; flex-direction: column; gap: 3px; }
.ai-prefs input { border: 1px solid #cbd5e1; border-radius: 6px; padding: 5px 7px; }
.ai-budget { display: flex; gap: 6px; }
.ai-budget input { width: 0; flex: 1; }
.ai-prefs-actions { display: flex; gap: 8px; }
.ai-prefs-actions button {
  border: 1px solid #cbd5e1; border-radius: 6px; padding: 5px 9px;
  background: #fff; cursor: pointer;
}
.ai-attribution {
  display: flex; align-items: center; gap: 6px; flex-wrap: wrap;
  margin-top: 6px; padding: 5px 7px; border-radius: 6px;
  background: #f1f5f9; color: #475569; font-size: 12px;
}
.ai-attribution button { border: 0; background: transparent; padding: 0; font-size: 12px; }
.ai-tools { margin: 6px 0 0; padding-left: 18px; color: #64748b; font-size: 12px; }
.ai-usage { margin: 4px 0 0; color: #94a3b8; font-size: 12px; }
.ai-draft {
  margin-top: 8px; padding: 10px; border: 1px solid #dbeafe; border-radius: 8px;
  background: #f8fbff; font-size: 13px;
}
.ai-draft ul { margin: 6px 0; padding-left: 18px; }
.ai-draft li { margin: 3px 0; }
.ai-draft button {
  border: 0; border-radius: 6px; padding: 6px 10px; cursor: pointer;
  background: var(--mall-primary, #2563eb); color: #fff;
}
.ai-draft button:disabled { opacity: 0.6; cursor: default; }
.ai-feedback { display: flex; align-items: center; gap: 6px; margin: 6px 0 0; color: #6b7280; font-size: 12px; }
.ai-feedback button { border: 1px solid #e5e7eb; background: #fff; border-radius: 6px; cursor: pointer; padding: 2px 6px; }
</style>

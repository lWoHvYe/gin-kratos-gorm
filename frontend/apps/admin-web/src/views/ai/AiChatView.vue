<script setup lang="ts">
import { reactive, ref } from 'vue'
import { adminApi, isCBEvent, streamAdminAIChat, type AdminAIChatEvent } from '@mall/api'

interface CampaignDraft {
  campaign: Record<string, unknown>
  rule: Record<string, unknown>
  notes?: string[]
}
interface CampaignAction {
  turnId: string
  actionId: string
  draftJson: string
  draft: CampaignDraft
  checkpointId: string
  state: string
  confirming: boolean
  confirmChecked: boolean
  notice: string
}
interface ChatMessage {
  role: 'user' | 'assistant'
  text: string
  tools: string[]
  usage?: string
  action?: CampaignAction
  error?: string
  /** Set only by a successful `done` terminal frame (bug bff-ai-timeout / F-1). */
  turnSucceeded?: boolean
}

const input = ref('')
const sending = ref(false)
const messages = ref<ChatMessage[]>([])
const sessionId = ref(`admin-${Date.now()}-${Math.random().toString(16).slice(2)}`)

function parseDraft(raw: string): CampaignDraft | null {
  try {
    const draft = JSON.parse(raw) as CampaignDraft
    return draft && typeof draft.campaign === 'object' && typeof draft.rule === 'object' ? draft : null
  } catch { return null }
}

function applyEvent(message: ChatMessage, event: AdminAIChatEvent): void {
  if (event.type === 'delta' && event.delta) message.text += event.delta
  if (isCBEvent(event, 'tool_call')) {
    message.tools.push(event.payload.name)
  }
  if (isCBEvent(event, 'tool_result')) {
    const name = event.payload.name
    const mark = `${name} ${event.payload.ok ? '✓' : '✗'}`
    const index = message.tools.findIndex(tool => tool === name)
    if (index >= 0) message.tools[index] = mark
    else message.tools.push(mark)
  }
  if (isCBEvent(event, 'usage')) {
    const cost = event.payload.cost_cents !== undefined ? ` · ~${(event.payload.cost_cents / 100).toFixed(2)} 元` : ''
    message.usage = `tokens ${event.payload.total_tokens}（prompt ${event.payload.prompt_tokens}/completion ${event.payload.completion_tokens}）${cost}`
  }
  if (isCBEvent(event, 'error')) message.error = event.error || '助手暂时不可用，请稍后再试。'
  // Only a successful done frame finalizes the turn; mall-ai writes the done
  // marker on successful commit only, so an error/stream-cut turn's Start is
  // always a 409. Keep the action button disabled and guide regeneration.
  if (event.type === 'done') message.turnSucceeded = true
  if (isCBEvent(event, 'draft') && event.draft_json && event.action_type === 'campaign_draft') {
    const draft = parseDraft(event.draft_json)
    if (draft && event.turn_id && event.action_id) message.action = reactive({
      turnId: event.turn_id, actionId: event.action_id, draftJson: event.draft_json, draft,
      checkpointId: '', state: '', confirming: false, confirmChecked: false, notice: '',
    })
  }
}

async function send(): Promise<void> {
  const text = input.value.trim()
  if (!text || sending.value) return
  input.value = ''
  sending.value = true
  messages.value.push({ role: 'user', text, tools: [] })
  const assistant = reactive<ChatMessage>({ role: 'assistant', text: '', tools: [] })
  messages.value.push(assistant)
  let finished = false
  try {
    await streamAdminAIChat({ session_id: sessionId.value, message: text }, (event) => {
      applyEvent(assistant, event)
      if (event.type === 'done' || event.type === 'error') finished = true
    })
    if (!finished && !assistant.error) assistant.error = '回复未完整结束，请重试并生成新的 turn。'
  } catch (err) {
    assistant.error = err instanceof Error ? err.message : '助手暂时不可用，请稍后再试。'
  } finally { sending.value = false }
}

async function startReview(action: CampaignAction, message: ChatMessage): Promise<void> {
  if (!message.turnSucceeded || action.confirming || action.checkpointId) return
  action.confirming = true; action.notice = ''
  try {
    const reply = await adminApi.ai.startCampaignDraft({ turn_id: action.turnId, action_id: action.actionId })
    const draft = parseDraft(reply.draft_json)
    if (!draft) throw new Error('服务端返回的草案无效')
    action.draft = draft; action.draftJson = reply.draft_json; action.checkpointId = reply.checkpoint_id
    action.state = 'INTERRUPTED'; action.confirmChecked = false
  } catch (err) {
    action.notice = err instanceof Error ? err.message : '发起审核失败，请重新生成草案。'
  } finally { action.confirming = false }
}

async function confirmAction(action: CampaignAction): Promise<void> {
  if (!action.checkpointId || !action.confirmChecked || action.confirming) return
  action.confirming = true; action.notice = ''
  try {
    const result = await adminApi.ai.confirmCampaignDraft(action.checkpointId, {
      campaign: action.draft.campaign, rule: action.draft.rule, confirm: true,
    })
    action.state = result.checkpoint_state ?? (result.checkpoint_closed ? 'SAVED' : 'CONFIRMING')
    action.notice = result.checkpoint_closed ? '已保存为 DRAFT；未生效。'
      : '已保存为 DRAFT，但 checkpoint 未关闭；请点击“重试关闭审核”。'
    if (result.checkpoint_closed) action.checkpointId = ''
  } catch (err) {
    action.notice = err instanceof Error ? err.message : '确认保存失败；若未保存请重试。'
  } finally { action.confirming = false }
}

async function abortAction(action: CampaignAction): Promise<void> {
  if (!action.checkpointId || action.confirming) return
  action.confirming = true; action.notice = ''
  try {
    await adminApi.ai.abortCampaignDraft(action.checkpointId)
    action.state = 'FAILED'; action.notice = '已标记 FAILED；可修正后重试确认。'
  } catch (err) { action.notice = err instanceof Error ? err.message : '标记 FAILED 失败' }
  finally { action.confirming = false }
}

function show(value: unknown): string { return JSON.stringify(value, null, 2) }
</script>

<template>
  <div class="page">
    <div class="page-header"><div><h1 class="page-title">AI 助手</h1>
      <div class="page-subtitle">管理员 Chat 生成活动草案；审核通过后才保存 DRAFT，AI 不直接写库</div></div></div>
    <div class="panel">
      <el-alert type="info" :closable="false" show-icon
        title="只在成功 turn 的 campaign draft 可“发起审核”；不会使用旧的无 turn 创建路径。" />
      <div class="messages">
        <div v-for="(message, index) in messages" :key="index" :class="['message', message.role]">
          <div class="bubble">
            <div v-if="message.role === 'assistant' && message.tools.length" class="tools">工具：{{ message.tools.join(' → ') }}</div>
            <div v-if="message.usage" class="usage">{{ message.usage }}</div>
            <div v-if="message.text" class="text">{{ message.text }}</div>
            <div v-if="message.error" class="error">{{ message.error }}</div>
            <div v-if="message.action" class="action">
              <div class="action-head">Campaign draft action</div>
              <div class="action-meta">turn: <code>{{ message.action.turnId }}</code><br />action: <code>{{ message.action.actionId }}</code></div>
              <pre class="draft">{{ show(message.action.draft) }}</pre>
              <el-alert v-if="message.action.notice" class="notice" :closable="false" show-icon
                :type="message.action.notice.includes('未关闭') ? 'warning' : 'info'" :title="message.action.notice" />
              <div class="action-buttons">
                <el-button type="primary" :loading="message.action.confirming"
                  :disabled="!message.turnSucceeded || Boolean(message.action.checkpointId) || message.action.confirming"
                  @click="startReview(message.action, message)">发起审核</el-button>
                <span v-if="!message.turnSucceeded" class="turn-wait">回复未完整结束，请重新生成草案后再发起审核。</span>
                <span v-if="message.action.state" class="state">state: {{ message.action.state }}</span>
              </div>
              <div v-if="message.action.checkpointId" class="confirm">
                <el-checkbox v-model="message.action.confirmChecked">我已核对草案，确认保存 DRAFT（不立即生效）</el-checkbox>
                <div class="action-buttons">
                  <el-button type="success" :loading="message.action.confirming"
                    :disabled="!message.action.confirmChecked || message.action.confirming"
                    @click="confirmAction(message.action)">{{ message.action.state === 'CONFIRMING' ? '重试关闭审核' : '确认保存 DRAFT' }}</el-button>
                  <el-button :disabled="message.action.confirming" @click="abortAction(message.action)">标记 FAILED</el-button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="composer">
        <el-input v-model="input" type="textarea" :rows="3" maxlength="2000" show-word-limit
          placeholder="例如：帮我生成一个满 300 减 30、持续 7 天的活动草案" @keydown.ctrl.enter.prevent="send" />
        <el-button type="primary" :loading="sending" :disabled="sending || !input.trim()" @click="send">发送</el-button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.page { display: grid; gap: 16px; }
.page-title { margin: 0; font-size: 22px; }
.page-subtitle { margin-top: 6px; color: var(--mall-muted); }
.panel { background: #fff; border: 1px solid var(--mall-border); border-radius: 10px; padding: 16px; display: grid; gap: 14px; }
.messages { display: grid; gap: 12px; max-height: 52vh; overflow-y: auto; }
.message { display: flex; }
.message.user { justify-content: flex-end; }
.bubble { max-width: 86%; padding: 10px 12px; border-radius: 10px; background: #f8fafc; display: grid; gap: 8px; }
.message.user .bubble { background: #eff6ff; }
.tools { color: var(--mall-muted); font-size: 12px; }
.usage { color: var(--mall-muted); font-size: 12px; }
.turn-wait { color: var(--mall-muted); font-size: 12px; }
.text { white-space: pre-wrap; }
.error { color: #b91c1c; white-space: pre-wrap; }
.action { border: 1px solid #bfdbfe; border-radius: 8px; padding: 10px; display: grid; gap: 8px; }
.action-head { font-weight: 600; }
.action-meta { font-size: 12px; color: var(--mall-muted); word-break: break-all; }
.draft { max-height: 180px; overflow: auto; background: #f8fafc; padding: 8px; border-radius: 6px; font-size: 12px; }
.action-buttons { display: flex; align-items: center; gap: 8px; }
.state { color: var(--mall-muted); font-size: 12px; }
.confirm { display: grid; gap: 8px; }
.composer { display: flex; gap: 8px; align-items: flex-end; }
</style>

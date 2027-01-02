import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ElementPlus from 'element-plus'

// SPEC-0042 SSE2-AC-08: v2 rendering, degradation tolerance and the
// campaign_draft decision surface (unchanged HITL gate) for the admin Chat UI.

const mockState = vi.hoisted(() => ({ frames: [] as Record<string, unknown>[] }))

vi.mock('@mall/api', async importOriginal => ({
  ...(await importOriginal<Record<string, unknown>>()),
  adminApi: {
    ai: {
      startCampaignDraft: vi.fn(),
      confirmCampaignDraft: vi.fn(),
      abortCampaignDraft: vi.fn(),
    },
  },
  ApiError: class ApiError extends Error {},
  streamAdminAIChat: vi.fn(async (_input: unknown, onEvent: (event: Record<string, unknown>) => void) => {
    for (const frame of mockState.frames) onEvent(frame)
  }),
}))

import AiChatView from '@/views/ai/AiChatView.vue'

async function sendTurn(frames: Record<string, unknown>[]) {
  mockState.frames = frames
  const wrapper = mount(AiChatView, { global: { plugins: [ElementPlus] } })
  await wrapper.find('textarea').setValue('生成一个活动草案')
  const sendButton = wrapper.findAll('button').find(button => button.text().includes('发送'))
  expect(sendButton, 'send button').toBeTruthy()
  await sendButton?.trigger('click')
  await flushPromises()
  return wrapper
}

describe('admin Chat v2 event rendering', () => {
  beforeEach(() => {
    mockState.frames = []
  })

  it('renders tool rounds, usage and the campaign_draft action; tolerates unknown frames', async () => {
    const wrapper = await sendTurn([
      { type: 'delta', turn_id: 't-9', delta: '草案' },
      { type: 'tool_call', turn_id: 't-9', payload: { name: 'search_products', arguments: '{}' } },
      { type: 'future_type', turn_id: 't-9' },
      { type: 'tool_result', turn_id: 't-9', payload: { name: 'search_products', ok: true, summary: '3 件', truncated: false } },
      { type: 'delta', turn_id: 't-9', delta: '已生成' },
      // Decoy draft on a different action_type must NOT open the HITL surface.
      { type: 'draft', turn_id: 't-9', draft_json: '{"campaign":{},"rule":{}}', action_id: 'other-1', action_type: 'cart_draft' },
      { type: 'draft', turn_id: 't-9', draft_json: '{"campaign":{"name":"夏促"},"rule":{}}', action_id: 'act-2', action_type: 'campaign_draft' },
      { type: 'usage', turn_id: 't-9', payload: { prompt_tokens: 10, completion_tokens: 5, total_tokens: 15 } },
      { type: 'done', turn_id: 't-9' },
    ])
    const text = wrapper.text()
    expect(text).toContain('草案已生成') // deltas appended across a degraded frame
    expect(text).toContain('search_products ✓') // v2 tool round
    expect(text).toContain('tokens 15')
    expect(text).toContain('turn:')
    expect(text).toContain('act-2') // campaign_draft action opened
    expect(text).not.toContain('other-1') // cart_draft decoy ignored by the decision surface
    expect(wrapper.findAll('.action')).toHaveLength(1)
  })

  it('keeps the unfinished-turn fallback when the stream lacks a terminal frame', async () => {
    const wrapper = await sendTurn([
      { type: 'delta', turn_id: 't-8', delta: '半句' },
      { type: 'future_type', turn_id: 't-8' },
    ])
    expect(wrapper.text()).toContain('半句')
    expect(wrapper.text()).toContain('回复未完整结束')
    expect(wrapper.findAll('.action')).toHaveLength(0)
  })

  it('shows the error terminal text from the BFF synthesis', async () => {
    const wrapper = await sendTurn([
      { type: 'delta', turn_id: 't-7', delta: '前' },
      { type: 'error', turn_id: 't-7', error: 'assistant stream interrupted' },
    ])
    expect(wrapper.text()).toContain('assistant stream interrupted')
  })
})

// Bug bff-ai-timeout (mall-ai brief 0045-hitl-v2/cross-repo/bff-ai-timeout.md):
// the Start race. The "发起审核" button must not be clickable before the turn
// reaches a successful `done` frame; an error / stream-cut turn keeps it
// disabled and guides regeneration (mall-ai writes the done marker only on
// successful commit, so Start on an error turn is always a 409).
describe('admin Chat HITL Start gate', () => {
  function startButton(wrapper: ReturnType<typeof mount>) {
    return wrapper.findAll('button').find(button => button.text().includes('发起审核'))
  }
  function isDisabled(button: ReturnType<typeof startButton>): boolean {
    return button?.attributes('disabled') !== undefined
  }
  const draftFrame = {
    type: 'draft', turn_id: 't-race', draft_json: '{"campaign":{"name":"夏促"},"rule":{}}',
    action_id: 'act-race', action_type: 'campaign_draft',
  }

  beforeEach(() => {
    mockState.frames = []
  })

  it('keeps Start disabled while the turn is still streaming, then enables it on done', async () => {
    const wrapper = await sendTurn([
      { type: 'delta', turn_id: 't-race', delta: '草案生成中' },
      draftFrame,
    ])
    const button = startButton(wrapper)
    expect(button, 'start review button').toBeTruthy()
    expect(isDisabled(button)).toBe(true)
    expect(wrapper.text()).toContain('回复未完整结束，请重新生成草案后再发起审核')
  })

  it('enables Start only after the successful done frame', async () => {
    const wrapper = await sendTurn([
      draftFrame,
      { type: 'delta', turn_id: 't-race', delta: '已生成' },
      { type: 'done', turn_id: 't-race' },
    ])
    const button = startButton(wrapper)
    expect(button, 'start review button').toBeTruthy()
    expect(isDisabled(button)).toBe(false)
    expect(wrapper.text()).not.toContain('回复未完整结束，请重新生成草案后再发起审核')
  })

  it('keeps Start disabled after an error terminal and guides regeneration', async () => {
    const wrapper = await sendTurn([
      draftFrame,
      { type: 'error', turn_id: 't-race', error: 'assistant stream interrupted' },
    ])
    const button = startButton(wrapper)
    expect(button, 'start review button').toBeTruthy()
    expect(isDisabled(button)).toBe(true)
    expect(wrapper.text()).toContain('回复未完整结束，请重新生成草案后再发起审核')
    expect(wrapper.text()).toContain('assistant stream interrupted')
  })
})

import { describe, expect, it, vi } from 'vitest'

import { applyCBEvent, type AssistantFragment } from './aiEvents'

function fragment(): AssistantFragment {
  return { text: '', tools: [] }
}

describe('applyCBEvent (v2 vocabulary)', () => {
  it('accumulates deltas and remembers turn_id', () => {
    const frag = fragment()
    applyCBEvent(frag, { type: 'delta', turn_id: 't1', delta: '你' })
    applyCBEvent(frag, { type: 'delta', turn_id: 't1', delta: '好' })
    expect(frag.text).toBe('你好')
    expect(frag.turnId).toBe('t1')
  })

  it('renders tool_call/tool_result pairs via v2 payloads', () => {
    const frag = fragment()
    applyCBEvent(frag, { type: 'tool_call', turn_id: 't1', payload: { name: 'search_products', arguments: '{}' } })
    expect(frag.tools).toEqual([{ name: 'search_products', state: 'running' }])
    applyCBEvent(frag, {
      type: 'tool_result', turn_id: 't1',
      payload: { name: 'search_products', ok: true, summary: '找到 2 件商品', truncated: false },
    })
    expect(frag.tools[0]).toEqual({ name: 'search_products', state: 'ok', summary: '找到 2 件商品', truncated: false })
  })

  it('pairs parallel results by name even when interleaved', () => {
    const frag = fragment()
    applyCBEvent(frag, { type: 'tool_call', turn_id: 't1', payload: { name: 'a', arguments: '{}' } })
    applyCBEvent(frag, { type: 'tool_call', turn_id: 't1', payload: { name: 'b', arguments: '{}' } })
    applyCBEvent(frag, { type: 'tool_result', turn_id: 't1', payload: { name: 'b', ok: false } })
    expect(frag.tools.find(t => t.name === 'b')?.state).toBe('failed')
    expect(frag.tools.find(t => t.name === 'a')?.state).toBe('running')
  })

  it('keeps usage numbers for the footer', () => {
    const frag = fragment()
    applyCBEvent(frag, { type: 'usage', turn_id: 't1', payload: { prompt_tokens: 12, completion_tokens: 3, total_tokens: 15, cost_cents: 2 } })
    expect(frag.usage).toEqual({ promptTokens: 12, completionTokens: 3, totalTokens: 15, costCents: 2 })
  })

  it('parses draft/attribution payloads and records error terminal text', () => {
    const frag = fragment()
    applyCBEvent(frag, { type: 'draft', turn_id: 't1', draft_json: '{"draft_id":"d1"}', action_id: 'd1', action_type: 'cart_draft' })
    applyCBEvent(frag, { type: 'attribution', turn_id: 't1', attribution_json: '{"brands":["云舟"]}' })
    expect(frag.draft).toEqual({ draft_id: 'd1' })
    expect(frag.attribution).toEqual({ brands: ['云舟'] })
    applyCBEvent(frag, { type: 'error', turn_id: 't1', error: 'assistant stream interrupted' })
    expect(frag.errorText).toBe('assistant stream interrupted')
  })
})

describe('applyCBEvent (degradation, SSE2-AC-07)', () => {
  it('ignores unknown vocabulary without touching the turn', () => {
    const frag = fragment()
    applyCBEvent(frag, { type: 'delta', turn_id: 't1', delta: 'a' })
    const warn = vi.fn()
    applyCBEvent(frag, { type: 'future_type', turn_id: 't1' }, warn)
    applyCBEvent(frag, { type: 'delta', turn_id: 't1', delta: 'b' })
    expect(frag.text).toBe('ab')
    expect(frag.tools).toHaveLength(0)
    expect(warn).toHaveBeenCalledTimes(1)
  })

  it('drops v1 tool events entirely (no tool line from retired vocabulary)', () => {
    const frag = fragment()
    const warn = vi.fn()
    applyCBEvent(frag, { type: 'tool', turn_id: 't1', tool: 'search_products' }, warn)
    expect(frag.tools).toHaveLength(0)
    expect(warn).toHaveBeenCalled()
  })

  it('skips malformed usage/draft payloads instead of crashing', () => {
    const frag = fragment()
    const warn = vi.fn()
    applyCBEvent(frag, { type: 'usage', turn_id: 't1', payload: { total_tokens: 'x' } }, warn)
    applyCBEvent(frag, { type: 'draft', turn_id: 't1', draft_json: '{oops' }, warn)
    expect(frag.usage).toBeUndefined()
    expect(frag.draft).toBeUndefined()
    expect(warn).toHaveBeenCalledTimes(1) // bad usage; bad draft_json is silently absent, not an error frame
  })
})

import { describe, expect, it } from 'vitest'
import { parseAdminAIChatChunk } from '@mall/api'

describe('admin AI SSE event parsing', () => {
  it('keeps turn and action identity on draft/action events', () => {
    const chunk = [
      'data: {"type":"delta","delta":"draft","turn_id":"turn-1"}',
      '',
      'data: {"type":"draft","draft_json":"{\\"campaign\\":{},\\"rule\\":{}}","turn_id":"turn-1","action_id":"act-1","action_type":"campaign_draft"}',
      '',
      'data: {"type":"done","turn_id":"turn-1"}',
      '',
      '',
    ].join('\n')
    const parsed = parseAdminAIChatChunk(chunk)
    expect(parsed.rest).toBe('')
    expect(parsed.events).toHaveLength(3)
    expect(parsed.events[0]).toMatchObject({ type: 'delta', turn_id: 'turn-1' })
    expect(parsed.events[1]).toMatchObject({
      type: 'draft', turn_id: 'turn-1', action_id: 'act-1', action_type: 'campaign_draft',
    })
    expect(parsed.events[2]).toMatchObject({ type: 'done', turn_id: 'turn-1' })
  })

  it('leaves a partial SSE frame buffered for the next chunk', () => {
    const parsed = parseAdminAIChatChunk('data: {"type":"delta","turn_id":"t-2"}\n\ndata: {"type":"do')
    expect(parsed.events).toHaveLength(1)
    expect(parsed.rest).toContain('"type":"do')
  })
})

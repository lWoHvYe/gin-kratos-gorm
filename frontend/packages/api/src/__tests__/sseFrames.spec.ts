import { describe, expect, it, vi } from 'vitest'

import { extractCBFrames, isCBKnown, isCBTerminal } from '../sseFrames'
import type { CBToolCallEvent } from '../generated/cb-events'

describe('extractCBFrames', () => {
  it('parses complete v2 frames and keeps the tail', () => {
    const input = 'data: {"type":"tool_call","turn_id":"t1","payload":{"name":"search","arguments":"{}"}}\n\n'
      + 'data: {"type":"delta","turn_id":"t1","delta":"你"}\n\ndata: {"type":"delta"'
    const warn = vi.fn()
    const { events, rest } = extractCBFrames(input, warn)
    expect(events.map(e => e.type)).toEqual(['tool_call', 'delta'])
    expect(rest).toBe('data: {"type":"delta"')
    expect((events[0] as CBToolCallEvent).payload).toEqual({ name: 'search', arguments: '{}' })
    expect(warn).not.toHaveBeenCalled()
  })

  it('returns nothing for an empty buffer', () => {
    expect(extractCBFrames('')).toEqual({ events: [], rest: '' })
  })

  it('degrades malformed frames with a warn and keeps later frames', () => {
    const warn = vi.fn()
    const { events } = extractCBFrames(
      'data: not-json\n\ndata: 7\n\ndata: {"delta":"x"}\n\ndata: {"type":"future","x":1}\n\ndata: {"type":"done"}\n\n',
      warn,
    )
    expect(events.map(e => e.type)).toEqual(['future', 'done'])
    expect(warn).toHaveBeenCalledTimes(3) // bad JSON, non-object, missing type
  })

  it('classifies vocabulary and terminal frames', () => {
    const warn = vi.fn()
    const { events } = extractCBFrames('data: {"type":"tool"}\n\ndata: {"type":"error","error":"x"}\n\n', warn)
    expect(isCBKnown(events[0]!)).toBe(false) // v1 tool is degraded
    expect(isCBTerminal(events[1]!)).toBe(true)
    expect(isCBTerminal(events[0]!)).toBe(false)
  })
})

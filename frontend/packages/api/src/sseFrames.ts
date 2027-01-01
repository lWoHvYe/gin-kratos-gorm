// Shared SSE frame parsing for the C-B v2 event stream (SPEC-0042 SSE2-AC-07/08).
// Single implementation for both frontends: framing, per-frame fault
// tolerance and terminal detection. Unknown types and bad frames degrade to a
// single-frame skip with a warn — never a broken session.

import { isCBEventType, type CBEvent } from './generated/cb-events'

export interface CBFrameParseResult {
  events: CBEvent[]
  /** The unfinished tail; feed it back on the next chunk. */
  rest: string
}

export type CBFrameWarn = (message: string, raw: string) => void

const defaultWarn: CBFrameWarn = (message, raw) => {
  // Degradation is observable but never throws (single-frame skip).
  console.warn(`[cb-sse] ${message}`, raw.slice(0, 200))
}

/** Consume a buffer of the SSE byte stream; complete frames become CBEvents. */
export function extractCBFrames(buffer: string, warn: CBFrameWarn = defaultWarn): CBFrameParseResult {
  const blocks = buffer.split('\n\n')
  const rest = blocks.pop() ?? ''
  const events: CBEvent[] = []
  for (const block of blocks) {
    const data = block
      .split('\n')
      .filter(line => line.startsWith('data:'))
      .map(line => line.slice(5).trim())
      .join('\n')
    if (!data) continue
    let parsed: unknown
    try {
      parsed = JSON.parse(data)
    } catch {
      warn('malformed JSON frame skipped', data)
      continue
    }
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      warn('non-object frame skipped', data)
      continue
    }
    const record = parsed as Record<string, unknown>
    if (typeof record.type !== 'string' || record.type === '') {
      warn('frame without type skipped', data)
      continue
    }
    events.push(record as CBEvent)
  }
  return { events, rest }
}

/** Terminal frames end the turn; nothing may follow them. */
export function isCBTerminal(event: CBEvent): boolean {
  return event.type === 'done' || event.type === 'error'
}

/** Known vs degraded vocabulary (the BFF already degrades; this is UI-side tolerance). */
export function isCBKnown(event: CBEvent): boolean {
  return isCBEventType(event.type)
}

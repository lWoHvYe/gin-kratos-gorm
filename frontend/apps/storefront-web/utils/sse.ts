// SSE frame parsing for the customer assistant. The v2 event vocabulary and
// the tolerant frame parser are owned by @mall/api (SPEC-0042 SSE2-AC-07);
// this module keeps the historical storefront entry point.

import { extractCBFrames, type CBEvent, type CBFrameWarn } from '@mall/api'

export type SSEEvent = CBEvent

export type { CBEvent } from '@mall/api'
export { isCBKnown, isCBTerminal } from '@mall/api'

// parseSSEChunk consumes one buffer of an SSE byte stream. It returns complete
// events and the unfinished tail, so callers can feed arbitrary chunk sizes.
// Unknown types and malformed frames degrade to a single-frame skip (warn),
// never a broken session.
export function parseSSEChunk(buffer: string, warn?: CBFrameWarn): { events: SSEEvent[]; rest: string } {
  return extractCBFrames(buffer, warn)
}

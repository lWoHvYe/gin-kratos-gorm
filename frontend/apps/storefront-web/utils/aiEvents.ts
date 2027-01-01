// Pure v2 event reduction for the storefront assistant (SPEC-0042 SSE2-AC-07).
// Kept outside the component so degradation behaviour is unit-testable.

import type { CBEvent } from '@mall/api'

export interface ToolActivity {
  name: string
  state: 'running' | 'ok' | 'failed'
  summary?: string
  truncated?: boolean
}

export interface UsageInfo {
  promptTokens: number
  completionTokens: number
  totalTokens: number
  costCents?: number
}

/** Mutable per-turn state the UI renders. */
export interface AssistantFragment {
  text: string
  draft?: unknown
  attribution?: unknown
  tools: ToolActivity[]
  usage?: UsageInfo
  turnId?: string
  errorText?: string
}

export type CBEventWarn = (message: string, event: CBEvent) => void

const defaultWarn: CBEventWarn = (message, event) => {
  console.warn(`[ai-event] ${message}`, event.type)
}

function num(value: unknown): number | undefined {
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

function parseJSON(raw: unknown): unknown | undefined {
  if (typeof raw !== 'string' || raw === '') return undefined
  try {
    const parsed: unknown = JSON.parse(raw)
    return parsed !== null && typeof parsed === 'object' ? parsed : undefined
  } catch {
    return undefined
  }
}

/**
 * Apply one C-B v2 frame to the turn fragment. Unknown vocabulary and bad
 * payloads degrade to a single-frame skip (warn) — the turn continues.
 */
export function applyCBEvent(frag: AssistantFragment, ev: CBEvent, warn: CBEventWarn = defaultWarn): void {
  if (typeof ev.turn_id === 'string' && ev.turn_id !== '') {
    frag.turnId = ev.turn_id
  }
  switch (ev.type) {
    case 'delta': {
      if (typeof ev.delta === 'string') frag.text += ev.delta
      break
    }
    case 'tool_call': {
      const payload = ev.payload as { name?: unknown } | undefined
      const name = typeof payload?.name === 'string' && payload.name !== '' ? payload.name : '工具'
      frag.tools.push({ name, state: 'running' })
      break
    }
    case 'tool_result': {
      const payload = ev.payload as { name?: unknown; ok?: unknown; summary?: unknown; truncated?: unknown } | undefined
      const name = typeof payload?.name === 'string' ? payload.name : '工具'
      const ok = payload?.ok === true
      let index = -1
      for (let i = frag.tools.length - 1; i >= 0; i -= 1) {
        if (frag.tools[i].state === 'running' && frag.tools[i].name === name) { index = i; break }
      }
      if (index === -1) {
        for (let i = frag.tools.length - 1; i >= 0; i -= 1) {
          if (frag.tools[i].state === 'running') { index = i; break }
        }
      }
      const activity: ToolActivity = {
        name,
        state: ok ? 'ok' : 'failed',
        summary: typeof payload?.summary === 'string' ? payload.summary : undefined,
        truncated: payload?.truncated === true,
      }
      if (index >= 0) frag.tools[index] = activity
      else frag.tools.push(activity)
      break
    }
    case 'usage': {
      const payload = ev.payload as Record<string, unknown> | undefined
      const prompt = num(payload?.prompt_tokens)
      const completion = num(payload?.completion_tokens)
      const total = num(payload?.total_tokens)
      if (prompt === undefined || completion === undefined || total === undefined) {
        warn('usage payload incomplete; frame skipped', ev)
        break
      }
      frag.usage = {
        promptTokens: prompt,
        completionTokens: completion,
        totalTokens: total,
        costCents: num(payload?.cost_cents),
      }
      break
    }
    case 'draft': {
      const draft = parseJSON(ev.draft_json)
      if (draft) frag.draft = draft
      break
    }
    case 'attribution': {
      const attribution = parseJSON(ev.attribution_json)
      if (attribution) frag.attribution = attribution
      break
    }
    case 'error': {
      frag.errorText = typeof ev.error === 'string' && ev.error !== '' ? ev.error : '助手暂时不可用，请稍后再试。'
      break
    }
    case 'done':
      break
    default: {
      // Unknown vocabulary that survived to the browser (the BFF degrades
      // first; this is defence in depth). Never break the turn.
      warn('unknown event type ignored', ev)
    }
  }
}

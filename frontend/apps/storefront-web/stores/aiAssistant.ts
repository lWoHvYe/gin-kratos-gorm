import { defineStore } from 'pinia'
import type { AiPageContext, AiPageLink } from '../utils/ai-context'
import { contextKey } from '../utils/ai-context'

function newSessionId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `ai-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

function loadGeneralSession(): string {
  if (typeof sessionStorage === 'undefined') return newSessionId()
  let id = sessionStorage.getItem('mall_ai_session')
  if (!id) {
    id = newSessionId()
    sessionStorage.setItem('mall_ai_session', id)
  }
  return id
}

function renewGeneralSession(): string {
  const id = newSessionId()
  if (typeof sessionStorage !== 'undefined') sessionStorage.setItem('mall_ai_session', id)
  return id
}

// One store owns the assistant entry/capability, the visible context and the
// current conversation episode. A record change always starts a new episode so
// old messages/session history can never be silently treated as the new record.
export const useAiAssistant = defineStore('aiAssistant', {
  state: () => ({
    available: false,
    statusChecked: false,
    open: false,
    context: null as AiPageContext | null,
    links: [] as AiPageLink[],
    conversationKey: 'general',
    sessionId: '',
    episode: 0,
  }),
  actions: {
    async ensureStatus(): Promise<void> {
      if (this.statusChecked) return
      try {
        const response = await fetch('/api/v1/ai/status')
        if (response.ok) {
          const body = await response.json() as { enabled?: boolean }
          this.available = body.enabled === true
        } else {
          this.available = false
        }
      } catch {
        this.available = false
      } finally {
        this.statusChecked = true
      }
    },

    ensureSession(): void {
      if (!this.sessionId) {
        this.sessionId = loadGeneralSession()
        this.conversationKey = 'general'
      }
    },

    // The global FAB is the general entry. If a record context was left over
    // from a previous page, opening the general entry clears it.
    openGeneral(): void {
      if (this.conversationKey !== 'general' || this.context !== null) {
        this.context = null
        this.links = []
        this.conversationKey = 'general'
        this.sessionId = renewGeneralSession()
        this.episode++
      } else if (!this.sessionId) {
        this.sessionId = loadGeneralSession()
      }
      this.open = true
    },

    attachContext(context: AiPageContext, links: AiPageLink[]): void {
      const key = contextKey(context)
      if (this.conversationKey !== key) {
        this.context = { kind: context.kind, ref: context.ref }
        this.conversationKey = key
        this.sessionId = newSessionId()
        this.episode++
      } else {
        this.context = { kind: context.kind, ref: context.ref }
      }
      this.links = links
      this.open = true
    },

    clearContext(): void {
      this.openGeneral()
    },

    detachContextIf(kind: AiPageContext['kind'], ref: string): void {
      if (!this.context || this.context.kind !== kind || this.context.ref !== ref) return
      this.context = null
      this.links = []
      this.conversationKey = 'general'
      this.sessionId = renewGeneralSession()
      this.episode++
    },

    close(): void {
      this.open = false
    },

    toggleGeneral(): void {
      if (this.open && !this.context) {
        this.open = false
        return
      }
      this.openGeneral()
    },
  },
})

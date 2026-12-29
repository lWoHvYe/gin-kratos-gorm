import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useAiAssistant } from './aiAssistant'

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('aiAssistant episode state', () => {
  it('starts a new session when context changes and when it is cleared', () => {
    const ai = useAiAssistant()
    ai.ensureSession()
    const generalSession = ai.sessionId

    ai.attachContext({ kind: 'order', ref: 'ORD-1' }, [{ label: '查看订单', to: '/orders/ORD-1' }])
    const orderSession = ai.sessionId
    expect(ai.conversationKey).toBe('order:ORD-1')
    expect(orderSession).not.toBe(generalSession)
    expect(ai.episode).toBe(1)
    expect(ai.links).toEqual([{ label: '查看订单', to: '/orders/ORD-1' }])

    // Re-opening the same record keeps its episode/session.
    ai.attachContext({ kind: 'order', ref: 'ORD-1' }, [])
    expect(ai.episode).toBe(1)
    expect(ai.sessionId).toBe(orderSession)

    ai.openGeneral()
    expect(ai.context).toBeNull()
    expect(ai.conversationKey).toBe('general')
    expect(ai.episode).toBe(2)
    expect(ai.sessionId).not.toBe(orderSession)
    expect(ai.links).toEqual([])
  })

  it('detaches only the context owned by the leaving page', () => {
    const ai = useAiAssistant()
    ai.attachContext({ kind: 'order', ref: 'ORD-1' }, [])

    ai.detachContextIf('order', 'ORD-2')
    expect(ai.context?.ref).toBe('ORD-1')

    ai.detachContextIf('order', 'ORD-1')
    expect(ai.context).toBeNull()
    expect(ai.conversationKey).toBe('general')
  })

  it('keeps the assistant unavailable when the capability status is disabled', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ enabled: false }),
    })
    vi.stubGlobal('fetch', fetchMock)
    try {
      const ai = useAiAssistant()
      await ai.ensureStatus()
      expect(ai.available).toBe(false)
      expect(ai.statusChecked).toBe(true)
      expect(fetchMock).toHaveBeenCalledWith('/api/v1/ai/status')
    } finally {
      vi.unstubAllGlobals()
    }
  })
})

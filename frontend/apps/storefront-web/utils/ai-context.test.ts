import { describe, expect, it } from 'vitest'
import { buildAfterSaleContextLinks, buildChatRequestBody, buildOrderContextLinks, contextHref, contextKey, contextLabel } from './ai-context'

describe('ai context helpers', () => {
  it('labels and links order and after-sale contexts', () => {
    expect(contextLabel({ kind: 'order', ref: 'ORD-1' })).toBe('订单 ORD-1')
    expect(contextLabel({ kind: 'after_sale', ref: 'AS-1' })).toBe('售后单 AS-1')
    expect(contextHref({ kind: 'order', ref: 'ORD 1' })).toBe('/orders/ORD%201')
    expect(contextHref({ kind: 'after_sale', ref: 'AS-1' })).toBe('/after-sales/AS-1')
    expect(contextKey({ kind: 'order', ref: 'ORD-1' })).toBe('order:ORD-1')
    expect(contextKey(null)).toBe('general')
  })

  it('includes context only when one is active', () => {
    expect(buildChatRequestBody('s1', '你好', null)).toEqual({ session_id: 's1', message: '你好' })
    expect(buildChatRequestBody('s1', '看看订单', { kind: 'order', ref: 'ORD-1' })).toEqual({
      session_id: 's1',
      message: '看看订单',
      context: { kind: 'order', ref: 'ORD-1' },
    })
  })

  it('builds deterministic existing order links from record actions', () => {
    const links = buildOrderContextLinks({
      order_no: 'ORD-1',
      available_actions: ['cancel', 'apply_after_sale_group:G2'],
      group_actions: [
        { group_no: 'G1', action: 'apply_after_sale' },
        { group_no: 'G1', action: 'receive' },
        { group_no: 'G2', action: 'apply_after_sale' },
      ],
    })
    expect(links).toContainEqual({ label: '查看订单', to: '/orders/ORD-1' })
    expect(links).toContainEqual({ label: '申请售后（G1）', to: '/after-sales/apply?order=ORD-1&group=G1' })
    expect(links).toContainEqual({ label: '申请售后（G2）', to: '/after-sales/apply?order=ORD-1&group=G2' })
    expect(links.some(link => link.label.includes('取消'))).toBe(false)
  })

  it('adds a top-level apply link only when no group action exists', () => {
    const links = buildOrderContextLinks({ order_no: 'ORD-1', available_actions: ['apply_after_sale'] })
    expect(links).toContainEqual({ label: '申请售后', to: '/after-sales/apply?order=ORD-1' })
  })

  it('links after-sale context to its related order without inventing routes', () => {
    const links = buildAfterSaleContextLinks({ after_sale_no: 'AS-1', order_no: 'ORD-1' })
    expect(links).toEqual([
      { label: '查看订单', to: '/orders/ORD-1' },
      { label: '查看售后', to: '/after-sales' },
    ])
  })
})

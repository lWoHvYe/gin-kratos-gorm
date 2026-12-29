import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import ElementPlus from 'element-plus'
import type { Component } from 'vue'

const mockState = vi.hoisted(() => ({
  route: { query: {} as Record<string, unknown> },
  listOrders: vi.fn(),
  listAfterSales: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRoute: () => mockState.route,
}))

vi.mock('@mall/api', () => ({
  adminApi: {
    orders: { list: mockState.listOrders },
    afterSales: { list: mockState.listAfterSales },
  },
  ApiError: class ApiError extends Error {},
}))

import OrdersView from '@/views/orders/OrdersView.vue'
import AfterSalesView from '@/views/aftersales/AfterSalesView.vue'

const body = { orders: [], after_sales: [], total: 0 }

function mountWithQuery(component: Component, query: Record<string, unknown>) {
  mockState.route = { query }
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return shallowMount(component, {
    global: {
      plugins: [ElementPlus, [VueQueryPlugin, { queryClient }]],
      stubs: { RouterLink: true },
    },
  })
}

beforeEach(() => {
  mockState.listOrders.mockReset().mockResolvedValue(body)
  mockState.listAfterSales.mockReset().mockResolvedValue(body)
})

describe('admin list status from route query', () => {
  it('passes CANCELLED from the orders route to the orders list', async () => {
    mountWithQuery(OrdersView, { status: 'CANCELLED' })
    await flushPromises()
    expect(mockState.listOrders).toHaveBeenCalledWith({
      page: 1,
      page_size: 20,
      status: 'CANCELLED',
    })
  })

  it('passes REFUNDED from the after-sales route to the after-sales list', async () => {
    mountWithQuery(AfterSalesView, { status: 'REFUNDED' })
    await flushPromises()
    expect(mockState.listAfterSales).toHaveBeenCalledWith({
      page: 1,
      page_size: 20,
      status: 'REFUNDED',
    })
  })

  it('keeps the lists unfiltered without a string status query', async () => {
    mountWithQuery(OrdersView, { status: ['CANCELLED'] })
    mountWithQuery(AfterSalesView, {})
    await flushPromises()
    expect(mockState.listOrders).toHaveBeenCalledWith({
      page: 1,
      page_size: 20,
      status: undefined,
    })
    expect(mockState.listAfterSales).toHaveBeenCalledWith({
      page: 1,
      page_size: 20,
      status: undefined,
    })
  })
})

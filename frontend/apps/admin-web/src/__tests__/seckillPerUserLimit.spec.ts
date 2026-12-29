import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import ElementPlus from 'element-plus'

const mockState = vi.hoisted(() => ({
  list: vi.fn(),
  campaignsList: vi.fn(),
  create: vi.fn(),
  update: vi.fn(),
  stock: vi.fn(),
  publish: vi.fn(),
  pause: vi.fn(),
  warmup: vi.fn(),
}))

vi.mock('@mall/api', () => ({
  adminApi: {
    seckill: {
      list: mockState.list,
      create: mockState.create,
      update: mockState.update,
      stock: mockState.stock,
      publish: mockState.publish,
      pause: mockState.pause,
      warmup: mockState.warmup,
    },
    campaigns: { list: mockState.campaignsList },
  },
  ApiError: class ApiError extends Error {},
}))

import SeckillView from '@/views/promotions/SeckillView.vue'

const nowUnix = Math.floor(Date.now() / 1000)
const legacyA = {
  id: 7, campaign_id: 11, sku_id: 1, warehouse_id: 1, name: 'Legacy A', price_cent: 100, stock_total: 10,
  per_user_limit: 2, start_at_unix: nowUnix + 3600, end_at_unix: nowUnix + 7200, status: 'DRAFT', version: 3,
  created_at_unix: nowUnix, updated_at_unix: nowUnix,
}
const normal = {
  id: 8, campaign_id: 11, sku_id: 1, warehouse_id: 1, name: 'Normal', price_cent: 100, stock_total: 10,
  per_user_limit: 1, start_at_unix: nowUnix + 3600, end_at_unix: nowUnix + 7200, status: 'DRAFT', version: 1,
  created_at_unix: nowUnix, updated_at_unix: nowUnix,
}
const legacyB = {
  id: 9, campaign_id: 11, sku_id: 1, warehouse_id: 1, name: 'Legacy B', price_cent: 100, stock_total: 10,
  per_user_limit: 4, start_at_unix: nowUnix + 3600, end_at_unix: nowUnix + 7200, status: 'DRAFT', version: 5,
  created_at_unix: nowUnix, updated_at_unix: nowUnix,
}

type MountedView = ReturnType<typeof mount>
let wrapper: MountedView | undefined

class ResizeObserverStub {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

beforeAll(() => {
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

beforeEach(() => {
  mockState.list.mockReset().mockResolvedValue({ activities: [legacyA, normal, legacyB], total: 3 })
  mockState.campaignsList.mockReset().mockResolvedValue({ campaigns: [{ id: 11, name: 'Campaign' }] })
  mockState.create.mockReset().mockResolvedValue({})
  mockState.update.mockReset().mockResolvedValue({})
  mockState.stock.mockReset().mockResolvedValue({
    activity_id: 7, sku_id: 1, warehouse_id: 1, total: 10, available: 10, held: 0, sold: 0,
    status: 'ALLOCATED', version: 1,
  })
  mockState.publish.mockReset().mockResolvedValue({})
  mockState.pause.mockReset().mockResolvedValue({})
  mockState.warmup.mockReset().mockResolvedValue({})
  document.body.innerHTML = ''
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
  document.body.innerHTML = ''
})

async function mountView(): Promise<MountedView> {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  wrapper = mount(SeckillView, {
    attachTo: document.body,
    global: {
      plugins: [ElementPlus, [VueQueryPlugin, { queryClient }]],
      // ElSelect/ElOption are not the per-user-limit boundary and trigger a
      // jsdom-only recursive update in this Element Plus build. Keep the
      // actual dialog, form controls, checkbox and table mounted.
      stubs: { teleport: true, ElSelect: true, ElOption: true },
    },
  })
  await flushPromises()
  return wrapper
}

function buttonByText(root: ParentNode, text: string): HTMLButtonElement {
  const button = Array.from(root.querySelectorAll<HTMLButtonElement>('button')).find(
    (candidate) => candidate.textContent?.trim() === text,
  )
  if (!button) throw new Error(`button "${text}" not found in ${root}`)
  return button
}

function rowByText(text: string): HTMLElement {
  const row = Array.from(document.querySelectorAll<HTMLElement>('.el-table__row')).find(
    (candidate) => candidate.textContent?.includes(text),
  )
  if (!row) throw new Error(`table row "${text}" not found`)
  return row
}

function dialogElement(): HTMLElement {
  const dialog = document.querySelector<HTMLElement>('.el-dialog')
  if (!dialog) throw new Error('seckill dialog not found')
  return dialog
}

function formItemByLabel(root: HTMLElement, label: string): HTMLElement {
  const item = Array.from(root.querySelectorAll<HTMLElement>('.el-form-item')).find(
    (candidate) => candidate.querySelector('.el-form-item__label')?.textContent?.trim() === label,
  )
  if (!item) throw new Error(`form item "${label}" not found`)
  return item
}

function ackInput(root: HTMLElement): HTMLInputElement {
  const label = Array.from(root.querySelectorAll<HTMLElement>('label')).find(
    (candidate) => candidate.textContent?.includes('我已确认'),
  )
  const input = label?.querySelector<HTMLInputElement>('input[type="checkbox"]')
  if (!input) throw new Error('legacy per-user-limit acknowledgement checkbox not found')
  return input
}

async function openCreate(): Promise<HTMLElement> {
  buttonByText(document, '新建秒杀').click()
  await flushPromises()
  return dialogElement()
}

async function openEdit(name: string): Promise<HTMLElement> {
  buttonByText(rowByText(name), '编辑').click()
  await flushPromises()
  return dialogElement()
}

describe('seckill per_user_limit admin boundary', () => {
  it('renders a fixed read-only 1 with no editable per_user_limit control', async () => {
    await mountView()
    const dialog = await openCreate()
    const field = formItemByLabel(dialog, '每人限购')

    expect(field.querySelector('input, textarea, select, [contenteditable="true"]')).toBeNull()
    expect(field.textContent).toContain('1 件（每用户每活动仅支持 1 件）')
  })

  it('requires legacy acknowledgement, sends 1 with the original version, and resets acknowledgement', async () => {
    await mountView()
    let dialog = await openEdit('Legacy A')
    expect(dialog.textContent).toContain('旧值 2 不受支持')
    expect(buttonByText(dialog, '保存').disabled).toBe(true)

    ackInput(dialog).click()
    await flushPromises()
    expect(buttonByText(dialog, '保存').disabled).toBe(false)
    buttonByText(dialog, '保存').click()
    await flushPromises()

    expect(mockState.update).toHaveBeenCalledTimes(1)
    expect(mockState.update).toHaveBeenCalledWith(7, expect.objectContaining({
      per_user_limit: 1,
      version: 3,
    }))

    dialog = await openEdit('Legacy B')
    expect(dialog.textContent).toContain('旧值 4 不受支持')
    expect(buttonByText(dialog, '保存').disabled).toBe(true)
    expect(ackInput(dialog).checked).toBe(false)
    expect(mockState.update).toHaveBeenCalledTimes(1)
  })

  it('marks legacy rows and leaves normal rows without the legacy warning', async () => {
    await mountView()
    expect(rowByText('Legacy A').textContent).toContain('旧值不受支持')
    expect(rowByText('Legacy B').textContent).toContain('旧值不受支持')
    expect(rowByText('Normal').textContent).not.toContain('旧值不受支持')
  })

  it('creates with constant per_user_limit 1 and keeps normal rows editable without a legacy warning', async () => {
    await mountView()
    let dialog = await openCreate()
    const skuInput = formItemByLabel(dialog, 'SKU ID').querySelector<HTMLInputElement>('input')
    const nameInput = formItemByLabel(dialog, '名称').querySelector<HTMLInputElement>('input')
    if (!skuInput || !nameInput) throw new Error('create form inputs not found')
    await new DOMWrapper(skuInput).setValue('5')
    await new DOMWrapper(nameInput).setValue('Created seckill')
    expect(buttonByText(dialog, '保存').disabled).toBe(false)
    buttonByText(dialog, '保存').click()
    await flushPromises()

    expect(mockState.create).toHaveBeenCalledTimes(1)
    expect(mockState.create).toHaveBeenCalledWith(expect.objectContaining({
      per_user_limit: 1,
      sku_id: 5,
      name: 'Created seckill',
    }))

    dialog = await openEdit('Normal')
    expect(dialog.textContent).not.toContain('旧值')
    expect(buttonByText(dialog, '保存').disabled).toBe(false)
  })
})

import { expect, test, type Page } from '@playwright/test'

const order = {
  order_no: 'ORD-E2E',
  status: 'PAID',
  total_cent: 1000,
  discount_cent: 0,
  promotion_discount_cent: 0,
  freight_cent: 0,
  pay_cent: 1000,
  paid_cent: 1000,
  refunded_cent: 0,
  refund_status: 'NONE',
  refund_state: 'NONE',
  available_actions: ['apply_after_sale'],
  shipment_status: 'UNSHIPPED',
  fulfillment_groups: [],
  group_actions: [{ group_no: 'G1', action: 'apply_after_sale' }],
  receiver_name: 'Demo',
  receiver_phone: '13800000000',
  receiver_address: 'Test address',
  items: [{ sku_id: 1, name: 'Widget', price_cent: 1000, quantity: 1, discount_cent: 0 }],
  created_at_unix: 1767000000,
  expire_at_unix: 1767003600,
}

const afterSale = {
  after_sale_no: 'AS-E2E',
  order_no: 'ORD-E2E',
  type: 'RETURN_REFUND',
  status: 'RETURNING',
  amount_cent: 500,
  effective_amount_cent: 500,
  amount_state: 'CONSUMED',
  restock_state: 'NONE',
  reason: 'test',
  return_carrier: 'SF',
  return_tracking_no: '',
  refund_no: 'REF-E2E',
  refunded_cent: 0,
  items: [{ sku_id: 1, quantity: 1 }],
  created_at_unix: 1767000000,
}

async function loginDemo(page: Page): Promise<void> {
  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL(/\/$/)
}

async function stubSelfContainedAuth(page: Page): Promise<void> {
  // Loopback runs (no live stack): register FIRST so every specific stub below
  // takes precedence via newest-wins, and unstubbed APIs resolve to empty 200s.
  await page.route(/\/api\/v1\//, route => route.fulfill({
    status: 200, contentType: 'application/json', body: '{"items":[],"total":0}',
  }))
  await page.route(/\/api\/v1\/auth\/login$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ access_token: 'e2e-token', refresh_token: 'e2e-refresh', user: { nickname: 'E2E' } }),
  }))
}

async function stubStatus(page: Page, enabled: boolean): Promise<void> {
  await page.route(/\/api\/v1\/ai\/status$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ enabled }),
  }))
}

async function stubAI(page: Page): Promise<Record<string, unknown>[]> {
  const requests: Record<string, unknown>[] = []
  await stubStatus(page, true)
  await page.route(/\/api\/v1\/ai\/chat$/, async route => {
    requests.push(route.request().postDataJSON() as Record<string, unknown>)
    await route.fulfill({
      status: 200,
      headers: { 'Content-Type': 'text/event-stream' },
      body: 'data: {"type":"delta","delta":"已基于当前记录回答"}\n\ndata: {"type":"done"}\n\n',
    })
  })
  return requests
}

async function stubBusinessApis(page: Page): Promise<void> {
  await page.route(/\/api\/v1\/orders\?.*$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ orders: [{ order_no: 'ORD-E2E', status: 'PAID', pay_cent: 1000, created_at_unix: 1767000000 }], total: 1 }),
  }))
  await page.route(/\/api\/v1\/orders\/ORD-E2E$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(order),
  }))
  await page.route(/\/api\/v1\/orders\/ORD-E2E\/shipments$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ shipments: [], total: 0 }),
  }))
  await page.route(/\/api\/v1\/orders\/ORD-E2E\/shortage$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ cases: [] }),
  }))
  await page.route(/\/api\/v1\/after-sales\?.*$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ after_sales: [{ after_sale_no: 'AS-E2E', order_no: 'ORD-E2E', type: 'RETURN_REFUND', status: 'RETURNING', amount_cent: 500, refunded_cent: 0 }], total: 1 }),
  }))
  await page.route(/\/api\/v1\/after-sales\/AS-E2E$/, route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(afterSale),
  }))
}

test('order detail attaches the current order and clears context on removal', async ({ page }) => {
  const requests = await stubAI(page)
  await stubBusinessApis(page)
  await loginDemo(page)

  await page.locator('header.store-header a[href="/orders"]').click()
  await expect(page).toHaveURL(/\/orders$/)
  await page.locator('a.order', { hasText: 'ORD-E2E' }).first().click()
  await expect(page).toHaveURL(/\/orders\/ORD-E2E$/)
  await expect(page.getByText('订单详情').first()).toBeVisible()

  await page.getByRole('button', { name: '问 AI 关于当前订单' }).click()
  await expect(page.locator('.ai-context-label')).toContainText('当前订单：ORD-E2E')
  await page.getByLabel('问题').fill('这个订单现在是什么状态？')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.locator('.ai-msg.assistant').last()).toContainText('已基于当前记录回答')
  await expect.poll(() => requests.length).toBe(1)
  expect(requests[0].context).toEqual({ kind: 'order', ref: 'ORD-E2E' })

  await page.getByRole('button', { name: '退出上下文' }).click()
  await expect(page.locator('.ai-context')).toHaveCount(0)
  await page.getByLabel('问题').fill('退货政策')
  await page.getByRole('button', { name: '发送' }).click()
  await expect.poll(() => requests.length).toBe(2)
  expect(requests[1].context).toBeUndefined()
})

test('after-sale detail attaches the current after-sale and related order', async ({ page }) => {
  const requests = await stubAI(page)
  await stubBusinessApis(page)
  await loginDemo(page)

  await page.locator('header.store-header a[href="/after-sales"]').click()
  await expect(page).toHaveURL(/\/after-sales$/)
  await page.locator('a.order', { hasText: 'AS-E2E' }).first().click()
  await expect(page).toHaveURL(/\/after-sales\/AS-E2E$/)
  await expect(page.getByText('售后详情').first()).toBeVisible()

  await page.getByRole('button', { name: '问 AI 关于当前售后单' }).click()
  await expect(page.locator('.ai-context-label')).toContainText('当前售后单：AS-E2E')
  await expect(page.locator('.ai-context a[href="/orders/ORD-E2E"]')).toBeVisible()
  await page.getByLabel('问题').fill('这个售后现在什么进度？')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.locator('.ai-msg.assistant').last()).toContainText('已基于当前记录回答')
  await expect.poll(() => requests.length).toBe(1)
  expect(requests[0].context).toEqual({ kind: 'after_sale', ref: 'AS-E2E' })
})

test('AI disabled hides the context entry while order actions remain usable', async ({ page }) => {
  await stubStatus(page, false)
  await stubBusinessApis(page)
  await loginDemo(page)

  await page.locator('header.store-header a[href="/orders"]').click()
  await page.locator('a.order', { hasText: 'ORD-E2E' }).first().click()
  await expect(page.getByText('订单详情').first()).toBeVisible()
  await expect(page.getByRole('button', { name: '问 AI 关于当前订单' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: '打开购物助手' })).toHaveCount(0)
  await expect(page.getByText('申请售后').first()).toBeVisible()
})

test('context failure is shown honestly and removing context falls back to general chat', async ({ page }) => {
  const requests: Record<string, unknown>[] = []
  await stubStatus(page, true)
  let calls = 0
  await page.route(/\/api\/v1\/ai\/chat$/, async route => {
    requests.push(route.request().postDataJSON() as Record<string, unknown>)
    calls++
    if (calls === 1) {
      await route.fulfill({
        status: 404,
        contentType: 'application/json',
        body: JSON.stringify({ message: 'record context is unavailable' }),
      })
      return
    }
    await route.fulfill({
      status: 200,
      headers: { 'Content-Type': 'text/event-stream' },
      body: 'data: {"type":"delta","delta":"已基于当前记录回答"}\n\ndata: {"type":"done"}\n\n',
    })
  })
  await stubBusinessApis(page)
  await loginDemo(page)

  await page.locator('header.store-header a[href="/orders"]').click()
  await page.locator('a.order', { hasText: 'ORD-E2E' }).first().click()
  await page.getByRole('button', { name: '问 AI 关于当前订单' }).click()
  await page.getByLabel('问题').fill('这个订单现在是什么状态？')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.locator('.ai-msg.assistant').last()).toContainText('当前记录上下文暂时不可用')
  expect(requests[0].context).toEqual({ kind: 'order', ref: 'ORD-E2E' })

  await page.getByRole('button', { name: '退出上下文' }).click()
  await page.getByLabel('问题').fill('退货政策')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.locator('.ai-msg.assistant').last()).toContainText('已基于当前记录回答')
  await expect.poll(() => requests.length).toBe(2)
  expect(requests[1].context).toBeUndefined()
})

test('a delayed old-episode stream cannot write into the new conversation', async ({ page }) => {
  const requests: Record<string, unknown>[] = []
  await stubStatus(page, true)
  let releaseFirst!: () => void
  const firstGate = new Promise<void>(resolve => { releaseFirst = resolve })
  let firstArrived!: () => void
  const firstArrivedPromise = new Promise<void>(resolve => { firstArrived = resolve })
  let firstFinished!: () => void
  const firstDone = new Promise<void>(resolve => { firstFinished = resolve })
  let calls = 0
  await page.route(/\/api\/v1\/ai\/chat$/, async route => {
    requests.push(route.request().postDataJSON() as Record<string, unknown>)
    calls++
    if (calls === 1) {
      firstArrived()
      await firstGate
      try {
        await route.fulfill({
          status: 200,
          headers: { 'Content-Type': 'text/event-stream' },
          body: 'data: {"type":"delta","delta":"旧上下文回答"}\n\ndata: {"type":"done"}\n\n',
        })
      } catch {
        // The frontend aborted the old request after leaving the context.
      } finally {
        firstFinished()
      }
      return
    }
    await route.fulfill({
      status: 200,
      headers: { 'Content-Type': 'text/event-stream' },
      body: 'data: {"type":"delta","delta":"新的通用回答"}\n\ndata: {"type":"done"}\n\n',
    })
  })
  await stubBusinessApis(page)
  await loginDemo(page)

  await page.locator('header.store-header a[href="/orders"]').click()
  await page.locator('a.order', { hasText: 'ORD-E2E' }).first().click()
  await page.getByRole('button', { name: '问 AI 关于当前订单' }).click()
  await page.getByLabel('问题').fill('这个订单现在是什么状态？')
  await page.getByRole('button', { name: '发送' }).click()
  await firstArrivedPromise

  await page.getByRole('button', { name: '退出上下文' }).click()
  releaseFirst()
  await firstDone
  await page.getByLabel('问题').fill('退货政策')
  await page.getByRole('button', { name: '发送' }).click()

  await expect(page.locator('.ai-msg.assistant').last()).toContainText('新的通用回答')
  await expect(page.locator('.ai-messages')).not.toContainText('旧上下文回答')
  await expect.poll(() => requests.length).toBe(2)
  expect(requests[0].context).toEqual({ kind: 'order', ref: 'ORD-E2E' })
  expect(requests[1].context).toBeUndefined()
  expect(requests[1].session_id).not.toBe(requests[0].session_id)
})

// SPEC-0042 v2 stream scripts (same UAT-stack convention as the context tests
// above; execution follows the joint phase per the Q1 ruling): the v2
// vocabulary, unknown-frame tolerance and stream-cut behaviour end to end.
test('v2 tool round, usage and unknown frames degrade without breaking the turn', async ({ page }) => {
  await stubSelfContainedAuth(page)
  await stubStatus(page, true)
  await page.route(/\/api\/v1\/ai\/chat$/, route => route.fulfill({
    status: 200,
    headers: { 'Content-Type': 'text/event-stream' },
    body: [
      'data: {"type":"tool_call","turn_id":"t-e2e","payload":{"name":"search_products","arguments":"{}"}}',
      '',
      'data: {"type":"future_event","turn_id":"t-e2e","payload":{"whatever":true}}',
      '',
      'data: {"type":"tool_result","turn_id":"t-e2e","payload":{"name":"search_products","ok":true,"summary":"找到 2 件商品","truncated":false}}',
      '',
      'data: {"type":"delta","turn_id":"t-e2e","delta":"为你找到两款"}',
      '',
      'data: {"type":"usage","turn_id":"t-e2e","payload":{"prompt_tokens":120,"completion_tokens":45,"total_tokens":165}}',
      '',
      'data: {"type":"done","turn_id":"t-e2e"}',
      '',
      '',
    ].join('\n'),
  }))
  await stubBusinessApis(page)
  await loginDemo(page)
  await page.locator('header.store-header a[href="/orders"]').click()
  await page.locator('a.order', { hasText: 'ORD-E2E' }).first().click()
  await page.getByRole('button', { name: '问 AI 关于当前订单' }).click()
  await page.getByLabel('问题').fill('有什么键盘推荐')
  await page.getByRole('button', { name: '发送' }).click()
  const assistant = page.locator('.ai-msg.assistant').last()
  await expect(assistant).toContainText('为你找到两款')
  await expect(assistant.locator('.ai-tools')).toContainText('search_products')
  await expect(assistant.locator('.ai-tools')).toContainText('工具完成')
  await expect(assistant.locator('.ai-usage')).toContainText('tokens 165')
})

test('stream cut mid-turn keeps partial text without a crash', async ({ page }) => {
  await stubSelfContainedAuth(page)
  await stubStatus(page, true)
  await page.route(/\/api\/v1\/ai\/chat$/, route => route.fulfill({
    status: 200,
    headers: { 'Content-Type': 'text/event-stream' },
    body: 'data: {"type":"delta","turn_id":"t-e2e","delta":"半句话"}\n\n',
  }))
  await stubBusinessApis(page)
  await loginDemo(page)
  await page.locator('header.store-header a[href="/orders"]').click()
  await page.locator('a.order', { hasText: 'ORD-E2E' }).first().click()
  await page.getByRole('button', { name: '问 AI 关于当前订单' }).click()
  await page.getByLabel('问题').fill('随便问问')
  await page.getByRole('button', { name: '发送' }).click()
  await expect(page.locator('.ai-msg.assistant').last()).toContainText('半句话')
})

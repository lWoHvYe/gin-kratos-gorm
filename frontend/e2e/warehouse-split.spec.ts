import { expect, test, type APIRequestContext } from '@playwright/test'

const gatewayBase = process.env.API_BASE_URL || ''
const adminBase = process.env.ADMIN_API_BASE_URL || gatewayBase
const gateway = `${gatewayBase}/api/v1`
const admin = `${adminBase}/api/admin/v1`
const skuA = Number(process.env.SPLIT_SKU_A || 10179)
const skuB = Number(process.env.SPLIT_SKU_B || 10178)

async function login(request: APIRequestContext, username: string, password: string): Promise<string> {
  for (let attempt = 0; attempt < 5; attempt++) {
    const reply = await request.post(`${gateway}/auth/login`, { data: { username, password } })
    if (reply.ok()) return (await reply.json()).access_token as string
    await new Promise((resolve) => setTimeout(resolve, 1000))
  }
  throw new Error(`login failed for ${username}`)
}

test('split order renders groups and receives one group', async ({ page, request }) => {
  test.setTimeout(90_000)
  const userToken = await login(request, 'demo', 'user123')
  const adminToken = await login(request, 'admin', 'admin123')
  const userHeaders = { Authorization: `Bearer ${userToken}` }
  const adminHeaders = { Authorization: `Bearer ${adminToken}` }

  // Keep both SKUs in stock in their dedicated warehouses. The dev seed places
  // A in warehouse 1 and B in warehouse 2; fail loudly if that is not true.
  for (const [sku, warehouse] of [[skuA, 1], [skuB, 2]] as const) {
    const reply = await request.post(`${admin}/inventory/adjust`, {
      headers: adminHeaders,
      data: { sku_id: sku, warehouse_id: warehouse, delta: 5, reason: 'split playwright' },
    })
    expect(reply.ok()).toBeTruthy()
  }

  const quoteReply = await request.post(`${gateway}/checkout/preview`, {
    headers: userHeaders,
    data: { items: [{ sku_id: skuA, quantity: 1 }, { sku_id: skuB, quantity: 1 }], address_id: 1 },
  })
  expect(quoteReply.ok()).toBeTruthy()
  const quote = await quoteReply.json()
  expect(quote.groups?.length, 'prepare stock in two different warehouses').toBe(2)

  const placeReply = await request.post(`${gateway}/checkout/place`, {
    headers: { ...userHeaders, 'Idempotency-Key': `split-pw-${Date.now()}` },
    data: {
      quote_id: quote.quote_id, address_id: 1,
      receiver_name: 'Split Playwright', receiver_phone: '13800000000', receiver_address: 'Shanghai',
    },
  })
  expect(placeReply.ok()).toBeTruthy()
  const placed = await placeReply.json()
  const orderNo = placed.order.order_no as string
  const paymentNo = placed.payment.payment_no as string
  const payReply = await request.post(`${gateway}/payments/${paymentNo}/pay`, {
    headers: userHeaders,
    data: { amount_cent: quote.pay_cent, event_id: `split-pw-${paymentNo}` },
  })
  expect(payReply.ok()).toBeTruthy()

  await expect.poll(async () => {
    const reply = await request.get(`${gateway}/orders/${orderNo}`, { headers: userHeaders })
    return (await reply.json()).status
  }, { timeout: 20_000 }).toBe('ALLOCATED')

  const shipmentsReply = await request.get(`${admin}/shipments`, {
    headers: adminHeaders, params: { order_no: orderNo, page: 1, page_size: 10 },
  })
  const shipments = (await shipmentsReply.json()).shipments as Array<{ shipment_no: string; fulfillment_group_no: string }>
  const g2 = shipments.find((shipment) => shipment.fulfillment_group_no === 'G2')
  expect(g2, 'G2 auto shipment').toBeTruthy()
  // AC-29: the paid order creates a CREATED placeholder without a carrier or
  // tracking number; the back office supplies them before shipping.
  const trackingNo = `SF-SPLIT-${Date.now()}`
  const labelReply = await request.post(`${admin}/shipments`, {
    headers: adminHeaders,
    data: { order_no: orderNo, fulfillment_group_no: 'G2', carrier: 'SF', tracking_no: trackingNo },
  })
  expect(labelReply.ok()).toBeTruthy()
  const labeled = await labelReply.json()
  expect(labeled.tracking_no).toBe(trackingNo)
  const shipReply = await request.post(`${admin}/shipments/${g2!.shipment_no}/ship`, { headers: adminHeaders, data: {} })
  expect(shipReply.ok()).toBeTruthy()
  // The shipment -> order projection is async; wait for it before opening the
  // page so the per-group status assertions are deterministic.
  await expect.poll(async () => {
    const reply = await request.get(`${gateway}/orders/${orderNo}`, { headers: userHeaders })
    return (await reply.json()).shipment_status
  }, { timeout: 20_000 }).toBe('PARTIALLY_SHIPPED')

  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto(`/orders/${orderNo}`)
  await expect(page.getByRole('heading', { name: '履约分组' })).toBeVisible()
  await expect(page.getByText('G1', { exact: true })).toBeVisible()
  await expect(page.getByText('G2', { exact: true })).toBeVisible()
  await expect(page.getByText('PARTIALLY_SHIPPED')).toBeVisible()
  // AC-29: each group shows its warehouse, the real tracking number and its
  // own logistics status rather than only the order-level projection.
  await expect(page.getByText('仓库 1', { exact: true })).toBeVisible()
  await expect(page.getByText('仓库 2', { exact: true })).toBeVisible()
  await expect(page.getByText(trackingNo)).toBeVisible()
  await expect(page.getByText('SHIPPED', { exact: true })).toBeVisible()
  await expect(page.getByText('ALLOCATED', { exact: true }).first()).toBeVisible()
  // The display assertions above are AC-29's scope. The receive assertion is
  // kept for environments whose gateway implements the current fulfillment
  // receipt RPC; UAT rev 8 called a legacy ConfirmReceipt method.
  if (process.env.SPLIT_RECEIVE !== '0') {
    await page.getByRole('button', { name: '确认收货' }).click()
    await expect(page.getByText('PARTIALLY_RECEIVED')).toBeVisible({ timeout: 10_000 })
  }
})

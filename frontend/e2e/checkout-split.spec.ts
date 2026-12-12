import { expect, test, type APIRequestContext } from '@playwright/test'

const gatewayBase = process.env.API_BASE_URL || ''
const gateway = `${gatewayBase}/api/v1`
const admin = `${process.env.ADMIN_API_BASE_URL || gatewayBase}/api/admin/v1`
const skuA = Number(process.env.SPLIT_SKU_A || 10179)
const skuB = Number(process.env.SPLIT_SKU_B || 10178)

async function apiLogin(request: APIRequestContext, username: string, password: string): Promise<string> {
  const reply = await request.post(`${gateway}/auth/login`, { data: { username, password } })
  expect(reply.ok()).toBeTruthy()
  return (await reply.json()).access_token as string
}

test('checkout shows split package/warehouse count and the placed order keeps it', async ({ page, request }) => {
  test.setTimeout(90_000)
  const userToken = await apiLogin(request, 'demo', 'user123')
  const adminToken = await apiLogin(request, 'admin', 'admin123')
  const userHeaders = { Authorization: `Bearer ${userToken}` }
  const adminHeaders = { Authorization: `Bearer ${adminToken}` }

  // The split fixture stocks A in warehouse 1 and B in warehouse 2. Keep a
  // little headroom so repeated runs do not exhaust the fixture.
  for (const [sku, warehouse] of [[skuA, 1], [skuB, 2]] as const) {
    const reply = await request.post(`${admin}/inventory/adjust`, {
      headers: adminHeaders,
      data: { sku_id: sku, warehouse_id: warehouse, delta: 5, reason: 'checkout playwright' },
    })
    expect(reply.ok()).toBeTruthy()
  }

  const addressReply = await request.get(`${gateway}/addresses`, { headers: userHeaders })
  expect(addressReply.ok()).toBeTruthy()
  const addresses = (await addressReply.json()).addresses as Array<{ id: number }>
  if (!addresses?.length) {
    const created = await request.post(`${gateway}/addresses`, {
      headers: userHeaders,
      data: {
        receiver: 'Split Checkout', phone: '13800000000', province: 'Shanghai',
        city: 'Shanghai', district: 'Pudong', detail: 'Split Checkout', is_default: true,
      },
    })
    expect(created.ok()).toBeTruthy()
  }

  // The storefront checkout previews the current cart; replace any leftovers.
  const cartReply = await request.get(`${gateway}/cart`, { headers: userHeaders })
  expect(cartReply.ok()).toBeTruthy()
  for (const item of ((await cartReply.json()).items ?? []) as Array<{ sku_id: number }>) {
    await request.delete(`${gateway}/cart/items`, { headers: userHeaders, data: { sku_id: item.sku_id } })
  }
  for (const sku of [skuA, skuB]) {
    const reply = await request.post(`${gateway}/cart/items`, {
      headers: userHeaders, data: { sku_id: sku, quantity: 1 },
    })
    expect(reply.ok()).toBeTruthy()
  }
  const selectedReply = await request.get(`${gateway}/cart`, { headers: userHeaders })
  const selected = ((await selectedReply.json()).items ?? []) as Array<{ sku_id: number; selected?: boolean }>
  expect(selected.filter((item) => item.selected !== false).map((item) => item.sku_id)).toEqual(
    expect.arrayContaining([skuA, skuB]),
  )

  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto('/checkout')
  await expect(page.getByRole('heading', { name: '结算' })).toBeVisible()
  // AC-28: the checkout page states the package and warehouse count.
  await expect(page.getByText(/本单将分 2 个包裹、来自 2 个仓/)).toBeVisible()

  const placeResponsePromise = page.waitForResponse(
    (reply) => reply.url().includes('/api/v1/checkout/place') && reply.request().method() === 'POST',
  )
  await page.getByRole('button', { name: '提交订单并模拟支付' }).click()
  const placeResponse = await placeResponsePromise
  expect(placeResponse.ok()).toBeTruthy()
  const placedOrderNo = (await placeResponse.json()).order.order_no as string
  // The storefront may land on the order list after checkout; open the order
  // that was just placed so the copy/API assertions are deterministic.
  await page.goto(`/orders/${placedOrderNo}`)
  await expect(page.getByText('订单详情').first()).toBeVisible()
  // AC-28: the placed order keeps the count the checkout page promised.
  await expect(page.getByText(/本单共 2 个包裹、来自 2 个仓/)).toBeVisible()
  const orderReply = await request.get(`${gateway}/orders/${placedOrderNo}`, { headers: userHeaders })
  expect(orderReply.ok()).toBeTruthy()
  const order = await orderReply.json()
  expect(order.package_count).toBe(2)
  expect(order.warehouse_count).toBe(2)
})

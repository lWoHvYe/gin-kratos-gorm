import { expect, test, type APIRequestContext } from '@playwright/test'

const orderNo = process.env.DISPUTE_ORDER_NO || ''
const shipmentNo = process.env.DISPUTE_SHIPMENT_NO || ''
const windowOrderNo = process.env.DISPUTE_WINDOW_ORDER_NO || ''
const windowShipmentNo = process.env.DISPUTE_WINDOW_SHIPMENT_NO || ''
const postReceiptOrderNo = process.env.DISPUTE_POST_RECEIPT_ORDER_NO || ''
const postReceiptShipmentNo = process.env.DISPUTE_POST_RECEIPT_SHIPMENT_NO || ''
const rejectedOrderNo = process.env.DISPUTE_REJECTED_ORDER_NO || ''
const rejectedShipmentNo = process.env.DISPUTE_REJECTED_SHIPMENT_NO || ''
const adminOrderNo = process.env.DISPUTE_ADMIN_ORDER_NO || ''
const adminShipmentNo = process.env.DISPUTE_ADMIN_SHIPMENT_NO || ''
const gateway = `${process.env.API_BASE_URL || ''}/api/v1`
const admin = `${process.env.ADMIN_API_BASE_URL || process.env.API_BASE_URL || ''}/api/admin/v1`

async function login(request: APIRequestContext, username: string, password: string): Promise<string> {
  const reply = await request.post(`${gateway}/auth/login`, { data: { username, password } })
  expect(reply.ok()).toBeTruthy()
  return (await reply.json()).access_token as string
}

async function openDispute(request: APIRequestContext, token: string, order: string, shipment: string): Promise<void> {
  const reply = await request.post(`${gateway}/orders/${order}/receipt-disputes`, {
    headers: { Authorization: `Bearer ${token}` },
    data: { shipment_no: shipment, reason: 'not received' },
  })
  expect(reply.ok()).toBeTruthy()
}

async function resolveDispute(request: APIRequestContext, token: string, disputeId: number, resolution = 'RESOLVED_UPHELD'): Promise<void> {
  const reply = await request.post(`${admin}/receipt-disputes/${disputeId}/resolve`, {
    headers: { Authorization: `Bearer ${token}` },
    data: { resolution, reason: 'delivery proof invalid' },
  })
  expect(reply.ok()).toBeTruthy()
}

async function shipmentGroup(request: APIRequestContext, token: string, order: string, shipment: string): Promise<string> {
  const reply = await request.get(`${gateway}/orders/${order}/shipments`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(reply.ok()).toBeTruthy()
  const list = (await reply.json()).shipments as Array<{ shipment_no: string; fulfillment_group_no?: string }>
  const found = list.find((item) => item.shipment_no === shipment)
  expect(found?.fulfillment_group_no, 'shipment group').toBeTruthy()
  return found!.fulfillment_group_no!
}

async function disputeId(request: APIRequestContext, token: string, order: string, shipment: string): Promise<number> {
  const reply = await request.get(`${gateway}/orders/${order}/shipments`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  expect(reply.ok()).toBeTruthy()
  const list = (await reply.json()).shipments as Array<{ shipment_no: string; dispute_id?: number }>
  const found = list.find((item) => item.shipment_no === shipment)
  expect(found?.dispute_id, 'dispute id').toBeTruthy()
  return found!.dispute_id!
}

test.skip(!orderNo || !shipmentNo, 'DISPUTE_ORDER_NO/DISPUTE_SHIPMENT_NO are required')

test('C-end opens a dispute, admin resolves it, and the outcome keeps the receipt trace', async ({ page, request }) => {
  const userToken = await login(request, 'demo', 'user123')
  const adminToken = await login(request, 'admin', 'admin123')
  const groupNo = await shipmentGroup(request, userToken, orderNo, shipmentNo)

  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto(`/orders/${orderNo}`)
  const group = page.locator('.group').filter({ hasText: groupNo }).first()
  await expect(group.getByRole('button', { name: '未收到？提交争议' })).toBeVisible()
  await group.getByRole('button', { name: '未收到？提交争议' }).click()
  await expect(group.getByText(/争议处理中，客服将在/)).toBeVisible()
  await expect(group.getByRole('button', { name: '未收到？提交争议' })).toHaveCount(0)

  await resolveDispute(request, adminToken, await disputeId(request, userToken, orderNo, shipmentNo))
  await page.reload()
  await expect(page.locator('.group').filter({ hasText: groupNo }).first().getByText(/争议成立/)).toBeVisible()
  await expect(page.locator('.group').filter({ hasText: groupNo }).first().getByText('已签收')).toHaveCount(0)
  await expect(page.locator('.group').filter({ hasText: groupNo }).first().getByRole('button', { name: '未收到？提交争议' })).toHaveCount(0)

  // Window outside 24h is a 422 at the API.
  const late = await request.post(`${gateway}/orders/${windowOrderNo}/receipt-disputes`, {
    headers: { Authorization: `Bearer ${userToken}` },
    data: { shipment_no: windowShipmentNo, reason: 'late' },
  })
  expect(late.status()).toBe(422)

  // Same user, another order's shipment is forbidden.
  const other = await request.post(`${gateway}/orders/${windowOrderNo}/receipt-disputes`, {
    headers: { Authorization: `Bearer ${userToken}` },
    data: { shipment_no: shipmentNo, reason: 'wrong order' },
  })
  expect(other.status()).toBe(403)
})

test('post-receipt UPHELD keeps the confirmed trace, never 已签收', async ({ page, request }) => {
  test.skip(!postReceiptOrderNo || !postReceiptShipmentNo, 'post-receipt fixture is required')
  const userToken = await login(request, 'demo', 'user123')
  const adminToken = await login(request, 'admin', 'admin123')
  const groupNo = await shipmentGroup(request, userToken, postReceiptOrderNo, postReceiptShipmentNo)
  await openDispute(request, userToken, postReceiptOrderNo, postReceiptShipmentNo)
  await resolveDispute(request, adminToken, await disputeId(request, userToken, postReceiptOrderNo, postReceiptShipmentNo))

  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto(`/orders/${postReceiptOrderNo}`)
  const group = page.locator('.group').filter({ hasText: groupNo }).first()
  await expect(group.getByText(/已自动确认收货（无物流轨迹） · 争议成立（未收到）/)).toBeVisible()
  await expect(group.getByText('已签收')).toHaveCount(0)
})


test('REJECTED shows the rejection trace and removes the entry', async ({ page, request }) => {
  test.skip(!rejectedOrderNo || !rejectedShipmentNo, 'rejected fixture is required')
  const userToken = await login(request, 'demo', 'user123')
  const adminToken = await login(request, 'admin', 'admin123')
  const groupNo = await shipmentGroup(request, userToken, rejectedOrderNo, rejectedShipmentNo)
  await openDispute(request, userToken, rejectedOrderNo, rejectedShipmentNo)
  await resolveDispute(request, adminToken, await disputeId(request, userToken, rejectedOrderNo, rejectedShipmentNo), 'RESOLVED_REJECTED')

  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto(`/orders/${rejectedOrderNo}`)
  const group = page.locator('.group').filter({ hasText: groupNo }).first()
  await expect(group.getByText(/争议未成立/)).toBeVisible()
  await expect(group.getByRole('button', { name: '未收到？提交争议' })).toHaveCount(0)
})

test('admin UI can resolve an open dispute and shows the deadline', async ({ page, request }) => {
  test.skip(!adminOrderNo || !adminShipmentNo, 'admin fixture is required')
  const userToken = await login(request, 'demo', 'user123')
  await openDispute(request, userToken, adminOrderNo, adminShipmentNo)

  await page.goto('/admin/login')
  const inputs = page.locator('input')
  await inputs.nth(0).fill('admin')
  await inputs.nth(1).fill('admin123')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL(/\/admin\/dashboard$/)
  await page.goto('/admin/shipments')
  await page.getByPlaceholder('订单号').fill(adminOrderNo)
  const row = page.getByRole('row').filter({ hasText: adminShipmentNo })
  await expect(row).toBeVisible()
  await expect(page.getByText('争议截止')).toBeVisible()
  await expect(row.getByText('OPEN')).toBeVisible()
  await row.getByRole('button', { name: '成立' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('textbox').fill('admin ui resolve')
  await dialog.getByRole('button', { name: 'OK' }).click()
  await expect(row.getByText('RESOLVED_UPHELD')).toBeVisible({ timeout: 15_000 })
})

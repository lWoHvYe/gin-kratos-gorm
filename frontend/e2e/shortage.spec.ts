import { expect, test } from '@playwright/test'

// D-01: the C-end order detail must show the shortage case (status, choose
// deadline, restock date) and let the user choose WAIT/REFUND. The order and
// its NOTIFIED shortage case are seeded by the caller (SHORTAGE_ORDER_NO).
const orderNo = process.env.SHORTAGE_ORDER_NO || ''

test.skip(!orderNo, 'SHORTAGE_ORDER_NO is required')

test('storefront shortage choice drives refund progress', async ({ page }) => {
  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL(/\/$/)
  await page.goto(`/orders/${orderNo}`)
  await expect(page.getByText('订单详情').first()).toBeVisible()

  await expect(page.getByText('缺货处理', { exact: true })).toBeVisible()
  await expect(page.getByText('待选择', { exact: true })).toBeVisible()
  await expect(page.getByText('预计补货')).toBeVisible()
  await expect(page.getByText('前选择')).toBeVisible()
  await expect(page.getByRole('button', { name: '等待补货', exact: true })).toBeVisible()

  await page.getByRole('button', { name: '退款', exact: true }).click()
  await expect(page.getByText('已选退款', { exact: true })).toBeVisible({ timeout: 20000 })
})

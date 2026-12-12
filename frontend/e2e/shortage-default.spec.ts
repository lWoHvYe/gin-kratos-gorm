import { expect, test } from '@playwright/test'

const orderNo = process.env.SHORTAGE_DEFAULT_ORDER_NO || ''

test.skip(!orderNo, 'SHORTAGE_DEFAULT_ORDER_NO is required')

// AC-30: after the 48h choice deadline the fail-safe default refund must be
// visible on the C-end order page (the worker path is covered by the Go
// integration test).
test('48h default refund is visible on the order page', async ({ page }) => {
  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto(`/orders/${orderNo}`)
  await expect(page.getByText('缺货处理', { exact: true })).toBeVisible()
  await expect(page.getByText('已选择退款，退款处理中')).toBeVisible()
  await expect(page.getByText('待选择', { exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: '等待补货', exact: true })).toHaveCount(0)
})

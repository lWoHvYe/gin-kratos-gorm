import { expect, test } from '@playwright/test'

const orderNo = process.env.AUTO_T7_ORDER_NO || ''

// AC-37: an AUTO_T7 receipt is not a carrier delivery. The order page must say
// so and must not contain the carrier "已签收" wording anywhere.
test.skip(!orderNo, 'AUTO_T7_ORDER_NO is required')

test('auto-confirmed receipt shows the no-tracking copy, never "已签收"', async ({ page }) => {
  await page.goto('/login')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL((url) => url.pathname === '/')
  await page.goto(`/orders/${orderNo}`)
  await expect(page.getByText('订单详情').first()).toBeVisible()
  await expect(page.getByText('已自动确认收货（无物流轨迹）')).toBeVisible()
  await expect(page.getByText('已签收')).toHaveCount(0)
})

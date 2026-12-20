import { expect, test } from '@playwright/test'

// Real admin Chat → action → HITL path. It requires the normal UAT stack with
// admin/AI enabled; a missing environment is a blocked prerequisite, not a
// reason to silently fall back to the old direct Start endpoint.
test('admin chat turn creates a campaign action and completes HITL', async ({ page }) => {
  test.setTimeout(180_000)
  await page.goto('/admin/login')
  const inputs = page.locator('input')
  await inputs.nth(0).fill('admin')
  await inputs.nth(1).fill('admin123')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL(/\/admin\/dashboard$/)

  await page.goto('/admin/ai/chat')
  await expect(page.getByRole('heading', { name: 'AI 助手' })).toBeVisible()
  const prompt = `请生成一个满300减30的满减活动草案，持续7天，名称用 E2E-AI-${Date.now()}`
  await page.locator('textarea').first().fill(prompt)
  await page.getByRole('button', { name: '发送', exact: true }).click()

  const action = page.locator('.action').first()
  await expect(action).toBeVisible({ timeout: 120_000 })
  await expect(action).toContainText('turn:')
  await expect(action).toContainText('action:')
  await expect(action.getByRole('button', { name: '发起审核', exact: true })).toBeEnabled()
  await action.getByRole('button', { name: '发起审核', exact: true }).click()
  await expect(action.getByText('state: INTERRUPTED')).toBeVisible({ timeout: 30_000 })

  await action.getByText('我已核对草案，确认保存 DRAFT（不立即生效）').click()
  await action.getByRole('button', { name: '确认保存 DRAFT', exact: true }).click()
  await expect(action.getByText(/已保存为 DRAFT|checkpoint 未关闭/)).toBeVisible({ timeout: 30_000 })

  // The legacy direct-Start path must no longer submit its old payload.
  await page.goto('/admin/promotions/draft')
  await page.getByRole('button', { name: 'AI 助手生成草案', exact: true }).click()
  await expect(page).toHaveURL(/\/admin\/ai\/chat/)
})


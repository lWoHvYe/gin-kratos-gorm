import { expect, test, type Page } from '@playwright/test'

// Real admin Chat → action → HITL path. It requires the normal UAT stack with
// admin/AI enabled; a missing environment is a blocked prerequisite, not a
// reason to silently fall back to the old direct Start endpoint.
// SPEC-0042/Q1: this real-stack script stays un-mocked; its re-baselining for
// the new default mock scenario belongs to the joint phase (mall-ai T029/T031).
async function login(page: Page): Promise<void> {
  await page.goto('/admin/login')
  const inputs = page.locator('input')
  await inputs.nth(0).fill('admin')
  await inputs.nth(1).fill('admin123')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL(/\/admin\/dashboard$/)
}

async function generateAction(page: Page, name: string) {
  await page.goto('/admin/ai/chat')
  await expect(page.getByRole('heading', { name: 'AI 助手' })).toBeVisible()
  await page.locator('textarea').first().fill(
    `请生成一个满300减30的满减活动草案，持续7天，名称用 E2E-AI-${name}-${Date.now()}`)
  await page.getByRole('button', { name: '发送', exact: true }).click()
  const action = page.locator('.action').first()
  await expect(action).toBeVisible({ timeout: 120_000 })
  await expect(action).toContainText('turn:')
  await expect(action).toContainText('action:')
  return action
}

test('admin chat turn creates a campaign action and completes HITL', async ({ page }) => {
  test.setTimeout(180_000)
  await login(page)
  const action = await generateAction(page, 'confirm')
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

test('admin chat draft can be aborted without using a legacy start', async ({ page }) => {
  test.setTimeout(180_000)
  await login(page)
  const action = await generateAction(page, 'abort')
  await action.getByRole('button', { name: '发起审核', exact: true }).click()
  await expect(action.getByText('state: INTERRUPTED')).toBeVisible({ timeout: 30_000 })
  await action.getByRole('button', { name: '标记 FAILED', exact: true }).click()
  await expect(action.getByText('state: FAILED')).toBeVisible({ timeout: 30_000 })
  await expect(action.getByText(/已标记 FAILED/)).toBeVisible()
})

test('admin chat Start failure is shown without fallback or a checkpoint', async ({ page }) => {
  test.setTimeout(180_000)
  await login(page)
  const action = await generateAction(page, 'start-fail')
  let startBody: Record<string, unknown> | null = null
  let startCalls = 0
  await page.route('**/api/admin/v1/ai/campaign-draft', async route => {
    if (route.request().method() !== 'POST') return route.continue()
    startCalls++
    startBody = route.request().postDataJSON() as Record<string, unknown>
    await route.fulfill({
      status: 409, contentType: 'application/json',
      body: JSON.stringify({ code: 'CONFLICT', message: 'campaign draft action was already used' }),
    })
  })
  await action.getByRole('button', { name: '发起审核', exact: true }).click()
  await expect(action.getByText('campaign draft action was already used')).toBeVisible({ timeout: 30_000 })
  expect(startCalls).toBe(1)
  expect(Object.keys(startBody ?? {}).sort()).toEqual(['action_id', 'turn_id'])
  await expect(action.getByRole('button', { name: '确认保存 DRAFT', exact: true })).toHaveCount(0)
})

test('admin chat close failure says saved and retries close without an automatic save', async ({ page }) => {
  test.setTimeout(180_000)
  await login(page)
  const action = await generateAction(page, 'close-fail')
  await action.getByRole('button', { name: '发起审核', exact: true }).click()
  await expect(action.getByText('state: INTERRUPTED')).toBeVisible({ timeout: 30_000 })
  let confirmCalls = 0
  await page.route('**/api/admin/v1/ai/campaign-draft/*/confirm', async route => {
    confirmCalls++
    await route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify({ campaign: { id: 1 }, rule: { id: 1 }, checkpoint_closed: confirmCalls > 1, checkpoint_state: confirmCalls > 1 ? 'SAVED' : 'CONFIRMING' }),
    })
  })
  await action.getByText('我已核对草案，确认保存 DRAFT（不立即生效）').click()
  await action.getByRole('button', { name: '确认保存 DRAFT', exact: true }).click()
  await expect(action.getByText(/已保存为 DRAFT，但 checkpoint 未关闭/)).toBeVisible({ timeout: 30_000 })
  await page.waitForTimeout(500)
  expect(confirmCalls).toBe(1)
  const retry = action.getByRole('button', { name: '重试关闭审核', exact: true })
  await expect(retry).toBeVisible()
  await retry.click()
  await expect(action.getByText('state: SAVED')).toBeVisible({ timeout: 30_000 })
  expect(confirmCalls).toBe(2)
})

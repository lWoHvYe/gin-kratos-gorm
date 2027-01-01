import { expect, test, type Page } from '@playwright/test'

// Self-contained (route-mock) admin Chat v2 E2E for SPEC-0042 SSE2-AC-08/12
// under the Q1 local-handoff ruling: login and the AI chat SSE are fulfilled
// from the test, so this file runs against a `vite preview` build without the
// UAT stack. The real-stack script (admin-ai-turn-action.spec.ts) stays
// untouched and its re-baselining follows mall-ai Phase 4 at the joint phase.
//
// Run locally:
//   pnpm --filter @mall/admin-web build
//   pnpm --filter @mall/admin-web exec vite preview --port 4173 --strictPort --host 127.0.0.1 &
//   WEB_BASE_URL=http://127.0.0.1:4173 WEB_HOST_RESOLVER=127.0.0.1 \
//     pnpm exec playwright test --config=e2e/playwright.config.ts admin-ai-stream-v2
// (WEB_HOST_RESOLVER must match the preview host: the shared config rewrites
// the baseURL host through Chrome host-resolver rules.)

function sse(frames: Record<string, unknown>[]): string {
  return frames.map(frame => `data: ${JSON.stringify(frame)}\n\n`).join('')
}

async function mockLogin(page: Page): Promise<void> {
  await page.route('**/api/v1/auth/login', route => route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({
      access_token: 'e2e-admin-token',
      refresh_token: 'e2e-refresh',
      user: { id: 1, username: 'admin', roles: ['admin'] },
    }),
  }))
}

async function openChat(page: Page, stream: string): Promise<void> {
  await mockLogin(page)
  await page.route('**/api/admin/v1/ai/chat', route => route.fulfill({
    status: 200,
    headers: { 'Content-Type': 'text/event-stream' },
    body: stream,
  }))
  await page.goto('/admin/login')
  await page.locator('input').nth(0).fill('admin')
  await page.locator('input').nth(1).fill('anything')
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.goto('/admin/ai/chat')
  await expect(page.getByRole('heading', { name: 'AI 助手' })).toBeVisible()
  await page.locator('textarea').first().fill('生成活动草案')
  await page.getByRole('button', { name: '发送', exact: true }).click()
}

function assistantBubble(page: Page) {
  return page.locator('.message.assistant .bubble').last()
}

test('v2 tool round, usage and campaign_draft action render with an unknown frame tolerated', async ({ page }) => {
  await openChat(page, sse([
    { type: 'tool_call', turn_id: 't-e2e', payload: { name: 'list_my_orders', arguments: '{"limit":3}' } },
    { type: 'future_event', turn_id: 't-e2e', payload: { whatever: true } },
    { type: 'tool_result', turn_id: 't-e2e', payload: { name: 'list_my_orders', ok: true, summary: '1 个订单', truncated: false } },
    { type: 'delta', turn_id: 't-e2e', delta: '草案已生成' },
    { type: 'draft', turn_id: 't-e2e', draft_json: '{"campaign":{"name":"夏促"},"rule":{}}', action_id: 'act-e2e', action_type: 'campaign_draft' },
    { type: 'usage', turn_id: 't-e2e', payload: { prompt_tokens: 120, completion_tokens: 45, total_tokens: 165, cost_cents: 3 } },
    { type: 'done', turn_id: 't-e2e' },
  ]))
  const action = page.locator('.action').first()
  await expect(action).toContainText('turn: t-e2e', { useInnerText: true })
  await expect(action).toContainText('action: act-e2e', { useInnerText: true })
  await expect(page.locator('.tools')).toContainText('list_my_orders ✓')
  await expect(page.locator('.usage')).toContainText('tokens 165')
  await expect(assistantBubble(page)).toContainText('草案已生成')
})

test('stream cut without a terminal frame keeps the unfinished-turn fallback', async ({ page }) => {
  await openChat(page, sse([
    { type: 'delta', turn_id: 't-e2e', delta: '半句' },
    { type: 'future_event', turn_id: 't-e2e' },
  ]))
  await expect(assistantBubble(page)).toContainText('半句')
  await expect(assistantBubble(page)).toContainText('回复未完整结束')
  await expect(page.locator('.action')).toHaveCount(0)
})

test('BFF-synthesized error frame surfaces as the terminal message', async ({ page }) => {
  await openChat(page, sse([
    { type: 'delta', turn_id: 't-e2e', delta: '前' },
    { type: 'error', error: 'assistant stream interrupted', turn_id: 't-e2e' },
  ]))
  await expect(assistantBubble(page)).toContainText('assistant stream interrupted')
})

export type AiContextKind = 'order' | 'after_sale'

export interface AiPageContext {
  kind: AiContextKind
  ref: string
}

export interface AiPageLink {
  label: string
  to: string
}

export interface ChatRequestBody {
  session_id: string
  message: string
  context?: AiPageContext
}

interface OrderContextRecord {
  order_no: string
  available_actions?: string[]
  group_actions?: Array<{ group_no?: string; action: string }>
}

interface AfterSaleContextRecord {
  after_sale_no: string
  order_no: string
}

function encodeRef(value: string): string {
  return encodeURIComponent(value)
}

export function contextKey(context: AiPageContext | null): string {
  return context ? `${context.kind}:${context.ref}` : 'general'
}

export function contextLabel(context: AiPageContext): string {
  return `${context.kind === 'order' ? '订单' : '售后单'} ${context.ref}`
}

export function contextHref(context: AiPageContext): string {
  return `${context.kind === 'order' ? '/orders' : '/after-sales'}/${encodeRef(context.ref)}`
}

// The body only carries the public record hint. Identity remains server-derived
// from the access token and this field is never trusted as authorization.
export function buildChatRequestBody(
  sessionId: string,
  message: string,
  context: AiPageContext | null,
): ChatRequestBody {
  const body: ChatRequestBody = { session_id: sessionId, message }
  if (context) {
    body.context = { kind: context.kind, ref: context.ref }
  }
  return body
}

export function buildOrderContextLinks(order: OrderContextRecord): AiPageLink[] {
  const links: AiPageLink[] = [
    { label: '查看订单', to: `/orders/${encodeRef(order.order_no)}` },
    { label: '查看售后', to: '/after-sales' },
  ]
  const groups = new Set<string>()
  for (const action of order.group_actions ?? []) {
    if (action.action === 'apply_after_sale' && action.group_no) groups.add(action.group_no)
  }
  for (const action of order.available_actions ?? []) {
    const prefix = 'apply_after_sale_group:'
    if (action.startsWith(prefix)) {
      const group = action.slice(prefix.length)
      if (group) groups.add(group)
    }
  }
  let added = 0
  for (const group of groups) {
    if (added >= 2) break
    links.push({
      label: `申请售后（${group}）`,
      to: `/after-sales/apply?order=${encodeRef(order.order_no)}&group=${encodeRef(group)}`,
    })
    added++
  }
  if (added === 0 && order.available_actions?.includes('apply_after_sale')) {
    links.push({
      label: '申请售后',
      to: `/after-sales/apply?order=${encodeRef(order.order_no)}`,
    })
  }
  return links
}

export function buildAfterSaleContextLinks(afterSale: AfterSaleContextRecord): AiPageLink[] {
  const links: AiPageLink[] = [{ label: '查看售后', to: '/after-sales' }]
  if (afterSale.order_no) {
    links.unshift({ label: '查看订单', to: `/orders/${encodeRef(afterSale.order_no)}` })
  }
  return links
}

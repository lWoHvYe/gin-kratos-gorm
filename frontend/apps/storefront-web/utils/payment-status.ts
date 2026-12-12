export interface PaymentStatusOrder {
  status?: string
}

export interface PaymentPollOptions {
  intervalMs?: number
  timeoutMs?: number
  now?: () => number
  sleep?: (ms: number) => Promise<void>
  signal?: AbortSignal
}

export const PAYMENT_POLL_INTERVAL_MS = 1200
export const PAYMENT_POLL_TIMEOUT_MS = 15_000
export const PAYMENT_LONG_PENDING_MS = 30 * 60 * 1000

// AC-61: the exact "payment processing" copy is promised after 30 minutes.
// created_at is a conservative lower bound until capture time is exposed.
export function isPaymentPendingLong(createdAtUnix?: number, nowMs = Date.now()): boolean {
  if (!createdAtUnix) return false
  return nowMs - createdAtUnix * 1000 >= PAYMENT_LONG_PENDING_MS
}

export function isPaymentPending(status?: string): boolean {
  return status === 'PENDING_PAYMENT'
}

/**
 * Poll an order until it leaves PENDING_PAYMENT or the timeout expires.
 *
 * The function always performs one load first, so an already-paid order costs
 * exactly one request. On timeout it returns the last observed order (still
 * pending); the caller decides whether to show a "sync delayed" hint. It never
 * invents a paid state.
 */
export async function pollOrderUntilPaymentSettled<T extends PaymentStatusOrder>(
  load: () => Promise<T>,
  options: PaymentPollOptions = {},
): Promise<T> {
  const intervalMs = options.intervalMs ?? PAYMENT_POLL_INTERVAL_MS
  const timeoutMs = options.timeoutMs ?? PAYMENT_POLL_TIMEOUT_MS
  const now = options.now ?? Date.now
  const sleep = options.sleep ?? ((ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms)))

  const deadline = now() + Math.max(0, timeoutMs)
  let order = await load()
  while (isPaymentPending(order.status) && now() < deadline) {
    if (options.signal?.aborted) return order
    await sleep(intervalMs)
    if (options.signal?.aborted) return order
    order = await load()
  }
  return order
}

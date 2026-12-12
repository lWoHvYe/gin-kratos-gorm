import { describe, expect, it } from 'vitest'
import { isPaymentPending, isPaymentPendingLong, pollOrderUntilPaymentSettled } from './payment-status'

describe('payment status polling', () => {
  it('recognises only PENDING_PAYMENT as pending', () => {
    expect(isPaymentPending('PENDING_PAYMENT')).toBe(true)
    expect(isPaymentPending('PAID')).toBe(false)
    expect(isPaymentPending('ALLOCATED')).toBe(false)
    expect(isPaymentPending(undefined)).toBe(false)
  })

  it('does not poll an already settled order', async () => {
    let calls = 0
    const result = await pollOrderUntilPaymentSettled(async () => {
      calls += 1
      return { status: 'PAID' }
    })
    expect(result.status).toBe('PAID')
    expect(calls).toBe(1)
  })

  it('stops as soon as the order leaves PENDING_PAYMENT', async () => {
    const statuses = ['PENDING_PAYMENT', 'PENDING_PAYMENT', 'PAID']
    let calls = 0
    let now = 0
    const result = await pollOrderUntilPaymentSettled(
      async () => ({ status: statuses[Math.min(calls++, statuses.length - 1)] }),
      {
        intervalMs: 100,
        timeoutMs: 1000,
        now: () => now,
        sleep: async (ms) => { now += ms },
      },
    )
    expect(result.status).toBe('PAID')
    expect(calls).toBe(3)
  })

  it('returns the last pending order on timeout without claiming success', async () => {
    let calls = 0
    let now = 0
    const result = await pollOrderUntilPaymentSettled(
      async () => { calls += 1; return { status: 'PENDING_PAYMENT' } },
      {
        intervalMs: 100,
        timeoutMs: 250,
        now: () => now,
        sleep: async (ms) => { now += ms },
      },
    )
    expect(result.status).toBe('PENDING_PAYMENT')
    expect(calls).toBe(4)
  })

  it('stops polling when the caller aborts', async () => {
    const controller = new AbortController()
    let calls = 0
    const result = await pollOrderUntilPaymentSettled(
      async () => { calls += 1; return { status: 'PENDING_PAYMENT' } },
      {
        timeoutMs: 10_000,
        signal: controller.signal,
        now: () => 0,
        sleep: async () => { controller.abort() },
      },
    )
    expect(result.status).toBe('PENDING_PAYMENT')
    expect(calls).toBe(1)
  })

  it('propagates a load failure instead of inventing a state', async () => {
    await expect(pollOrderUntilPaymentSettled(async () => {
      throw new Error('network')
    })).rejects.toThrow('network')
  })
})


describe('isPaymentPendingLong', () => {
  it('is false without a creation time and before 30 minutes', () => {
    expect(isPaymentPendingLong(undefined)).toBe(false)
    expect(isPaymentPendingLong(1000, 1000_000 + 29 * 60 * 1000)).toBe(false)
  })
  it('is true at and after 30 minutes', () => {
    expect(isPaymentPendingLong(1000, 1000_000 + 30 * 60 * 1000)).toBe(true)
    expect(isPaymentPendingLong(1000, 1000_000 + 31 * 60 * 1000)).toBe(true)
  })
})

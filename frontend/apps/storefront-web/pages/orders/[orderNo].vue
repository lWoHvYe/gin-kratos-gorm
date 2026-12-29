<script setup lang="ts">
import { isPaymentPending, isPaymentPendingLong, pollOrderUntilPaymentSettled } from '~/utils/payment-status'
import { useAiAssistant } from '~/stores/aiAssistant'
import { buildOrderContextLinks } from '~/utils/ai-context'

interface Item { sku_id: number; name: string; price_cent: number; quantity: number; discount_cent: number; warehouse_id?: number; group_no?: string }
interface FulfillmentGroup { group_no: string; warehouse_id: number; freight_cent: number; status: string; refund_state?: string; refund_review_required?: boolean; refund_review_ticket?: string }
interface OrderGroupAction { group_no: string; action: string }
interface Shipment { shipment_no: string; order_no: string; fulfillment_group_no?: string; warehouse_id?: number; status: string; carrier: string; tracking_no: string; delivery_source?: string; track_status?: string; receipt_state?: string; exception_state?: string; delivered_at_unix?: number; dispute_id?: number; dispute_status?: string; dispute_deadline_at_unix?: number; dispute_reason?: string }
interface Order { order_no: string; status: string; total_cent: number; discount_cent: number; promotion_discount_cent: number; freight_cent: number; pay_cent: number; paid_cent: number; refunded_cent: number; refund_status: string; refund_state: string; available_actions: string[]; shipment_status: string; package_count?: number; warehouse_count?: number; fulfillment_groups?: FulfillmentGroup[]; group_actions?: OrderGroupAction[]; receiver_name: string; receiver_phone: string; receiver_address: string; items: Item[]; created_at_unix: number; expire_at_unix: number }
interface ShortageCase { order_no: string; group_no: string; status: string; resolution?: string; notified_at_unix?: number; choose_deadline_unix?: number; restock_eta?: string; refund_after_sale_no?: string; refunded_at_unix?: number; refund_state?: string }
const route = useRoute()
const orderNo = String(route.params.orderNo)
const { request, token } = useApi()
const ai = useAiAssistant()
const message = ref('')
const paymentSyncing = ref(false)
const paymentTimedOut = ref(false)
const paymentPollRequested = computed(() => route.query.pay === '1')
// AC-61 only promises the exact "payment processing" copy after 30 minutes.
// created_at is a conservative lower bound until a capture timestamp is exposed.
const paymentPendingLong = computed(() => isPaymentPendingLong(order.value?.created_at_unix))
const paymentPollAbort = new AbortController()
onBeforeUnmount(() => {
  paymentPollAbort.abort()
  ai.detachContextIf('order', orderNo)
})

async function loadOrder(): Promise<Order> {
  return await request<Order>(`/api/v1/orders/${orderNo}`)
}

async function syncPaymentStatus(): Promise<void> {
  if (!paymentPollRequested.value || !order.value || !isPaymentPending(order.value.status)) return
  paymentSyncing.value = true
  paymentTimedOut.value = false
  try {
    const final = await pollOrderUntilPaymentSettled(loadOrder, { signal: paymentPollAbort.signal })
    order.value = final
    if (isPaymentPending(final.status)) paymentTimedOut.value = true
  } catch (err) {
    message.value = err instanceof Error ? err.message : '支付状态同步失败'
  } finally {
    paymentSyncing.value = false
  }
}

onMounted(syncPaymentStatus)
const { data: order, pending, refresh } = await useAsyncData(`order-${orderNo}`, async () => {
  if (!token.value) return null
  return await request<Order>(`/api/v1/orders/${orderNo}`)
})
const { data: shipments, refresh: refreshShipments } = await useAsyncData(`shipments-${orderNo}`, async () => {
  if (!token.value) return { shipments: [] as Shipment[], total: 0 }
  return await request<{ shipments: Shipment[]; total: number }>(`/api/v1/orders/${orderNo}/shipments`)
})
const { data: shortage, refresh: refreshShortage } = await useAsyncData(`shortage-${orderNo}`, async () => {
  if (!token.value || !order.value) return { cases: [] as ShortageCase[] }
  return await request<{ cases: ShortageCase[] }>(`/api/v1/orders/${orderNo}/shortage`)
})
async function act(path: string, body: Record<string, unknown> = {}, settleMs = 0): Promise<void> {
  message.value = ''
  try {
    await request(`/api/v1/orders/${orderNo}${path}`, { method: 'POST', body })
    await refresh(); await refreshShipments()
    // Shipment -> order is an async projection. Poll briefly so the per-group
    // status and PARTIALLY_* header converge without a manual reload.
    const deadline = Date.now() + settleMs
    do {
      await new Promise((resolve) => setTimeout(resolve, 700))
      await refresh(); await refreshShipments()
    } while (Date.now() < deadline)
  } catch (err) { message.value = err instanceof Error ? err.message : '操作失败' }
}
function hasGroupAction(action: string, groupNo: string): boolean {
  if (order.value?.group_actions?.some((item) => item.action === action && item.group_no === groupNo)) return true
  // Compatibility for an older Order service during a rolling deployment.
  return order.value?.available_actions?.includes(`${action}_group:${groupNo}`) ?? false
}
function shipmentFor(groupNo: string): Shipment | undefined {
  return shipments.value?.shipments?.find((shipment) => shipment.fulfillment_group_no === groupNo)
}
function receiptLabel(shipment: Shipment): string {
  if (shipment.exception_state === 'OPEN') return '异常待处理'
  if (shipment.receipt_state === 'CONFIRMED' && !shipment.delivery_source) return '已自动确认收货（无物流轨迹）'
  if (shipment.delivery_source === 'CARRIER_DELIVERED') return '已签收'
  if (shipment.delivery_source === 'USER_CONFIRM') return '已确认收货'
  return shipment.status
}
function shipmentLabel(shipment: Shipment | undefined): string {
  if (!shipment) return ''
  const base = receiptLabel(shipment)
  if (shipment.dispute_status === 'OPEN') return '争议处理中'
  if (shipment.dispute_status === 'RESOLVED_UPHELD') {
    // AC-36: a post-receipt dispute keeps the confirmation trace, but a user
    // win must never degrade to a plain carrier "已签收".
    if (shipment.receipt_state === 'CONFIRMED') {
      return `${shipment.delivery_source ? '已确认收货' : '已自动确认收货（无物流轨迹）'} · 争议成立（未收到）`
    }
    return '未收到 · 争议成立'
  }
  if (shipment.dispute_status === 'RESOLVED_REJECTED') return `${base} · 争议未成立`
  return base
}
function canOpenDispute(shipment: Shipment | undefined): boolean {
  if (!shipment || shipment.dispute_status) return false
  return (shipment.delivered_at_unix ?? 0) > 0 || shipment.receipt_state === 'CONFIRMED'
}
async function openDispute(groupNo: string): Promise<void> {
  const shipment = shipmentFor(groupNo)
  if (!canOpenDispute(shipment)) return
  message.value = ''
  try {
    await request(`/api/v1/orders/${orderNo}/receipt-disputes`, {
      method: 'POST',
      body: { shipment_no: shipment!.shipment_no, reason: '用户反馈未收到' },
    })
    await refresh(); await refreshShipments()
  } catch (err) { message.value = err instanceof Error ? err.message : '提交争议失败' }
}
async function receiveGroup(groupNo: string): Promise<void> {
  const shipment = shipmentFor(groupNo)
  if (!shipment) { message.value = '该组暂无可收货的物流单'; return }
  await act('/receive', { shipment_no: shipment.shipment_no }, 8000)
}
function afterSaleLink(groupNo: string): string {
  return `/after-sales/apply?order=${orderNo}&group=${encodeURIComponent(groupNo)}`
}
function askAI(): void {
  if (!order.value) return
  ai.attachContext({ kind: 'order', ref: order.value.order_no }, buildOrderContextLinks(order.value))
}
async function chooseShortage(groupNo: string, resolution: 'WAIT' | 'REFUND'): Promise<void> {
  message.value = ''
  try {
    await request(`/api/v1/orders/${orderNo}/groups/${encodeURIComponent(groupNo)}/shortage/resolution`, {
      method: 'POST', body: { resolution },
    })
    await refresh(); await refreshShortage()
    // The refund projection is async; poll briefly so the progress converges
    // without a manual reload.
    if (resolution === 'REFUND') {
      const deadline = Date.now() + 6000
      do {
        await new Promise((resolve) => setTimeout(resolve, 700))
        await refresh(); await refreshShortage()
      } while (Date.now() < deadline)
      const selected = shortage.value?.cases?.find((item) => item.group_no === groupNo)
      if (!selected?.refund_state || selected.refund_state === 'NONE') {
        message.value = '退款已受理，退款进度稍后更新'
      }
    }
  } catch (err) { message.value = err instanceof Error ? err.message : '操作失败' }
}
function shortageLabel(status: string): string {
  switch (status) {
    case 'OPEN': return '缺货待通知'
    case 'NOTIFIED': return '待选择'
    case 'RESOLVED_WAIT': return '已选等待补货'
    case 'RESOLVED_REFUND': return '已选退款'
    default: return status
  }
}
function formatUnix(unix?: number): string {
  return unix ? new Date(unix * 1000).toLocaleString() : ''
}
</script>

<template>
  <div>
    <h1>订单详情</h1>
    <div v-if="!token" class="panel"><van-empty description="请先登录" /><NuxtLink to="/login"><van-button type="primary" block>去登录</van-button></NuxtLink></div>
    <div v-else-if="pending" class="state">加载中…</div>
    <div v-else-if="!order" class="panel"><van-empty description="订单不存在" /></div>
    <div v-else class="panel">
      <div class="order-head"><span class="mono">{{ order.order_no }}</span><van-tag type="primary">{{ order.status }}</van-tag><van-tag v-if="order.shipment_status" type="success">{{ order.shipment_status }}</van-tag></div>
      <div class="muted">{{ new Date(order.created_at_unix * 1000).toLocaleString() }}</div>
      <div v-if="paymentSyncing" class="notice">支付确认中，正在同步订单状态…</div>
      <div v-else-if="paymentTimedOut && isPaymentPending(order.status)" class="notice">
        <template v-if="paymentPendingLong">支付处理中，已记录，无需重复支付；请稍后刷新页面确认。</template>
        <template v-else>支付状态同步可能延迟；请稍后刷新页面确认。</template>
      </div>
      <h3>商品</h3>
      <div v-for="item in order.items" :key="item.sku_id" class="line"><span>{{ item.name }} × {{ item.quantity }}</span><span>¥{{ (((item.price_cent ?? 0) * item.quantity - (item.discount_cent ?? 0)) / 100).toFixed(2) }}</span></div>
      <div class="totals">
        <div><span>商品</span><span>¥{{ ((order.total_cent ?? 0) / 100).toFixed(2) }}</span></div>
        <div><span>促销优惠</span><span>-¥{{ ((order.promotion_discount_cent ?? 0) / 100).toFixed(2) }}</span></div>
        <div><span>总优惠</span><span>-¥{{ ((order.discount_cent ?? 0) / 100).toFixed(2) }}</span></div>
        <div><span>运费</span><span>¥{{ ((order.freight_cent ?? 0) / 100).toFixed(2) }}</span></div>
        <div v-if="(order.package_count ?? 0) > 1" class="muted">本单共 {{ order.package_count }} 个包裹、来自 {{ order.warehouse_count }} 个仓</div>
        <div class="grand"><span>应付</span><span>¥{{ ((order.pay_cent ?? 0) / 100).toFixed(2) }}</span></div>
        <div v-if="order.refunded_cent"><span>已退款</span><span>¥{{ ((order.refunded_cent ?? 0) / 100).toFixed(2) }}</span></div>
        <div v-if="order.refund_state && order.refund_state !== 'NONE'"><span>退款进度</span><span>{{ order.refund_state }}</span></div>
      </div>
      <template v-if="order.fulfillment_groups?.length">
        <h3>履约分组</h3>
        <div v-for="group in order.fulfillment_groups" :key="group.group_no" class="group">
          <div class="group-head"><strong>{{ group.group_no }}</strong><span>仓库 {{ group.warehouse_id }}</span><van-tag>{{ group.status }}</van-tag><van-tag v-if="group.refund_state && group.refund_state !== 'NONE'" type="warning">{{ group.refund_state }}</van-tag></div>
          <div v-if="group.refund_review_required" class="review">
            退款处理中（需人工核对）
            <span v-if="group.refund_review_ticket">· 工单 {{ group.refund_review_ticket }}</span>
            <div>请联系客服并提供工单号，我们会在 24 小时内首次响应。</div>
          </div>
          <div v-if="shipmentFor(group.group_no)" class="muted">{{ shipmentFor(group.group_no)?.carrier }} {{ shipmentFor(group.group_no)?.tracking_no }} · {{ shipmentLabel(shipmentFor(group.group_no)) }}</div>
          <div v-if="shipmentFor(group.group_no)?.dispute_status === 'OPEN'" class="muted">争议处理中，客服将在 {{ formatUnix(shipmentFor(group.group_no)?.dispute_deadline_at_unix ?? 0) }} 前答复</div>
          <div class="group-actions">
            <van-button v-if="canOpenDispute(shipmentFor(group.group_no))" size="small" type="warning" plain @click="openDispute(group.group_no)">未收到？提交争议</van-button>
            <van-button v-if="hasGroupAction('receive', group.group_no)" size="small" type="primary" @click="receiveGroup(group.group_no)">确认收货</van-button>
            <NuxtLink v-if="hasGroupAction('apply_after_sale', group.group_no)" :to="afterSaleLink(group.group_no)"><van-button size="small" type="warning" plain>申请售后</van-button></NuxtLink>
          </div>
        </div>
      </template>
      <template v-if="shortage?.cases?.length">
        <h3>缺货处理</h3>
        <div v-for="item in shortage.cases" :key="item.group_no" class="group">
          <div class="group-head">
            <strong>{{ item.group_no || 'G1' }}</strong>
            <van-tag type="warning">{{ shortageLabel(item.status) }}</van-tag>
          </div>
          <div v-if="item.status === 'NOTIFIED' && item.choose_deadline_unix" class="muted">
            请在 {{ formatUnix(item.choose_deadline_unix) }} 前选择
          </div>
          <div v-if="item.restock_eta" class="muted">预计补货：{{ item.restock_eta }}</div>
          <div v-if="item.refund_state && item.refund_state !== 'NONE'" class="muted">
            退款进度：{{ item.refund_state }}
            <NuxtLink v-if="item.refund_after_sale_no" :to="`/after-sales/${item.refund_after_sale_no}`">
              售后单 {{ item.refund_after_sale_no }}
            </NuxtLink>
          </div>
          <div v-else-if="item.status === 'RESOLVED_REFUND'" class="muted">
            已选择退款，退款处理中；进度以订单退款状态为准
          </div>
          <div v-if="item.status === 'NOTIFIED'" class="group-actions">
            <van-button v-if="item.restock_eta" size="small" type="primary" @click="chooseShortage(item.group_no, 'WAIT')">等待补货</van-button>
            <van-button size="small" type="warning" plain @click="chooseShortage(item.group_no, 'REFUND')">退款</van-button>
          </div>
        </div>
      </template>
      <h3>收货信息</h3>
      <p>{{ order.receiver_name }} {{ order.receiver_phone }}</p>
      <p class="muted">{{ order.receiver_address }}</p>
      <div class="actions">
        <van-button v-if="order.available_actions?.includes('cancel')" type="danger" plain @click="act('/cancel', { reason: 'user cancelled' })">取消订单</van-button>
        <van-button v-if="order.available_actions?.includes('receive')" type="primary" @click="act('/receive')">确认收货</van-button>
        <NuxtLink v-if="order.available_actions?.includes('apply_after_sale')" :to="`/after-sales/apply?order=${order.order_no}`"><van-button type="warning" plain>申请售后</van-button></NuxtLink>
      </div>
      <div v-if="ai.available" class="ai-entry">
        <van-button size="small" type="primary" plain aria-label="问 AI 关于当前订单" @click="askAI">问 AI</van-button>
      </div>
      <p v-if="message" class="muted">{{ message }}</p>
    </div>
  </div>
</template>

<style scoped>
.panel { background:#fff; border:1px solid #e5e7eb; border-radius:14px; padding:16px; }
.order-head { display:flex; justify-content:space-between; align-items:center; gap:8px; margin-bottom:4px; }
.mono { font-family: ui-monospace, monospace; font-size:12px; }
.ai-entry { margin-top: 12px; }
h3 { font-size:16px; margin:18px 0 8px; }
.line { display:flex; justify-content:space-between; padding:8px 0; border-bottom:1px solid #f1f5f9; }
.totals { display:grid; gap:6px; margin:16px 0; }
.totals div { display:flex; justify-content:space-between; }
.totals .grand { border-top:1px solid #e5e7eb; padding-top:8px; font-size:18px; font-weight:700; }
.actions { display:flex; gap:10px; flex-wrap:wrap; margin-top:16px; }
.group { border:1px solid var(--mall-border); border-radius:10px; padding:12px; margin:8px 0; display:grid; gap:6px; }
.group-head { display:flex; gap:10px; align-items:center; }
.group-actions { display:flex; gap:8px; flex-wrap:wrap; }
.review { padding:8px 10px; border-radius:8px; background:#fff7ed; color:#9a3412; font-size:13px; }
.state { padding:40px; text-align:center; color:var(--mall-muted); }
.notice { margin-top:10px; padding:10px 12px; border-radius:10px; background:#fff7ed; color:#9a3412; font-size:13px; }
</style>

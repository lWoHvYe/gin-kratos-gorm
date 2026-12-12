<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi, type Shipment } from '@mall/api'

const page = ref(1)
const status = ref('')
const orderNo = ref('')
const query = useQuery({
  queryKey: computed(() => ['shipments', page.value, status.value, orderNo.value]),
  queryFn: () => adminApi.shipments.list({
    page: page.value, page_size: 20,
    status: status.value || undefined, order_no: orderNo.value.trim() || undefined,
  }),
})

async function resolveDispute(row: Shipment, resolution: 'RESOLVED_UPHELD' | 'RESOLVED_REJECTED'): Promise<void> {
  if (!row.dispute_id) return
  try {
    const { value } = await ElMessageBox.prompt('请输入处置理由（写入审计留痕）', '争议处置', {
      inputValidator: (input: string) => (input.trim() ? true : '请填写理由'),
    })
    await adminApi.shipments.resolveDispute(row.dispute_id, resolution, value.trim())
    ElMessage.success('争议已处置')
    await query.refetch()
  } catch (err) {
    if (err !== 'cancel' && err !== 'close') {
      ElMessage.error(err instanceof Error ? err.message : '处置失败')
    }
  }
}
</script>

<template>
  <div class="page">
    <div class="page-header"><div><h1 class="page-title">发货</h1><div class="page-subtitle">订单发货与物流状态</div></div></div>
    <div class="panel">
      <div class="toolbar">
        <el-input v-model="orderNo" placeholder="订单号" clearable style="width:240px" @change="page = 1" />
        <el-select v-model="status" placeholder="全部状态" clearable style="width:150px" @change="page = 1"><el-option label="CREATED" value="CREATED" /><el-option label="SHIPPED" value="SHIPPED" /><el-option label="RECEIVED" value="RECEIVED" /></el-select>
      </div>
      <el-table :data="query.data.value?.shipments ?? []" :loading="query.isLoading.value" empty-text="暂无发货记录">
        <el-table-column prop="shipment_no" label="发货单号" min-width="220" class="mono" />
        <el-table-column prop="order_no" label="订单号" min-width="220"><template #default="{ row }"><router-link :to="`/orders/${row.order_no}`" class="mono">{{ row.order_no }}</router-link></template></el-table-column>
        <el-table-column prop="status" label="状态" width="120" />
        <el-table-column prop="carrier" label="承运商" width="110" />
        <el-table-column prop="tracking_no" label="物流单号" min-width="150" />
        <el-table-column label="争议" min-width="200">
          <template #default="{ row }">
            <template v-if="row.dispute_status">
              <el-tag :type="row.dispute_status === 'OPEN' ? 'warning' : 'info'">{{ row.dispute_status }}</el-tag>
              <div v-if="row.dispute_reason" class="muted">{{ row.dispute_reason }}</div>
            </template>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column label="争议截止" width="180">
          <template #default="{ row }">
            {{ row.dispute_deadline_at_unix ? new Date(row.dispute_deadline_at_unix * 1000).toLocaleString() : '—' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="170">
          <template #default="{ row }">
            <template v-if="row.dispute_status === 'OPEN'">
              <el-button size="small" type="success" @click="resolveDispute(row, 'RESOLVED_UPHELD')">成立</el-button>
              <el-button size="small" @click="resolveDispute(row, 'RESOLVED_REJECTED')">驳回</el-button>
            </template>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180"><template #default="{ row }">{{ new Date(row.created_at_unix * 1000).toLocaleString() }}</template></el-table-column>
      </el-table>
      <el-pagination v-if="(query.data.value?.total ?? 0) > 20" class="pager" layout="prev, pager, next, total" :total="query.data.value?.total ?? 0" :page-size="20" :current-page="page" @current-change="(p:number) => page = p" />
    </div>
  </div>
</template>

<style scoped>.pager { margin-top:16px; justify-content:flex-end; }</style>

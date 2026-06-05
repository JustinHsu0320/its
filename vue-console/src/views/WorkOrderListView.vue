<script setup lang="ts">
/**
 * 工單管理 — 篩選查詢 + 工單表格 + 派工 / 詳情 + 匯出
 * 對應 GET /its-biz-job-view（Supabase 式：?state= ?priority= ?makercode= ?q=…）。
 * 完整 40+ 欄位（門市/類型/現象分類/超時/回執確認…）依舊系統 1:1 保留於後端。
 */
import { onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import { useJobStore } from '@/stores'
import { JOB_STATE, JOB_PRIORITY } from '@/constants/dict'
import { exportToXlsx } from '@/utils/exportXlsx'
import WorkOrderTable from '@/components/work-order/WorkOrderTable.vue'
import Pagination from '@/components/ui/Pagination.vue'

const route = useRoute()
const jobStore = useJobStore()

onMounted(async () => {
  jobStore.resetFilters()
  if (route.query.state) jobStore.filters.state = String(route.query.state)
  await Promise.all([jobStore.fetchList(), jobStore.fetchVendors(), jobStore.fetchCounts()])
})

const kw = computed({ get: () => jobStore.keyword, set: (v: string) => { jobStore.keyword = v } })

function exportXls() {
  exportToXlsx('OSS_工單清單', jobStore.jobs as unknown as Record<string, unknown>[])
  toast.success(`已匯出 ${jobStore.jobs.length} 筆`, { description: 'GET /its-biz-job-view?...&format=xlsx' })
}
function onAction(p: { act: string; id: string }) { jobStore.openModal(p.act as 'dispatch' | 'approve' | 'settle', p.id) }
</script>

<template>
  <div class="page-container">
    <div>
      <h1 class="text-xl font-extrabold text-dark">工單管理</h1>
      <p class="text-sm text-bodytext mt-0.5">查詢、派案與追蹤工單進度</p>
    </div>

    <!-- 篩選 -->
    <div class="card p-4">
      <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3">
        <div>
          <label class="form-label">工單編號 / 關鍵字</label>
          <input v-model="kw" class="form-input" placeholder="工單號 / 門市 / 資產 / 問題" @keyup.enter="jobStore.setKeyword(kw)" />
        </div>
        <div>
          <label class="form-label">工單狀態</label>
          <select :value="jobStore.filters.state" class="form-select" @change="jobStore.setFilter('state', ($event.target as HTMLSelectElement).value)">
            <option value="">全部狀態</option>
            <option v-for="(t, k) in JOB_STATE" :key="k" :value="k">{{ t }}</option>
          </select>
        </div>
        <div>
          <label class="form-label">優先級</label>
          <select :value="jobStore.filters.priority" class="form-select" @change="jobStore.setFilter('priority', ($event.target as HTMLSelectElement).value)">
            <option value="">全部優先級</option>
            <option v-for="(t, k) in JOB_PRIORITY" :key="k" :value="k">{{ t }}</option>
          </select>
        </div>
        <div>
          <label class="form-label">維護廠商</label>
          <select :value="jobStore.filters.makercode" class="form-select" @change="jobStore.setFilter('makercode', ($event.target as HTMLSelectElement).value)">
            <option value="">全部廠商</option>
            <option v-for="v in jobStore.vendors" :key="v.makercode" :value="v.makercode">{{ v.name }}</option>
          </select>
        </div>
      </div>
      <div class="flex items-center gap-2.5 mt-3.5">
        <span class="text-xs text-bodytext/70">共 {{ jobStore.total }} 筆 · 完整篩選/欄位依舊系統 1:1 保留</span>
        <span class="flex-1"></span>
        <button class="btn btn-ghost btn-sm" @click="jobStore.resetFilters()">重置</button>
        <button class="btn btn-primary btn-sm" @click="jobStore.setKeyword(kw)"><iconify-icon icon="solar:magnifer-linear"></iconify-icon>查詢</button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="card overflow-hidden">
      <div class="flex items-center gap-2.5 px-5 py-3.5 border-b border-border/70">
        <span class="card-accent"></span><span class="font-bold">工單清單</span>
        <span class="flex-1"></span>
        <button class="btn btn-ghost btn-sm" @click="exportXls"><iconify-icon icon="solar:file-download-linear"></iconify-icon>匯出</button>
      </div>
      <div v-if="jobStore.loading" class="p-12 text-center"><div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto"></div></div>
      <WorkOrderTable v-else :jobs="jobStore.jobs" @open="jobStore.openJob" @action="onAction" />
      <Pagination :current-page="jobStore.page" :page-size="jobStore.pageSize" :total="jobStore.total" @change="jobStore.setPage" />
    </div>
  </div>
</template>

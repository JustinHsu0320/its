<script setup lang="ts">
/** 我的工單 — 狀態分頁 + 搜尋 + 篩選 + 工單卡 */
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTechStore } from '@/stores'
import { JOB_TYPE, JOB_PRIORITY } from '@/constants/dict'
import AppBar from '@/components/AppBar.vue'
import StatusTag from '@/components/StatusTag.vue'
import BottomSheet from '@/components/BottomSheet.vue'

const router = useRouter()
const tech = useTechStore()

const LIST_TABS = [
  { k: '', lab: '全部' }, { k: '3', lab: '待接受' }, { k: '4', lab: '已接受' },
  { k: '5', lab: '處理中' }, { k: '6', lab: '已完工' }, { k: '8.5', lab: '費用確認' }, { k: '8', lab: '已駁回' },
]
const kw = computed({ get: () => tech.keyword, set: (v: string) => (tech.keyword = v) })
const orders = computed(() => tech.list)

const overdue = (o: typeof orders.value[number]) => {
  const s = o.subjob
  return s && (s.overreceiving === '01' || s.overstartwork === '01' || s.overendwork === '01')
}

// 篩選 sheet
const filterOpen = ref(false)
const fPriority = ref('')
const fOver = ref(false)
const activeFilters = computed(() => (fPriority.value ? 1 : 0) + (fOver.value ? 1 : 0))
const shown = computed(() => orders.value.filter((o) => {
  if (fPriority.value && o.priority !== fPriority.value) return false
  if (fOver.value && !overdue(o)) return false
  return true
}))
function resetFilter() { fPriority.value = ''; fOver.value = false }

function open(id: string) { router.push({ name: 'JobDetail', params: { id } }) }
</script>

<template>
  <AppBar title="我的工單">
    <template #right>
      <button class="iconbtn" aria-label="篩選" style="position:relative" @click="filterOpen = true">
        <iconify-icon icon="solar:filter-linear"></iconify-icon>
        <span v-if="activeFilters" style="position:absolute;top:4px;right:4px;background:#fff;color:var(--brand-600);font-size:10px;font-weight:800;border-radius:999px;min-width:14px;height:14px;display:grid;place-items:center;">{{ activeFilters }}</span>
      </button>
    </template>
    <template #below>
      <div class="searchbar" style="margin-top:12px">
        <iconify-icon icon="solar:magnifer-linear"></iconify-icon>
        <input v-model="kw" placeholder="搜尋問題描述 / 工單號 / 門市" />
      </div>
      <div class="tabs">
        <div v-for="t in LIST_TABS" :key="t.k" class="chip" :class="{ active: tech.listState === t.k }" @click="tech.listState = t.k">
          {{ t.lab }}<span class="cnt">{{ tech.chipCount(t.k) }}</span>
        </div>
      </div>
    </template>
  </AppBar>

  <div class="screen has-tabbar">
    <div class="pad section-gap">
      <div v-if="tech.loading" class="empty"><iconify-icon class="ei" icon="svg-spinners:ring-resize"></iconify-icon><div class="et">載入中…</div></div>
      <template v-else-if="shown.length">
        <div v-for="o in shown" :key="o.id" class="wo-card" @click="open(o.id)">
          <div class="wo-top">
            <StatusTag kind="priority" :value="o.priority" />
            <div class="ttl">{{ JOB_TYPE[o.jobtype] }} · {{ o.assetsname }}</div>
            <StatusTag :value="o.state" />
          </div>
          <div>
            <div class="wo-row"><span class="k">門市</span><span class="v">{{ o.storename }}</span></div>
            <div class="wo-row"><span class="k">問題</span><span class="v clamp2">{{ o.depict }}</span></div>
            <div class="wo-row"><span class="k">建立</span><span class="v">{{ o.createTime }}</span></div>
          </div>
          <div class="wo-foot">
            <span class="wo-code">{{ o.jobcode }}</span>
            <span v-if="overdue(o)" class="tag tag-over dot">超時</span>
            <span class="small" style="color:var(--brand-600);font-weight:600">查看 <iconify-icon icon="solar:alt-arrow-right-linear"></iconify-icon></span>
          </div>
        </div>
      </template>
      <div v-else class="empty"><iconify-icon class="ei" icon="solar:inbox-linear"></iconify-icon><div class="et">此狀態目前沒有工單</div></div>
    </div>
  </div>

  <!-- 篩選 -->
  <BottomSheet v-model:open="filterOpen" title="篩選工單">
    <div class="fg-l" style="margin:4px 0 8px">優先級</div>
    <div class="row" style="flex-wrap:wrap;gap:8px">
      <div class="chip" :class="{ active: fPriority === '' }" @click="fPriority = ''">不限</div>
      <div v-for="(t, k) in JOB_PRIORITY" :key="k" class="chip" :class="{ active: fPriority === k }" @click="fPriority = k">{{ t }}</div>
    </div>
    <div class="opt" style="margin-top:14px" @click="fOver = !fOver">
      只看超時工單<iconify-icon v-if="fOver" class="ck" icon="solar:check-circle-bold" style="font-size:22px"></iconify-icon>
    </div>
    <template #footer>
      <div class="row" style="gap:10px">
        <button class="btn btn-ghost flex1" @click="resetFilter">重置</button>
        <button class="btn btn-primary flex1" @click="filterOpen = false">套用（{{ shown.length }}）</button>
      </div>
    </template>
  </BottomSheet>
</template>

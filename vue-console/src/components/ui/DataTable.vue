<!--
  DataTable.vue — 基於 TanStack Table 的通用表格元件

  符合規範：
  - §3.2  TypeScript 規範：使用泛型 <T> 取代 any，保留型別安全
  - §17.1 無障礙規範：ARIA sort / role / tabindex 支援鍵盤操作
  - §4.1  元件設計：純展示元件，不做 API 呼叫（分頁由父元件控制）
  - §2.2  SFC 順序：<script> → <template>

  說明：
  這個元件接收「已載入的資料」和「欄位定義」，負責：
  1. 用 TanStack Table 建立表格（自動處理排序、用戶端篩選）
  2. 顯示空狀態提示
  分頁、API 篩選不是這個元件的責任，由各頁面（如 CustomerList.vue）自行處理。

  使用方式：
    <DataTable :data="store.list" :columns="columns" aria-label="客戶清單" />
-->
<script setup lang="ts" generic="T">
/**
 * §2.1 匯入順序：外部套件 → Vue 核心
 *
 * 說明：
 * generic="T" 是 Vue 3.3+ 的泛型元件語法，
 * 讓 DataTable 可以同時用於 Customer[]、QcQuestion[] 等不同型別，
 * 而不需要使用 any。
 */
import {
  FlexRender,
  getCoreRowModel,
  getSortedRowModel,
  getFilteredRowModel,
  useVueTable,
  type ColumnDef,
  type SortingState,
  type Header
} from '@tanstack/vue-table'
import { ref, computed } from 'vue'
import { exportToXlsx, type ExportColumn } from '@/utils/exportXlsx'
import { toast } from 'vue-sonner'

// ─── §4.2 Props（使用泛型 T 取代 any）──────────────────────────
// ⚠️ 注意：Vue 3 對 Boolean props 有特殊 casting —— 若不用 withDefaults 宣告預設值，
// 未傳入的 Boolean prop 會自動變 false（而非 undefined），導致 `!== false` 永遠為 false。
// 因此這裡改用 withDefaults 明示「showGlobalFilter / showExport 預設為 true」。
const props = withDefaults(defineProps<{
  /** 表格資料來源（由父元件透過 store.list 傳入） */
  data: T[]
  /**
   * §3.2：欄位定義陣列。
   * ColumnDef<T> 確保 cell renderer 的 row.original 有正確型別。
   */
  columns: ColumnDef<T, unknown>[]
  /** 表格的無障礙描述文字（螢幕閱讀器會朗讀） */
  ariaLabel?: string
  /** 是否顯示用戶端搜尋框（預設 true） */
  showGlobalFilter?: boolean
  /** 搜尋框 placeholder */
  globalFilterPlaceholder?: string
  /** 是否顯示匯出 Excel 按鈕（預設 true） */
  showExport?: boolean
  /** 匯出檔名（會自動加時間戳 + .xlsx） */
  exportFilename?: string
  /**
   * 匯出時使用的欄位定義（key + label）。
   * - 若提供，匯出會按這個順序、使用 label 作表頭
   * - 若沒提供，自動用資料第一筆的 keys
   */
  exportColumns?: ExportColumn[]
  /**
   * 伺服端匯出：呼叫時應回傳「依當前 API 篩選條件的全部資料」。
   * 給了才會以整個查詢結果匯出（跨頁）；沒給則只匯出當前已載入（props.data）。
   */
  exportFn?: () => Promise<any[]>
}>(), {
  showGlobalFilter: true,
  showExport: true,
})

// ─── 匯出狀態 ─────────────────────────────────────────────────
const exporting = ref(false)

// 工具列顯示 — showGlobalFilter / showExport 預設為 true（undefined 也視為 true）
const showToolbar = computed(() => props.showGlobalFilter !== false || props.showExport !== false)

async function handleExport() {
  if (exporting.value) return
  exporting.value = true
  try {
    let rows: any[]
    if (typeof props.exportFn === 'function') {
      rows = await props.exportFn()
    } else {
      // fallback：只匯出當前已載入的資料（等同目前頁）
      rows = (props.data as any[]) || []
    }
    if (!rows.length) {
      toast.info('沒有可匯出的資料')
      return
    }
    const name = props.exportFilename || (props.ariaLabel ? props.ariaLabel : 'table')
    exportToXlsx(name, rows, props.exportColumns)
    toast.success(`已匯出 ${rows.length} 筆`)
  } catch (e: any) {
    toast.error(e?.message || '匯出失敗')
  } finally {
    exporting.value = false
  }
}

// ─── §2.1 響應式狀態 ────────────────────────────────────────────
/** 目前的排序狀態（哪些欄位、升冪或降冪） */
const sorting = ref<SortingState>([])

/**
 * 用戶端全文搜尋關鍵字。
 *
 * 說明：
 * 這是「在當前頁面已載入的資料中」搜尋，不會打 API。
 * 如果需要 API 搜尋（搜尋整個資料庫），應該由父元件的 store 處理。
 */
const globalFilter = ref('')

// ─── Table Instance ─────────────────────────────────────────────
/**
 * TanStack Table 核心實例。
 *
 * 說明：
 * useVueTable 會根據 data / columns / sorting / globalFilter
 * 自動計算「最終要顯示哪些 rows」，我們只要綁定到 template 即可。
 */
const table = useVueTable({
  get data() { return props.data },
  get columns() { return props.columns },
  state: {
    get sorting() { return sorting.value },
    get globalFilter() { return globalFilter.value }
  },
  onSortingChange: updater => {
    sorting.value = typeof updater === 'function' ? updater(sorting.value) : updater
  },
  onGlobalFilterChange: updater => {
    globalFilter.value = typeof updater === 'function' ? updater(globalFilter.value) : updater
  },
  getCoreRowModel: getCoreRowModel(),
  getSortedRowModel: getSortedRowModel(),
  getFilteredRowModel: getFilteredRowModel(),
  globalFilterFn: 'includesString'
})

// ─── §17.1 無障礙輔助函式 ───────────────────────────────────────

/**
 * 取得 ARIA sort 屬性值，讓螢幕閱讀器朗讀排序方向。
 *
 * 說明：
 * aria-sort 告訴螢幕閱讀器「這個欄位目前的排序方向」，
 * 視障使用者才知道自己點了哪個欄位排序。
 */
function getAriaSortValue(header: Header<T, unknown>): 'ascending' | 'descending' | 'none' | undefined {
  if (!header.column.getCanSort()) return undefined
  const sorted = header.column.getIsSorted()
  if (sorted === 'asc') return 'ascending'
  if (sorted === 'desc') return 'descending'
  return 'none'
}

/**
 * §17.1：讓鍵盤使用者可以用 Enter/Space 觸發排序。
 */
function handleHeaderKeydown(event: KeyboardEvent, header: Header<T, unknown>) {
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    header.column.getToggleSortingHandler()?.(event)
  }
}
</script>

<template>
  <div class="flex flex-col">
    <!-- §17.1：工具列 — 搜尋（客端） + 匯出 Excel（伺服端，若父元件提供 exportFn） -->
    <div
      v-if="showGlobalFilter !== false || showExport !== false"
      class="px-4 py-2.5 border-b border-border/60 flex items-center gap-2 bg-muted/20 flex-wrap"
    >
      <div v-if="showGlobalFilter !== false" class="relative">
        <input
          v-model="globalFilter"
          type="text"
          :placeholder="globalFilterPlaceholder ?? '在當前頁結果中搜尋…'"
          aria-label="在當前頁結果中搜尋"
          class="w-52 lg:w-64 rounded-lg border border-border bg-white pl-8 pr-3 py-1.5 text-xs outline-none
                 focus:border-primary focus:ring-1 focus:ring-primary/20 transition-all
                 dark:bg-dark dark:text-white dark:border-darkborder placeholder:text-bodytext/50"
        />
        <iconify-icon
          icon="solar:magnifer-linear"
          aria-hidden="true"
          class="absolute left-2.5 top-1/2 -translate-y-1/2 text-bodytext/50 text-sm pointer-events-none"
        ></iconify-icon>
        <button
          v-if="globalFilter"
          @click="globalFilter = ''"
          aria-label="清除搜尋"
          class="absolute right-2 top-1/2 -translate-y-1/2 text-bodytext/50 hover:text-bodytext transition-colors"
          type="button"
        >
          <iconify-icon icon="solar:close-circle-linear" class="text-sm"></iconify-icon>
        </button>
      </div>
      <span v-if="globalFilter" class="text-[11px] text-bodytext" role="status">
        符合 <span class="font-semibold text-dark dark:text-white">{{ table.getFilteredRowModel().rows.length }}</span> 筆
      </span>

      <!-- 匯出 Excel（右側） -->
      <div class="ml-auto flex items-center gap-2">
        <span class="hidden sm:inline text-[11px] text-bodytext/60">
          <iconify-icon icon="solar:info-circle-linear" class="align-middle"></iconify-icon>
          左側搜尋 = 當前頁過濾；API 篩選條件請使用上方搜尋區
        </span>
        <button
          v-if="showExport !== false"
          @click="handleExport"
          :disabled="exporting"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg border border-success/30 bg-lightsuccess/60 hover:bg-success/10
                 px-3 py-1.5 text-xs font-medium text-success transition-colors disabled:opacity-50"
          :title="exportFn ? '依 API 篩選條件匯出全部資料' : '僅匯出當前頁面資料'"
        >
          <iconify-icon v-if="exporting" icon="solar:spinner-linear" class="text-base animate-spin"></iconify-icon>
          <iconify-icon v-else icon="solar:file-download-linear" class="text-base"></iconify-icon>
          {{ exporting ? '匯出中…' : '匯出 Excel' }}
        </button>
      </div>
    </div>

    <!-- Table -->
    <div class="overflow-x-auto">
      <table class="w-full text-left min-w-[640px]" :aria-label="ariaLabel">
        <thead>
          <tr
            v-for="headerGroup in table.getHeaderGroups()"
            :key="headerGroup.id"
            class="bg-muted/50 dark:bg-dark/30"
          >
            <th
              v-for="header in headerGroup.headers"
              :key="header.id"
              class="px-4 py-3 text-[11px] font-semibold text-bodytext uppercase tracking-wider select-none"
              :class="{ 'cursor-pointer hover:text-dark dark:hover:text-white transition-colors': header.column.getCanSort() }"
              :aria-sort="getAriaSortValue(header)"
              :tabindex="header.column.getCanSort() ? 0 : undefined"
              @click="header.column.getToggleSortingHandler()?.($event)"
              @keydown="header.column.getCanSort() ? handleHeaderKeydown($event, header) : undefined"
            >
              <div class="flex items-center gap-1">
                <FlexRender
                  v-if="!header.isPlaceholder"
                  :render="header.column.columnDef.header"
                  :props="header.getContext()"
                />
                <!-- §17.1：排序圖示對螢幕閱讀器隱藏（已有 aria-sort 表達） -->
                <span
                  v-if="header.column.getCanSort()"
                  class="ml-0.5 opacity-40"
                  :class="{ 'opacity-100 text-primary': header.column.getIsSorted() }"
                  aria-hidden="true"
                >
                  <iconify-icon
                    v-if="header.column.getIsSorted() === 'asc'"
                    icon="solar:sort-from-bottom-to-top-linear"
                    class="text-xs"
                  />
                  <iconify-icon
                    v-else-if="header.column.getIsSorted() === 'desc'"
                    icon="solar:sort-from-top-to-bottom-linear"
                    class="text-xs"
                  />
                  <iconify-icon
                    v-else
                    icon="solar:sort-vertical-linear"
                    class="text-xs"
                  />
                </span>
              </div>
            </th>
          </tr>
        </thead>

        <tbody class="divide-y divide-border/40 dark:divide-darkborder/40">
          <template v-if="table.getFilteredRowModel().rows.length">
            <tr
              v-for="row in table.getFilteredRowModel().rows"
              :key="row.id"
              class="hover:bg-primary/[0.025] transition-colors group"
            >
              <td
                v-for="cell in row.getVisibleCells()"
                :key="cell.id"
                class="px-4 py-3"
              >
                <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
              </td>
            </tr>
          </template>

          <!-- §17.1：空狀態加上 role="status" 讓螢幕閱讀器知道目前沒有資料 -->
          <template v-else>
            <tr>
              <td
                :colspan="columns.length"
                class="px-4 py-12 text-center"
                role="status"
              >
                <div class="flex flex-col items-center gap-2 text-bodytext/50">
                  <iconify-icon icon="solar:magnifer-linear" class="text-2xl" aria-hidden="true"></iconify-icon>
                  <span class="text-sm">{{ globalFilter ? '沒有符合的結果' : '沒有資料' }}</span>
                </div>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
  </div>
</template>

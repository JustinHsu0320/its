<script setup lang="ts">
/**
 * 廠商 / 費用主檔 — 廠商 SLA·聯絡人 + 費用主檔
 * GET /ssp-mst-assets-maker（廠商）、GET /its-mst-charge（費用）。
 */
import { onMounted, ref } from 'vue'
import { useJobStore } from '@/stores'
import { money } from '@/constants/dict'

const jobStore = useJobStore()
const loading = ref(true)

onMounted(async () => { try { await jobStore.fetchMasters() } finally { loading.value = false } })
</script>

<template>
  <div class="page-container">
    <div>
      <h1 class="text-xl font-extrabold text-dark">廠商 / 費用主檔</h1>
      <p class="text-sm text-bodytext mt-0.5">廠商 SLA、聯絡人與費用主檔 · ssp_mst_assets_maker · its_mst_charge</p>
    </div>

    <div v-if="loading" class="card p-12 text-center"><div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto"></div></div>

    <div v-else class="grid grid-cols-1 xl:grid-cols-2 gap-4">
      <!-- 廠商 -->
      <section class="card overflow-hidden">
        <div class="card-title"><span class="card-accent"></span><span class="font-bold">維護廠商</span></div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-[13px]">
            <thead><tr class="bg-muted text-bodytext text-[12px]"><th class="px-5 py-3 font-semibold">廠商</th><th class="px-5 py-3 font-semibold">分類</th><th class="px-5 py-3 font-semibold">時效</th><th class="px-5 py-3 font-semibold">聯絡人</th></tr></thead>
            <tbody class="divide-y divide-border/60">
              <tr v-for="v in jobStore.vendors" :key="v.makercode" class="hover:bg-lightprimary/40">
                <td class="px-5 py-3"><div class="font-semibold text-dark">{{ v.name }}</div><div class="text-[11px] text-bodytext/60">{{ v.makercode }}</div></td>
                <td class="px-5 py-3 text-bodytext">{{ v.classcode_dictText }}</td>
                <td class="px-5 py-3"><span v-if="v.work24h" class="badge st-3">24 小時</span><span v-else class="text-bodytext">{{ v.workstart }}~{{ v.workend }}</span></td>
                <td class="px-5 py-3">{{ v.contacts }} · <span class="text-bodytext/70">{{ v.tel }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- 費用 -->
      <section class="card overflow-hidden">
        <div class="card-title"><span class="card-accent"></span><span class="font-bold">費用主檔</span></div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-[13px]">
            <thead><tr class="bg-muted text-bodytext text-[12px]"><th class="px-5 py-3 font-semibold">費用名稱</th><th class="px-5 py-3 font-semibold">類別</th><th class="px-5 py-3 font-semibold text-right">單價(未稅)</th></tr></thead>
            <tbody class="divide-y divide-border/60">
              <tr v-for="c in jobStore.charges" :key="c.chargecode" class="hover:bg-lightprimary/40">
                <td class="px-5 py-3 font-semibold text-dark">{{ c.chargename }}</td>
                <td class="px-5 py-3"><span class="badge badge-neutral">{{ c.chargetype_dictText }}</span></td>
                <td class="px-5 py-3 text-right tabular-nums font-semibold">{{ money(c.pricenet) }} <span class="text-bodytext/60 text-[11px]">/{{ c.unit }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </div>
</template>

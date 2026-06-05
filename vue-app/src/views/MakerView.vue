<script setup lang="ts">
/** 廠商資訊 — 時效 / SLA / 聯絡人 */
import { computed, onMounted } from 'vue'
import { useTechStore } from '@/stores'
import AppBar from '@/components/AppBar.vue'

const tech = useTechStore()
const m = computed(() => tech.maker)
onMounted(() => { tech.fetchMaker() })

const dotColor: Record<string, string> = { gray: 'var(--gray-500)', warn: 'var(--warn-500)', danger: 'var(--danger-500)' }
function call(tel?: string) { if (tel) window.location.href = `tel:${tel}` }
</script>

<template>
  <AppBar title="廠商資訊" back />
  <div class="screen">
    <div v-if="m" class="pad section-gap">
      <div class="card pad">
        <div class="row" style="gap:14px">
          <div class="li-ic" style="width:52px;height:52px;border-radius:16px;background:var(--brand-50);color:var(--brand-500);font-size:26px"><iconify-icon icon="solar:wrench-bold"></iconify-icon></div>
          <div><div style="font-size:18px;font-weight:800">{{ m.name }}</div><div class="muted small">{{ m.makercode }} · {{ m.classcode_dictText }}</div></div>
        </div>
        <div class="row" style="margin-top:14px;flex-wrap:wrap;gap:6px"><span v-for="t in m.jobtype_dictText.split(',')" :key="t" class="tag tag-ok">{{ t }}</span></div>
      </div>

      <div class="card">
        <div class="card-head"><span class="accent"></span><span class="ct">服務時效</span></div>
        <div class="fields">
          <div class="field"><span class="lbl">服務時間</span><span class="val">{{ m.work24h === '01' ? '24 小時' : `${m.workstarttime} ~ ${m.workendtime}` }}</span></div>
          <div class="field"><span class="lbl">回應時效</span><span class="val">{{ m.respondHours }} 小時內</span></div>
          <div class="field"><span class="lbl">處理方式</span><span class="val">{{ m.handletype_dictText }}</span></div>
        </div>
      </div>

      <div class="card">
        <div class="card-head"><span class="accent" style="background:var(--warn-500)"></span><span class="ct">SLA 時效標準</span></div>
        <div class="fields">
          <div v-for="row in m.sla" :key="row.lv" class="field">
            <span class="lbl"><span class="tag dot" :style="{ color: dotColor[row.dot] }">{{ row.lv }}</span></span>
            <span class="val">開工 {{ row.start }} 小時內 · 完工 {{ row.end }} 小時內</span>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="card-head"><span class="accent" style="background:var(--ok-500)"></span><span class="ct">聯絡人</span></div>
        <div class="contact" v-for="(c, i) in m.contacts" :key="i" @click="call(c.tel || c.emergtel)">
          <div class="av">{{ (c.contacts || c.emergcontacts || '?').charAt(0) }}</div>
          <div class="grow"><div class="cname">{{ c.contacts || c.emergcontacts }}</div><div class="cphone">{{ c.tel || c.emergtel }}</div><div class="crole">{{ c.role }}</div></div>
          <iconify-icon :icon="c.urgent ? 'solar:phone-rounded-bold' : 'solar:phone-linear'" :style="c.urgent ? 'color:var(--danger-500)' : 'color:var(--brand-500)'" style="font-size:22px"></iconify-icon>
        </div>
      </div>
    </div>
    <div v-else class="empty"><iconify-icon class="ei" icon="svg-spinners:ring-resize"></iconify-icon><div class="et">載入中…</div></div>
  </div>
</template>

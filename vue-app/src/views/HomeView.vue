<script setup lang="ts">
/** 首頁 — 我的待辦統計 + 快速作業 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore, useTechStore } from '@/stores'
import AppBar from '@/components/AppBar.vue'

const router = useRouter()
const auth = useAuthStore()
const tech = useTechStore()
const c = computed(() => tech.counts)

function goList(state: string) { tech.listState = state; tech.keyword = ''; router.push({ name: 'JobList' }) }

const stats = computed(() => [
  { state: '3', label: '待接受', n: c.value['3'] },
  { state: '4', label: '已接受', n: c.value['4'] },
  { state: '5', label: '處理中', n: c.value['5'] },
  { state: '8.5', label: '費用確認', n: c.value['8.5'] },
])
const stats2 = computed(() => [
  { state: '8', label: '已駁回', n: c.value['8'], hot: true },
  { state: 'over', label: '超時', n: c.value.over, hot: true },
  { state: '6', label: '已完工', n: c.value['6'] },
])
const quick = [
  { icon: 'solar:check-circle-linear', label: '立即接單', color: '#0081ff', state: '3' },
  { icon: 'solar:wrench-linear', label: '處理中', color: '#f08a24', state: '5' },
  { icon: 'solar:clipboard-check-linear', label: '完工回報', color: '#16a36a', state: '5' },
  { icon: 'solar:undo-left-linear', label: '請求轉派', color: '#e5484d', state: '3' },
  { icon: 'solar:dollar-minimalistic-linear', label: '費用確認', color: '#8b5cf6', state: '8.5' },
  { icon: 'solar:star-linear', label: '滿意度', color: '#f5b338', state: '6' },
  { icon: 'solar:shop-linear', label: '已完工', color: '#0ea5a5', state: '6' },
  { icon: 'solar:list-linear', label: '全部工單', color: '#4f7bff', state: '' },
]
</script>

<template>
  <AppBar>
    <template #title>
      <div class="grow"></div>
    </template>
    <template #right><button class="iconbtn" aria-label="通知"><iconify-icon icon="solar:bell-linear"></iconify-icon></button></template>
    <template #below>
      <div class="hero">
        <div class="hi">嗨，{{ auth.displayName }} 👋</div>
        <div class="greet">{{ auth.org }} · 維護廠商 · 工程師</div>
      </div>
    </template>
  </AppBar>

  <div class="screen has-tabbar">
    <div class="pad section-gap">
      <div class="card pad">
        <div class="sec-title"><span class="bar"></span><span class="t">我的待辦</span>
          <span class="more" @click="goList('')">查看全部 <iconify-icon icon="solar:alt-arrow-right-linear"></iconify-icon></span>
        </div>
        <div class="stat-grid">
          <div v-for="s in stats" :key="s.label" class="stat" @click="goList(s.state)">
            <span v-if="s.n > 0" class="pin"></span>
            <div class="num" style="color:var(--brand-500)">{{ s.n }}</div><div class="lab">{{ s.label }}</div>
          </div>
        </div>
        <div class="stat-grid" style="margin-top:10px">
          <div v-for="s in stats2" :key="s.label" class="stat" :class="{ hot: s.hot }" @click="goList(s.state)">
            <span v-if="s.hot && s.n > 0" class="pin"></span>
            <div class="num" :style="!s.hot ? 'color:var(--ok-500)' : ''">{{ s.n }}</div><div class="lab">{{ s.label }}</div>
          </div>
          <div class="stat" @click="goList('')">
            <div class="num" style="color:var(--brand-500)"><iconify-icon icon="solar:list-linear"></iconify-icon></div><div class="lab">全部工單</div>
          </div>
        </div>
      </div>

      <div class="card pad">
        <div class="sec-title"><span class="bar"></span><span class="t">快速作業</span></div>
        <div class="quick-grid">
          <div v-for="q in quick" :key="q.label" class="quick" @click="goList(q.state)">
            <div class="qi" :style="{ background: q.color + '1a', color: q.color }"><iconify-icon :icon="q.icon"></iconify-icon></div>
            <div class="ql">{{ q.label }}</div>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="li">
          <div class="li-ic" style="background:var(--brand-50);color:var(--brand-500)"><iconify-icon icon="solar:phone-calling-linear"></iconify-icon></div>
          <div class="li-main"><div class="li-t">服務專線</div><div class="li-s">派工 / 系統問題請撥 0800-200-100</div></div>
          <iconify-icon class="li-x" icon="solar:alt-arrow-right-linear"></iconify-icon>
        </div>
      </div>
    </div>
  </div>
</template>

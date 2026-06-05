<script setup lang="ts">
/** 我的 — 個人資料 / 變更密碼 / 通知 / 登出 */
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores'
import AppBar from '@/components/AppBar.vue'

const router = useRouter()
const auth = useAuthStore()

async function logout() { await auth.logout(); toast.success('已登出'); router.replace('/login') }

const menu = [
  { icon: 'solar:lock-password-linear', label: '變更密碼', to: 'ChangePassword' },
  { icon: 'solar:bell-linear', label: '通知設定', toast: '通知設定（示意）' },
  { icon: 'solar:smartphone-linear', label: 'API 對應檢視', toast: '工單列表 GET /its-biz-job · 工作流 POST /its-biz-job/{id}/*' },
  { icon: 'solar:question-circle-linear', label: '幫助與支援', toast: '請撥服務專線 0800-200-100' },
]
function onMenu(m: typeof menu[number]) {
  if (m.to) router.push({ name: m.to })
  else if (m.toast) toast(m.label, { description: m.toast })
}
</script>

<template>
  <AppBar title="我的" />
  <div class="screen has-tabbar">
    <div class="pad section-gap">
      <!-- 個人資料 -->
      <div class="card pad">
        <div class="row" style="gap:14px">
          <div style="width:56px;height:56px;border-radius:50%;background:linear-gradient(135deg,var(--brand-400),var(--brand-600));color:#fff;display:grid;place-items:center;font-size:24px;font-weight:800">{{ auth.displayName.charAt(0) }}</div>
          <div class="grow">
            <div style="font-size:18px;font-weight:800">{{ auth.displayName }}</div>
            <div class="muted small">{{ auth.org }}</div>
            <span class="tag st-4" style="margin-top:6px">維護廠商 · 工程師</span>
          </div>
        </div>
      </div>

      <div class="list">
        <div v-for="m in menu" :key="m.label" class="li" @click="onMenu(m)">
          <div class="li-ic" style="background:var(--brand-50);color:var(--brand-500)"><iconify-icon :icon="m.icon"></iconify-icon></div>
          <div class="li-main"><div class="li-t">{{ m.label }}</div></div>
          <iconify-icon class="li-x" icon="solar:alt-arrow-right-linear"></iconify-icon>
        </div>
      </div>

      <button class="btn btn-danger block" @click="logout"><iconify-icon icon="solar:logout-2-linear"></iconify-icon> 登出</button>
      <p class="muted small center">OSS 技師端 v1.0 · 改接新系統 Go API</p>
    </div>
  </div>
</template>

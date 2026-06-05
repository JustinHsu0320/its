<!--
  Auth.vue — 權限控制 wrapper 元件（§10.2）

  使用方式：

    <!-- 單一權限 -->
    <Auth permission="case:close_edit">
      <button @click="saveClose">儲存結案</button>
    </Auth>

    <!-- 多權限任一符合 -->
    <Auth :permission="['users:write', 'users:delete']">
      <AdminPanel />
    </Auth>

    <!-- 角色檢查 -->
    <Auth role="admin">
      <ForceLogoutButton />
    </Auth>

    <!-- 找不到權限時的替代內容 -->
    <Auth permission="case:close_edit">
      <CloseForm />
      <template #fallback>
        <p class="text-sm text-bodytext">僅主任級以上可編輯結案欄位。</p>
      </template>
    </Auth>

  設計理由：
  - 使用 computed 而非 v-if 指令，使權限變更（例如管理員變更後 /auth/me 重新載入）能即時反應
  - §5.2：不直接讀取 store 內部狀態，透過 hasRole / hasPermission getter
-->
<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/stores'

const props = defineProps<{
  /** `resource:action` 格式；單一字串或陣列（任一符合即通過） */
  permission?: string | string[]
  /** 角色名稱；單一字串或陣列（任一符合即通過） */
  role?: string | string[]
}>()

const authStore = useAuthStore()

/**
 * 授權邏輯：
 * - 同時給 permission 與 role 時，視為「AND」—— 兩者皆須通過
 * - 皆未給時一律允許（呼叫端應明確指定至少一個條件）
 */
const authorized = computed(() => {
  const permOk = !props.permission || authStore.hasPermission(props.permission)
  const roleOk = !props.role || authStore.hasRole(props.role)
  return permOk && roleOk
})
</script>

<template>
  <slot v-if="authorized" />
  <slot v-else name="fallback" />
</template>

<script setup lang="ts">
/**
 * 變更密碼（§M8-6 密碼政策；登入若回傳 change_password_required 會被導向此頁）
 */
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const oldPassword = ref('')
const newPassword = ref('')
const confirm = ref('')
const submitting = ref(false)
const forced = route.query.reason === 'expired'

async function submit() {
  if (newPassword.value.length < 12) { toast.warning('新密碼至少需 12 字元'); return }
  if (newPassword.value !== confirm.value) { toast.warning('兩次輸入的新密碼不一致'); return }
  submitting.value = true
  try {
    await authStore.changePassword(oldPassword.value, newPassword.value)
    toast.success('密碼已更新')
    router.replace('/')
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '變更失敗')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-muted p-4">
    <div class="card w-full max-w-md p-7 space-y-5">
      <div>
        <h1 class="text-xl font-extrabold text-dark">變更密碼</h1>
        <p v-if="forced" class="text-sm text-warning mt-1">您的密碼已逾期，請先變更後再進入系統。</p>
        <p v-else class="text-sm text-bodytext mt-1">為維護帳號安全，請定期更新密碼。</p>
      </div>
      <div class="space-y-3.5">
        <div><label class="form-label">目前密碼</label><input v-model="oldPassword" type="password" class="form-input" autocomplete="current-password" /></div>
        <div><label class="form-label">新密碼（至少 12 字元）</label><input v-model="newPassword" type="password" class="form-input" autocomplete="new-password" /></div>
        <div><label class="form-label">確認新密碼</label><input v-model="confirm" type="password" class="form-input" autocomplete="new-password" /></div>
      </div>
      <div class="flex justify-end gap-2.5">
        <button v-if="!forced" class="btn btn-ghost" @click="router.back()">取消</button>
        <button class="btn btn-primary" :disabled="submitting" @click="submit">{{ submitting ? '更新中…' : '確認變更' }}</button>
      </div>
    </div>
  </div>
</template>

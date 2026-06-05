<script setup lang="ts">
/** 變更密碼 — PUT /auth/change-password（§10.1） */
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores'
import AppBar from '@/components/AppBar.vue'

const router = useRouter()
const auth = useAuthStore()
const oldPwd = ref('')
const newPwd = ref('')
const confirmPwd = ref('')
const submitting = ref(false)
const useMock = import.meta.env.VITE_USE_MOCK !== 'false'

async function submit() {
  if (!oldPwd.value || !newPwd.value) { toast.warning('請填寫舊密碼與新密碼'); return }
  if (newPwd.value.length < 12) { toast.warning('新密碼至少 12 碼（§M8-6 密碼政策）'); return }
  if (newPwd.value !== confirmPwd.value) { toast.warning('兩次新密碼不一致'); return }
  submitting.value = true
  try {
    if (useMock) { toast.success('密碼已變更（示意）') }
    else { await auth.changePassword(oldPwd.value, newPwd.value); toast.success('密碼已變更') }
    router.back()
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '變更失敗')
  } finally { submitting.value = false }
}
</script>

<template>
  <AppBar title="變更密碼" back />
  <div class="screen">
    <div class="pad section-gap">
      <div class="form-group">
        <div class="fg-row"><div class="fg-l req">目前密碼</div><input v-model="oldPwd" type="password" class="input" autocomplete="current-password" /></div>
        <div class="fg-row"><div class="fg-l req">新密碼</div><input v-model="newPwd" type="password" class="input" autocomplete="new-password" placeholder="至少 12 碼" /></div>
        <div class="fg-row" style="border:0"><div class="fg-l req">確認新密碼</div><input v-model="confirmPwd" type="password" class="input" autocomplete="new-password" /></div>
      </div>
      <button class="btn btn-primary block" :disabled="submitting" @click="submit">{{ submitting ? '送出中…' : '確認變更' }}</button>
    </div>
  </div>
</template>

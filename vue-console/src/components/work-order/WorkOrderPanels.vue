<!--
  WorkOrderPanels.vue — 抽屜 + 動作 Modal 的單一掛載點（置於 MainLayout）
  全站由 jobStore 驅動：openJob → 抽屜；openModal → 對應 Modal。
-->
<script setup lang="ts">
import { useJobStore } from '@/stores'
import WorkOrderDrawer from './WorkOrderDrawer.vue'
import DispatchModal from './DispatchModal.vue'
import ActionModal from './ActionModal.vue'

const jobStore = useJobStore()
</script>

<template>
  <WorkOrderDrawer />

  <Teleport to="body">
    <transition name="fade">
      <div v-if="jobStore.modal && jobStore.modalJob" class="fixed inset-0 z-[60] flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/45" @click="jobStore.closeModal()"></div>
        <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-[640px] max-h-[88vh] flex flex-col overflow-hidden">
          <DispatchModal v-if="jobStore.modal.type === 'dispatch'" :job="jobStore.modalJob" />
          <ActionModal v-else :job="jobStore.modalJob" :mode="jobStore.modal.type" />
        </div>
      </div>
    </transition>
  </Teleport>
</template>

<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity .2s; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>

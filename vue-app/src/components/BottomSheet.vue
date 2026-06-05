<!--
  BottomSheet.vue — 底部彈出表單（在手機框內定位）
  v-model:open 控制顯示；#default 內容、#footer 動作。不使用 Teleport，
  讓遮罩/面板以 .app-frame（position:relative）為定位基準，維持框內體驗。
-->
<script setup lang="ts">
const props = defineProps<{ open: boolean; title?: string }>()
const emit = defineEmits<{ (e: 'update:open', v: boolean): void }>()
const close = () => emit('update:open', false)
void props
</script>

<template>
  <transition name="mask">
    <div v-if="open" class="sheet-mask" @click="close"></div>
  </transition>
  <transition name="sheet">
    <div v-if="open" class="sheet" role="dialog" aria-modal="true">
      <div class="sheet-handle"></div>
      <div class="sheet-head">
        <div class="st">{{ title }}</div>
        <button class="iconbtn" style="color:var(--ink-400)" aria-label="關閉" @click="close">
          <iconify-icon icon="solar:close-circle-linear" style="font-size:22px"></iconify-icon>
        </button>
      </div>
      <div class="sheet-body"><slot /></div>
      <div v-if="$slots.footer" class="sheet-foot"><slot name="footer" /></div>
    </div>
  </transition>
</template>

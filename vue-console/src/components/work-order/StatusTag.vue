<!-- StatusTag.vue — 工單狀態 / 優先級色票（對應 main.css 的 .st-* / .pr-*） -->
<script setup lang="ts">
import { computed } from 'vue'
import { stateClass, stateText, priorityClass, priorityText } from '@/constants/dict'

const props = defineProps<{ kind?: 'state' | 'priority'; value: string }>()

const cls = computed(() => (props.kind === 'priority' ? priorityClass(props.value) : stateClass(props.value)))
const text = computed(() => (props.kind === 'priority' ? priorityText(props.value) : stateText(props.value)))
</script>

<template>
  <span class="badge" :class="cls">{{ text }}</span>
</template>

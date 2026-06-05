<!-- StatusTag.vue — 工單狀態 / 優先級色票 -->
<script setup lang="ts">
import { computed } from 'vue'
import { stateClass, stateText, priorityClass, priorityText } from '@/constants/dict'

const props = withDefaults(defineProps<{ kind?: 'state' | 'priority'; value: string; lg?: boolean }>(), { kind: 'state', lg: false })
const cls = computed(() => (props.kind === 'priority' ? priorityClass(props.value) : stateClass(props.value)))
const text = computed(() => (props.kind === 'priority' ? priorityText(props.value) : stateText(props.value)))
</script>

<template>
  <span class="tag" :class="[cls, { lg }]">{{ text }}</span>
</template>

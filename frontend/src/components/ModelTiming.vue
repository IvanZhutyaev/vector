<script setup lang="ts">
defineProps<{ result: { model?: string; latency_ms?: number } }>()
</script>

<template>
  <small v-if="result.latency_ms != null">
    <template v-if="result.model">{{ result.model }} · </template>
    {{ (result.latency_ms / 1000).toLocaleString('ru-RU', { minimumFractionDigits: 1, maximumFractionDigits: 2 }) }} с
  </small>
</template>

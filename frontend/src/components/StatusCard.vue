<script setup lang="ts">
defineProps<{
  title: string
  state: 'loading' | 'ok' | 'error'
  detail: string
}>()
</script>

<template>
  <article class="card">
    <div class="card-head">
      <h2>{{ title }}</h2>
      <span class="badge" :data-state="state">
        {{ state === 'loading' ? 'проверка' : state === 'ok' ? 'работает' : 'нет ответа' }}
      </span>
    </div>
    <p>{{ detail }}</p>
  </article>
</template>

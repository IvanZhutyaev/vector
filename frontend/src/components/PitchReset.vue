<script setup lang="ts">
function restart() {
  // All pitch edits live in memory. Keep the regular app's account and storage intact.
  history.replaceState(null, '', '#/demo')
  window.location.reload()
}
</script>

<template>
  <button class="button primary" @click="restart">Сбросить демо</button>
</template>

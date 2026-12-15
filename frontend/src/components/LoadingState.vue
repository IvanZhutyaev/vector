<script setup lang="ts">
defineProps<{ label:string; compact?:boolean }>()
</script>
<template>
  <div class="load-state" :class="{small:compact}" role="status">
    <strong>{{ label }}</strong>
    <div v-if="!compact" aria-hidden="true"><i/><i/><i/></div>
  </div>
</template>
<style scoped>
.load-state { display:grid; gap:18px; padding:var(--panel); border:1px solid var(--line); background:var(--paper); border-radius:var(--radius); color:var(--muted); font-size:.9rem }
.small { padding:10px 0; background:none; border:none }
strong { display:flex; align-items:center; gap:12px }
strong::before { content:""; width:18px; height:18px; border:2px solid var(--line); border-top-color:var(--primary); border-radius:50%; animation:spin .85s linear infinite }
.load-state div { display:grid; gap:10px }
i { height:14px; border-radius:6px; background:linear-gradient(110deg,var(--tint) 35%,var(--paper),var(--tint) 65%); background-size:250% 100%; animation:light 1.6s linear infinite }
i:first-child { width:52%; height:24px }
i:last-child { width:76% }
@keyframes spin { to {transform:rotate(360deg)} }
@keyframes light { to {background-position:-160% 0} }
</style>

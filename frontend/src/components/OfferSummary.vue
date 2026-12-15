<script setup lang="ts">
import type { ApiOffer } from '../services/api'
import { when } from '../services/implementation'
import { money } from '../utils/labels'
defineProps<{ offer: ApiOffer; currency?: string }>()
</script>

<template>
  <div class="terms">
    <span class="eyebrow">Предложение · версия {{ offer.revision }}</span>
    <div><strong>{{ money(offer.amount, currency) }}</strong> <span>до {{ when(offer.deadline) }}</span></div>
    <p>{{ offer.scope }}</p>
    <ol>
      <li v-for="point in offer.milestones" :key="point.due">{{ point.title }} · {{ when(point.due) }}</li>
    </ol>
  </div>
</template>

<style scoped>
.terms { display:grid; gap:10px; padding:18px; border-radius:18px; background:#edf6f1; overflow-wrap:anywhere; color:#153c33 }
.terms div { display:flex; flex-wrap:wrap; gap:4px 14px; align-items:baseline }
.terms strong { font-size:1.35rem; letter-spacing:-.03em }
.terms ol { margin:0; padding-left:20px; font-size:.88rem; line-height:1.6 }
.terms p { white-space:pre-line }
</style>

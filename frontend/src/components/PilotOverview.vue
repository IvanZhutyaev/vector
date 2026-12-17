<script setup lang="ts">
import { computed } from 'vue'
import type { ApiPilot, ApiPilotEvent } from '../services/api'
import { usePlatformStore } from '../stores/platform'
import { escrowStatusText, money, ndaStatusText, pilotStatusText } from '../utils/labels'
import ImplementationPanel from './ImplementationPanel.vue'

const props = defineProps<{
  pilot: ApiPilot
  events: ApiPilotEvent[]
  deadline?: string
  isDeveloper: boolean
}>()
const platform = usePlatformStore()
const agreement = computed(() => platform.pilotAgreements[props.pilot.id])
const canSign = computed(() => agreement.value &&
  !['ACCEPTED', 'CANCELLED'].includes(props.pilot.status) && !platform.myNdaAccepted(props.pilot))
</script>

<template>
  <div class="proposal-meta">
    <span class="status" :class="{ selected: pilot.status === 'ACCEPTED' }">{{ pilotStatusText(pilot.status) }}</span>
    <strong>{{ money(pilot.agreed_amount, pilot.currency) }}</strong>
  </div>
  <p class="demo-note">Демонстрационная эскроу-модель: средства {{ escrowStatusText(pilot.simulated_escrow.status) }}. Реальные платежи не проводятся.</p>
  <p v-if="pilot.is_microtask || pilot.mentor_name" class="demo-note">
    <template v-if="pilot.is_microtask">Микрозадача для начинающего специалиста. </template>
    <template v-if="pilot.mentor_name">Наставник: {{ pilot.mentor_name }} — контролирует выполнение и видит ход работ.</template>
  </p>
  <p v-if="pilot.simulated_escrow.commission_amount != null" class="demo-note">Комиссия платформы: {{ money(pilot.simulated_escrow.commission_amount, pilot.currency) }} · К выплате исполнителю: {{ money(pilot.simulated_escrow.payout_amount ?? undefined, pilot.currency) }} · расчёт демонстрационный</p>
  <div v-if="agreement || pilot.nda_required" class="content-block">
    <span>NDA</span>
    <p v-if="agreement">Статус: {{ ndaStatusText(agreement) }}</p>
    <p v-else>Требуется подтверждение NDA обеими сторонами.</p>
    <template v-if="canSign">
      <div class="field-row">
        <label>Реквизиты документа <input v-model="platform.pilotNdaDoc[pilot.id]" placeholder="Необязательно" />
        </label>
      </div>
      <div class="form-actions">
        <button class="button quiet" type="button" @click="platform.acceptNda(pilot)">Подтвердить NDA</button>
      </div>
    </template>
    <p v-else-if="pilot.nda_accepted || agreement?.status === 'ACCEPTED'" class="demo-note">NDA подтверждено обеими сторонами.</p>
  </div>
  <ImplementationPanel :key="pilot.id" :pilot="pilot" :events="events" :deadline="deadline" :executor="isDeveloper"/>
  <p v-if="pilot.customer_note" class="demo-note">Комментарий заказчика: {{ pilot.customer_note }}</p>
</template>

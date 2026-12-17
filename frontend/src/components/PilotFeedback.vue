<script setup lang="ts">
import type { ApiPilot } from '../services/api'
import { usePlatformStore } from '../stores/platform'

defineProps<{ pilot: ApiPilot; isDeveloper: boolean }>()
const platform = usePlatformStore()
</script>

<template>
  <div v-if="pilot.status === 'ACCEPTED'" class="content-block">
    <span>ОТЗЫВ</span>
    <template v-if="!platform.reviewDone[pilot.id]">
      <p>{{ isDeveloper ? 'Оцените заказчика — отзыв зафиксирует репутацию по проекту.' : 'Оцените исполнителя — отзыв будет виден в его профиле.' }}</p>
      <div class="field-row">
        <label>Оценка
          <select v-model.number="platform.reviewRating[pilot.id]">
            <option :value="0" disabled>Выберите</option>
            <option v-for="n in 5" :key="n" :value="n">{{ n }}</option>
          </select>
        </label>
      </div>
      <label>Комментарий
        <textarea v-model="platform.reviewText[pilot.id]" rows="2" placeholder="Что получилось хорошо, что можно улучшить"></textarea>
      </label>
      <div class="form-actions">
        <button class="button quiet" type="button" @click="platform.submitReview(pilot)">Отправить отзыв</button>
      </div>
    </template>
    <p v-else class="demo-note">Спасибо! Ваш отзыв опубликован.</p>
  </div>
</template>

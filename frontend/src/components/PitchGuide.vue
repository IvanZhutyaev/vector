<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from './AppIcon.vue'

const online = window.location.protocol === 'https:'
const dialog = ref<HTMLDialogElement>()
const steps = [
  { to: '/demo', title: 'Выберите склад на карте',
    text: 'Сверка 1 200 позиций занимает 160 часов в месяц. Сколько времени освободит автоматизация?' },
  { to: '/demo#process', title: 'Измените прогноз',
    text: 'Нажмите «Изменить этап». Замените одну минуту на две в правом поле и сохраните. Резерв снизится со 100 до 80 часов.' },
  { to: '/demo#pilot', title: 'Проверьте качество',
    text: 'Смоделируйте пилот. Введите 3 минуты и 5 ошибок, затем снизьте число ошибок до 2. Сравните решения о приёмке.' },
  { to: '/demo/finance', title: 'Сравните бюджеты',
    text: 'Замените 250 000 ₽ на 180 000 ₽ и нажмите «Подобрать портфель». Посмотрите, какие проекты вошли в бюджет.' },
]
</script>

<template>
  <button class="guide-trigger" aria-haspopup="dialog" aria-label="Гид по демо" @click="dialog?.showModal()">
    <AppIcon name="compass" :size="17" />Гид<span> по демо</span>
  </button>
  <dialog ref="dialog" aria-labelledby="guide-title">
    <header>
      <h2 id="guide-title">Автоматизация в «Севере»</h2>
      <button class="icon-button" aria-label="Закрыть гид" @click="dialog?.close()"><AppIcon name="close"/></button>
    </header>
    <p>Данные вымышлены. Расчёты выполняются в браузере. Для ИИ-анализа ваших документов нужна серверная версия.</p>
    <ol>
      <li v-for="(step, index) in steps" :key="step.to">
        <RouterLink :to="step.to" @click="dialog?.close()">
          <span>{{ index + 1 }}</span>
          <div><b>{{ step.title }}</b><p>{{ step.text }}</p></div>
          <AppIcon name="arrow" :size="18" />
        </RouterLink>
      </li>
    </ol>
    <small>«Сбросить демо» вернёт исходные данные. Изменения не сохраняются после перезагрузки.</small>
    <a v-if="online" class="repo" href="https://github.com/IvanZhutyaev/vector" target="_blank" rel="noopener noreferrer">
      Проект на GitHub <AppIcon name="arrow" :size="16" />
    </a>
  </dialog>
</template>

<style scoped>
.guide-trigger { display: flex; align-items: center; white-space: pre; border-radius: 12px; padding: 8px 11px; background: var(--tint); color: var(--primary); font-size: .82rem; font-weight: 720 }
.guide-trigger svg { margin-right: 6px }
dialog { width: min(94vw, 560px); max-height: 90dvh; padding: clamp(16px, 4vw, 28px); color: var(--ink); background: var(--paper); border: 0; border-radius: 22px }
dialog::backdrop { background: #09163188; backdrop-filter: blur(5px) }
header, a { display: flex; align-items: center; justify-content: space-between; gap: 12px }
header { margin-bottom: 8px }
h2 { font-size: 1.32rem }
p { font-size: .88rem; line-height: 1.48 }
ol { list-style: none; padding: 0; margin: 12px 0; border-bottom: 1px solid var(--line) }
li { border-top: 1px solid var(--line) }
a { padding: 12px 4px; font-size: .94rem }
a:hover { background: var(--tint) }
.repo { justify-content: flex-start; font-size: .83rem; font-weight: 720; padding-bottom: 0 }
a span { flex: 0 0 28px; text-align: center; line-height: 28px; border-radius: 50%; background: var(--tint); font-weight: 750 }
a div { flex: 1 }
@media (max-width: 1150px) {
  .guide-trigger span { display: none }
}
@media (max-width: 520px) {
  .guide-trigger { padding: 8px; font-size: .76rem }
  .guide-trigger svg { display: none }
  a { gap: 8px; padding-inline: 0 }
}
</style>

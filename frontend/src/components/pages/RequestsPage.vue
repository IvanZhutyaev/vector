<script setup lang="ts">
import { usePageLoad } from '../../stores/usePageLoad'
import LoadingState from '../LoadingState.vue'
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'
import { requestStatusText } from '../../utils/labels'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()
const route = useRoute()

const page = computed(() => String(route.name || 'requests'))
const isDeveloper = computed(() => workspace.profile.role === 'developer')
const query = ref('')
const category = ref('Все')
const categories = computed(()=>['Все',...new Set(requests.value.map(t=>t.category).filter(Boolean))])

const requests = computed(() => workspace.requests.filter(r => isDeveloper.value || r.companyId === workspace.companyId))
// На странице «Сохранённое» фильтры каталога (declined, selected) не
// применяем — явное сохранение важнее авто-скрытия. Задачи, которые уже
// недоступны (закрыты/ушли другому исполнителю), показываем пометкой.
const savedIds = computed(() => new Set(workspace.saved))
const missingSavedCount = computed(() =>
  workspace.saved.filter(id => !workspace.requests.some(r => r.id === id)).length,
)
const visibleRequests = computed(() => {
  const base = page.value === 'saved'
    ? workspace.requests.filter(r => savedIds.value.has(r.id))
    : requests.value
  return base.filter(r =>
    (page.value === 'saved' || (!isDeveloper.value || ['open','review'].includes(r.status))) &&
    (page.value === 'saved' || !workspace.declined.includes(r.id)) &&
    (category.value === 'Все' || r.category === category.value) &&
    `${r.title} ${r.company} ${r.problem}`.toLowerCase().includes(query.value.toLowerCase()),
  )
})

function toggleSaved(rid: string) {
  workspace.saved = workspace.saved.includes(rid)
    ? workspace.saved.filter(value => value !== rid)
    : [...workspace.saved, rid]
  workspace.notify(workspace.saved.includes(rid) ? 'Добавлено в сохранённое' : 'Удалено из сохранённого')
}

const { pending, reload } = usePageLoad()
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
      <button class="button outline" @click="reload">Повторить загрузку</button>
    </div>
<div class="page-intro">
<div>
<span class="eyebrow">{{ isDeveloper ? 'ПОИСК ПРОЕКТОВ' : 'ВАШИ ПРОЕКТЫ' }}</span>
<h1>{{ page === 'saved' ? 'Сохранённое' : isDeveloper ? 'Возможности' : 'Мои запросы' }}</h1>
<p>{{ isDeveloper ? 'Изучите контекст бизнеса, требования и ожидаемый результат.' : 'Отслеживайте задачи и предложения в одном месте.' }}</p>
</div>
<RouterLink v-if="!isDeveloper" class="button primary" to="/new-request">
<AppIcon name="plus" :size="18" /> Новый запрос</RouterLink>
</div>
<LoadingState v-if="pending" label="Загружаем запросы…"/>
<template v-else-if="!platform.error">
<div class="list-tools">
<div class="search-field">
<AppIcon name="search" :size="19" />
<input v-model="query" aria-label="Поиск запросов" placeholder="Поиск по задачам и компаниям" />
</div>
<div class="filter-pills">
<button v-for="c in categories" :key="c" :aria-pressed="category===c" :class="{ active: category === c }" @click="category = c">{{ c }}</button>
</div>
</div>
<div class="request-grid">
<template v-for="r in visibleRequests" :key="r.id">
<article v-if="page !== 'saved' || workspace.saved.includes(r.id)" class="surface request-card">
<div class="card-top">
<span class="eyebrow">{{ isDeveloper ? r.company : r.category }}</span>
<button v-if="isDeveloper" class="icon-button save-button" :class="{ selected: workspace.saved.includes(r.id) }" :aria-label="workspace.saved.includes(r.id) ? 'Удалить из сохранённого' : 'Сохранить'" @click="toggleSaved(r.id)">
<AppIcon name="bookmark" :size="19" />
</button>
<span v-else class="status" :class="r.status">{{ requestStatusText(r) }}</span>
</div>
<h2>{{ r.title }}</h2>
<p>{{ r.problem }}</p>
<div class="tag-row">
<span v-for="tag in r.tags" :key="tag">{{ tag }}</span>
</div>
<div class="card-foot">
<span>
<AppIcon name="clock" :size="16" /> {{ r.timeline }}</span>
<RouterLink class="subtle-link" :to="`/${isDeveloper ? 'opportunity' : 'request'}/${r.id}`">Подробнее <AppIcon name="arrow" :size="16" />
</RouterLink>
</div>
</article>
</template>
</div>
<div v-if="page === 'saved' && missingSavedCount" class="surface empty-block">
<p>Ещё {{ missingSavedCount }} сохранённых {{ missingSavedCount === 1 ? 'задача' : 'задач' }} больше недоступн{{ missingSavedCount === 1 ? 'а' : 'ы' }} — закрыты или назначены другому исполнителю.</p>
</div>
<div v-if="page === 'saved' && !workspace.saved.length" class="surface empty-block">
<h2>Пока ничего не сохранено</h2>
<p>Добавляйте интересные возможности, чтобы вернуться к ним позже.</p>
<RouterLink class="button primary" to="/opportunities">Смотреть возможности</RouterLink>
</div>
<div v-else-if="!visibleRequests.length" class="surface empty-block">
<h2>Ничего не найдено</h2>
<template v-if="query || category!=='Все'">
  <p>Попробуйте изменить поиск или фильтр.</p>
  <button class="button quiet" @click="query=''; category='Все'">Сбросить фильтры</button>
</template>
<p v-else>{{ isDeveloper?'Пока нет доступных задач. Проверьте приглашения в своих предложениях.':'Создайте первый запрос или начните с аудита документа.' }}</p>
</div>
</template>
  </div>
</template>

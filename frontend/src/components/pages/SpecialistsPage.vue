<script setup lang="ts">
import { onMounted } from 'vue'
import AppIcon from '../AppIcon.vue'
import { useWorkspaceStore } from '../../stores/workspace'
import { usePlatformStore } from '../../stores/platform'

const workspace = useWorkspaceStore()
const platform = usePlatformStore()

function memberSince(iso?: string) {
  if (!iso) return ''
  return new Date(iso).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' })
}

onMounted(async () => {
  await platform.refreshMe()
  await platform.loadWorkspace()
  await platform.loadSpecialistsDirectory()
})
</script>

<template>
  <div class="page-wrap">
    <div v-if="platform.error" class="surface empty-block" role="alert">
      <p>{{ platform.error }}</p>
    </div>
<div class="page-intro">
<div>
<span class="eyebrow">СООБЩЕСТВО СПЕЦИАЛИСТОВ</span>
<h1>Специалисты</h1>
<p>Узнайте об опыте и подходе разработчиков, прежде чем выбрать решение.</p>
</div>
</div>
<div class="people-grid">
<article v-for="d in workspace.catalog.developers" :key="d.id" class="surface person-card">
<span class="person-avatar large" :class="d.color">{{ d.initials }}</span>
<h2>{{ d.name }}</h2>
<p class="person-title">{{ d.title }}</p>
<p v-if="d.memberSince" class="person-title">На платформе с {{ memberSince(d.memberSince) }}</p>
<div class="tag-row">
<span v-for="skill in d.skills" :key="skill">{{ skill }}</span>
</div>
<p class="person-bio">{{ d.bio }}</p>
<RouterLink class="subtle-link" :to="`/specialist/${d.id}`">Смотреть профиль <AppIcon name="arrow" :size="16" />
</RouterLink>
</article>
</div>
  </div>
</template>

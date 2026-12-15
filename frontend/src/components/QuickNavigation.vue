<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { destinations, type Destination } from '../services/navigation'
import { useWorkspaceStore } from '../stores/workspace'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ links:Destination[]; developer:boolean }>()
const workspace = useWorkspaceStore()
const route = useRoute()
const router = useRouter()
const modal = ref<HTMLDialogElement>()
const query = ref('')
const index = ref(0)
const tasks = computed(() => workspace.requests.filter(t => props.developer || t.companyId === workspace.companyId))
const results = computed(() => destinations(props.links,tasks.value,props.developer,query.value))
function resetSelection() {
  index.value=0
  const list=modal.value?.querySelector('#jump-list')
  if (list) list.scrollTop=0
}
watch(results, resetSelection)
watch(() => route.fullPath, () => modal.value?.close())
function show() {
  query.value=''
  modal.value?.showModal()
  resetSelection()
  modal.value?.querySelector('input')?.focus()
}
function shortcut(e:KeyboardEvent) {
  if (!(e.metaKey || e.ctrlKey) || e.altKey || e.shiftKey || e.code!=='KeyK' || e.repeat) return
  if (document.querySelector('dialog[open]') && !modal.value?.open) return
  e.preventDefault()
  if (modal.value?.open) modal.value.close()
  else show()
}
onMounted(()=>document.addEventListener('keydown',shortcut))
onUnmounted(()=>document.removeEventListener('keydown',shortcut))
async function move(step:number) {
  const n=results.value.length
  if (!n) return
  index.value=(index.value+n+step)%n
  await nextTick()
  modal.value?.querySelector('[aria-selected=true]')?.scrollIntoView({block:'nearest'})
}
function go(item?: Destination) {
  if (!item) return
  modal.value?.close()
  void router.push(item.to)
}
</script>

<template>
  <button class="quick-open" aria-label="Быстрый переход" aria-haspopup="dialog" aria-keyshortcuts="Control+k Meta+k" @click="show">
    <AppIcon name="search" :size="18"/><span>Быстрый переход</span><kbd>Ctrl K</kbd>
  </button>
  <dialog ref="modal" aria-label="Быстрый переход" class="quick-dialog" @click.self="modal?.close()">
    <div>
      <div class="quick-field">
        <AppIcon name="search"/>
        <input v-model="query" autofocus aria-label="Поиск разделов и задач" placeholder="Раздел или задача" role="combobox"
          aria-autocomplete="list" aria-expanded="true" aria-controls="jump-list"
          :aria-activedescendant="results.length?'jump-'+index:undefined"
          @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)"
          @keydown.enter.prevent="!$event.isComposing && go(results[index])"/>
        <button class="icon-button" aria-label="Закрыть поиск" @click="modal?.close()"><AppIcon name="close"/></button>
      </div>
      <div id="jump-list" role="listbox" aria-label="Результаты">
        <div v-for="(item,i) in results" :id="'jump-'+i" :key="item.to" role="option" :aria-selected="index===i"
          @pointermove="index=i" @click="go(item)">
          <AppIcon :name="item.icon" :size="18"/><b>{{ item.label }}</b><small>{{ item.group }}</small>
        </div>
      </div>
      <p v-if="!results.length" role="status">Совпадений нет. Попробуйте другое название.</p>
      <footer>↑ ↓ Выбор · Enter Открыть · Esc Закрыть</footer>
    </div>
  </dialog>
</template>

<style scoped>
.quick-open,.quick-field,[role=option] { display:flex; align-items:center; gap:10px }
.quick-open { border-radius:12px; color:var(--muted); font-size:.84rem; padding:7px 10px 7px 14px; background:var(--canvas); min-height:40px }
kbd { border-radius:6px; border:1px solid var(--line); background:white; padding:2px 6px; font:650 .73rem Manrope,sans-serif }
.quick-dialog { width:min(540px,94vw); margin: min(12dvh,100px) auto auto; padding:0; border:0; border-radius:22px; color:var(--ink); box-shadow:var(--float) }
.quick-field { border-bottom:1px solid var(--line); padding:8px 12px 8px 20px }
.quick-field input { border:none; box-shadow:none; padding-left:2px }
.quick-field:focus-within { border-color:var(--primary) }
#jump-list { overflow:auto; max-height:56dvh; padding:8px; overscroll-behavior:contain }
[role=option] { padding:12px; border-radius:12px; cursor:pointer; font-size:.93rem }
[role=option] small { margin-left:auto }
[aria-selected=true] { background:var(--tint); color:var(--primary) }
footer,p { padding:14px 20px; font-size:.8rem; color:var(--muted) }
footer { border-top:1px solid var(--line) }
@media(max-width:1100px) {
  .quick-open span,kbd { display:none }
  .quick-open { background:none; padding:10px; min-height:44px; min-width:44px; justify-content:center }
}
@media(max-width:600px) { footer { display:none } }
</style>

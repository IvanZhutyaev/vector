<script setup lang="ts">
import { onUnmounted, ref, shallowRef } from 'vue'
import AppIcon from './AppIcon.vue'
import { stamp, type Report } from '../services/reports/model'
import type { Format } from '../services/reports/export.worker'

const props = defineProps<{ build: () => Report; disabled?:boolean }>()
const formats = [
  { key:'pdf', icon:'file', label:'PDF', hint:'Для печати и презентации' },
  { key:'docx', icon:'documents', label:'Word', hint:'Редактируемый документ DOCX' },
  { key:'xlsx', icon:'grid', label:'Excel', hint:'Таблицы с числовыми данными XLSX' },
] as const
const dialog = ref<HTMLDialogElement>()
const preview = shallowRef<Report>()
const busy = ref<Format>()
const error = ref('')
let worker: Worker | undefined
let timer: number | undefined
function stop() {
  clearTimeout(timer)
  worker?.terminate()
  worker=undefined
  busy.value=undefined
}
onUnmounted(stop)
function open() {
  error.value=''
  preview.value=undefined
  try {
    preview.value=props.build()
  } catch(e) {
    error.value=e instanceof Error?e.message:'Проверьте параметры расчёта.'
  }
  dialog.value?.showModal()
}
function fail() {
  stop()
  error.value='Не удалось создать файл. Повторите попытку или выберите другой формат.'
}
function download(format: Format) {
  const report=preview.value
  if (busy.value || !report) return
  busy.value=format
  error.value=''
  try {
    worker=new Worker(new URL('../services/reports/export.worker.ts', import.meta.url), { type:'module' })
    worker.onerror=fail
    worker.onmessageerror=fail
    worker.onmessage=({data}:MessageEvent<Blob>)=>{
      if (!(data instanceof Blob) || !data.size) return fail()
      const a=document.createElement('a')
      a.download='vector-'+(report.demo?'demo-':'')+report.kind+'-'+report.date.slice(0,10)+'.'+format
      a.href=URL.createObjectURL(data)
      a.click()
      setTimeout(()=>URL.revokeObjectURL(a.href),30000)
      stop()
      dialog.value?.close()
    }
    timer=window.setTimeout(fail,90000)
    worker.postMessage({format, report})
  } catch { fail() }
}
</script>

<template>
  <button class="button dark" :disabled="disabled" aria-haspopup="dialog" @click="open">
    <AppIcon name="download"/>Скачать отчёт
  </button>
  <dialog ref="dialog" aria-label="Скачать отчёт" @close="stop" @click.self="dialog?.close()">
    <div class="report">
      <div class="section-heading">
        <h2>{{ preview?.title || 'Скачать отчёт' }}</h2>
        <button class="icon-button" autofocus :aria-label="busy?'Отменить выгрузку':'Закрыть'" @click="dialog?.close()"><AppIcon name="close"/></button>
      </div>
      <template v-if="preview">
        <small>{{ stamp(preview) }}</small>
        <strong>{{ preview.company }} · {{ preview.period }}</strong>
        <p>{{ preview.lead }}</p>
        <button v-for="f in formats" :key="f.key" class="format" :disabled="!!busy" @click="download(f.key)">
          <AppIcon :name="f.icon"/>
          <span><b>{{ f.label }}</b><small>{{ f.key==='xlsx' && preview.calculator?'XLSX с отдельным листом для пересчёта':f.hint }}</small></span>
          <AppIcon name="download" :size="18"/>
        </button>
        <small role="status">{{ busy?'Готовим '+busy.toUpperCase()+'… Чтобы отменить, закройте окно.':'Файл создаётся в браузере. В него попадут текущие настройки и источники.' }}</small>
      </template>
      <p v-if="error" role="alert">{{ error }}</p>
    </div>
  </dialog>
</template>

<style scoped>
dialog { margin:auto; width:min(475px,94vw); max-height:92dvh; border:none; border-radius:22px; background:white; color:var(--ink); padding:0; box-shadow:var(--float) }
.report { display:grid; gap:11px; padding:clamp(16px,4vw,25px) }
.section-heading { flex-wrap:nowrap }
h2 { font-size:1.28rem }
small { font-size:.8rem; line-height:1.45; color:var(--muted) }
p { padding:13px 15px; border-radius:12px; background:var(--tint); font-size:.9rem; color:var(--depth) }
.format { padding:12px 15px; border-radius:14px; border:1px solid var(--line); display:flex; text-align:left; align-items:center; gap:14px; color:var(--primary) }
.format:hover { background:var(--tint); border-color:var(--primary) }
.format span { display:grid; flex:1; color:var(--ink) }
p[role=alert] { background:#fff0eb; color:var(--danger) }
</style>

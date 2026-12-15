<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import ModelTiming from '../components/ModelTiming.vue'
import AppIcon from '../components/AppIcon.vue'
import BusinessAudit from '../components/BusinessAudit.vue'
import { auditExample, type Audit } from '../services/audit'
import KnowledgeImport from '../components/KnowledgeImport.vue'
import ProcessStudio from '../components/ProcessStudio.vue'
import ProcessFlow from '../components/ProcessFlow.vue'
import { apiRequest, ApiError } from '../services/api'
import { handbook } from '../services/sever'
import { example, type KnowledgeDocument, type Reading } from '../services/knowledge'

const route = useRoute()
const studio = ref<InstanceType<typeof ProcessStudio>>()
const auditMode = ref(route.query.audit === '1')
const importer = ref<InstanceType<typeof KnowledgeImport>>()
const docs = ref<KnowledgeDocument[]>([])
const selected = ref('')
const subset = ref<string[]>([])
const regulations = computed(() => [example.title, handbook].map(title => docs.value.find(d => d.title === title)?.id).filter((id): id is string => !!id))
function compareReturns() {
  auditMode.value = false
  select('')
  subset.value = regulations.value
  prompt.value = example.question
  ask(false)
}
function changeSubset(ids: string[]) {
  response.value = undefined
  error.value = ''
  subset.value = ids
}
const current = computed(() => docs.value.find(d => d.id === selected.value))
const prompt = ref('')
const question = ref('')
const busy = ref('')
const loaded = ref(false)
const error = ref('')
const response = ref<Reading>()
const report = ref<Audit>()
const citation = ref(0)
const sourcePanel = ref<HTMLElement>()
const excerpts = computed(() => ['extract', 'fallback'].includes(response.value?.provider || ''))
const method = { overview: 'Обзор документа', lexical: 'Текстовый поиск', hybrid: 'Гибридный поиск' }
const engine = { gigachat: 'GigaChat', local: 'Ответ LLM', none: 'Нет ответа', extract: 'Выдержки без LLM', fallback: 'LLM недоступна · выдержки' }
const sample = [
  { text: 'Менеджер регистрирует заявку на возврат' },
  { text: 'Склад проверяет товар за 48 часов' },
  { text: 'Если есть повреждения, эксперт оформляет акт' },
  { text: 'Бухгалтерия перечисляет деньги' },
]

async function run(status: string, operation: () => Promise<void>) {
  if (busy.value) return
  busy.value = status
  error.value = ''
  try { await operation() }
  catch (e) { error.value = e instanceof ApiError ? e.message : 'Не удалось получить данные. Повторите попытку.' }
  finally { busy.value = '' }
}
function select(id: string) {
  subset.value = []
  selected.value = id
  citation.value = 0
  response.value = undefined
  report.value = undefined
  error.value = ''
  prompt.value = ''
}
function load() {
  run('Загружаем документы…', async () => {
    docs.value = await apiRequest<KnowledgeDocument[]>('/knowledge')
    const requested = route.query.document
    const match = docs.value.find(doc => doc.id === requested)
    select(match?.id || (requested ? '' : docs.value[0]?.id || ''))
    if (requested && !match) error.value = 'Документ больше не доступен.'
    loaded.value = true
    if (match && route.query.process === '1') {
      await nextTick()
      studio.value?.open(Number(route.query.position) || 1)
    }
  })
}
onMounted(load)
function saved(doc: KnowledgeDocument) {
  docs.value = [doc, ...docs.value.filter(d => d.id !== doc.id)]
  select(doc.id)
}
function remove(doc: KnowledgeDocument) {
  if (!confirm('Удалить «' + doc.title + '» и все его фрагменты и версии моделей из базы знаний?')) return
  run('Удаляем документ…', async () => {
    await apiRequest('/knowledge/' + doc.id, { method: 'DELETE' })
    docs.value = docs.value.filter(d => d.id !== doc.id)
    select(docs.value[0]?.id || '')
  })
}
function ask(analysis: boolean) {
  if (subset.value.length === 1 || (analysis ? !current.value : !prompt.value.trim())) return
  response.value = undefined
  report.value = undefined
  citation.value = 0
  if (analysis) prompt.value = ''
  question.value = prompt.value.trim()
  run(analysis ? 'Изучаем документ и выделяем этапы процесса…' : 'Ищем подтверждения в документах…', async () => {
    response.value = await apiRequest<Reading>('/knowledge/query', {
      method: 'POST', body: JSON.stringify({ question: question.value, analysis, document_id: selected.value, document_ids: subset.value.length ? subset.value : undefined }),
    }, 110000)
  })
}
function audit() {
  if (!current.value) return
  response.value = undefined
  report.value = undefined
  run('Проверяем нагрузку и готовим предложения по автоматизации…', async () => {
    report.value = await apiRequest<Audit>('/knowledge/' + selected.value + '/audit', { method: 'POST' }, 110000)
  })
}
async function cite(index: number) {
  citation.value = index
  await nextTick()
  sourcePanel.value?.querySelector<HTMLElement>('[aria-expanded=true]')?.focus({ preventScroll: true })
  sourcePanel.value?.querySelector('.source.open')?.scrollIntoView({ block: 'nearest' })
}
</script>

<template>
  <div class="page-wrap knowledge">
    <div class="page-intro">
      <div><h1>База знаний</h1><p>Задавайте вопросы по документам и собирайте схемы процессов.</p></div>
      <button class="button primary" :disabled="!!busy || !loaded || docs.length >= 20" @click="importer?.open()">
        <AppIcon name="plus" /> Добавить документ
      </button>
    </div>
    <ProcessStudio v-if="current" :key="current.id + current.version" ref="studio" :doc="current" />
    <KnowledgeImport ref="importer" @saved="saved" />
    <section v-if="auditMode && loaded && !response && !report && !error && !subset.length" class="surface guide">
      <div>
        <small>Аудит документа · шаг {{ current ? '2 из 3' : '1 из 3' }}</small>
        <h2>{{ current ? 'Проверьте выбранный документ' : 'Добавьте данные о процессе' }}</h2>
        <p>{{ current ? 'Выбран документ «' + current.title + '». Аудит найдёт ручные операции и оценит резерв времени.' : 'Укажите объём за месяц, текущее и целевое время одной операции. Можно начать с примера ниже.' }}</p>
      </div>
      <button class="button primary" :disabled="!!busy" @click="current ? audit() : importer?.open()">{{ current ? 'Запустить аудит' : 'Выбрать документ' }} <AppIcon name="arrow" /></button>
      <button class="icon-button" aria-label="Скрыть подсказку" @click="auditMode=false"><AppIcon name="close" /></button>
    </section>
    <section v-if="auditMode && report?.items.length && !busy" class="surface guide">
      <div>
        <small>Аудит документа · шаг 3 из 3</small>
        <h2>Сравните результаты с другими процессами</h2>
        <p>Замеры добавлены в аналитику компании. В копилоте можно проверить источники и сравнить бюджеты внедрения.</p>
      </div>
      <RouterLink class="button primary" to="/copilot?intent=priority"><AppIcon name="copilot" /> Обсудить приоритеты</RouterLink>
    </section>
    <div v-if="error" role="alert" class="empty-block">
      <p>{{ error }}</p><button v-if="!loaded" class="text-button" @click="load">Обновить</button>
    </div>
    <div v-if="!loaded && busy" role="status">{{ busy }}</div>
    <section v-else-if="loaded && !docs.length" class="surface welcome">
      <div class="lead">
        <span class="kicker"><AppIcon name="spark" :size="17" /> Пример разбора</span>
        <h2>Как устроен возврат товара?</h2>
        <p>Откройте тестовый регламент, сохраните его и спросите, сколько времени есть у склада на проверку. Сверьте ответ с текстом и постройте схему.</p>
        <button class="button primary" @click="importer?.open(example)">Открыть пример <AppIcon name="arrow" /></button>
        <button class="text-button audit-demo" @click="importer?.open(auditExample)"><AppIcon name="sales" /> Пример аудита</button>
        <small>Или добавьте свой PDF, DOCX, XLSX, CSV, TXT или MD</small>
      </div>
      <ProcessFlow title="Схема возврата" :steps="sample" />
    </section>
    <div v-else-if="loaded" class="library">
      <aside class="surface documents">
        <div class="section-heading"><strong>Документы</strong><small>{{ docs.length }} / 20</small></div>
        <select class="mobile-docs" aria-label="Где искать" :value="selected" :disabled="!!busy" @change="select(($event.target as HTMLSelectElement).value)">
          <option value="">Все документы</option>
          <option v-for="doc in docs" :key="doc.id" :value="doc.id">{{ doc.title }}</option>
        </select>
        <div class="doc-list">
          <button :disabled="!!busy" :aria-pressed="!selected" @click="select('')"><AppIcon name="documents" /> Все документы</button>
          <button v-for="doc in docs" :key="doc.id" :disabled="!!busy" :aria-pressed="doc.id === selected" @click="select(doc.id)">
            <AppIcon name="file" />
            <span>{{ doc.title }}<small>{{ doc.encoder === 'lexical' ? 'Текст' : 'E5 + текст' }} · Версия {{ doc.version }} · {{ doc.count }} фр.</small></span>
          </button>
        </div>
        <button v-if="docs.length < 20 && !docs.some(d => d.title === example.title)" class="text-button" :disabled="!!busy" @click="importer?.open(example)">Открыть пример <AppIcon name="arrow" /></button>
        <button v-if="docs.length < 20 && !docs.some(d => d.title === auditExample.title)" class="text-button" :disabled="!!busy" @click="importer?.open(auditExample)"><AppIcon name="sales" /> Пример аудита</button>
      </aside>

      <div class="desk">
        <section class="surface console">
          <div class="section-heading">
            <h2>{{ current?.title || (subset.length ? 'Поиск по выборке' : 'Все документы') }}</h2>
            <button v-if="current" class="remove" :disabled="!!busy" @click="remove(current)">Удалить</button>
          </div>
          <div v-if="current" class="revision">
            <small>Версия {{ current.version }} · {{ new Date(current.indexed_at).toLocaleDateString('ru') }}</small>
            <button class="text-button" :disabled="!!busy" @click="importer?.replace(current)">Загрузить новую версию</button>
          </div>
          <details v-else-if="docs.length > 1" class="filter">
            <summary>{{ subset.length ? 'Выбрано документов · ' + subset.length : 'Ограничить поиск по документам' }}</summary>
            <small>Выберите от 2 до 6 документов или снимите все отметки для поиска по всей базе.</small>
            <label v-for="doc in docs" :key="doc.id">
              <input type="checkbox" :checked="subset.includes(doc.id)" :disabled="!!busy || (subset.length >= 6 && !subset.includes(doc.id))"
                     @change="changeSubset(subset.includes(doc.id) ? subset.filter(id => id !== doc.id) : [...subset, doc.id])" />
              {{ doc.title }}
            </label>
          </details>
          <form @submit.prevent="ask(false)">
            <input v-model="prompt" aria-label="Вопрос по документам" :disabled="!!busy" maxlength="600" placeholder="Что найти в документах?" />
            <button class="button primary" aria-label="Задать вопрос" :disabled="!!busy || !prompt.trim() || subset.length === 1"><AppIcon name="send" /></button>
          </form>
          <button v-if="regulations.length === 2 && !response?.conflict" class="hint" :disabled="!!busy" @click="compareReturns">Сравнить сроки проверки возврата в двух документах →</button>
          <button v-else-if="current?.title === example.title && !prompt" class="hint" :disabled="!!busy" @click="prompt = example.question">{{ example.question }}</button>
          <div class="actions">
            <button v-if="current" class="button primary" :disabled="!!busy" @click="studio?.open()"><AppIcon name="grid" /> Модели процессов</button>
            <button class="button quiet" :disabled="!!busy || !current" @click="ask(true)"><AppIcon name="network" /> Анализ и схема</button>
            <button class="button dark" :disabled="!!busy || !current" @click="audit"><AppIcon name="sales" /> Аудит затрат</button>
            <RouterLink v-if="current" class="text-button" :to="{path:'/copilot',query:{document:current.id}}"><AppIcon name="copilot" /> Копилот</RouterLink>
            <small v-if="!current">Для анализа выберите один документ</small>
          </div>
        </section>

        <section v-if="busy" class="surface loading" role="status"><i />{{ busy }}</section>
        <BusinessAudit v-else-if="report" :report="report" :document-title="current?.title" />
        <article v-else-if="response" class="surface result">
          <div class="badges">
            <span>{{ method[response.search] }}</span><span>{{ engine[response.provider] }}</span>
            <ModelTiming :result="response" />
            <small>Фрагментов {{ response.sources.length }} из {{ response.total }}</small>
          </div>
          <h3>{{ question || (excerpts ? 'Выдержки из документа' : 'Результаты анализа') }}</h3>
          <p v-if="!question && response.sources.length < response.total" class="caution">Обзор по выборке. Между фрагментами могут быть другие этапы.</p>
          <p v-if="response.conflict" class="conflict" role="status">В документах разные значения. Уточните у владельца процесса, какое правило действует.</p>
          <p v-for="(claim, i) in response.claims" :key="i" class="claim">
            {{ claim.text }} <button :aria-label="'К источнику ' + claim.source" @click="cite(claim.source)">{{ claim.source }}</button>
          </p>
          <p v-if="!response.claims.length && !response.steps.length">Не удалось подтвердить ответ. Уточните вопрос или выберите другой документ.</p>
          <ProcessFlow v-if="response.steps.length" :steps="response.steps" :title="excerpts ? 'Фрагменты по порядку' : 'Схема процесса'" @cite="cite" />
          <p v-else-if="!question && response.claims.length">Не удалось выделить этапы процесса.</p>
          <section v-if="response.sources.length" ref="sourcePanel" class="sources">
            <strong>Источники</strong>
            <div v-for="(source, i) in response.sources" :key="i" class="source" :class="{ open: citation === i+1 }">
              <button :aria-expanded="citation === i+1" @click="citation = citation === i+1 ? 0 : i+1">
                <b>{{ i + 1 }}</b><span>{{ source.title }}<small>{{ source.location }} · Версия {{ source.version }} · Фрагмент {{ source.seq }}</small></span>
                <AppIcon :name="citation === i+1 ? 'close' : 'plus'" :size="17" />
              </button>
              <p v-if="citation === i+1">{{ source.text }}</p>
            </div>
          </section>
        </article>
        <p v-else class="footnote"><AppIcon name="lock" :size="16" /> Вопрос и найденные фрагменты могут передаваться провайдеру ИИ. Сверяйте выводы с источниками.</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.revision { display:flex; gap:12px; flex-wrap:wrap; align-items:center; margin-top:6px; font-size:.85rem }
.filter { margin-top:10px; font-size:.9rem }
.filter summary { cursor:pointer; color:var(--primary); padding:6px 0 }
.filter label { display:flex; gap:10px; align-items:center; margin-top:8px }
.filter input { width:17px; height:17px; flex:none }
.conflict { padding:12px; background:#fff3dc; color:#804309; border-radius:12px; font-weight:650 }
.guide { background: linear-gradient(110deg, #f8fbff, #e6eeff); display:flex; gap:14px; align-items:center; flex-wrap:wrap }
.guide div { flex: 1 1 320px; min-width: 0; overflow-wrap:anywhere }
.guide small { color:var(--primary); font-weight:750 }
.guide h2 { font-size:1.13rem; margin:5px 0 }
.guide p { color:var(--muted); font-size:.88rem; max-width:66ch }

.welcome { display: grid; grid-template-columns: 2fr 3fr; align-items: center; gap: clamp(24px, 3vw, 52px); padding: clamp(22px, 3.2vw, 54px); background: radial-gradient(ellipse at 0 0, #e0ebff, transparent 65%), white }
.kicker, .actions, .badges, .loading { display: flex; align-items: center; gap: 10px; flex-wrap: wrap }
.kicker { font-size: .86rem; font-weight: 750; color: var(--primary) }
.lead h2 { margin: 20px 0 14px; font-size: clamp(27px, 2.45vw, 40px); line-height: 1.16 }
.lead p { max-width: 46ch }
.lead button { margin: 26px 0 12px }
.lead .audit-demo { margin-left: 12px }
.lead small, .doc-list small, .source small { display: block }
.library { display: grid; grid-template-columns: minmax(232px, 26%) minmax(0,1fr); align-items: start; gap: var(--gap) }
.documents { padding: 14px }
.documents .section-heading { padding: 6px 9px 15px }
.documents > button { padding: 6px 10px }
.mobile-docs { display: none }
.doc-list { display: grid; gap: 5px; max-height: 65vh; overflow: auto; padding: 4px }
.doc-list button { display: flex; text-align: left; align-items: center; padding: 14px 12px; gap: 11px; font-weight: 700; font-size: .9rem; border-radius: 14px }
.doc-list button:hover, .source:hover { background: #f5f8fc }
.doc-list button[aria-pressed=true] { color: var(--primary); background: var(--tint) }
.doc-list small, .source small { margin-top: 3px }
.desk { display: grid; gap: 16px; grid-template-columns: minmax(0,1fr) }
.console { background: linear-gradient(133deg,#f1f6ff,white 72%) }
.console h2 { flex: 1 }
.remove { padding: 8px; color: var(--muted); font-size: .83rem }
.remove:hover { color: var(--danger) }
.console form { display: flex; align-items: center; gap: 8px; margin: 18px 0 0; border-radius: 18px; background: white; border: 1px solid #afbfde; padding: 5px; box-shadow: var(--shadow) }
.console form:focus-within { border-color: var(--primary) }
.console form input { box-shadow: none; border: 0; background: transparent; outline: none; flex: 1 }
.console form button { padding: 12px 15px; border-radius: 14px }
.hint { color: var(--primary); margin-top: 10px; font-size: .84rem; text-align: left }
.actions { margin-top: 18px }
.actions small { flex: 1 1 160px }
.footnote { font-size: .83rem; margin-inline: 8px }
.badges { margin-bottom: 16px; gap: 8px }
.badges span { background: #edf4ff; color: var(--depth); font-weight: 700; font-size: .76rem; border-radius: 10px; padding: 5px 9px }
.badges span + span { background: #e6f7f1; color: #0c664d }
.result h3 { margin-bottom: 14px }
.result p { margin-top: 10px }
.claim { color: #26354d }
.caution { color: var(--warning); font-size: .85rem }
.claim button, .source b { display: inline-grid; place-items: center; line-height: 1; background: #e4edff; color: var(--primary); font-weight: 750; font-size: .82rem; width: 25px; height: 25px; border-radius: 8px }
.claim button:hover { color: white; background: var(--primary) }
.sources { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--line) }
.source { margin-top: 6px; border-radius: 13px }
.source.open { background: #f1f6ff }
.source button { width: 100%; padding: 10px; display: grid; grid-template-columns: auto 1fr auto; gap: 12px; text-align: left; align-items: center; font-size: .88rem; font-weight: 680 }
.source p { padding: 0 15px 16px; white-space: pre-wrap; font-size: .91rem; color: #24395a }
.loading i { height: 20px; width: 20px; border: 2px solid #dce5fc; border-top-color: var(--primary); border-radius: 50%; animation: spin 1s linear infinite }
@keyframes spin { to { transform: rotate(360deg) } }
@media (max-width: 1080px) {
  .welcome, .library { grid-template-columns: minmax(0,1fr) }
  .doc-list { display: none }
  .mobile-docs { display: block; margin-top: 6px; text-overflow: ellipsis }
  .documents .section-heading { padding-bottom: 5px }
}
@media (max-width: 540px) {
  .console, .result, .welcome { padding: 16px }
  .actions button { width: 100% }
  .actions small { text-align: center }
  .console h2 { font-size: 19px }
  .console form input { padding-inline: 7px; font-size: .9rem }
}
</style>

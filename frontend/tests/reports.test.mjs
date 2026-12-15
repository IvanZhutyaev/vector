import test from 'node:test'
import assert from 'node:assert/strict'
import { unzipSync, strFromU8 } from 'fflate'
import { getDocument } from 'pdfjs-dist/legacy/build/pdf.mjs'
import { managementDemo } from '../src/services/managementDemo.ts'
import { measure } from '../src/services/management.ts'
import { demoCosts } from '../src/services/economics.ts'
import { portfolio } from '../src/services/finance.ts'
import { financeReport, managementReport } from '../src/services/reports/model.ts'
import { render as excel } from '../src/services/reports/excel.ts'
import { render as word } from '../src/services/reports/word.ts'
import { render as pdf } from '../src/services/reports/pdf.ts'

const clock=new Date('2026-01-03T00:00:00Z')
const demo=managementDemo(clock)
const priorities=demo.opportunities.map(measure)
const selected=priorities.filter(p=>p.saved && p.data.label!=='Склад').map(p=>p.key)
const management=months=>managementReport(demo,demo.history.slice(-months),priorities,selected,demoCosts(),true)
const plan={
  title:'План цеха',start:'2026-03',rate:15,budget:180000,spread:20,
  projects:[{name:'Склад',source:'Аудит · Ведомость',hours:100,...demoCosts()}],
}
const ledger=[{month:0,benefit:0,cost:190000},{month:2,benefit:0,cost:10000}]
const finance=(baseline=plan,entries=ledger)=>financeReport('Мастерская',baseline,entries,false,'План · версия 2',clock)
const section=(report,sheet)=>report.sections.find(s=>s.sheet===sheet).rows
const unpack=async blob=>unzipSync(new Uint8Array(await blob.arrayBuffer()))

test('Management reports follow the selected months, sources and forecast checkboxes',()=>{
  const report=management(3)
  assert.equal(report.period,'2025-11 — 2026-01 · UTC')
  assert.equal(section(report,'История').length,3)
  assert.equal(section(report,'Результаты')[3][1],1215000)
  assert.equal(section(report,'Приоритеты')[0][6],'Нет')
  assert.equal(section(report,'Приоритеты').at(-1)[5],null)
  assert.match(section(report,'Источники')[0][1],/Нагрузка отделов за месяц · Раздел 1/)
  assert.match(section(report,'Источники').at(-1)[1],/Диагностика/)
  assert.equal(section(report,'Прогноз')[0][1],80)
  assert.equal(section(report,'Прогноз')[2][3],84000)
  const none=managementReport(demo,[],priorities,[],demoCosts(),false)
  assert.ok(!none.sections.some(s=>s.sheet==='Прогноз'))
  assert.match(none.lead,/выберите процессы/)
})

test('All scenarios agree with the finance page. Blank months and measured zeros stay distinct',()=>{
  const report=finance()
  const scenarios=section(report,'Сценарии')
  scenarios.forEach((s,i)=>assert.equal(s[3],portfolio(plan.projects,plan,i).npv))
  assert.equal(report.balances[12],scenarios[1][3])
  assert.equal(section(report,'План и факт')[1][4],null)
  assert.equal(section(report,'План и факт')[2][2],0)
  assert.deepEqual(section(report,'Отклонения')[1].slice(1),[-149000,-200000,-51000])
  assert.throws(()=>finance(plan,[{month:1,cost:'',benefit:0}]),/расходы/)
  assert.throws(()=>finance({...plan,budget:0}),/бюджет/)
  assert.throws(()=>finance({...plan,projects:[]}),/состав/)
  assert.ok(!finance(plan,[]).sections.some(s=>s.sheet==='Отклонения'))
})

test('Annual PDF has searchable Cyrillic, source locations and demo identification on each page',async()=>{
  for (const report of [management(12),finance()]) {
    const task=getDocument({data:new Uint8Array(await (await pdf(report)).arrayBuffer())})
    try {
      const file=await task.promise
      assert.equal(file.numPages,2)
      const pages=[]
      for(let i=1;i<=file.numPages;i++){
        const items=(await (await file.getPage(i)).getTextContent()).items
        const text=items.map(v=>v.str).join('').replace(/\s+/gu,'')
        assert.equal(text.includes('УЧЕБНЫЕДАННЫЕ'),report.demo)
        pages.push(text)
      }
      if(report.demo){
        assert.match(pages[0],/2785000₽/)
        assert.match(pages[1],/Нагрузкаотделовзамесяц·Раздел1/)
        assert.match(pages[1],/84000/)
      } else {
        assert.match(pages[0],/165156₽/)
        assert.match(pages[1],/-51000/)
        assert.match(pages[1],/НакопленныйNPV/)
      }
    } finally { await task.destroy() }
  }
})

test('Word exports editable tables and repeated headings, with XML-safe source names',async()=>{
  const p={...plan,projects:[{...plan.projects[0],source:'<Документ> & контроль\u0003'}]}
  const report=finance(p)
  const files=await unpack(await word(report))
  const xml=strFromU8(files['word/document.xml'])
  assert.match(xml,/&lt;Документ&gt; &amp; контроль/)
  assert.doesNotMatch(xml,/\u0003/)
  assert.equal(xml.match(/<w:tbl>/g).length,report.sections.length)
  assert.match(xml,/w:tblHeader/)
  assert.match(xml,/План и факт по месяцам/)
  assert.match(strFromU8(files['word/header1.xml']),/версия 2/)
})

test('Excel stores user-provided formulas as text and restricts calculations to the editable sheet',async()=>{
  const p={...plan,projects:[{...plan.projects[0],name:'=1+2',source:'+SUM(A1:A5)'}]}
  const files=await unpack(await excel(finance(p)))
  const strings=strFromU8(files['xl/sharedStrings.xml'])
  assert.match(strings,/=1\+2/)
  assert.match(strings,/\+SUM\(A1:A5\)/)
  assert.match(strFromU8(files['xl/workbook.xml']),/Расчёт/)
  const sheets=Object.keys(files).filter(k=>/^xl\/worksheets\/sheet\d+\.xml$/.test(k)).sort()
  const calculation=strFromU8(files[sheets.pop()])
  assert.match(calculation,/<f>B5\*C5\*D5\/100-F5<\/f>/)
  assert.match(calculation,/<f>IF\(\$B\$3=0,H5,PV\(/)
  for(const name of sheets) assert.doesNotMatch(strFromU8(files[name]),/<f>/)
  assert.match(strFromU8(files['xl/worksheets/sheet7.xml']),/<v>-51000<\/v>/)
  const demoFiles=await unpack(await excel(management(3)))
  assert.match(strFromU8(demoFiles['xl/sharedStrings.xml']),/Учебные данные/)
  assert.match(strFromU8(demoFiles['xl/worksheets/sheet2.xml']),/<v>1215000<\/v>/)
})

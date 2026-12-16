import writeExcelFile, { type CellObject, type Row, type Sheet } from 'write-excel-file/universal'
import { clean, stamp, type Report, type Section, type Value } from './model.ts'

const navy='#152B52', blue='#234FD1'
const decimals='#,##0.00;[Red](#,##0.00);0.00'
type CellStyle = Omit<CellObject, 'value' | 'type'>

function text(value:string, style:CellStyle={}):CellObject {
  // Always encode external strings, including names starting with "=" or "+", as literal cells.
  return {wrap:true,alignVertical:'center',textColor:navy,...style,value:clean(value),type:String}
}
function number(value:number,style:CellStyle={}):CellObject {
  const format=Number.isInteger(value)?'#,##0;[Red](#,##0);0':Math.abs(value)<0.01?'0.00E+00':decimals
  return {alignVertical:'center',textColor:navy,format,...style,value,type:Number}
}
const title=(s:string,n:number):Row=>[text(s,{columnSpan:n,backgroundColor:navy,textColor:'#FFFFFF',fontSize:14,fontWeight:'bold',height:32,indent:1}), ...Array(n-1).fill(null)]
const header=(labels:string[])=>labels.map(v=>text(v,{backgroundColor:blue,textColor:'#FFFFFF',height:34,fontWeight:'bold'}))
function row(values:Value[], i:number):Row {
  const style={backgroundColor:i%2?'#FFFFFF':'#EFF4FC'}
  return values.map(v=>v===null?null:typeof v==='string'?text(v,style):number(v,style))
}
function snapshot(s:Section):Sheet<Blob> {
  const n=s.headers.length
  const data:Row[]=[title(s.title,n),header(s.headers),...s.rows.map(row)]
  if (s.note) data.push([text(s.note,{columnSpan:n,height:55,textColor:'#445877'}),...Array(n-1).fill(null)])
  return {
    sheet:s.sheet, data, columns:s.widths.map(w=>({width:Math.max(20,w*1.14)})),
    orientation:'landscape',stickyRowsCount:2,showGridLines:false,
  }
}
function calculator(plan:NonNullable<Report['calculator']>):Sheet<Blob> {
  const input=(v:number)=>number(v,{format:decimals,textColor:'#1344C9',backgroundColor:'#EAF2FF'})
  // Formula addresses derive only from the fixed layout and project index.
  const formula=(value:string):CellObject=>({type:'Formula',value,format:decimals,alignVertical:'center'})
  const rows=plan.projects.map((p,i)=>{
    const r=5+i
    return [text(p.name),input(+p.hours),input(+p.hourly),input(+p.conversion),input(+p.upfront),input(+p.monthly),
      formula('B'+r+'*C'+r+'*D'+r+'/100-F'+r),formula('12*G'+r+'-E'+r),
      formula('IF($B$3=0,H'+r+',PV((1+$B$3/100)^(1/12)-1,12,-G'+r+')-E'+r+')')]
  })
  const total=['E','F','G','H','I'].map(c=>formula('SUM('+c+'5:'+c+(4+rows.length)+')'))
  return {
    sheet:'Расчёт',showGridLines:false,stickyRowsCount:4,orientation:'landscape',
    columns:[32,15,16,14,21,21,21,21,21].map(width=>({width})),
    data:[
      title('Расчёт базового сценария на 12 месяцев',9),
      [text('Меняйте голубые ячейки. Доля и ставка задаются в процентах. Остальные листы сохраняют исходные значения отчёта.',{columnSpan:9,height:32}),...Array(8).fill(null)],
      [text('Дисконт за год, %',{height:26}),input(+plan.rate)],
      header(['Проект','Резерв, ч/мес.','Ставка, ₽/ч','Доля, %','Внедрение, ₽','Поддержка, ₽/мес.','Эффект, ₽/мес.','За год, ₽','NPV, ₽']),
      ...rows,[text('Итого',{fontWeight:'bold',height:26}),null,null,null,...total],
    ],
  }
}

export function render(r:Report) {
  const overview:Sheet<Blob>={
    sheet:'Обзор',showGridLines:false,columns:[{width:30},{width:82}],
    data:[
      title('Вектор     /     '+r.title,2),
      [text('Компания'),text(r.company,{fontWeight:'bold'})],
      [text('Период'),text(r.period)],
      [text('Статус и дата'),text(stamp(r),{textColor:r.demo?'#985400':blue})],
      [text('Итог'),text(r.lead,{height:67,backgroundColor:'#EFF4FC'})],
      header(['Лист','Содержание']),
      ...r.sections.map((s,i)=>row([s.sheet,s.title],i)),
      ...(r.calculator?[row(['Расчёт','Редактируемая модель базового сценария'],r.sections.length)]:[]),
    ],
  }
  const sheets=[overview,...r.sections.map(snapshot)]
  if (r.calculator) sheets.push(calculator(r.calculator))
  return writeExcelFile(sheets).toBlob()
}

import pdfMake from 'pdfmake/build/pdfmake.js'
import fonts from 'pdfmake/build/vfs_fonts.js'
import type { Content, TableCell, TDocumentDefinitions } from 'pdfmake/interfaces'
import { rub } from '../economics.ts'
import { displayDate } from '../management.ts'
import { clean, display, type Report, type Section } from './model.ts'

pdfMake.addVirtualFileSystem(fonts)
const navy='#152B52', blue='#234FD1', muted='#465D78'
function table(s:Section, padding:number):Content[] {
  const numeric=s.headers.map((_,c)=>s.rows.some(row=>typeof row[c]==='number'))
  const heading:TableCell[]=[{text:s.title,colSpan:s.headers.length,bold:true,fontSize:13,
    color:navy,margin:[0,7,0,2]},...s.headers.slice(1).map(()=>'')]
  const body:TableCell[][]=[heading,...[s.headers,...s.rows].map((row,i)=>row.map((v,c):TableCell=>({
    text:display(v).replaceAll('\u00a0',' '), alignment:numeric[c]?'right':'left',
    color:i===0?'#FFFFFF':navy, bold:i===0 || c===0,
    fontSize:i===0?8.2:9, lineHeight:1.13,
    fillColor:i===0?navy:i%2?'#EFF4FC':'#FAFBFE',
  })))]
  const block:Content={
    pageBreak:s.newPage?'before':undefined,
    table:{headerRows:2,keepWithHeaderRows:1,dontBreakRows:true,widths:s.widths.map(w=>w+'%'),body},
    layout:{hLineWidth:()=>0,vLineWidth:()=>0,paddingTop:()=>padding,paddingBottom:()=>padding,
      paddingLeft:()=>5,paddingRight:()=>5},
  }
  return s.note ? [block,{text:clean(s.note),color:muted,fontSize:8.5,lineHeight:1.18,margin:[0,6,0,0]}] : [block]
}

function chart(series:number[]):Content {
  const high=Math.max(0,...series), low=Math.min(0,...series)
  const y=(v:number)=>6+(high-v)*79/(high-low||1)
  const points=series.map((v,i)=>({x:4+42.8*i,y:y(v)}))
  const crossing=series.findIndex(v=>v>=0)
  const caption=crossing<0?'За год NPV остаётся отрицательным.':
    crossing===0?'При старте нет вложений.':'NPV становится неотрицательным в месяце № '+crossing+'.'
  return {unbreakable:true, stack:[
    {text:'Накопленный NPV базового сценария',fontSize:13,bold:true,margin:[0,18,0,6]},
    {text:'Пунктир обозначает ноль. '+caption,fontSize:9,color:muted,margin:[0,0,0,6]},
    {canvas:[
      {type:'rect',x:0,y:0,w:523,h:91,color:'#F5F8FE'},
      {type:'line',x1:0,x2:523,y1:y(0),y2:y(0),lineWidth:1,lineColor:muted,dash:{length:4,space:3}},
      {type:'polyline',points,lineWidth:2,lineColor:blue},
      ...points.map(({x,y})=>({type:'ellipse' as const,x,y,r1:2.6,r2:2.6,color:blue})),
    ]},
    {columns:[0,6,12].map(i=>({text:(i?'Месяц '+i:'Внедрение')+' · '+rub(series[i]!),
      alignment:i===0?'left' as const:i===6?'center' as const:'right' as const})),fontSize:9,margin:[0,5,0,0]},
  ]}
}

export async function render(report: Report) {
  let dense=report.denseSummary
  const sections=report.sections.flatMap(section=>{
    if (section.newPage) dense=false
    return table(section,dense?1.9:4)
  })
  const pdf:TDocumentDefinitions={
    info:{title:report.title,author:'Вектор'},
    pageSize:'A4',pageMargins:[36,57,36,49],
    defaultStyle:{font:'Roboto',fontSize:10,color:navy},
    header:()=>({
      margin:[36,24,36,0],columns:[
        {text:'ВЕКТОР    /    '+report.state.toUpperCase(),bold:true,color:blue,fontSize:9,width:'*'},
        {text:(report.demo?'УЧЕБНЫЕ ДАННЫЕ     ·     ':'')+displayDate(report.date),
          alignment:'right',bold:true,color:report.demo?'#985400':muted,fontSize:9,width:'auto'},
      ],
    }),
    footer:(page,count)=>({
      margin:[36,14,36,0],fontSize:9,color:muted,
      columns:[{text:report.title+'     /     '+report.period},{text:page+'   /   '+count,alignment:'right',width:60}],
    }),
    content:[
      {text:report.title,bold:true,fontSize:23,characterSpacing:-0.4},
      {text:clean(report.company)+'     /     '+report.period,color:muted,fontSize:11,margin:[0,5,0,12]},
      {table:{widths:['*'],body:[[{text:report.lead,bold:true,fontSize:11.5,lineHeight:1.28,color:'#183D96',fillColor:'#EBF1FF',margin:[12,8,12,8]}]]},layout:'noBorders'},
      ...sections,
      ...(report.balances?[chart(report.balances)]:[]),
    ],
  }
  return pdfMake.createPdf(pdf).getBlob()
}

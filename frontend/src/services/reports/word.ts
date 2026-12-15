import {
  AlignmentType, BorderStyle, Document, Footer, Header, HeadingLevel, Packer, PageNumber, Paragraph,
  Table, TableCell, TableLayoutType, TableRow, TextRun, WidthType,
} from 'docx'
import { clean, display, stamp, type Report, type Section } from './model.ts'

const navy='152B52', blue='234FD1', muted='465D78'
const none={style:BorderStyle.NONE,size:0,color:'FFFFFF'}
const width=10200
function table(s:Section) {
  const widths=s.widths.map(w=>w*width/100)
  const numeric=s.headers.map((_,c)=>s.rows.some(row=>typeof row[c]==='number'))
  const rows=[s.headers,...s.rows].map((row,i)=>new TableRow({
    tableHeader:i===0,cantSplit:true,
    children:row.map((v,c)=>new TableCell({
      width:{size:widths[c]!,type:WidthType.DXA},
      shading:{fill:i===0?navy:i%2?'EFF4FC':'FAFBFE'},
      children:[new Paragraph({
        alignment:numeric[c]?AlignmentType.RIGHT:AlignmentType.LEFT,
        spacing:{before:0,after:0},keepNext:i===0,
        children:[new TextRun({text:display(v).replaceAll('\u00a0',' '),size:i===0?16:18,
          color:i===0?'FFFFFF':navy,bold:i===0||c===0})],
      })],
    })),
  }))
  return [
    new Paragraph({heading:HeadingLevel.HEADING_1,pageBreakBefore:s.newPage,keepNext:true,
      spacing:{before:210,after:95},children:[new TextRun({text:s.title,bold:true,size:26,color:navy})]}),
    new Table({rows,columnWidths:widths,width:{size:width,type:WidthType.DXA},layout:TableLayoutType.FIXED,
      margins:{top:65,bottom:65,left:85,right:85},
      borders:{top:none,bottom:none,left:none,right:none,insideHorizontal:none,insideVertical:none}}),
    ...(s.note?[new Paragraph({spacing:{before:90,after:0},
      children:[new TextRun({text:clean(s.note),color:muted,size:17})]})]:[]),
  ]
}

export function render(report:Report) {
  const doc=new Document({
    title:report.title,creator:'Вектор',
    styles:{default:{document:{run:{font:'Arial',size:20,color:navy}}}},
    sections:[{
      properties:{page:{size:{width:11906,height:16838},margin:{top:1100,bottom:1000,left:853,right:853,header:490,footer:460}}},
      headers:{default:new Header({children:[new Paragraph({children:[
        new TextRun({text:'ВЕКТОР     /     '+stamp(report),bold:true,size:18,color:blue}),
      ]})]})},
      footers:{default:new Footer({children:[new Paragraph({alignment:AlignmentType.RIGHT,children:[
        new TextRun({children:[report.title+'     /     ',PageNumber.CURRENT,' из ',PageNumber.TOTAL_PAGES],size:17,color:muted}),
      ]})]})},
      children:[
        new Paragraph({heading:HeadingLevel.TITLE,spacing:{after:100},children:[
          new TextRun({text:report.title,color:'000000',size:44,bold:true}),
        ]}),
        new Paragraph({spacing:{after:170},children:[new TextRun({text:clean(report.company)+'     /     '+report.period,color:muted})]}),
        new Paragraph({spacing:{after:60},children:[new TextRun({text:report.lead,bold:true,color:blue,size:23})]}),
        ...report.sections.flatMap(table),
      ],
    }],
  })
  return Packer.toBlob(doc)
}

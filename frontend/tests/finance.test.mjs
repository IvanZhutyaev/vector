import test from 'node:test'
import assert from 'node:assert/strict'
import { portfolio, pick, reconcile, actualRows, exportFinance, sourceProjects, monthName } from '../src/services/finance.ts'
import { managementDemo } from '../src/services/managementDemo.ts'

const rule={budget:250000,rate:15,spread:20}
const warehouse={name:'Склад',source:'Север',hours:100,hourly:900,conversion:50,monthly:14000,upfront:180000}
const close = (x,y) => assert.ok(Math.abs(x-y)<1e-6, String(x)+' vs '+y)

test('effective annual discount reconciles independently with a monthly annuity',()=>{
  const result=portfolio([warehouse],rule)
  const monthly=Math.pow(1.15,1/12)-1
  const independently=-180000+31000*(1-1/1.15)/monthly
  close(result.npv,independently)
  assert.equal(result.annual,192000)
  assert.equal(result.balances[0],-180000)
  close(result.balances[12],independently)
  assert.equal(portfolio([warehouse],{...rule,rate:0}).npv,192000)
  assert.equal(portfolio([warehouse],rule,0).net,22000)
  assert.equal(portfolio([warehouse],rule,2).net,40000)
  assert.equal(portfolio([{...warehouse,conversion:95}],rule,2).benefit,90000)
  assert.equal(portfolio([{...warehouse,hours:''}],rule),null)
  assert.equal(portfolio([warehouse],{...rule,rate:-1}),null)
})
test('unprofitable projects and missing inputs are not automatic investments',()=>{
  const bad={...warehouse,conversion:0}
  const value=portfolio([bad],rule)
  assert.equal(value.annual,-348000)
  assert.ok(value.npv<0 && value.payback===null)
  assert.deepEqual(pick([bad,{...warehouse,upfront:''}],rule).indices,[])
  assert.deepEqual(pick([{...warehouse,upfront:0}],{...rule,budget:0}).indices,[0])
  assert.equal(pick([warehouse],{...rule,budget:''}),null)
  assert.equal(portfolio([warehouse,{...warehouse,name:'  СКЛАД '}],rule),null)
})
test('combination beats a single expensive option, names are exclusive, no fractional overspend',()=>{
  const list=[{...warehouse,upfront:160000}, ...['Два','Три'].map(name=>({...warehouse,name,upfront:100000,hours:75}))]
  assert.deepEqual(pick(list,{...rule,budget:200000}).indices,[1,2])
  assert.deepEqual(pick([warehouse,{...warehouse,name:'склад',upfront:150000}],{...rule,budget:500000}).indices,[1])
  const small=list.map((p,i)=>({...p,upfront:[0.31,0.1,0.2][i]}))
  assert.deepEqual(pick(small,{...rule,budget:0.3}).indices,[1,2])
})
test('optimizer agrees with exhaustive search including ties and excluded alternatives',()=>{
  let seed=5
  const rand=()=> (seed=seed*16807%2147483647)%100
  for(let trial=0;trial<40;trial++){
    const settings={...rule,budget:rand()*2000}
    const rows=Array.from({length:8},(_,i)=>({...warehouse,name:String(i%6),hours:rand(),upfront:rand()*1000}))
    const result=pick(rows,settings)
    assert.ok(result.exact)
    let best=0
    for(let n=1;n<256;n++){
      const p=portfolio(rows.filter((_,i)=>n&(1<<i)),settings)
      if(p && p.upfront<=settings.budget) best=Math.max(best,p.npv)
    }
    const selected=portfolio(result.indices.map(i=>rows[i]),settings)
    close(selected?.npv??0,best)
    assert.ok(!selected || selected.upfront<=settings.budget)
  }
})
test('unreported months are absent, zero is real and costs are compared only for matched periods',()=>{
  const base=portfolio([warehouse],rule)
  const rows=actualRows([{month:0,cost:190000,benefit:0},{month:2,cost:10000,benefit:0}])
  const r=reconcile(base,rule.rate,rows)
  assert.deepEqual([r.months,r.measured,r.planned,r.actual],[1,2,-149000,-200000])
  assert.deepEqual([r.plannedBenefit,r.actualBenefit],[45000,0])
  close(r.actualPV,-190000-10000/Math.pow(1.15,2/12))
  assert.equal(r.rows[1].delta,null)
  assert.equal(r.rows[2].delta,-41000)
  rows[1].benefit=0
  assert.ok(reconcile(base,rule.rate,rows).invalid)
  assert.match(monthName('2026-12',2),/2027/)
})
test('finance export quotes untrusted titles and does not fabricate missing figures',()=>{
  const candidates=sourceProjects([],managementDemo().opportunities)
  assert.equal(candidates[0].hours,100)
  assert.equal(candidates.at(-1).hours,'')
  const baseline={...rule,start:'2026-01',title:'=title',projects:[{...warehouse,source:'@link'}]}
  const csv=exportFinance(baseline,[],true)
  assert.match(csv,/'=title/)
  assert.match(csv,/'@link/)
  assert.match(csv,/192000/)
  assert.doesNotMatch(csv,/Сопоставимые периоды/)
})

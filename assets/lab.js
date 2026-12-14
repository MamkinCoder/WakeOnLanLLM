function estimateCost(input,output,inputRate,outputRate){return (input*inputRate+output*outputRate)/1000000}
function estimateRange(input,output,rates,biggest){
  const price=(a,b)=>estimateCost(input,output,Number(a),Number(b))
  const low=price(rates.inputPrice,rates.outputPrice)
  const high=rates.longInputPrice&&(rates.rangeAlways==='true'||biggest>Number(rates.longThreshold||100000))?price(rates.longInputPrice,rates.longOutputPrice):null
  return {low,high}
}

const lab=document.querySelector('.lab-panel')

if(lab){
  const status=lab.querySelector('#lab-status')
  const fields=Object.fromEntries([...lab.querySelectorAll('[data-lab]')].map(el=>[el.dataset.lab,el]))
  const number=new Intl.NumberFormat('ru-RU')
  const format=value=>Number.isFinite(value)?number.format(value):'—'
  const memory=(used,total)=>Number.isFinite(used)&&Number.isFinite(total)?(used/1073741824).toFixed(1)+' / '+(total/1073741824).toFixed(1)+' ГиБ':'—'
  const set=(name,value)=>{fields[name].textContent=value}
  const template=document.querySelector('#prices-template')
  const tabs=[...lab.querySelectorAll('[role="tab"]')]
  const panels=[document.querySelector('#panel-pc'),document.querySelector('#panel-tide'),document.querySelector('#panel-cost')]
  const summary=(input,output)=>'Вход: '+format(input)+' · выход: '+format(output)+' · всего: '+format(input+output)+' токенов'
  function currency(value){return '$'+value.toLocaleString('en-US',{minimumFractionDigits:value<0.01?4:2,maximumFractionDigits:value<0.01?4:2})}
  function showPrices(holder,input,output,biggest){
    const content=template.content.cloneNode(true)
    for(const row of content.querySelectorAll('.price-row')){
      const {low,high}=estimateRange(input,output,row.dataset,biggest)
      row.querySelector('.price-value').textContent=high===null?currency(low):currency(low)+'–'+currency(high)
    }
    holder.replaceChildren(content)
  }
  function selectTab(index,focus){
    tabs.forEach((tab,i)=>{tab.setAttribute('aria-selected',String(i===index));tab.tabIndex=i===index?0:-1;panels[i].hidden=i!==index;panels[i].tabIndex=i===index?0:-1})
    if(focus)tabs[index].focus()
  }
  tabs.forEach((tab,index)=>{
    tab.addEventListener('click',()=>selectTab(index,false))
    tab.addEventListener('keydown',event=>{
      let next=index
      if(event.key==='ArrowRight')next=(index+1)%tabs.length
      else if(event.key==='ArrowLeft')next=(index+tabs.length-1)%tabs.length
      else if(event.key==='Home')next=0
      else if(event.key==='End')next=tabs.length-1
      else return
      event.preventDefault();selectTab(next,true)
    })
  })
  const dialog=document.querySelector('#person-cost-dialog')
  for(const button of document.querySelectorAll('.person-button')){
    button.addEventListener('click',()=>{
      const input=Number(button.dataset.prompt),output=Number(button.dataset.completion),biggest=Number(button.dataset.biggest)
      document.querySelector('#person-cost-title').textContent=button.dataset.personName+' · стоимость API'
      document.querySelector('#person-cost-summary').textContent=summary(input,output)
      showPrices(document.querySelector('#person-prices'),input,output,biggest)
      dialog.showModal()
    })
  }
  let busy=false
  async function refresh(){
    if(document.hidden||busy)return
    busy=true
    try{
      const response=await fetch('/lab/stats',{cache:'no-store'})
      if(!response.ok)throw new Error('unavailable')
      const data=await response.json()
      status.textContent=data.online?'Датчики на связи':'Датчики ПК недоступны'
      const pc=data.pc||{}
      set('gpu',Number.isFinite(pc.gpu_busy)?format(pc.gpu_busy)+'%':'—')
      set('vram',memory(pc.vram_used,pc.vram_total))
      set('ram',memory(pc.ram_used,pc.ram_total))
      set('cpu',Number.isFinite(pc.load_1m)?pc.load_1m.toFixed(2)+' / '+format(pc.cpu_cores)+' потоков':'—')
      set('uptime',Number.isFinite(pc.uptime_seconds)?Math.floor(pc.uptime_seconds/3600)+' ч '+Math.floor(pc.uptime_seconds%3600/60)+' мин':'—')
      const tide=data.tide
      document.querySelector('#tide-status').textContent=tide?'SmallTide на связи':'Модель выгружена или недоступна'
      set('experts',tide?format(tide.vram_resident_experts)+' / '+format(tide.total_experts):'—')
      set('hit',Number.isFinite(tide?.vram_hit_rate_pct)?tide.vram_hit_rate_pct.toFixed(1)+'%':'—')
      set('context',tide?format(tide.kv_pool_tokens)+' / '+format(tide.max_seq):'—')
      set('tide-vram',tide?.vram_pressure?(tide.vram_pressure.usage_mib/1024).toFixed(1)+' / '+(tide.vram_pressure.budget_mib/1024).toFixed(1)+' ГиБ':'—')
      const cache=tide?.prefix_cache
      set('cache',cache?format(cache.live_hits+cache.park_hits)+' / '+format(cache.misses):'—')
      set('disk',tide?format(tide.rescue_disk_reads):'—')
      set('draft',tide?.last_req?.spec_steps>0&&Number.isFinite(tide.last_req.tokens_per_step)?tide.last_req.tokens_per_step.toFixed(2):'—')
      set('lanes',tide?format(tide.lanes):'—')
      set('activity',format(data.active)+' / '+format(data.queued))
      set('requests',format(data.requests))
      set('tokens',format(data.prompt_tokens+data.completion_tokens))
      set('rate',data.last_rate>0?data.last_rate.toFixed(1):'—')
      document.querySelector('#lab-cost-summary').textContent=summary(data.prompt_tokens,data.completion_tokens)
      showPrices(document.querySelector('#lab-prices'),data.prompt_tokens,data.completion_tokens,data.biggest_prompt)
    }catch{
      status.textContent='Нет связи с лабораторией'
      for(const field of Object.values(fields))field.textContent='—'
    }finally{busy=false}
  }
  const details=lab.querySelector('.lab-map')
  const holder=lab.querySelector('.lab-map-frame')
  details.addEventListener('toggle',()=>{
    holder.replaceChildren()
    if(details.open){
      const frame=document.createElement('iframe')
      frame.title='Живая карта экспертов SmallTide'
      frame.sandbox='allow-scripts'
      frame.src='/lab/expert-map'
      holder.append(frame)
    }
  })
  refresh()
  setInterval(refresh,5000)
  document.addEventListener('visibilitychange',refresh)
}

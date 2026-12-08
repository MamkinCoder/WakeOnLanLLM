const lab=document.querySelector('.lab-panel')

if(lab){
  const status=lab.querySelector('#lab-status')
  const fields=Object.fromEntries([...lab.querySelectorAll('[data-lab]')].map(el=>[el.dataset.lab,el]))
  const number=new Intl.NumberFormat('ru-RU')
  const format=value=>Number.isFinite(value)?number.format(value):'—'
  const set=(name,value)=>{fields[name].textContent=value}
  let busy=false
  async function refresh(){
    if(document.hidden||busy)return
    busy=true
    try{
      const response=await fetch('/lab/stats',{cache:'no-store'})
      if(!response.ok)throw new Error('unavailable')
      const data=await response.json()
      status.textContent=data.online?'Приборы на связи':'Модель недоступна · данные станции сохранены'
      set('activity',format(data.active)+' / '+format(data.queued))
      set('requests',format(data.requests))
      set('tokens',format(data.prompt_tokens+data.completion_tokens))
      set('biggest',format(data.biggest_prompt))
      set('cached',format(data.cached_tokens))
      set('rate',data.last_rate>0?data.last_rate.toFixed(1):'—')
      set('first',data.first_token_seconds>0?data.first_token_seconds.toFixed(1)+' с':'—')
      const tide=data.online?data.tide:null
      set('experts',tide?format(tide.vram_resident_experts)+' / '+format(tide.total_experts):'—')
      set('hit',Number.isFinite(tide?.vram_hit_rate_pct)?tide.vram_hit_rate_pct.toFixed(1)+'%':'—')
      set('context',tide?format(tide.kv_pool_tokens)+' / '+format(tide.max_seq):'—')
      set('vram',tide?.vram_pressure?(tide.vram_pressure.usage_mib/1024).toFixed(1)+' / '+(tide.vram_pressure.budget_mib/1024).toFixed(1)+' ГиБ':'—')
      const cache=tide?.prefix_cache
      set('cache',cache?format(cache.live_hits+cache.park_hits)+' / '+format(cache.misses):'—')
      set('disk',tide?format(tide.rescue_disk_reads):'—')
      const draft=tide?.last_req
      set('draft',draft?.spec_steps>0&&Number.isFinite(draft.tokens_per_step)?draft.tokens_per_step.toFixed(2):'—')
      set('lanes',tide?format(tide.lanes):'—')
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
  setInterval(refresh,5000)
  document.addEventListener('visibilitychange',refresh)
  refresh()
}

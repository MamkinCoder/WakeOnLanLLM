const lab=document.querySelector('.lab-panel')

if(lab){
  const status=lab.querySelector('#lab-status')
  const fields=Object.fromEntries([...lab.querySelectorAll('[data-lab]')].map(el=>[el.dataset.lab,el]))
  const number=new Intl.NumberFormat('ru-RU')
  const format=value=>Number.isFinite(value)?number.format(value):'—'
  const memory=(used,total)=>Number.isFinite(used)&&Number.isFinite(total)?(used/1073741824).toFixed(1)+' / '+(total/1073741824).toFixed(1)+' ГиБ':'—'
  const set=(name,value)=>{fields[name].textContent=value}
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
      set('activity',format(data.active)+' / '+format(data.queued))
      set('requests',format(data.requests))
      set('tokens',format(data.prompt_tokens+data.completion_tokens))
      set('rate',data.last_rate>0?data.last_rate.toFixed(1):'—')
    }catch{
      status.textContent='Нет связи с лабораторией'
      for(const field of Object.values(fields))field.textContent='—'
    }finally{busy=false}
  }
  refresh()
  setInterval(refresh,5000)
  document.addEventListener('visibilitychange',refresh)
}

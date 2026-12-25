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
  const temp=value=>Number.isFinite(value)?value.toFixed(1)+' °C':'—'
  const mhz=value=>Number.isFinite(value)?format(value)+' МГц':'—'
  const watts=value=>Number.isFinite(value)?value.toFixed(0)+' Вт':'—'
  const percent=value=>Number.isFinite(value)?format(value*100)+'%':'—'
  const set=(name,value)=>{if(fields[name])fields[name].textContent=value}
  const template=document.querySelector('#prices-template')
  const tabs=[...lab.querySelectorAll('[role="tab"]')]
  const panels=[document.querySelector('#panel-pc'),document.querySelector('#panel-cost')]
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
  const restart=lab.querySelector('#restart-open')
  const restartDialog=lab.querySelector('#restart-dialog')
  const form=lab.querySelector('#restart-form')
  const feedback=lab.querySelector('#restart-status')
  restart.addEventListener('click',()=>restartDialog.showModal())
  lab.querySelector('#restart-cancel').addEventListener('click',()=>restartDialog.close())
  restartDialog.addEventListener('close',()=>form.reset())
  form.addEventListener('submit',async event=>{
    event.preventDefault()
    if(restart.disabled)return
    const body=new URLSearchParams(new FormData(form))
    restartDialog.close()
    restart.disabled=true
    feedback.textContent='Перезапускаем модель… Это может занять до двух минут.'
    try{
      const response=await fetch('/lab/restart',{method:'POST',body})
      feedback.textContent=({
        204:'Модель снова на связи. Можно повторить запрос.',
        403:'Проверь общий пароль лаборатории.',
        409:'Сейчас идёт смена модели или перезапуск. Попробуй позже.',
        429:'Слишком много попыток. Попробуй позже.'
      })[response.status]||'Не удалось подтвердить запуск модели. Проверь состояние ПК.'
    }catch{
      feedback.textContent='Связь с лабораторией прервалась. Проверь состояние ПК.'
    }finally{
      restart.disabled=false
    }
  })
  const choices=[...lab.querySelectorAll('[data-mode]')]
  const modeState=lab.querySelector('#mode-state')
  const labels={fast:'Radiance IQ3R-V4 · Fast',quality:'Radiance Heretic IQ4R-V4 · Quality',turbo:'Inkling'}
  const sizes={fast:'36,1 ГиБ',quality:'39,4 ГиБ',turbo:'14,5 ГиБ'}
  let revision=0,posting=false,modelsReady={},pendingMode=null
  const modeDialog=lab.querySelector('#mode-dialog')
  const modeDialogTitle=lab.querySelector('#mode-dialog-title')
  function renderMode(data){
    const {selected,current}=data.mode
    const pending=selected!==current
    const cooldown=data.cooldown||0
    for(const model of data.models||[]){
      modelsReady[model.id]=model.ready
    }
    for(const button of choices){
      const chosen=button.dataset.mode===selected
      const ready=modelsReady[button.dataset.mode]!==false
      button.setAttribute('aria-pressed',String(chosen))
      button.disabled=chosen||posting||cooldown>0||data.switching||!ready
    }
    let text='Выбран '+labels[selected]
    if(data.mode_error)text='Не удалось переключить. Остался '+labels[current]
    else if(pending){
      if(!data.online)text=labels[selected]+' при запуске ПК'
      else if(data.active)text=labels[current]+' → '+labels[selected]+' после ответа'
      else text='Загружаем '+labels[selected]+'…'
    }else if(cooldown)text+=' · смена через '+cooldown+' с'
    modeState.textContent=text
  }
  async function applyMode(mode){
    posting=true
    revision++
    choices.forEach(b=>b.disabled=true)
    modeState.textContent='Сохраняем выбор…'
    try{
      const response=await fetch('/lab/mode',{method:'POST',headers:{'X-Lab-Mode':mode}})
      if(!response.ok)throw new Error(response.status)
      const data=await response.json()
      renderMode({mode:data,online:true,models:Object.keys(modelsReady).map(id=>({id,ready:modelsReady[id]}))})
      refresh()
    }catch(error){
      modeState.textContent=error.message==='429'?'Подожди минуту перед сменой модели':'Не удалось сохранить выбор'
    }finally{
      posting=false
    }
  }
  for(const button of choices)button.addEventListener('click',()=>{
    if(posting||button.disabled)return
    pendingMode=button.dataset.mode
    modeDialogTitle.textContent='Переключить на '+labels[pendingMode]+'?'
    modeDialog.showModal()
  })
  lab.querySelector('#mode-cancel').addEventListener('click',()=>modeDialog.close())
  lab.querySelector('#mode-confirm').addEventListener('click',()=>{
    const mode=pendingMode
    pendingMode=null
    modeDialog.close()
    if(mode)applyMode(mode)
  })
  let busy=false
  async function refresh(){
    if(document.hidden||busy)return
    busy=true
    const version=revision
    try{
      const response=await fetch('/lab/stats',{cache:'no-store'})
      if(!response.ok)throw new Error('unavailable')
      const data=await response.json()
      if(!posting&&version===revision&&data.mode)renderMode(data)
      status.textContent=data.online?'Датчики на связи':'Датчики ПК недоступны'
      const pc=data.pc||{}
      set('pc-status',data.online?(data.gaming?'Играют в Windows':'Датчики на связи'):'ПК спит или недоступен')
      set('uptime',Number.isFinite(pc.uptime_seconds)?Math.floor(pc.uptime_seconds/3600)+' ч '+Math.floor(pc.uptime_seconds%3600/60)+' мин':'—')
      set('activity',format(data.active)+' / '+format(data.queued))
      set('requests',format(data.requests))
      set('tokens',format(data.prompt_tokens+data.completion_tokens))
      set('rate',data.last_rate>0?data.last_rate.toFixed(1):'—')
      set('cpu',Number.isFinite(pc.load_1m)?pc.load_1m.toFixed(2)+' / '+format(pc.cpu_cores)+' потоков':'—')
      set('cpu-temp',temp(pc.cpu_temp_c))
      set('cpu-clock',mhz(pc.cpu_clock_mhz))
      set('gpu',Number.isFinite(pc.gpu_busy)?format(pc.gpu_busy)+'%':'—')
      set('gpu-temp',temp(pc.gpu_temp_c))
      set('gpu-junction',temp(pc.gpu_junction_c))
      set('vram',memory(pc.vram_used,pc.vram_total))
      set('gpu-clock',mhz(pc.gpu_clock_mhz))
      set('gpu-power',watts(pc.gpu_power_w))
      set('ram',memory(pc.ram_used,pc.ram_total))
      set('ram-available',memory(pc.ram_available,pc.ram_total))
      const rad=data.radiance
      const radStates={done:'Готова к работе',running:'Пишет ответ',waiting:'Запросы ждут'}
      document.querySelector('#radiance-status').textContent=rad?radStates[rad.running>0?'running':rad.waiting>0?'waiting':'done']:'Radiance выключен или недоступен'
      const loaded=(data.models||[]).find(model=>model.loaded)
      const uptime=rad&&rad.uptime_s>0?(rad.uptime_s>=3600?Math.floor(rad.uptime_s/3600)+' ч '+Math.floor(rad.uptime_s%3600/60)+' мин':Math.floor(rad.uptime_s/60)+' мин '+Math.floor(rad.uptime_s%60)+' с'):null
      set('rad-model',rad?(loaded?(labels[loaded.id]||rad.model):rad.model):null)
      set('rad-model-size',loaded?(sizes[loaded.id]||loaded.gib+' ГиБ'):null)
      set('rad-kv',rad&&rad.kv_tokens_total?format(rad.kv_tokens_used)+' / '+format(rad.kv_tokens_max):null)
      set('rad-decode',rad?format(Number(rad.decode_tps.toFixed(1))):null)
      set('rad-prefill',rad?format(Number(rad.prefill_tps.toFixed(1))):null)
      const radLast=rad&&rad.requests&&rad.requests[0]
      set('rad-first',radLast&&radLast.ttft_s>0?radLast.ttft_s.toFixed(2)+' с':'—')
      set('rad-cache',rad&&rad.prefix_hit_rate>0?percent(rad.prefix_hit_rate):'—')
      set('rad-draft',rad&&rad.draft_accept>0?percent(rad.draft_accept):'—')
      set('rad-running',rad?format(rad.running)+' / '+format(rad.waiting):null)
      const experts=rad&&rad.experts&&rad.experts.n_units>0?rad.experts.tiers?.find(tier=>tier.name==='vram'):null
      set('rad-experts',experts?format(experts.units)+' / '+format(rad.experts.n_units):null)
      set('rad-requests',rad?format(rad.total_requests):null)
      set('rad-version',rad?'v'+rad.version+(uptime?' · '+uptime:''):null)
      document.querySelector('#lab-cost-summary').textContent=summary(data.prompt_tokens,data.completion_tokens)
      showPrices(document.querySelector('#lab-prices'),data.prompt_tokens,data.completion_tokens,data.biggest_prompt)
    }catch{
      status.textContent='Нет связи с лабораторией'
      for(const field of Object.values(fields))field.textContent='—'
    }finally{busy=false}
  }
  refresh()
  setInterval(refresh,5000)
  document.addEventListener('visibilitychange',refresh)
}
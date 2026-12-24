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
  const panels=[document.querySelector('#panel-pc'),document.querySelector('#panel-strata'),document.querySelector('#panel-radiance'),document.querySelector('#panel-cost')]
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
  const monitor=document.querySelector('#strata-dialog')
  const frame=monitor.querySelector('iframe')
  document.querySelector('#open-monitor').addEventListener('click',()=>{
    frame.src='/lab/strata/monitor.html?'+(matchMedia(document.querySelector('#dark-theme').media).matches?'dark':'light')
    monitor.showModal()
  })
  monitor.addEventListener('close',()=>frame.removeAttribute('src'))
  window.addEventListener('message',event=>{
    if(event.origin===location.origin&&event.source===frame.contentWindow&&event.data==='close-strata')monitor.close()
  })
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
    feedback.textContent='Перезапускаем Strata… Это может занять до двух минут.'
    try{
      const response=await fetch('/lab/restart',{method:'POST',body})
      feedback.textContent=({
        204:'Strata снова на связи. Можно повторить запрос.',
        403:'Проверь общий пароль лаборатории.',
        409:'Сейчас идёт смена модели или перезапуск. Попробуй позже.',
        429:'Слишком много попыток. Попробуй позже.'
      })[response.status]||'Не удалось подтвердить запуск Strata. Проверь состояние ПК.'
    }catch{
      feedback.textContent='Связь с лабораторией прервалась. Проверь состояние ПК.'
    }finally{
      restart.disabled=false
    }
  })
  const choices=[...lab.querySelectorAll('[data-mode]')]
  const modeState=lab.querySelector('#mode-state')
  const labels={compact:'Compact',balanced:'Balanced',ultra:'Ultra',nemochonk:'NemoChonk',muse:'Muse Glimmer',radiance:'Radiance'}
  let revision=0,posting=false
  function renderMode(data){
    const {selected,current}=data.mode
    for(const key of ['experts','hit'])fields[key].closest('.lab-reading').hidden=current==='muse'
    const single=current==='nemochonk'||current==='muse'
    document.querySelector('#mode-parallel').textContent=single?'01':'02'
    document.querySelector('#mode-parallel-label').textContent=single?'запрос за раз':'запроса одновременно'
    const pending=selected!==current
    const cooldown=data.cooldown||0
    for(const button of choices){
      const chosen=button.dataset.mode===selected
      button.setAttribute('aria-pressed',String(chosen))
      button.disabled=chosen||posting||cooldown>0||data.switching
    }
    lab.querySelector('#monitor-mode').textContent=current==='radiance'?'Qwen4 Uncensored · Radiance IQ3R-V4 · DFlash2':current==='muse'?'Muse Glimmer 1.5 · AtomicChat IQ3_S':current==='nemochonk'?'NemoChonk 95B · Heretic':(current==='ultra'?'Qwen4 Unbound':'Qwen4 Heretic v3')+' · '+labels[current]
    let text='Выбран '+labels[selected]
    if(data.mode_error)text='Не удалось переключить. Остался '+labels[current]
    else if(pending){
      if(!data.online)text=labels[selected]+' при запуске ПК'
      else if(data.active)text=labels[current]+' → '+labels[selected]+' после ответа'
      else text='Загружаем '+labels[selected]+'…'
    }else if(cooldown)text+=' · смена через '+cooldown+' с'
    modeState.textContent=text
  }
  for(const button of choices)button.addEventListener('click',async()=>{
    if(posting||button.disabled)return
    posting=true
    revision++
    choices.forEach(b=>b.disabled=true)
    modeState.textContent='Сохраняем выбор…'
    try{
      const response=await fetch('/lab/mode',{method:'POST',headers:{'X-Lab-Mode':button.dataset.mode}})
      if(!response.ok)throw new Error(response.status)
      const mode=await response.json()
      renderMode({mode,online:true})
    }catch(error){
      modeState.textContent=error.message==='429'?'Подожди минуту перед сменой режима':'Не удалось сохранить выбор'
    }finally{
      posting=false
      refresh()
    }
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
      set('gpu',Number.isFinite(pc.gpu_busy)?format(pc.gpu_busy)+'%':'—')
      set('vram',memory(pc.vram_used,pc.vram_total))
      set('ram',memory(pc.ram_used,pc.ram_total))
      set('cpu',Number.isFinite(pc.load_1m)?pc.load_1m.toFixed(2)+' / '+format(pc.cpu_cores)+' потоков':'—')
      set('uptime',Number.isFinite(pc.uptime_seconds)?Math.floor(pc.uptime_seconds/3600)+' ч '+Math.floor(pc.uptime_seconds%3600/60)+' мин':'—')
      const {engine,live,requests}=data.strata||{}
      const last=requests?.[0]
      const states={idle:'Готова к работе',reading:'Читает промпт',generating:'Пишет ответ',unloaded:'Модель выгружена'}
      document.querySelector('#strata-status').textContent=states[live?.state]||'Модель выгружена или недоступна'
      const pair=(a,b)=>Number.isFinite(a)&&Number.isFinite(b)?format(a)+' / '+format(b):'—'
      set('decode',format(live?.tok_s))
      set('progress',pair(live?.prompt_read,live?.prompt_total))
      set('generated',format(live?.generated))
      set('experts',pair(engine?.expert_slots,engine?.experts))
      set('context',format(engine?.max_context))
      set('lanes',format(live?.parallel??(engine&&['nemochonk','muse'].includes(data.mode?.current)?1:null)))
      set('last-decode',format(last?.decode_tok_s))
      set('first',Number.isFinite(last?.first_engine_token_s)?format(last.first_engine_token_s)+' с':'—')
      set('cache',pair(last?.reused,last?.prompt_total))
      set('hit',Number.isFinite(last?.hit_rate)?format(last.hit_rate*100)+'%':'—')
      set('output',format(last?.output_tokens))
      set('vision',engine?.images==null?'—':engine.images?'Включена':'Выключена')
      const rad=data.radiance
      const radStates={done:'Готова к работе',running:'Пишет ответ',waiting:'Запросы ждут'}
      document.querySelector('#radiance-status').textContent=rad?radStates[rad.running>0?'running':rad.waiting>0?'waiting':'done']:'Radiance выключен или недоступен'
      set('rad-version',rad?rad.model+' · v'+rad.version:null)
      set('rad-uptime',rad&&rad.uptime_s>0?(rad.uptime_s>=3600?Math.floor(rad.uptime_s/3600)+' ч '+Math.floor(rad.uptime_s%3600/60)+' мин':Math.floor(rad.uptime_s/60)+' мин '+Math.floor(rad.uptime_s%60)+' с'):null)
      set('rad-decode',rad?format(Number(rad.decode_tps.toFixed(1))):null)
      set('rad-prefill',rad?format(Number(rad.prefill_tps.toFixed(1))):null)
      set('rad-draft',rad&&rad.draft_accept>0?format(rad.draft_accept*100)+'%':null)
      set('rad-requests',rad?format(rad.total_requests):null)
      const radLast=rad&&rad.requests&&rad.requests[0]
      set('rad-last-decode',radLast?format(Number(radLast.tps.toFixed(1))):null)
      set('rad-last-first',radLast&&radLast.ttft_s>0?radLast.ttft_s.toFixed(2)+' с':null)
      set('rad-cache',rad&&rad.prefix_hit_rate>0?format(rad.prefix_hit_rate*100)+'%':null)
      set('rad-kv',rad&&rad.kv_tokens_total?format(rad.kv_tokens_used)+' / '+format(rad.kv_tokens_total):null)
      set('rad-context',rad&&rad.kv_tokens_max?format(rad.kv_tokens_max):null)
      set('rad-running',rad?format(rad.running)+' / '+format(rad.waiting):null)
      set('activity',format(data.active)+' / '+format(data.queued))
      set('requests',format(data.requests))
      set('tokens',format(data.prompt_tokens+data.completion_tokens))
      set('rate',data.last_rate>0?data.last_rate.toFixed(1):'—')
      document.querySelector('#lab-cost-summary').textContent=summary(data.prompt_tokens,data.completion_tokens)
      showPrices(document.querySelector('#lab-prices'),data.prompt_tokens,data.completion_tokens,data.biggest_prompt)
    }catch{
      document.querySelector('#strata-status').textContent='Нет данных'
      status.textContent='Нет связи с лабораторией'
      for(const field of Object.values(fields))field.textContent='—'
    }finally{busy=false}
  }
  refresh()
  setInterval(refresh,5000)
  document.addEventListener('visibilitychange',refresh)
}

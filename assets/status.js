const statusTile=document.querySelector('.state-tile')

if(statusTile){
  const statusName=statusTile.querySelector('.state-name')
  const statusNote=statusTile.querySelector('.state-note')
  const statusIcon=statusTile.querySelector('.state-icon')
  const avatarLayer=statusTile.querySelector('.active-avatars')
  const previewButtons=[...statusTile.querySelectorAll('[data-preview-state]')]
  const motionButton=statusTile.querySelector('.status-motion-toggle')
  const states={
    ready:{name:'Готов',note:'Модель на месте. Можно запускать запросы.',icon:'loading'},
    coding:{name:'Вайбкодят',note:'Сейчас кто-то активно вайбкодит.',icon:'loading'},
    gaming:{name:'Играют',note:'ПК загружен в Windows. Модель недоступна, попробуй позже.',icon:'gaming'},
    off:{name:'Спит',note:'Отправь запрос к API — ПК проснётся и скоро ответит.',icon:'sleep'}
  }
  let realState=statusTile.dataset.state
  let wakeConfigured=statusTile.dataset.wakeConfigured==='true'
  let previewState=null
  let activeUsers=[]

  function renderStatus(state){
    if(!states[state])return
    statusTile.classList.remove('ready','coding','gaming','off')
    statusTile.classList.add(state)
    statusName.textContent=states[state].name
    statusNote.textContent=state==='off'&&previewState===null&&!wakeConfigured?'ПК спит. Пробуждение по сети пока не настроено.':states[state].note
    if(state==='coding'&&previewState===null&&activeUsers.length){
      const names=activeUsers.map(person=>person.name).join(' и ')
      statusNote.textContent=activeUsers.length===1?'Сейчас вайбкодит '+names+'.':'Сейчас вайбкодят '+names+'.'
    }
    const icon='/assets/status-'+states[state].icon+'.png'
    if(statusIcon.getAttribute('src')!==icon)statusIcon.src=icon
    const runners=state!=='coding'?[]:previewState===null?activeUsers:[{name:'Демо',avatar:'/assets/avatars/av01.png'}]
    avatarLayer.replaceChildren(...runners.map(person=>{
      const image=document.createElement('img')
      image.className='active-avatar'
      image.src=person.avatar
      image.alt=''
      image.title=person.name
      return image
    }))
    for(const button of previewButtons)button.setAttribute('aria-pressed',String(button.dataset.previewState===(previewState??'')))
  }

  for(const button of previewButtons){
    button.addEventListener('click',()=>{
      previewState=button.dataset.previewState||null
      renderStatus(previewState??realState)
    })
  }

  motionButton.addEventListener('click',()=>{
    const paused=statusTile.classList.toggle('motion-paused')
    motionButton.textContent=paused?'Продолжить':'Пауза'
  })

  async function refreshStatus(){
    if(document.hidden)return
    try{
      const response=await fetch('/status',{cache:'no-store'})
      if(!response.ok)return
      const data=await response.json()
      if(!states[data.state])return
      const nextActive=Array.isArray(data.active)?data.active.filter(person=>typeof person.name==='string'&&typeof person.avatar==='string'&&person.avatar.startsWith('/assets/avatars/')):[]
      const changed=realState!==data.state||wakeConfigured!==(data.wake_configured===true)||JSON.stringify(activeUsers)!==JSON.stringify(nextActive)
      realState=data.state
      wakeConfigured=data.wake_configured===true
      activeUsers=nextActive
      if(changed&&previewState===null)renderStatus(realState)
    }catch{}
  }

  setInterval(refreshStatus,5000)
  document.addEventListener('visibilitychange',refreshStatus)
  refreshStatus()
}

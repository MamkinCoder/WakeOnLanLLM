const statusTile=document.querySelector('.state-tile')

if(statusTile){
  const statusName=statusTile.querySelector('.state-name')
  const statusNote=statusTile.querySelector('.state-note')
  const statusIcon=statusTile.querySelector('.state-icon')
  const avatarLayer=statusTile.querySelector('.active-avatars')
  const motionButton=statusTile.querySelector('.status-motion-toggle')
  const states={
    ready:{name:'Готов',note:'Модель на месте. Можно запускать запросы.',icon:'loading'},
    coding:{name:'Вайбкодят',note:'Сейчас кто-то активно вайбкодит.',icon:'loading'},
    starting:{name:'Просыпается',note:'ПК запускается. Запрос ждёт, скоро ответим.',icon:'loading'},
    gaming:{name:'Играют',note:'ПК загружен в Windows. Модель недоступна, попробуй позже.',icon:'gaming'},
    off:{name:'Спит',note:'Отправь запрос к API — ПК проснётся и скоро ответит.',icon:'sleep'}
  }
  let realState=statusTile.dataset.state
  let wakeConfigured=statusTile.dataset.wakeConfigured==='true'
  let activeUsers=[]

  function renderStatus(state){
    if(!states[state])return
    statusTile.classList.remove('ready','coding','starting','gaming','off')
    statusTile.classList.add(state)
    statusName.textContent=states[state].name
    statusNote.textContent=state==='off'&&!wakeConfigured?'ПК спит. Пробуждение по сети пока не настроено.':states[state].note
    if(state==='coding'&&activeUsers.length){
      const names=activeUsers.map(person=>person.name).join(' и ')
      statusNote.textContent=activeUsers.length===1?'Сейчас вайбкодит '+names+'.':'Сейчас вайбкодят '+names+'.'
    }
    const icon='/assets/status-'+states[state].icon+'.png'
    if(statusIcon.getAttribute('src')!==icon)statusIcon.src=icon
    const runners=state==='coding'?activeUsers:[]
    avatarLayer.replaceChildren(...runners.map(person=>{
      const image=document.createElement('img')
      image.className='active-avatar'
      image.src=person.avatar
      image.alt=''
      image.title=person.name
      return image
    }))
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
      if(changed)renderStatus(realState)
    }catch{}
  }

  setInterval(refreshStatus,5000)
  document.addEventListener('visibilitychange',refreshStatus)
  refreshStatus()
}

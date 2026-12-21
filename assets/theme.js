(function(){
  const key='wakeclub-theme'
  const stylesheet=document.getElementById('dark-theme')
  const choices=['system','light','dark']
  let theme='system'
  try{
    const saved=localStorage.getItem(key)
    if(choices.includes(saved))theme=saved
  }catch{}
  function apply(value){
    theme=value
    stylesheet.media=value==='system'?'(prefers-color-scheme: dark)':value==='dark'?'all':'not all'
  }
  apply(theme)
  document.addEventListener('DOMContentLoaded',()=>{
    const buttons=document.querySelectorAll('.theme-picker button')
    function updateButtons(){
      buttons.forEach(button=>button.setAttribute('aria-pressed',String(button.dataset.theme===theme)))
    }
    updateButtons()
    buttons.forEach(button=>button.addEventListener('click',()=>{
      apply(button.dataset.theme)
      updateButtons()
      try{localStorage.setItem(key,theme)}catch{}
    }))
  })
})()

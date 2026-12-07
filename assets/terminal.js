const toggle=document.querySelector('.terminal-toggle')
const reducedMotion=matchMedia('(prefers-reduced-motion: reduce)')
const blocks=[...document.querySelectorAll('.terminal-block')].map((element,index)=>({element,text:element.textContent,length:0,direction:1,wait:index*10}))
let timer
function updateTerminal(){
  clearInterval(timer)
  if(document.hidden||document.body.classList.contains('terminal-paused')||reducedMotion.matches)return
  timer=setInterval(()=>{
    for(const block of blocks){
      if(block.wait>0){block.wait--;continue}
      block.length=Math.max(0,Math.min(block.text.length,block.length+block.direction))
      block.element.textContent=block.text.slice(0,block.length)
      if(block.length===block.text.length){block.direction=-2;block.wait=30}
      else if(block.length===0){block.direction=1;block.wait=18}
    }
  },110)
}
if(!reducedMotion.matches){for(const block of blocks)block.element.textContent='';updateTerminal()}
toggle.addEventListener('click',()=>{const paused=document.body.classList.toggle('terminal-paused');toggle.textContent=paused?'Включить фон':'Пауза фона';updateTerminal()})
document.addEventListener('visibilitychange',updateTerminal)
reducedMotion.addEventListener('change',updateTerminal)

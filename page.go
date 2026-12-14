package main

const pageHTML = `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="theme-color" content="#eef2f4">
<link rel="icon" type="image/png" href="/assets/logo.png">
<title>dovibecodilovka labs — общая вычислительная станция</title>
<style>
@font-face{font-family:"Roboto Condensed";font-style:normal;font-weight:400 700;font-display:swap;src:url("/assets/fonts/roboto-condensed-cyrillic.woff2") format("woff2");unicode-range:U+0301,U+0400-045F,U+0490-0491,U+04B0-04B1,U+2116}
@font-face{font-family:"Roboto Condensed";font-style:normal;font-weight:400 700;font-display:swap;src:url("/assets/fonts/roboto-condensed-latin.woff2") format("woff2");unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
:root{font:16px/1.48 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;color:#142332;background:#eef2f4;accent-color:#087bc5;scrollbar-color:#8498a7 #e2e8ec}
*{box-sizing:border-box}
::selection{background:#087bc5;color:#fff}
body{position:relative;isolation:isolate;margin:0;min-width:320px;background:#e8eef2}
body::before{content:"";position:absolute;inset:0;z-index:0;pointer-events:none;background:repeating-linear-gradient(0deg,#fff 0 1px,#8196a4 1px 2px),repeating-linear-gradient(90deg,#1599d52b 0 1px,#ec79252b 1px 2px);background-blend-mode:overlay;mix-blend-mode:multiply;animation:scanline-flicker .1s linear infinite alternate}
@keyframes scanline-flicker{from{opacity:.42}to{opacity:.46}}
body.terminal-paused::before,body.key-page::before{animation:none;opacity:.44}
.terminal-field{position:absolute;inset:0;z-index:0;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-template-rows:repeat(12,minmax(0,1fr));overflow:hidden;pointer-events:none;color:#81909b;font:500 .78rem/1.55 ui-monospace,SFMono-Regular,Consolas,monospace;letter-spacing:.02em}
.terminal-block{width:min(var(--width),96%);margin:0;white-space:pre-wrap;overflow-wrap:anywhere}
.terminal-block:nth-child(odd){justify-self:start;margin-left:clamp(0px,2vw,24px)}
.terminal-block:nth-child(even){justify-self:end;margin-right:clamp(0px,2vw,24px)}
.terminal-block:nth-child(3n){justify-self:center;margin-inline:0}
.terminal-block:nth-child(5n){justify-self:end;margin-right:8%}
.terminal-block:nth-child(7n){justify-self:start;margin-left:12%}
.terminal-toggle{position:fixed;right:14px;bottom:14px;z-index:3;min-height:32px;padding:6px 10px;border:1px solid #b5c3cc;border-radius:8px;background:#eef2f4ed;color:#40586a;font:600 .72rem/1 ui-monospace,SFMono-Regular,Consolas,monospace;cursor:pointer;box-shadow:0 3px 12px #64778635}
main{position:relative;z-index:1;max-width:1220px;margin:0 auto;padding:24px clamp(16px,4vw,48px) 72px}
a{color:#075b97;text-underline-offset:3px}
button,input{font:inherit}
:where(a,button,input):focus-visible{outline:3px solid #006cb4;outline-offset:3px}
.shell{padding:clamp(8px,2vw,20px)}
.topbar{display:flex;align-items:center;justify-content:space-between;gap:16px;padding-bottom:24px;border-bottom:1px solid #d5e0e7}
.brand{display:flex;align-items:center;gap:12px;font-family:"Roboto Condensed",sans-serif;font-size:1.55rem;font-weight:700;letter-spacing:.025em;line-height:1}
.brand-logo{width:42px;height:42px;object-fit:contain;flex:none}
.brand-name{line-height:.9}
.top-meta{font-family:"Roboto Condensed",sans-serif;font-weight:700;font-size:.95rem;letter-spacing:.11em;text-transform:uppercase;color:#466275;text-align:right}
.hero{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(270px,.7fr);gap:20px;margin-top:22px}
.tile{position:relative;background:#fff;border-radius:16px;box-shadow:0 13px 28px #869baa2b,0 3px 7px #758b9a1f;overflow:hidden}
.hero .intro,.metrics .tile,.work .tile{background:#fff}
.intro{padding:clamp(25px,4vw,48px);min-height:290px;display:flex;flex-direction:column;justify-content:center}
h1,h2,h3,p{margin-top:0}
h1,h2,h3,.metric-number,.state-name,.rank-number{font-family:"Roboto Condensed",sans-serif}
h1{font-size:clamp(3.35rem,8vw,6rem);font-weight:700;line-height:.91;letter-spacing:-.025em;margin-bottom:20px;max-width:680px;text-wrap:balance}
.intro h1{font-size:clamp(2.4rem,5.5vw,4.4rem);overflow-wrap:anywhere}
h1 em{font-style:normal;color:#087bc5}
.intro p{max-width:54ch;color:#466071;font-size:1.04rem;margin-bottom:0}
.intro-details{display:grid;gap:15px}
.intro-details h2{margin:0 0 5px;color:#087bc5;font-size:.76rem;font-weight:700;letter-spacing:.11em;text-transform:uppercase}
.intro-details section:nth-child(2) h2{color:#bc5818}
.intro-details strong{color:#1a3345;font-weight:700}
.intro-details section p+p{margin-top:8px}
.state-tile{background:#e8f4fc;padding:22px;display:flex;flex-direction:column;justify-content:space-between;gap:8px;min-height:280px;align-self:start;aspect-ratio:1;isolation:isolate;container-type:inline-size}
.state-tile:before{content:"";position:absolute;width:188px;height:188px;right:-48px;top:-50px;border-radius:38px;transform:rotate(22deg);background:#d4eaf8;box-shadow:0 16px 30px #227fb42d;z-index:-1}
.state-tile.ready,.state-tile.coding,.state-tile.starting{background:#e5f3fc}.state-tile.gaming{background:#fff0e4}.state-tile.off{background:#edf1f3}
.state-heading{display:flex;align-items:center;justify-content:space-between;gap:10px;font-family:"Roboto Condensed",sans-serif;letter-spacing:.12em;font-size:.92rem;font-weight:700;text-transform:uppercase;color:#385771}
.state-scene{position:relative;display:grid;place-items:center;width:clamp(150px,18vw,220px);aspect-ratio:10/7;margin:0 auto}
.state-scene>img{display:block;grid-area:1/1;object-fit:contain}
.aperture-wheel{width:70%;height:auto}
.state-icon{width:40%;height:auto;transform-origin:50% 75%}
.active-avatars{position:absolute;inset:0;display:none;pointer-events:none}
.coding .active-avatars:not(:empty){display:block}
.active-avatar{position:absolute;top:60%;left:0;width:24%;height:24%;object-fit:contain;border-radius:12px;background:#fff;box-shadow:0 6px 14px #18394e55}
.active-avatar:nth-child(2){top:9%;left:75%}
@keyframes coding-wheel{0%,9%{transform:rotate(0)}19%{transform:rotate(-16deg)}52%{transform:rotate(390deg)}66%,100%{transform:rotate(360deg)}}
@keyframes coding-jitter{0%,100%{transform:translate(0,0) rotate(0)}18%{transform:translate(-2px,1px) rotate(-3deg)}37%{transform:translate(2px,-2px) rotate(2deg)}61%{transform:translate(-1px,-1px) rotate(-2deg)}79%{transform:translate(1px,2px) rotate(2deg)}}
@keyframes gaming-wheel{0%,100%{transform:translate(0,0) rotate(0)}16%{transform:translate(-4px,2px) rotate(-7deg)}33%{transform:translate(3px,-3px) rotate(6deg)}53%{transform:translate(-3px,-1px) rotate(-5deg)}73%{transform:translate(4px,2px) rotate(7deg)}87%{transform:translate(-2px,1px) rotate(-3deg)}}
@keyframes gaming-rattle{0%,100%{transform:translate(0,0) rotate(0)}22%{transform:translate(4px,-3px) rotate(7deg)}47%{transform:translate(-4px,2px) rotate(-7deg)}72%{transform:translate(3px,3px) rotate(5deg)}}
@keyframes sleep-rock{from{transform:rotate(-8deg)}to{transform:rotate(8deg)}}
@keyframes avatar-run-one{0%,100%{transform:translate(0,0) rotate(-10deg)}18%{transform:translate(65%,-75%) rotate(11deg)}38%{transform:translate(145%,-130%) rotate(-14deg)}59%{transform:translate(225%,-50%) rotate(13deg)}80%{transform:translate(125%,35%) rotate(-9deg)}}
@keyframes avatar-run-two{0%,100%{transform:translate(0,0) rotate(9deg)}20%{transform:translate(-90%,80%) rotate(-13deg)}40%{transform:translate(-180%,130%) rotate(12deg)}60%{transform:translate(-90%,150%) rotate(-11deg)}80%{transform:translate(5%,90%) rotate(8deg)}}
@media(prefers-reduced-motion:no-preference){.coding .aperture-wheel,.starting .aperture-wheel{animation:coding-wheel 3.5s ease-in-out infinite}.coding .state-icon,.starting .state-icon{animation:coding-jitter 1.8s ease-in-out infinite}.gaming .aperture-wheel{animation:gaming-wheel .95s ease-in-out infinite}.gaming .state-icon{animation:gaming-rattle .43s ease-in-out infinite}.off .state-icon{animation:sleep-rock 2.8s ease-in-out infinite alternate}.coding .active-avatar:first-child{animation:avatar-run-one 2.2s ease-in-out infinite}.coding .active-avatar:nth-child(2){animation:avatar-run-two 1.9s ease-in-out infinite}.state-tile.motion-paused .state-scene img{animation-play-state:paused}}
.state-name{font-size:clamp(2.3rem,4vw,3rem);font-size:clamp(2.3rem,15cqi,4.7rem);font-weight:700;text-transform:uppercase;line-height:.86;letter-spacing:-.025em;margin:8px 0 7px}
.state-note{color:#466071;font-size:.9rem;margin:0}
.status-motion-toggle{min-height:30px;padding:5px 8px;border:1px solid #a9bfcc;border-radius:8px;background:#f8fbfc;color:#36576c;font:700 .75rem/1 "Roboto Condensed",sans-serif;cursor:pointer;transition:background-color .15s ease,transform .15s ease}
.status-motion-toggle:hover{background:#d8edf9}
.status-motion-toggle:active{transform:scale(.96)}
.status-motion-toggle{white-space:nowrap;letter-spacing:0;text-transform:none}
.metrics{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px;margin:18px 0 32px}
.metric{padding:16px 22px;display:flex;align-items:baseline;gap:12px;min-height:74px}
.metric-number{font-size:2.55rem;line-height:1;font-weight:700;color:#087bc5;font-variant-numeric:tabular-nums}
.metric:nth-child(2) .metric-number{color:#e97020}
.metric-label{color:#496273;font-size:.85rem;font-weight:650}
.lab-panel{margin:0 0 20px}
.lab-summary{display:flex;flex-wrap:wrap;justify-content:space-between;align-items:baseline;gap:12px}
.lab-status{font-size:.85rem;color:#496273;font-weight:700}
.lab-readings{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:0;margin:20px 0 0}
.lab-reading{padding:13px 15px 13px 0;border-top:1px solid #c8dce8;min-width:0}
.lab-reading dt{color:#496273;font-size:.8rem;line-height:1.3}
.lab-reading dd{margin:5px 0 0;color:#075b97;font-family:"Roboto Condensed",sans-serif;font-size:1.55rem;font-weight:700;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.lab-reading:nth-child(3n) dd{color:#b85415}
.lab-note{font-size:.8rem;line-height:1.45;color:#496273;margin:12px 0}
.lab-map{border-top:1px solid #c8dce8;padding-top:14px;margin-top:16px}.lab-map summary{cursor:pointer;font-weight:700;color:#075b97;padding:5px 0}.lab-map iframe{display:block;width:100%;height:650px;border:0;border-radius:10px;margin-top:12px;background:#34373a}.lab-tabs{display:flex;gap:8px;margin-top:18px;border-bottom:1px solid #c8dce8;overflow-x:auto}.lab-tab{position:relative;flex:none;border:0;background:transparent;padding:10px 12px;color:#496273;font:700 1rem "Roboto Condensed",sans-serif;cursor:pointer}.lab-tab[aria-selected="true"]{color:#075b97}.lab-tab[aria-selected="true"]:after{content:"";position:absolute;inset:auto 0 0;border-bottom:3px solid #087bc5}.lab-tab:focus-visible,.person-button:focus-visible,.cost-close:focus-visible{outline:3px solid #087bc5;outline-offset:3px}.person-button{display:flex;align-items:center;gap:11px;width:100%;padding:0;text-align:left;background:none;border:0;color:inherit;font:inherit;cursor:pointer}.person-button:hover .person-name{text-decoration:underline;text-decoration-color:#087bc5;text-underline-offset:3px}.prices{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,230px),1fr));gap:12px;margin:18px 0}.price-group{background:#f1f7fa;border:1px solid #d5e6ef;border-radius:12px;padding:15px}.price-group h3{margin:0 0 9px;color:#3c6075;font-size:.95rem;letter-spacing:.08em;text-transform:uppercase}.price-row{display:flex;justify-content:space-between;align-items:baseline;gap:12px;padding:7px 0;border-top:1px solid #dbe8ef}.price-name{font-weight:700;color:#1a3345}.price-rates{display:block;color:#607b8b;font-size:.72rem;font-weight:400}.price-value{color:#075b97;font-family:"Roboto Condensed",sans-serif;font-size:1.2rem;font-weight:700;font-variant-numeric:tabular-nums;white-space:nowrap}.price-group:nth-child(2) .price-value{color:#bc5818}.cost-title{font-size:clamp(2rem,4vw,2.7rem);line-height:1.05;margin:0}.cost-dialog{width:min(920px,calc(100% - 32px));max-height:min(85vh,850px);padding:clamp(20px,4vw,36px);border:0;border-radius:18px;background:#fff;color:#102332;box-shadow:0 24px 80px #10233266}.cost-dialog:modal{overscroll-behavior:contain}.cost-dialog::backdrop{background:#071d2cb3;overflow:hidden;overscroll-behavior:contain}.cost-dialog-head{display:flex;align-items:start;justify-content:space-between;gap:15px}.cost-close{flex:none;border:1px solid #b6d4e5;background:#e8f4fc;color:#075b97;border-radius:10px;padding:8px 13px;font:700 1rem "Roboto Condensed",sans-serif;cursor:pointer}.cost-summary{color:#496273;margin:12px 0 0}.pricing-copy{font-size:.8rem;color:#496273;line-height:1.5}.pricing-copy a{color:#075b97}.cost-panel[hidden]{display:none}
.work{display:grid;grid-template-columns:minmax(0,1.28fr) minmax(320px,.72fr);gap:20px;align-items:start}
.panel{padding:clamp(20px,3vw,32px)}
.panel-head{display:flex;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:17px}
h2{font-size:clamp(2rem,4vw,2.7rem);font-weight:700;line-height:1.02;letter-spacing:-.01em;margin:0}
.panel-index{font-family:"Roboto Condensed",sans-serif;font-size:.94rem;font-weight:700;letter-spacing:.1em;color:#557183;text-transform:uppercase}
.table-scroll{overflow-x:auto}
table{width:100%;border-collapse:separate;border-spacing:0;min-width:520px;text-align:left;font-variant-numeric:tabular-nums}
th{font-family:"Roboto Condensed",sans-serif;text-transform:uppercase;letter-spacing:.1em;font-size:.85rem;color:#537085;font-weight:700;padding:10px 8px;border-bottom:2px solid #c8dce8}
td{padding:13px 8px;border-bottom:1px solid #dfe8ed;vertical-align:middle}
th:nth-child(3),th:nth-child(4),td:nth-child(3),td:nth-child(4){text-align:right}
tbody tr:first-child td{background:#e7f4fc}tbody tr:first-child td:first-child{border-radius:12px 0 0 12px}tbody tr:first-child td:last-child{border-radius:0 12px 12px 0}
.rank-number{display:inline-grid;place-items:center;width:34px;height:34px;border-radius:9px;background:#e6edf2;color:#476174;font-size:1.25rem;font-weight:700}
tbody tr:first-child .rank-number{background:#087bc5;color:#fff;box-shadow:0 3px 12px #087bc55a}
.person{display:flex;align-items:center;gap:11px;font-weight:700;min-width:0}
.person-name{overflow-wrap:anywhere}
.avatar{display:block;flex:none;width:42px;height:42px;object-fit:contain;background:#f4f7f9;border-radius:11px}
.substat{display:block;color:#546d7d;font-size:.78rem;font-weight:450;margin-top:2px}
.token-value{white-space:nowrap;font-family:"Roboto Condensed",sans-serif;font-size:1.55rem;font-weight:700;color:#0b639e}
.board-empty{min-height:690px;display:flex;flex-direction:column}
.empty-state{flex:1;display:grid;place-content:center;justify-items:center;gap:22px;text-align:center;color:#506879}
.empty-state p{max-width:29ch;margin:0}
.empty-art{display:flex;align-items:flex-end;gap:9px;height:91px}
.empty-art span{display:block;width:57px;height:57px;border-radius:14px;background:#d5eaf7;box-shadow:0 12px 18px #3a83b438,inset 0 2px 2px #fff}
.empty-art span:nth-child(2){height:77px;background:#f6bf94;box-shadow:0 12px 18px #bb6b3840,inset 0 2px 2px #fff}
.footnote{color:#536b7b;font-size:.79rem;line-height:1.55;margin:20px 0 0}
.form-intro{color:#496273;margin:12px 0 23px;font-size:.94rem}
.field{margin-bottom:17px}
.field label,legend{display:block;font-family:"Roboto Condensed",sans-serif;font-size:1.07rem;font-weight:700;letter-spacing:.02em;margin-bottom:7px}
input[type=text],input[type=password]{width:100%;min-height:50px;border:1.5px solid #8da7b7;border-radius:10px;background:#f5f9fb;color:#142332;padding:11px 13px;font-size:1rem}
input[type=text]:user-invalid,input[type=password]:user-invalid{border-color:#bd481f}
fieldset{border:0;padding:0;margin:22px 0 0;min-width:0}
legend{padding:0}
.avatars{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:7px}
.avatars label{position:relative;cursor:pointer}
.avatars input{position:absolute;clip-path:inset(50%);width:1px;height:1px;overflow:hidden;white-space:nowrap}
.avatars span{display:block;width:100%;aspect-ratio:1;border-radius:10px;background-color:#f3f7f9;box-shadow:inset 0 1px 4px #8397a827;transition:background-color .18s ease,box-shadow .18s ease,transform .18s ease}
.avatars img{display:block;width:100%;height:100%;object-fit:contain}
.avatars label:hover span{background-color:#e2f2fc;transform:translateY(-2px)}
.avatars input:checked+span{background-color:#d9effc;box-shadow:inset 0 0 0 2px #087bc5,0 5px 12px #087bc52b}
.avatars input:focus-visible+span{outline:3px solid #006cb4;outline-offset:3px}
.submit{display:block;width:100%;min-height:54px;margin-top:24px;border:0;border-radius:11px;background:#ed7728;color:#18212a;font-family:"Roboto Condensed",sans-serif;font-size:1.36rem;font-weight:700;letter-spacing:.025em;cursor:pointer;box-shadow:0 8px 18px #e9702040;transition:background .18s ease,transform .18s ease,box-shadow .18s ease}
.submit:hover{background:#ff9044;transform:translateY(-2px);box-shadow:0 12px 24px #e9702052}
.submit:active{transform:translateY(0)}
.registration-note{color:#5d7180;font-size:.8rem;margin:15px 0 0}
.key-layout{display:grid;grid-template-columns:minmax(0,1fr) minmax(220px,.45fr);gap:20px;margin-top:22px}
.key-panel{padding:clamp(24px,4vw,44px)}
.key-panel h1{max-width:700px}
.key-panel p{max-width:63ch;color:#496273}
.key-box{padding:18px;border-radius:11px;background:#e8f4fc;box-shadow:inset 0 0 0 2px #087bc5;color:#073d62;font:600 .94rem/1.6 ui-monospace,SFMono-Regular,Consolas,monospace;overflow-wrap:anywhere;user-select:all}
.endpoint{overflow-wrap:anywhere;font-weight:700;color:#075b97}
.key-detail{margin:23px 0 0}
.key-detail dt{font-family:"Roboto Condensed",sans-serif;font-weight:700;font-size:1.1rem}
.key-detail dd{margin:2px 0 15px}
.warning-tile{background:#fff0e4;padding:26px;align-self:start}
.warning-tile strong{display:block;font-family:"Roboto Condensed",sans-serif;font-size:2rem;line-height:1.05;margin-bottom:12px}
.warning-tile p{margin:0;color:#6d452b;font-size:.9rem}
.back{display:inline-block;margin-top:23px;font-weight:700}
@media(max-width:850px){.hero,.work{grid-template-columns:1fr}.state-tile{min-height:280px;aspect-ratio:auto}.key-layout{grid-template-columns:1fr}.metrics{margin-bottom:22px}.board-empty{min-height:0}.empty-state{min-height:210px}}
@media(max-width:530px){main{padding:12px 12px 42px}.shell{padding:4px}.topbar{gap:8px;padding:5px 3px 18px}.brand{gap:8px;font-size:1.1rem}.brand-logo{width:34px;height:34px}.top-meta{font-size:.68rem;max-width:90px}.intro{min-height:235px;padding:30px 24px}.state-tile{min-height:260px;padding:18px}.state-scene{width:160px}.status-motion-toggle{font-size:.68rem}.metrics{gap:8px}.metric{display:block;min-height:78px;padding:14px}.metric-number{font-size:2.1rem}.metric-label{display:block;font-size:.74rem}.panel{padding:21px 17px}.avatars{gap:5px}h1{font-size:3.3rem}table{min-width:0}th:nth-child(4),td:nth-child(4){display:none}th:first-child{width:48px}th:nth-child(3){width:78px}td{padding:9px 5px}.avatar{width:36px;height:36px}.rank-number{width:28px;height:28px}.terminal-field{grid-template-columns:1fr;grid-template-rows:repeat(24,minmax(0,1fr));font-size:.68rem;line-height:1.25;color:#9da9b3}}
@media(prefers-reduced-motion:reduce){body::before{animation:none;opacity:.44}.avatars span,.submit{transition:none}.terminal-field,.terminal-toggle,.status-motion-toggle{display:none}}
</style>
</head>
<body class="{{if .Key}}key-page{{end}}">
{{if not .Key}}
<div class="terminal-field" aria-hidden="true">
<p class="terminal-block" style="--width:58ch">$ cat /lab/notes/001
Подопытный сообщил, что у него «всего один маленький вопрос». Машина проснулась, изучила вопрос и тихо попросила ещё электричества. Эксперимент продолжается.</p>
<p class="terminal-block" style="--width:38ch">$ tail -f /var/log/curiosity
Заявка на гениальную идею принята. Идея поставлена в очередь за двумя другими гениальными идеями и одним вопросом про кота. Ожидание не считается научной неудачей.</p>
<p class="terminal-block" style="--width:63ch">$ inspect /shared/brain
Внутри обнаружены токены, немного кеша и следы ночного вдохновения. Сотрудникам запрещено кормить модель после полуночи. Модель утверждает, что это правило придумали сотрудники.</p>
<p class="terminal-block" style="--width:34ch">$ ./find-answer --verbose
Ответ пока не найден, зато обнаружены семь новых способов сформулировать вопрос. Один из них выглядит подозрительно умным. Система записала его на всякий случай.</p>
<p class="terminal-block" style="--width:46ch">$ cat /experiments/tomorrow.txt
Завтра мы снова проверим, сколько людей могут одновременно спорить с одной видеокартой. Видеокарта уже знает результат, но отказывается делиться им без API-ключа.</p>
<p class="terminal-block" style="--width:36ch">$ inspect /lab/coffee
Кофе помечен как зависимость.
Без него сервер отвечает вздохами.
Третья чашка повысила уверенность.
Четвёртую забрал отдел этики.</p>
<p class="terminal-block" style="--width:49ch">$ watch /jobs/queue
Очередь обещала быть короткой.
Потом попросили перевести роман.
Ожидание получило свой аватар.
Теперь оно лидирует по токенам.</p>
<p class="terminal-block" style="--width:32ch">$ cat /lab/ethics.txt
Модель не ругается на вопросы.
Она сохраняет их для мемуаров.
Первый том уже почти готов.
Редактор просит больше экшена.</p>
<p class="terminal-block" style="--width:44ch">$ ./check-hypothesis
Гипотеза выглядела убедительно.
Затем пришёл первый пользователь.
Гипотеза попросила отпуск.
Пользователь открыл второй чат.</p>
<p class="terminal-block" style="--width:39ch">$ ping common-sense
Здравый смысл отвечает редко.
У него включён режим «занят».
Мы оставили голосовое сообщение.
Оно тоже попало в очередь.</p>
<p class="terminal-block" style="--width:68ch">$ tail /var/log/gpu
Видеокарта просит личное пространство.
Десять человек называют её «нашей».
Она предпочитает «Ваше Высочество».
Заявка передана в отдел кадров.</p>
<p class="terminal-block" style="--width:35ch">$ cat /science/results
Эксперимент признан успешным.
Что именно проверяли — секрет.
Протокол унесла утка.
Утка отрицает свою причастность.</p>
<p class="terminal-block" style="--width:47ch">$ ./debug --confidence=maximum
Ошибка исчезла после перезапуска.
Мы записали это как открытие.
Потом ошибка вернулась с друзьями.
Теперь у них есть отдельный канал.</p>
<p class="terminal-block" style="--width:26ch">$ cat /office/rules
Не гладить горячий SSD.
Не спорить с вентиляторами.
Не называть таймаут «отдыхом».
Коту можно всё, но он не наш.</p>
<p class="terminal-block" style="--width:45ch">$ grep -r genius /prompts
Найдено сорок гениальных промптов.
Тридцать девять написаны ночью.
Сороковой просит их удалить.
Мы пока не решили, кому верить.</p>
<p class="terminal-block" style="--width:37ch">$ ./measure-chaos
Хаос измерен в попугаях.
Один попугай равен двум багам.
Метрика прошла код-ревью.
Попугаи подали апелляцию.</p>
<p class="terminal-block" style="--width:50ch">$ cat /lab/incident-042
Подопытный нажал «попробовать ещё».
Система восприняла это как вызов.
Часы показывали три ночи.
В соседней комнате аплодировал Pi.</p>
<p class="terminal-block" style="--width:33ch">$ shutdown --maybe
ПК пообещал лечь спать.
Сначала он закончит одну мысль.
Затем ещё одну маленькую.
Спокойной ночи отменяется.</p>
<p class="terminal-block" style="--width:16ch">$ ./fortune
Утка права.
Опять.</p>
<p class="terminal-block" style="--width:72ch">$ cat /lab/quarterly-report
Три месяца мы учили машину отвечать на вопросы, а она научилась считать, сколько раз мы спрашивали одно и то же. Отчёт засекречен, потому что цифра обидная.</p>
<p class="terminal-block" style="--width:20ch">$ ./ask-pi
Он всё слышал.
Он всё помнит.
Он очень мал.</p>
<p class="terminal-block" style="--width:64ch">$ tail -f /var/log/ideas
Идея пришла в четыре утра с пометкой «срочно». Утром выяснилось, что это рецепт бутерброда, но система уже выделила ей два гигабайта памяти.</p>
<p class="terminal-block" style="--width:24ch">$ cat /lab/warning
Не будите модель.
Она сама проснётся.
И спросит зачем.</p>
<p class="terminal-block" style="--width:80ch">$ ./simulate --users=everyone
Симуляция показала: когда все одновременно просят «быстро кое-что проверить», время становится философским понятием. Видеокарта попросила отпуск, а очередь — отдельную страницу в Википедии.</p>
</div>
{{end}}
<main><div class="shell">
<header class="topbar"><div class="brand"><img class="brand-logo" src="/assets/logo.png" alt="" width="42" height="42"><span class="brand-name">dovibecodilovka<br>labs</span></div><div class="top-meta">Общая вычислительная станция<br>Qwen4 / SmallTide</div></header>
{{if .Key}}
<div class="key-layout">
<section class="tile key-panel"><h1>Подопытный <em>допущен.</em></h1><p>Твой личный API-ключ готов. Сохрани его сейчас: второй раз мы его не покажем.</p><div class="key-box">{{.Key}}</div><dl class="key-detail"><dt>Базовый URL OpenAI API</dt><dd class="endpoint">{{.Endpoint}}</dd><dt>Модель</dt><dd><code>qwen4-35b-a3b</code></dd></dl><a class="back" href="/">К таблице лидеров</a></section>
<aside class="tile warning-tile"><strong>Не потеряй ключ.</strong><p>Входа в аккаунт и восстановления нет. Сохрани ключ в менеджере паролей, прежде чем закрыть страницу.</p></aside>
</div>
{{else}}
<button class="terminal-toggle" type="button">Пауза фона</button>
<section class="hero" aria-label="Состояние станции">
<div class="tile intro"><h1>P2P 67 SaaS<br><em>Я вайбкодер-...</em></h1><div class="intro-details"><section aria-labelledby="intro-model"><h2 id="intro-model">35 миллиардов на всех</h2><p>Одна <strong>Qwen4 35B A3B</strong> на всех и видеокарта с 16 ГБ памяти. Для каждого токена модель задействует около 3 миллиардов параметров из 35. SmallTide держит часть экспертов в видеопамяти, остальные — в RAM и на NVMe, подгружая нужных по мере работы. DFlash 2 помогает ускорить генерацию, а кеш префиксов позволяет не обрабатывать один и тот же контекст заново.</p></section><section aria-labelledby="intro-wake"><h2 id="intro-wake">Если компьютер выключен</h2><p><strong>Raspberry Pi разбудит его по Ethernet</strong> через Wake-on-LAN. Сначала запустится Windows, затем компьютер перезагрузится в Arch и загрузит модель. Первый ответ может занять около двух минут. Если в Windows кто-то играет, придётся подождать конца игры.</p><p>Через <strong>20 минут без запросов</strong> модель выгрузится из памяти. После <strong>40 минут без запросов и активности за компьютером</strong> Arch выключится.</p></section><p>Для регистрации введи общий пароль, выбери аватар и получи личный API-ключ.</p></div></div>
<div class="tile state-tile {{.State}}" data-state="{{.State}}" data-wake-configured="{{.WakeConfigured}}">
<div class="state-heading"><span>Состояние ПК / Сейчас</span><button class="status-motion-toggle" type="button">Пауза</button></div>
<div class="state-scene" aria-hidden="true"><img class="aperture-wheel" src="/assets/aperture-spinner.png" alt="" width="220" height="220"><img class="state-icon" src="{{if eq .State "gaming"}}/assets/status-gaming.png{{else if eq .State "off"}}/assets/status-sleep.png{{else}}/assets/status-loading.png{{end}}" alt="" width="88" height="88"><div class="active-avatars" aria-hidden="true"></div></div>
<div class="state-copy" aria-live="polite"><div class="state-name">{{if eq .State "ready"}}Готов{{else if eq .State "coding"}}Вайбкодят{{else if eq .State "gaming"}}Играют{{else if eq .State "starting"}}Ждём ПК{{else}}Спит{{end}}</div><p class="state-note">{{if eq .State "ready"}}Модель на месте. Можно запускать запросы.{{else if eq .State "coding"}}Сейчас кто-то активно вайбкодит.{{else if eq .State "gaming"}}ПК загружен в Windows. Модель недоступна, попробуй позже.{{else if eq .State "starting"}}Сигнал отправлен. Запрос ждёт связи с ПК.{{else if .WakeConfigured}}Отправь запрос к API — ПК проснётся и скоро ответит.{{else}}ПК спит. Пробуждение по сети пока не настроено.{{end}}</p></div>
</div>
</section>
<div class="metrics" aria-label="Нагрузка на станцию"><div class="tile metric"><span class="metric-number">{{printf "%02d" (len .People)}}</span><span class="metric-label">подопытных</span></div><div class="tile metric"><span class="metric-number">{{printf "%02d" .Queued}}</span><span class="metric-label">ждут в очереди</span></div><div class="tile metric"><span class="metric-number">02</span><span class="metric-label">запроса одновременно</span></div></div>
<section class="tile panel lab-panel" aria-labelledby="lab-title"><div class="lab-summary"><h2 id="lab-title">Пульт лаборатории</h2><span class="lab-status" id="lab-status">Подключаем приборы…</span></div><div class="lab-tabs" role="tablist" aria-label="Разделы пульта"><button type="button" class="lab-tab" role="tab" id="tab-pc" aria-selected="true" tabindex="0">Состояние ПК</button><button type="button" class="lab-tab" role="tab" id="tab-tide" aria-selected="false" tabindex="-1">SmallTide</button><button type="button" class="lab-tab" role="tab" id="tab-cost" aria-selected="false" tabindex="-1">Стоимость API</button></div><div class="cost-panel" role="tabpanel" aria-labelledby="tab-pc" id="panel-pc" tabindex="0"><dl class="lab-readings"><div class="lab-reading"><dt>Загрузка GPU</dt><dd data-lab="gpu">—</dd></div><div class="lab-reading"><dt>Видеопамять</dt><dd data-lab="vram">—</dd></div><div class="lab-reading"><dt>Оперативная память</dt><dd data-lab="ram">—</dd></div><div class="lab-reading"><dt>Нагрузка CPU · 1 мин</dt><dd data-lab="cpu">—</dd></div><div class="lab-reading"><dt>Время работы ПК</dt><dd data-lab="uptime">—</dd></div><div class="lab-reading"><dt>Генерируют / в очереди</dt><dd data-lab="activity">—</dd></div><div class="lab-reading"><dt>Запросов за всё время</dt><dd data-lab="requests">—</dd></div><div class="lab-reading"><dt>Токенов всего</dt><dd data-lab="tokens">—</dd></div><div class="lab-reading"><dt>Последний запрос · токенов/с</dt><dd data-lab="rate">—</dd></div></dl><p class="lab-note">Нагрузка CPU — среднее число активных задач за минуту. Скорость последнего завершённого запроса включает обработку промпта.</p></div><div class="cost-panel" role="tabpanel" aria-labelledby="tab-tide" id="panel-tide" hidden><p class="lab-note" id="tide-status">Данные модели недоступны</p><dl class="lab-readings"><div class="lab-reading"><dt>Экспертов в GPU</dt><dd data-lab="experts">—</dd></div><div class="lab-reading"><dt>Попадания экспертов в GPU</dt><dd data-lab="hit">—</dd></div><div class="lab-reading"><dt>Контекст · выделено / максимум</dt><dd data-lab="context">—</dd></div><div class="lab-reading"><dt>GPU · занято / бюджет</dt><dd data-lab="tide-vram">—</dd></div><div class="lab-reading"><dt>Кеш · попадания / промахи</dt><dd data-lab="cache">—</dd></div><div class="lab-reading"><dt>Чтения экспертов с диска</dt><dd data-lab="disk">—</dd></div><div class="lab-reading"><dt>Принято токенов за шаг</dt><dd data-lab="draft">—</dd></div><div class="lab-reading"><dt>Линий модели</dt><dd data-lab="lanes">—</dd></div></dl><p class="lab-note">Данные SmallTide сбрасываются при перезапуске или выгрузке модели.</p><details class="lab-map"><summary>Открыть живую карту экспертов</summary><p class="lab-note">Текст токенов скрыт. Карта доступна, пока модель загружена.</p><div class="lab-map-frame"></div></details></div><div class="cost-panel" role="tabpanel" aria-labelledby="tab-cost" id="panel-cost" hidden><p class="cost-summary" id="lab-cost-summary">Загружаем статистику…</p><div id="lab-prices"></div></div></section>
<div class="work">
<section class="tile panel {{if not .People}}board-empty{{end}}" aria-labelledby="board"><div class="panel-head"><h2 id="board">Таблица лидеров</h2><span class="panel-index">Потрачено токенов</span></div>{{if .People}}<div class="table-scroll" role="region" aria-labelledby="board" tabindex="0"><table><thead><tr><th>Место</th><th>Подопытный</th><th>Токены</th><th>Запросы</th></tr></thead><tbody>{{range $i, $p := .People}}<tr><td><span class="rank-number">{{$i | rank}}</span></td><td><button type="button" class="person person-button" data-person-name="{{$p.Name}}" data-prompt="{{$p.PromptTokens}}" data-completion="{{$p.CompletionTokens}}" data-biggest="{{$p.BiggestPrompt}}" aria-label="Стоимость API для {{$p.Name}}"><img class="avatar" src="{{avatarPath $p.Avatar}}" alt="" width="42" height="42" decoding="async"><span class="person-name">{{$p.Name}}<span class="substat">Самый большой промпт: <span title="{{$p.BiggestPrompt}}">{{compact $p.BiggestPrompt}}</span> · Из кеша: <span title="{{$p.CachedTokens}}">{{compact $p.CachedTokens}}</span></span></span></button></td><td class="token-value" title="{{total $p}}">{{compact (total $p)}}</td><td>{{$p.Requests}}</td></tr>{{end}}</tbody></table></div>{{else}}<div class="empty-state"><div class="empty-art" aria-hidden="true"><span></span><span></span><span></span></div><p>Пока тут тихо. Первый подопытный сразу возглавит таблицу.</p></div>{{end}}<p class="footnote">Статистика обновляется после завершения запросов к Qwen4. Токены из кеша входят в общий счёт.</p></section>
<section class="tile panel" aria-labelledby="join"><div class="panel-head"><h2 id="join">Заходи в камеру</h2><span class="panel-index">Регистрация</span></div><p class="form-intro">Общий пароль открывает регистрацию. Личный API-ключ покажем один раз после неё.</p><form action="/register" method="post"><div class="field"><label for="name">Твоё имя</label><input id="name" name="name" type="text" autocomplete="name" minlength="2" maxlength="40" required></div><div class="field"><label for="password">Общий пароль</label><input id="password" name="password" type="password" autocomplete="current-password" required></div><fieldset><legend>Выбери аватар</legend><div class="avatars">{{range $i, $a := .Avatars}}<label><input type="radio" name="avatar" value="{{$a}}" aria-label="{{avatarName $i}}" {{if eq $i 0}}checked{{end}} required><span aria-hidden="true"><img src="/assets/avatars/{{$a}}.png" alt="" width="72" height="72" decoding="async"></span></label>{{end}}</div></fieldset><button class="submit" type="submit">Получить API-ключ</button><p class="registration-note">Сохрани ключ. Куки, пароля от аккаунта и восстановления нет.</p></form></section>
</div>
<dialog id="person-cost-dialog" class="cost-dialog" aria-labelledby="person-cost-title" closedby="any"><div class="cost-dialog-head"><h1 class="cost-title" id="person-cost-title">Стоимость API</h1><form method="dialog"><button class="cost-close" autofocus>Закрыть</button></form></div><p class="cost-summary" id="person-cost-summary"></p><div id="person-prices"></div></dialog>
<template id="prices-template"><div class="prices"><section class="price-group"><h3>Others</h3><div class="price-row" data-input-price="0.06" data-output-price="0.36"><span class="price-name">Qwen4 35B A3B <small class="price-rates">$0.06 / $0.36 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="0.15" data-output-price="0.6" data-long-input-price="0.3" data-long-output-price="1.2" data-range-always="true"><span class="price-name">DeepSeek V4.1 Flash <small class="price-rates">$0.15–0.30 / $0.60–1.20 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="3" data-output-price="15"><span class="price-name">Gemini 4 Neon <small class="price-rates">$3 / $15 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="2" data-output-price="6" data-long-input-price="4" data-long-output-price="12" data-long-threshold="199999"><span class="price-name">Grok 4.6 <small class="price-rates">от $2 / $6 за 1M</small></span><strong class="price-value">—</strong></div></section><section class="price-group"><h3>OpenAI</h3><div class="price-row" data-input-price="2" data-output-price="10"><span class="price-name">GPT-6.2 Sol <small class="price-rates">$2 / $10 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="8" data-output-price="40"><span class="price-name">GPT-6.2 Astra <small class="price-rates">$8 / $40 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="1" data-output-price="5"><span class="price-name">GPT-6.1 Terra <small class="price-rates">$1 / $5 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="0.1" data-output-price="0.5"><span class="price-name">GPT-6 Luna <small class="price-rates">$0.10 / $0.50 за 1M</small></span><strong class="price-value">—</strong></div></section><section class="price-group"><h3>Anthropic</h3><div class="price-row" data-input-price="0.1" data-output-price="0.5" data-long-input-price="0.5" data-long-output-price="2.5"><span class="price-name">Claude Haiku 5.5 <small class="price-rates">от $0.10 / $0.50 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="2" data-output-price="10"><span class="price-name">Claude Sonnet 5.5 <small class="price-rates">$2 / $10 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="4" data-output-price="20"><span class="price-name">Claude Opus 5.5 <small class="price-rates">$4 / $20 за 1M</small></span><strong class="price-value">—</strong></div><div class="price-row" data-input-price="8" data-output-price="40"><span class="price-name">Claude Fable 5.2 <small class="price-rates">$8 / $40 за 1M</small></span><strong class="price-value">—</strong></div></section></div><p class="pricing-copy">Примерная стоимость по стандартным тарифам за вход / выход, без скидок за кеш и дополнительных услуг. Токены других моделей могут считаться иначе. Haiku дороже при запросах длиннее 100K, Grok — от 200K; для них показан диапазон, если такие запросы были. У DeepSeek цена зависит от времени суток, поэтому указан диапазон. Цены на 8 декабря 2026: <a href="https://docs.qwencloud.com/models/qwen4-35b-a3b" target="_blank" rel="noopener noreferrer">QwenCloud</a> · <a href="https://developers.openai.com/api/docs/pricing" target="_blank" rel="noopener noreferrer">OpenAI</a> · <a href="https://platform.claude.com/docs/en/about-claude/pricing" target="_blank" rel="noopener noreferrer">Anthropic</a> · <a href="https://api-docs.deepseek.com/quick_start/pricing/" target="_blank" rel="noopener noreferrer">DeepSeek</a> · <a href="https://blog.google/innovation-and-ai/models-and-research/gemini-models/introducing-gemini-4-neon/" target="_blank" rel="noopener noreferrer">Google</a> · <a href="https://x.ai/news/grok-4-6-amazon-bedrock" target="_blank" rel="noopener noreferrer">Grok</a>.</p></template>
<script src="/assets/terminal.js" defer></script>
<script src="/assets/status.js?v=wake-2" defer></script>
<script src="/assets/lab.js?v=smalltide-3" defer></script>
{{end}}
</div></main>
</body>
</html>`

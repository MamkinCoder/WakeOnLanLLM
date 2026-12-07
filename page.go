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
body{position:relative;margin:0;min-width:320px;background:#e8eef2}
body::before{content:"";position:fixed;inset:0;z-index:2;pointer-events:none;background:repeating-linear-gradient(0deg,#fff 0 1px,#8196a4 1px 2px),repeating-linear-gradient(90deg,#1599d52b 0 1px,#ec79252b 1px 2px);background-blend-mode:overlay;mix-blend-mode:multiply;animation:scanline-flicker .1s linear infinite alternate}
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
.hero .intro,.metrics .tile,.work .tile{background:#ffffffe0}
.intro{padding:clamp(25px,4vw,48px);min-height:290px;display:flex;flex-direction:column;justify-content:center}
h1,h2,h3,p{margin-top:0}
h1,h2,h3,.metric-number,.state-name,.rank-number{font-family:"Roboto Condensed",sans-serif}
h1{font-size:clamp(3.35rem,8vw,6rem);font-weight:700;line-height:.91;letter-spacing:-.025em;margin-bottom:20px;max-width:680px;text-wrap:balance}
.intro h1{font-size:clamp(2.4rem,5.5vw,4.4rem);overflow-wrap:anywhere}
h1 em{font-style:normal;color:#087bc5}
.intro p{max-width:54ch;color:#466071;font-size:1.04rem;margin-bottom:0}
.state-tile{background:#e8f4fce0;padding:27px 28px;display:flex;flex-direction:column;justify-content:space-between;min-height:290px;isolation:isolate;container-type:inline-size}
.state-tile:before{content:"";position:absolute;width:188px;height:188px;right:-48px;top:-50px;border-radius:38px;transform:rotate(22deg);background:#d4eaf8;box-shadow:0 16px 30px #227fb42d;z-index:-1}
.state-tile.ready{background:#e5f3fce0}.state-tile.gaming{background:#fff0e4e0}.state-tile.off{background:#edf1f3e0}
.state-heading{font-family:"Roboto Condensed",sans-serif;letter-spacing:.12em;font-size:.92rem;font-weight:700;text-transform:uppercase;color:#385771}
.signal{width:48px;height:48px;border-radius:14px;background:#087bc5;box-shadow:0 8px 17px #087bc56b;align-self:flex-end}
.gaming .signal{background:#e97020;box-shadow:0 8px 17px #e970206b}.off .signal{background:#81909b;box-shadow:0 8px 17px #81909b38}
.ready .signal{animation:signal 3.2s ease-in-out infinite}
@keyframes signal{50%{box-shadow:0 12px 28px #087bc5a0;background:#119be8}}
.state-name{font-size:clamp(2.3rem,4vw,3rem);font-size:clamp(2.3rem,15cqi,4.7rem);font-weight:700;text-transform:uppercase;line-height:.86;letter-spacing:-.025em;margin:8px 0 7px}
.state-note{color:#466071;font-size:.9rem;margin:0}
.metrics{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px;margin:18px 0 32px}
.metric{padding:16px 22px;display:flex;align-items:baseline;gap:12px;min-height:74px}
.metric-number{font-size:2.55rem;line-height:1;font-weight:700;color:#087bc5;font-variant-numeric:tabular-nums}
.metric:nth-child(2) .metric-number{color:#e97020}
.metric-label{color:#496273;font-size:.85rem;font-weight:650}
.work{display:grid;grid-template-columns:minmax(0,1.28fr) minmax(320px,.72fr);gap:20px;align-items:start}
.panel{padding:clamp(20px,3vw,32px)}
.panel-head{display:flex;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:17px}
h2{font-size:clamp(2rem,4vw,2.7rem);font-weight:700;line-height:1.02;letter-spacing:-.01em;margin:0}
.panel-index{font-family:"Roboto Condensed",sans-serif;font-size:.94rem;font-weight:700;letter-spacing:.1em;color:#557183;text-transform:uppercase}
.table-scroll{overflow-x:auto}
table{width:100%;border-collapse:collapse;min-width:520px;text-align:left;font-variant-numeric:tabular-nums}
th{font-family:"Roboto Condensed",sans-serif;text-transform:uppercase;letter-spacing:.1em;font-size:.85rem;color:#537085;font-weight:700;padding:10px 8px;border-bottom:2px solid #c8dce8}
td{padding:13px 8px;border-bottom:1px solid #dfe8ed;vertical-align:middle}
th:nth-child(3),th:nth-child(4),td:nth-child(3),td:nth-child(4){text-align:right}
tbody tr:first-child{background:#e7f4fc}
.rank-number{display:inline-grid;place-items:center;width:34px;height:34px;border-radius:9px;background:#e6edf2;color:#476174;font-size:1.25rem;font-weight:700}
tbody tr:first-child .rank-number{background:#087bc5;color:#fff;box-shadow:0 3px 12px #087bc55a}
.person{display:flex;align-items:center;gap:11px;font-weight:700;min-width:0}
.person-name{overflow-wrap:anywhere}
.avatar{flex:none;width:42px;height:42px;border-radius:11px;box-shadow:inset 0 1px 3px #8ca4b51f}
.avatar-art{display:block;background-color:#f4f7f9;background-image:url("/assets/avatars.png");background-repeat:no-repeat;background-size:600% 400%}
.avatar-sprite-0{background-position:0% 0%}
.avatar-sprite-1{background-position:20% 0%}
.avatar-sprite-2{background-position:40% 0%}
.avatar-sprite-3{background-position:60% 0%}
.avatar-sprite-4{background-position:80% 0%}
.avatar-sprite-5{background-position:100% 0%}
.avatar-sprite-6{background-position:0% 33.333333%}
.avatar-sprite-7{background-position:20% 33.333333%}
.avatar-sprite-8{background-position:40% 33.333333%}
.avatar-sprite-9{background-position:60% 33.333333%}
.avatar-sprite-10{background-position:80% 33.333333%}
.avatar-sprite-11{background-position:100% 33.333333%}
.avatar-sprite-12{background-position:0% 66.666667%}
.avatar-sprite-13{background-position:20% 66.666667%}
.avatar-sprite-14{background-position:40% 66.666667%}
.avatar-sprite-15{background-position:60% 66.666667%}
.avatar-sprite-16{background-position:80% 66.666667%}
.avatar-sprite-17{background-position:100% 66.666667%}
.avatar-sprite-18{background-position:0% 100%}
.avatar-sprite-19{background-position:20% 100%}
.avatar-sprite-20{background-position:40% 100%}
.avatar-sprite-21{background-position:60% 100%}
.avatar-sprite-22{background-position:80% 100%}
.avatar-sprite-23{background-position:100% 100%}
.substat{display:block;color:#546d7d;font-size:.78rem;font-weight:450;margin-top:2px}
.token-value{font-family:"Roboto Condensed",sans-serif;font-size:1.55rem;font-weight:700;color:#0b639e}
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
.avatars span{width:100%;aspect-ratio:1;border-radius:10px;background-color:#f3f7f9;box-shadow:inset 0 1px 4px #8397a827;transition:background-color .18s ease,box-shadow .18s ease,transform .18s ease}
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
@media(max-width:850px){.hero,.work{grid-template-columns:1fr}.state-tile{min-height:210px}.key-layout{grid-template-columns:1fr}.metrics{margin-bottom:22px}.board-empty{min-height:0}.empty-state{min-height:210px}}
@media(max-width:530px){main{padding:12px 12px 42px}.shell{padding:4px}.topbar{gap:8px;padding:5px 3px 18px}.brand{gap:8px;font-size:1.1rem}.brand-logo{width:34px;height:34px}.top-meta{font-size:.68rem;max-width:90px}.intro{min-height:235px;padding:30px 24px}.state-tile{min-height:190px;padding:22px}.metrics{gap:8px}.metric{display:block;min-height:78px;padding:14px}.metric-number{font-size:2.1rem}.metric-label{display:block;font-size:.74rem}.panel{padding:21px 17px}.avatars{gap:5px}h1{font-size:3.3rem}table{min-width:0}th:nth-child(4),td:nth-child(4){display:none}th:first-child{width:48px}th:nth-child(3){width:78px}td{padding:9px 5px}.avatar{width:36px;height:36px}.rank-number{width:28px;height:28px}.terminal-field{grid-template-columns:1fr;grid-template-rows:repeat(24,minmax(0,1fr));font-size:.68rem;line-height:1.25;color:#9da9b3}}
@media(prefers-reduced-motion:reduce){body::before{animation:none;opacity:.44}.ready .signal{animation:none}.avatars span,.submit{transition:none}.terminal-field,.terminal-toggle{display:none}}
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
<div class="tile intro"><h1>P2P 67 SaaS<br><em>Я вайбкодер-...</em></h1><p>Одна модель Qwen4 на всех. Вводи общий пароль, выбирай аватар и отправляй запросы. Когда настроим пробуждение по сети, маленький Pi сам поднимет выключенный ПК.</p></div>
<div class="tile state-tile {{.State}}" role="status"><div class="state-heading">Состояние ПК / Сейчас</div><div class="signal" aria-hidden="true"></div><div><div class="state-name">{{if eq .State "ready"}}Готов{{else if eq .State "gaming"}}Играют{{else}}Выключен{{end}}</div><p class="state-note">{{if eq .State "ready"}}Модель принимает запросы.{{else if eq .State "gaming"}}Сейчас на ПК играют. Попробуй позже.{{else if .WakeConfigured}}ПК проснётся после следующего запроса.{{else}}Пробуждение по сети пока не настроено.{{end}}</p></div></div>
</section>
<div class="metrics" aria-label="Нагрузка на станцию"><div class="tile metric"><span class="metric-number">{{len .People}}</span><span class="metric-label">подопытных</span></div><div class="tile metric"><span class="metric-number">{{.Queued}}</span><span class="metric-label">ждут в очереди</span></div><div class="tile metric"><span class="metric-number">02</span><span class="metric-label">запроса одновременно</span></div></div>
<div class="work">
<section class="tile panel {{if not .People}}board-empty{{end}}" aria-labelledby="board"><div class="panel-head"><h2 id="board">Таблица лидеров</h2><span class="panel-index">Потрачено токенов</span></div>{{if .People}}<div class="table-scroll"><table><thead><tr><th>Место</th><th>Подопытный</th><th>Токены</th><th>Запросы</th></tr></thead><tbody>{{range $i, $p := .People}}<tr><td><span class="rank-number">{{$i | rank}}</span></td><td><div class="person"><span class="avatar avatar-art avatar-sprite-{{$p.Avatar | avatarIndex}}" aria-hidden="true"></span><span class="person-name">{{$p.Name}}<span class="substat">Самый большой промпт: {{$p.BiggestPrompt}} · Из кеша: {{$p.CachedTokens}}</span></span></div></td><td class="token-value">{{total $p}}</td><td>{{$p.Requests}}</td></tr>{{end}}</tbody></table></div>{{else}}<div class="empty-state"><div class="empty-art" aria-hidden="true"><span></span><span></span><span></span></div><p>Пока тут тихо. Первый подопытный сразу возглавит таблицу.</p></div>{{end}}<p class="footnote">Статистика обновляется после завершения запросов к SmallTide. Токены из кеша входят в общий счёт.</p></section>
<section class="tile panel" aria-labelledby="join"><div class="panel-head"><h2 id="join">Заходи в камеру</h2><span class="panel-index">Регистрация</span></div><p class="form-intro">Общий пароль открывает регистрацию. Личный API-ключ покажем один раз после неё.</p><form action="/register" method="post"><div class="field"><label for="name">Твоё имя</label><input id="name" name="name" type="text" autocomplete="name" minlength="2" maxlength="40" required></div><div class="field"><label for="password">Общий пароль</label><input id="password" name="password" type="password" autocomplete="current-password" required></div><fieldset><legend>Выбери аватар</legend><div class="avatars">{{range $i, $a := .Avatars}}<label><input type="radio" name="avatar" value="{{$a}}" aria-label="{{avatarName $i}}" {{if eq $i 0}}checked{{end}} required><span class="avatar-art avatar-sprite-{{$i}}" aria-hidden="true"></span></label>{{end}}</div></fieldset><button class="submit" type="submit">Получить API-ключ</button><p class="registration-note">Сохрани ключ. Куки, пароля от аккаунта и восстановления нет.</p></form></section>
</div>
<script src="/assets/terminal.js" defer></script>
{{end}}
</div></main>
</body>
</html>`

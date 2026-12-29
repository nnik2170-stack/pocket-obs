import os,subprocess,time,socket,threading,json,tempfile,hashlib,base64
from websockets.sync.server import serve
from playwright.sync_api import sync_playwright
ip=socket.gethostbyname(socket.gethostname())
calls=[]
params={'Mode':'Advanced','RecRB':'false','RecRBTime':'20'}

def handler(ws):
 global db,mute
 def send(op,**d):ws.send(json.dumps(dict(op=op,d=d)))
 send(0,authentication=dict(salt="a",challenge="b"))
 m=json.loads(ws.recv())
 enc=lambda x:base64.b64encode(hashlib.sha256(x.encode()).digest()).decode()
 if m['d']['authentication']!=enc(enc('testa')+'b'):return
 live=False;send(2);scene="Игра";mute={};db={};buffer=False
 for raw in ws:
  m=json.loads(raw)['d'];t=m['requestType'];a=m['requestData'];calls.append((t,a))
  if t=="StartStream":live=True
  if t=="StopStream":live=False
  if t=="SetCurrentProgramScene":scene=a["sceneName"]
  if t=="SetInputMute":mute[a['inputName']]=a['inputMuted']
  if t=="SetInputVolume":db[a['inputName']]=a['inputVolumeDb']
  if t=='SetProfileParameter':
   assert a['parameterCategory']=='AdvOut'
   params[a['parameterName']]=a['parameterValue']
  if t=="StartReplayBuffer" :buffer=True
  if t=="SaveReplayBuffer":send(5,eventType='ReplayBufferSaved',eventData=dict(savedReplayPath='D:/Clips/game.mkv'))
  send(5,eventType="InputVolumeMeters",eventData=dict(inputs=[dict(inputName="Mic",inputLevelsMul=[[0.2,0.3,0.4]])]))
  d=dict(GetProfileParameter=dict(parameterValue=params.get(a.get('parameterName'))),GetSceneList=dict(scenes=[dict(sceneName=n) for n in ('Игра','Пауза')],currentProgramSceneName=scene),GetStreamStatus=dict(outputActive=live,outputDuration=987000),GetReplayBufferStatus=dict(outputActive=buffer),GetInputList=dict(inputs=[dict(inputName="Mic",inputKind="wasapi_input_capture"),dict(inputName="Discord"),dict(inputName="Custom")]),GetInputMute=dict(inputMuted=mute.get(a.get("inputName"),False)),GetInputVolume=dict(inputVolumeDb=db.get(a.get("inputName"),-6)),GetSourceScreenshot=dict(imageData='data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==')).get(t,{})
  send(7,requestId=m['requestId'],requestStatus=dict(result=True),responseData=d)
srv=serve(handler,'127.0.0.1',4557);threading.Thread(target=srv.serve_forever,daemon=True).start()
from pathlib import Path
root=Path(tempfile.mkdtemp())
conf=root/'obs-studio/plugin_config/obs-websocket/config.json';conf.parent.mkdir(parents=True)
conf.write_text(json.dumps(dict(server_password='test',server_port=4557,server_enabled=True,auth_required=True)))
p=subprocess.Popen(['./check'],env=dict(os.environ,XDG_CONFIG_HOME=str(root)))
try:
 with sync_playwright() as pw:
  b=pw.chromium.launch(executable_path='/tmp/chromium',args=['--no-sandbox','--no-proxy-server'])
  page=b.new_page(viewport=dict(width=390,height=844));page.set_default_timeout(8500)
  page.on('pageerror',lambda e:print(e));page.on('console',lambda e:print(e.text[:140]) if e.type=='error' else None)
  page.goto("http://localhost:17891");page.wait_for_selector('#replay')
  assert page.input_value('#language')=='en'
  assert page.inner_text('#tabs button:first-child')=='Scenes'
  assert page.evaluate("statusText('Порт 4455 вернул HTTP 400 вместо WebSocket. Сверь порт в OBS.')").startswith('Port 4455 returned HTTP 400')
  assert page.evaluate("statusText('Нет подключения к OBS на портах [4455 4456]. Запусти OBS на этом ПК, включи сервер WebSocket и сверь порт.')").startswith('Cannot reach OBS')
  def switch(page,code):
   with page.expect_navigation():
    page.select_option('#language',code)
   page.wait_for_function("lang=>document.documentElement.lang===lang",arg=code)
   assert page.input_value('#language')==code
  for code,scenes in [('de','Szenen'),('zh-CN','场景'),('ja','シーン'),('en','Scenes'),('ru','Сцены')]:
   switch(page,code)
   page.wait_for_selector('#replay')
   assert page.inner_text('#tabs button:first-child')==scenes
   assert page.evaluate('document.body.scrollWidth')<=390
   if code!='ru':
    assert page.evaluate("""()=>!/[а-яё]/i.test(document.querySelector('#settings').textContent)"""),page.inner_text('#settings')
  print("Five desktop languages verified")
  page.on('dialog',lambda dialog:dialog.accept())
  page.click('#replay');page.wait_for_selector('#result:has-text("120")')
  assert params['RecRBTime']=='120' and params['RecRB']=='true'
  page.click('#studio summary');page.fill('#tid','exampleclient123');page.fill('#did','12345')
  with page.expect_download() as dl:page.click('#publish')
  data=dl.value.path().read_bytes();assert data.startswith(Path('./check').read_bytes()) and data[len(Path('./check').read_bytes()):]==b'\nPocketOBS-PUBLIC-ID-v1:{"Twitch":"exampleclient123","Alerts":"12345"}'
  print("Distribution verified")
  page.click('#more summary')
  page.wait_for_function("document.querySelector('#gameChoice').options.length===4")
  page.select_option('#gameChoice','Custom')
  page.select_option('#discordChoice','Custom')
  page.click('#save');page.wait_for_selector('#toast:has-text("разные")')
  page.select_option('#discordChoice','Discord');page.click('#save')
  page.wait_for_selector('#toast:has-text("Сохранено")')
  page.reload();page.wait_for_function("document.querySelector('#gameChoice').value==='Custom'")
  page.wait_for_timeout(500)
  print(page.inner_text('#ip'));key=page.inner_text("#key");url=page.inner_text('#ip').split()[0]+'/'
  assert page.locator('code#ip').inner_text()=='http://127.0.0.1:17892'
  assert page.locator('select#ip').count()==0
  page.wait_for_function("document.querySelector('#qr').naturalWidth===492")
  assert not page.is_visible('#feedback')
  page.goto('http://localhost:17891/#phone')
  page.wait_for_function("document.querySelector('#qr').naturalWidth===492")
  page.wait_for_timeout(500)
  assert page.evaluate("document.querySelector('#qr').getBoundingClientRect().bottom<innerHeight")
  photo=page.locator('#qr').screenshot()
  import base64
  angled=base64.b64decode(page.evaluate("""()=>{
   const c=document.createElement('canvas'),g=c.getContext('2d'),qr=document.getElementById('qr')
   c.width=2400;c.height=3200;g.fillStyle='#242631';g.fillRect(0,0,c.width,c.height)
   g.save();g.translate(800,1050);g.rotate(.26);g.transform(.92,.08,.04,.96,0,0)
   g.filter='blur(1.3px) brightness(68%)';g.drawImage(qr,-270,-270,540,540);g.restore()
   g.fillStyle='rgba(0,0,0,.13)';for(let y=0;y<c.height;y+=4)g.fillRect(0,y,c.width,1)
   return c.toDataURL('image/jpeg',.72).split(',')[1]
  }"""))
  phone=b.new_page(viewport=dict(width=390,height=844),has_touch=True)
  phone.add_init_script("Object.defineProperty(navigator,'vibrate',{value:undefined});Object.defineProperty(HTMLInputElement.prototype,'switch',{value:false})")
  phone.goto(url);phone.wait_for_selector('#scan')
  assert phone.locator('#photo').get_attribute('capture')=='environment'
  with phone.expect_file_chooser() as picker:phone.tap('#scan')
  phone.route('**/jsQR.js',lambda route:route.abort())
  picker.value.set_files(dict(name='angled.jpg',mimeType='image/jpeg',buffer=angled))
  phone.wait_for_selector('#pic')
  assert phone.evaluate("localStorage.panel") == key
  phone.evaluate("localStorage.clear()")
  phone.unroute('**/jsQR.js')
  phone.route('**/zxing.js',lambda route:route.abort())
  phone.reload();phone.wait_for_selector('#album',state='attached')
  phone.set_input_files('#album',dict(name='qr.png',mimeType='image/png',buffer=photo))
  phone.wait_for_selector('#pic')
  phone.close()
  print("Camera and gallery verified")
  page.add_init_script("window.taps=[];Object.defineProperty(navigator,'vibrate',{configurable:true,value:ms=>{taps.push(ms);return true}})")
  page.goto(url);page.fill('#code','wrong');page.click('#pair button');page.wait_for_timeout(800);assert page.is_visible('#login')
  page.fill('#code',url+'#'+key);page.click('#pair button');page.wait_for_selector('#pic');print(page.inner_text('body')[:320])
  assert page.input_value('#language')=='en'
  for code,labels in [('de','Stream starten'),('zh-CN','开始直播'),('ja','配信開始'),('ru','Начать эфир')]:
   switch(page,code)
   page.wait_for_selector('#pic')
   assert page.inner_text('#broadcast')==labels
   assert page.locator('#sceneList').inner_text().find('Пауза')>=0
   assert page.evaluate('document.body.scrollWidth')<=390
  print("Mobile languages and original scene names verified")
  assert page.evaluate("document.body.scrollWidth")<=390
  page.evaluate("taps.length=0")
  page.click('#tabs button:nth-child(2)')
  assert page.evaluate('taps')==[18]
  page.click('#vibrate');page.click('#tabs button:first-child')
  assert page.evaluate('taps')==[18]
  page.reload();page.wait_for_selector('#pic')
  assert page.get_attribute('#vibrate','aria-pressed')=='false'
  page.click('#vibrate')
  assert page.evaluate('taps')==[18]
  page.evaluate("document.querySelector('#tabs button:first-child').click()")
  assert page.evaluate('taps')==[18]
  page.evaluate("() => { Object.defineProperty(navigator,'vibrate',{value:()=>{throw Error('unsupported')}}) }")
  page.click('#broadcast');page.wait_for_selector('#broadcast:has-text("Завершить")')
  page.click('#broadcast');page.wait_for_selector('#broadcast:has-text("Начать")')
  assert [t for t,a in calls if t in ('StartStream','StopStream')]==['StartStream','StopStream']
  page.click('#editStream')
  page.wait_for_selector('#titleInfo:has-text("Twitch")')
  page.fill('#streamNote','Раунд 8 — клатч')
  page.click('#saveNote');page.wait_for_selector('#noteInfo:has-text("сохранена")')
  page.click('#editStream');page.click('#editStream')
  page.wait_for_function("document.querySelector('#streamNote').value==='Раунд 8 — клатч'")
  page.click('#editStream')
  page.click('text=Пауза');page.click('#mic');page.click('#clip');page.wait_for_selector('#clip:has-text("Клип")');page.click('#clip');page.wait_for_selector('#path:has-text("game.mkv")')
  page.click('#tabs button:nth-child(2)')
  page.wait_for_function("document.querySelectorAll('#featured input').length===3")
  assert page.evaluate("document.body.scrollWidth")<=390
  for i,name in enumerate(['Custom','Discord','Mic']):
   sel='#featured>div:nth-child(%d) '%(i+1)
   page.locator(sel+'input').press('ArrowRight')
   page.wait_for_timeout(450)
   assert db==dict.fromkeys(['Custom','Discord','Mic'][:i+1],-5.5),db
   page.click(sel+'button')
   page.wait_for_timeout(450)
   assert mute[name]==(name!='Mic'),mute
  print("Three independent channels verified")
  assert page.evaluate("fetch('/settings',{method:'POST',headers:{'X-Panel':localStorage.panel}}).then(r=>r.status)")==403
  assert page.evaluate('''fetch('/action',{method:'POST',headers:{'X-Panel':localStorage.panel},body:JSON.stringify({Op:'setupReplay'})}).then(r=>r.status)''')==403
  page.goto(url+'chat');page.wait_for_selector('#chat');assert not page.is_visible('#controls')
  page.evaluate("""render({...last,chat:[{name:'alex',text:'Привет <img>'}],donations:[{ID:5,Username:'Test',Amount:100,Currency:'RUB',Message:'Спасибо'}],viewers:42})""")
  assert page.evaluate("document.querySelector('#messages').textContent.includes('Привет <img>') && document.querySelector('#alerts').textContent.includes('100 RUB')")
  for fallback in (False,True):
   tab=b.new_page(viewport=dict(width=390,height=844),has_touch=True)
   tab.add_init_script("Object.defineProperty(navigator,'vibrate',{value:undefined});"+("Object.defineProperty(HTMLInputElement.prototype,'switch',{value:false});" if fallback else "")+"localStorage.panel="+json.dumps(key))
   tab.goto(url);tab.wait_for_selector('#vibrate')
   assert tab.locator('#testPulse').count()==0
   tab.set_viewport_size(dict(width=390,height=540))
   tab.evaluate("document.body.style.paddingBottom='800px'")
   tab.wait_for_timeout(280)
   session=tab.context.new_cdp_session(tab)
   def touch(kind,x=0,y=0):
    session.send('Input.dispatchTouchEvent',dict(type=kind,touchPoints=[] if kind=='touchEnd' else [dict(x=x,y=y)]))
   for index in (1,2,3,0):
    startY=tab.evaluate("()=>{window.scrollTo(0,0);document.querySelector('#tabs').scrollIntoView({block:'center'});return scrollY}")
    tab.wait_for_timeout(250)
    box=tab.locator('#tabs > *').nth(index).bounding_box()
    x,y=box['x']+box['width']/2,box['y']+box['height']/2
    assert y<540
    touch('touchStart',x,y)
    for dy in (6,15,32,55,80):
     touch('touchMove',x,y-dy)
     tab.wait_for_timeout(30)
    touch('touchEnd')
    tab.wait_for_timeout(180)
    assert tab.is_visible('#scenes') and tab.evaluate('scrollY')>startY
    assert tab.locator('#tabs input:checked').count()==0
   tab.set_viewport_size(dict(width=390,height=844))
   tab.evaluate("document.body.style.paddingBottom='';window.scrollTo(0,0)")
   tab.wait_for_timeout(350)
   tab.locator('#tabs > *').nth(1).tap()
   assert tab.is_visible('#audio')
   if fallback:
    assert tab.locator('#tabs input[switch]').nth(1).is_checked()
    tab.locator('.touchBox:has(#vibrate)').tap()
    assert tab.get_attribute('#vibrate','aria-pressed')=='false'
    tab.locator('#tabs > *').first.tap()
    assert tab.is_visible('#scenes')
    tab.tap('#vibrate')
    tab.wait_for_selector('#sceneList .touchBox')
    n=len([x for x in calls if x[0]=='SetCurrentProgramScene'])
    tab.locator('#sceneList .touchBox').first.tap()
    tab.wait_for_timeout(600)
    assert len([x for x in calls if x[0]=='SetCurrentProgramScene'])==n+1
    assert tab.evaluate('document.body.scrollWidth')<=390
   else:assert tab.is_disabled('#vibrate')
   tab.close()
  print("OK")
finally:p.terminate();srv.shutdown()

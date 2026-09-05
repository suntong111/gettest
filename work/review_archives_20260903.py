from pathlib import Path
import tarfile,io,re,json
BASE=Path('D:/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file/2026-08')
OUT=Path('D:/Go/workspace/gin/work/material-review-20260903')
terms=[b'PostOnvifVmsVideo',b'DeleteOnvifVmsVideo',b'ImsPhotoTest',b'WsMessageHandle',b'vmsVideoControl',b'LiveStatCheck',b'spragFoldJobRealTimeCheck',b'websocket.Dial',b'/vms/video',b'/vms/analysis',b'/vms/detection',b'/vms/status',b'-aimodel',b'libx264',b'nvenc',b'ZLMediaKit',b's_mims_',b's_mss_',b'rtspUrl1',b'rtspUrl2']
for name in ('nmm_server_Upgrade.tar.gz','vdm_server_Upgrade(1).tar.gz','vms_server_Upgrade.tar.gz','webMims_server_Upgrade.tar.gz','live_server_Upgrade.tar.gz'):
    with tarfile.open(BASE/name) as outer:
        nested=next(m for m in outer if m.name.endswith('.tar.gz'))
        with tarfile.open(fileobj=outer.extractfile(nested),mode='r|gz') as inner:
            inventory=[]; hits={}
            for m in inner:
                inventory.append(f'{m.size}\t{m.name}')
                if not m.isfile(): continue
                p=Path(m.name)
                if p.name.endswith('_main') or p.name=='live_server':
                    data=inner.extractfile(m).read()
                    hits[m.name]={'bytes':len(data),'terms':{t.decode():[x.start() for x in re.finditer(re.escape(t),data)][:8] for t in terms if t in data},'vms_paths':sorted(set(x.decode() for x in re.findall(rb'/vms/[A-Za-z0-9_/-]{1,35}',data)))}
                    snippets=[]
                    for token in (b'./codec',b'-aimodel',b'rtsp://%s',b'rtmp://%s'):
                        offset=data.find(token)
                        if offset>=0: snippets.append({'token':token.decode(),'offset':offset,'excerpt':data[max(0,offset-30):offset+200].decode('utf8','replace')})
                    hits[m.name]['snippets']=snippets
                if p.suffix in ('.conf','.sql','.sh','.json') or p.name=='nginx.conf':
                    dest=OUT/'tar-text'/name.removesuffix('.tar.gz')/p
                    if dest.resolve().is_relative_to((OUT/'tar-text').resolve()):
                        dest.parent.mkdir(parents=True,exist_ok=True)
                        dest.write_bytes(inner.extractfile(m).read())
            (OUT/(name+'.inner.txt')).write_text('\n'.join(inventory),encoding='utf8')
            (OUT/(name+'.evidence.json')).write_text(json.dumps(hits,ensure_ascii=False,indent=2),encoding='utf8')
            print(name,len(inventory),'members',json.dumps(hits,ensure_ascii=True))

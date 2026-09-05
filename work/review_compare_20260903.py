from pathlib import Path
import re,json,tarfile
OUT=Path('D:/Go/workspace/gin/work/material-review-20260903')
BASE=Path('D:/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file/2026-08')
src=OUT/'zip-source/mims/src'
routes=re.findall(r'^\s*r\.Add(?:Raw)?\("([^"]+)"',(src/'routers/router.go').read_text(encoding='utf8'),re.M)
result={'zip_routes':routes,'tar':{}}
for product in ('webMims','vms','nmm','vdm','live'):
    filename=product+'_server_Upgrade'+('(1)' if product=='vdm' else '')+'.tar.gz'
    with tarfile.open(BASE/filename) as outer:
        member=next(m for m in outer if m.name.endswith('.tar.gz'))
        with tarfile.open(fileobj=outer.extractfile(member),mode='r|gz') as inner:
            for m in inner:
                if m.name.endswith('version.txt'):
                    result['tar'][product+'_version']=inner.extractfile(m).read().decode('utf8','replace')
                if m.name.endswith('/webMims_main'):
                    data=inner.extractfile(m).read()
                    markers=['/webMims/video','/mims/video','/webMims/user','/webMims/place','/webMims/right','/webMims/photos/alarm/','/webMims/screen/video','/webMims/region','/webMims/component','/webMims/behaviorJob','/webMims/device','/webMims/voice','/webMims/login','/webMims/position','/nmm/','/vdm/','dbs.DbAddUser','dbs.DbGetUser','models.AddUser','models.AddRegion','models.AddComponent','models.PostVideo','clients.PostOnvifVmsVideo']
                    result['tar']['webMims_markers']={x:data.find(x.encode()) for x in markers}
for f in ('server.conf','server.sql'):
    z=(src/'conf'/f).read_bytes(); t=(OUT/'tar-text/webMims_server_Upgrade/webMims_server/conf'/f).read_bytes()
    result[f]={'byte_equal':z==t,'zip_bytes':len(z),'tar_bytes':len(t)}
result['sql_tables']={str(p.relative_to(OUT)):re.findall(r'CREATE TABLE[^\n]+',p.read_text(encoding='utf8',errors='replace')) for p in OUT.rglob('*.sql')}
(OUT/'comparison.json').write_text(json.dumps(result,ensure_ascii=False,indent=2),encoding='utf8')
print(json.dumps(result,ensure_ascii=True,indent=2))

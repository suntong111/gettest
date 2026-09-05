from pathlib import Path
import zipfile, tarfile, json
from collections import Counter
from xml.etree import ElementTree as ET
from openpyxl import load_workbook

ROOT=Path('D:/Go/workspace/gin')
BASE=Path('D:/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file')
OUT=ROOT/'work/material-review-20260903'
OUT.mkdir(exist_ok=True)
zpath=BASE/'2026-09/mims(1).zip'
with zipfile.ZipFile(zpath) as z:
    infos=z.infolist()
    (OUT/'zip-manifest.txt').write_text('\n'.join(f'{i.file_size}\t{i.filename}' for i in infos),encoding='utf-8')
    print('ZIP',len(infos),Counter(Path(i.filename).suffix for i in infos).most_common(15))
    for i in infos:
        p=Path(i.filename)
        if p.suffix in ('.go','.conf','.sql','.mod') and not any(x in p.parts for x in ('vendor','.git')):
            dest=OUT/'zip-source'/p
            if not dest.resolve().is_relative_to((OUT/'zip-source').resolve()): continue
            dest.parent.mkdir(parents=True,exist_ok=True)
            dest.write_bytes(z.read(i))
with zipfile.ZipFile(BASE/'2026-09/【设计文档】WEB组态式AI视频监控系统设计.docx') as z:
    tree=ET.fromstring(z.read('word/document.xml'))
    ns={'w':'http://schemas.openxmlformats.org/wordprocessingml/2006/main'}
    rows=[]
    for idx,p in enumerate(tree.findall('.//w:p',ns),1):
        text=''.join(p.itertext()) if False else ''.join(n.text or '' for n in p.findall('.//w:t',ns))
        if text: rows.append(f'P{idx}: {text}')
    (OUT/'design.txt').write_text('\n'.join(rows),encoding='utf-8')
    print('DOCX paragraphs',len(rows),'images',len([n for n in z.namelist() if n.startswith('word/media/')]))
for name in ('功能列表.xlsx','web组态软件问题列表.xlsx'):
    wb=load_workbook(BASE/'2026-09'/name,data_only=False)
    lines=[]
    for sh in wb:
        lines.append(f'SHEET {sh.title} rows={sh.max_row} cols={sh.max_column}')
        for row in sh:
            vals=[f'{c.coordinate}={c.value}' for c in row if c.value is not None]
            if vals: lines.append(' | '.join(vals))
    (OUT/(name+'.txt')).write_text('\n'.join(lines),encoding='utf-8')
    print(name,'\n'.join(lines))
for name in ('nmm_server_Upgrade.tar.gz','vdm_server_Upgrade(1).tar.gz','vms_server_Upgrade.tar.gz','webMims_server_Upgrade.tar.gz','live_server_Upgrade.tar.gz'):
    with tarfile.open(BASE/'2026-08'/name) as t:
        members=t.getmembers()
        (OUT/(name+'.manifest.txt')).write_text('\n'.join(f'{i.size}\t{i.name}' for i in members),encoding='utf-8')
        print(name,'files',len(members),'top',Counter(i.name.split('/')[1] if '/' in i.name else i.name for i in members).most_common(10))

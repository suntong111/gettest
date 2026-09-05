#!/usr/bin/env python3
"""WSL-only trial: shorten optional-track discovery; --restore restores saved value."""
import argparse
import json
import re
from pathlib import Path
import urllib.parse
import urllib.request

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--restore', action='store_true')
args = parser.parse_args()
key = 'general.wait_add_track_ms'
state = Path(__file__).resolve().parents[2] / '.cache' / 'track-wait-trial.json'
secret = Path('/etc/webmims/live-server1/api.secret').read_text().strip()
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def api(name, **values):
    body = urllib.parse.urlencode(dict(secret=secret, **values)).encode()
    with opener.open('http://127.0.0.1:18080/index/api/' + name, body, timeout=5) as response:
        result = json.load(response)
    if result.get('code') != 0:
        raise RuntimeError('ZLM API rejected ' + name)
    return result


before = str(api('getServerConfig')['data'][0][key])
if args.restore:
    target = str(json.loads(state.read_text())['original'])
else:
    target = '500'
    if not state.exists():
        state.parent.mkdir(parents=True, exist_ok=True)
        state.write_text(json.dumps({'key': key, 'original': before}) + '\n')
api('setServerConfig', **{key: target})
after = str(api('getServerConfig')['data'][0][key])
if after != target:
    raise RuntimeError('Runtime setting verification failed')
config = Path('/etc/webmims/live-server1/config.ini')
updated, count = re.subn(r'(?m)^wait_add_track_ms=\d+\s*$',
                         'wait_add_track_ms=' + target, config.read_text())
if count != 1:
    raise RuntimeError('Runtime changed, but persistent configuration key was not unique')
config.write_text(updated)
print(f'{key}: {before} -> {after}; runtime and configuration file verified')

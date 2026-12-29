"""Reuse only the published OAuth client IDs from the verified previous release."""
from pathlib import Path
import hashlib, json, zipfile, re

previous = Path('prior.zip')
if hashlib.sha256(previous.read_bytes()).hexdigest() != '1b67995bffb09a3cb6d6ad58baea7215c8a7cf3cee7ac9717adc59b0fe3e9d94':
    raise ValueError('Unexpected 0.5.6 archive')
marker = b'\nPocketOBS-PUBLIC-ID-v1:'
with zipfile.ZipFile(previous) as archive:
    data = archive.read('PocketOBS_Setup_0.5.6.exe')
metadata = data.rsplit(marker, 1)[1]
ids = json.loads(metadata)
if set(ids) != {'Twitch','Alerts'} or not re.fullmatch('[a-zA-Z0-9]{10,64}',ids['Twitch']) or not re.fullmatch('[0-9]{1,20}',ids['Alerts']):
    raise ValueError('Unexpected public metadata')
exe = Path('PocketOBS_Setup_0.6.0.exe')
base = exe.read_bytes()
if not base.startswith(b'MZ') or marker in base[-512:]:
    raise ValueError('Expected unpackaged Windows executable')
for filename in ('ui.html','localize.js','PocketOBS.lua'):
    if Path(filename).read_bytes() not in base:
        raise ValueError('Missing embedded file: ' + filename)
exe.write_bytes(base + marker + metadata)
output = Path('PocketOBS_Windows_0.6.0.zip')
with zipfile.ZipFile(output, 'w') as archive:
    info = zipfile.ZipInfo(exe.name, (2026,12,30,0,0,0))
    archive.writestr(info, exe.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
with zipfile.ZipFile(output) as archive:
    if archive.read(exe.name) != exe.read_bytes():
        raise ValueError('Installer verification failed')
digest = hashlib.sha256(output.read_bytes()).hexdigest()
Path('notes.md').write_text(Path('docs/release-0.6.0.md').read_text() + '\n**ZIP SHA-256** `' + digest + '`\n')
print(digest)

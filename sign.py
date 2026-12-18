from pathlib import Path
import json,sys,base64
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
if sys.argv[1]=='init':
 k=Ed25519PrivateKey.generate()
 with open('../soundfast-private.key','xb') as f:f.write(k.private_bytes_raw())
 Path('public.key').write_bytes(k.public_key().public_bytes_raw())
else:
 k=Ed25519PrivateKey.from_private_bytes(Path(sys.argv[2]).read_bytes())
 assert k.public_key().public_bytes_raw()==Path('public.key').read_bytes()
 data=json.dumps(dict(version=int(sys.argv[1]),js=Path('soundfast.js').read_text(encoding='utf8'),css=Path('user.css').read_text(encoding='utf8'),colors=Path('color.ini').read_text(encoding='utf8'))).encode()
 Path('../SoundFast-'+sys.argv[1]+'.sfu').write_bytes(k.sign(data)+data)

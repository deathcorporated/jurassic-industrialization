#!/usr/bin/env python3
"""Private client/server builder for Jurassic Industrialization (Python 3.9+)."""
import argparse, concurrent.futures, hashlib, json, os, pathlib, shutil, stat, sys, tempfile, urllib.request, zipfile
P=pathlib.Path
ROOT=P(__file__).resolve().parent
LOCK=json.loads((ROOT/'jurassic-industrialization.lock.json').read_text(encoding='utf-8'))
AGENT='JurassicIndustrialization/1.0 (personal Minecraft pack installation)'

def sha_file(path, alg):
 h=hashlib.new(alg)
 with open(path,'rb') as f:
  for b in iter(lambda:f.read(1024*1024),b''): h.update(b)
 return h.hexdigest()

def verify(path, item):
 if not path.is_file(): return False
 if item['size']!=path.stat().st_size: return False
 return all(sha_file(path,k)==v for k,v in item['hashes'].items() if k in ('sha1','sha256','sha512'))

def download(item, path):
 if verify(path,item): print('[OK cache]',path.name); return path
 if path.exists(): raise ValueError(f'File exists but hash/size differs: {path}\nRemove or move this cache file, then retry.')
 path.parent.mkdir(parents=True,exist_ok=True)
 tmp=path.with_name(path.name+'.part')
 if tmp.exists(): tmp.unlink()
 print('[Download]',item['name'],flush=True)
 try:
  request=urllib.request.Request(item['url'],headers={'User-Agent':AGENT})
  with urllib.request.urlopen(request,timeout=90) as r,tmp.open('wb') as out:
   shutil.copyfileobj(r,out,1024*1024)
  if not verify(tmp,item): raise ValueError('Downloaded file failed size/hash validation.')
  tmp.replace(path); print('[OK hash]',path.name,flush=True);return path
 except Exception as e:
  tmp.unlink(missing_ok=True)
  raise RuntimeError(f"Could not download {item['name']}: {e}\nOpen the official page: {item['page']}\nDownload the exact file and place it here: {path}\nThen run the same command again.") from e

def acquire(item, cache, source=None, manual_dir=None):
 if source is not None:
  path=source.resolve()
  if not verify(path,item): raise ValueError(f'Wrong official file or checksum: {path}\nExpected {item["filename"]}.')
  print('[OK local]',path.name);return path
 if manual_dir is not None:
  candidate=manual_dir/item['filename']
  if candidate.exists():
   if not verify(candidate,item): raise ValueError('Manual file hash differs: '+str(candidate))
   print('[OK manual]',candidate.name);return candidate
 return download(item,cache/item['filename'])

def get_additions(cache,manual_dir=None,only_cf=False):
 items=[a for a in LOCK['additions'] if not only_cf or a['source']=='CurseForge']
 with concurrent.futures.ThreadPoolExecutor(max_workers=4) as ex:
  paths=list(ex.map(lambda a:acquire(a,cache,manual_dir=manual_dir),items))
 return dict(zip([a['filename'] for a in items],paths))

def safe_names(z):
 for i in z.infolist():
  n=i.filename; parts=pathlib.PurePosixPath(n).parts
  if not parts or n.startswith('/') or '\\' in n or ':' in parts[0] or '..' in parts or (i.external_attr>>16 & 0o170000)==stat.S_IFLNK:
   raise ValueError('Unsafe archive entry: '+n)
 if z.testzip(): raise ValueError('Corrupt archive')

def output_new(path):
 if path.exists(): raise FileExistsError(f'Output already exists; choose a fresh --out directory: {path}')

def build_client(base,out,local_cf=None):
 output_new(out)
 with zipfile.ZipFile(base) as src:
  safe_names(src);idx=json.loads(src.read('modrinth.index.json')); oldnames=set(src.namelist()); paths={x['path'].casefold() for x in idx['files']}
  if idx['game']!='minecraft' or idx['dependencies']['minecraft']!=LOCK['minecraft']:raise ValueError('Wrong base client')
  idx['name']=LOCK['name'];idx['versionId']=LOCK['version'];idx['summary']='Private customization of Jurassic World Rebirth 3.1.7 by kesselot: industry, dungeons and team park.';idx['dependencies']['forge']=LOCK['forge']
  with zipfile.ZipFile(out,'x',zipfile.ZIP_DEFLATED,compresslevel=5) as z:
   for inf in src.infolist():
    if inf.filename=='modrinth.index.json':continue
    z.writestr(inf,src.read(inf.filename))
   for item in LOCK['additions']:
    dest='mods/'+item['filename'];override='overrides/'+dest
    if dest.casefold() in paths or override in oldnames:raise ValueError('Duplicate mod path '+dest)
    paths.add(dest.casefold())
    if local_cf is not None and item['source']=='CurseForge':
     # Only stored locally, not offered as a redistributed mod binary.
     z.write(local_cf[item['filename']],override)
    else:
     zdata={'path':dest,'hashes':{k:item['hashes'][k] for k in ('sha1','sha512')},'env':{'client':'required','server':'required'},'downloads':[item['url']],'fileSize':item['size']}
     idx['files'].append(zdata)
   z.writestr('modrinth.index.json',json.dumps(idx,ensure_ascii=False,indent=2))
 with zipfile.ZipFile(out) as z:
  safe_names(z); i=json.loads(z.read('modrinth.index.json')); modset={f['path'].split('/')[-1] for f in i['files'] if f['path'].startswith('mods/') and f['path'].endswith('.jar')}|{n.split('/')[-1] for n in z.namelist() if n.startswith('overrides/mods/') and n.endswith('.jar')}
  if i['dependencies']!={'minecraft':LOCK['minecraft'],'forge':LOCK['forge']} or len(modset)!=112:raise ValueError('Unexpected client output inventory')
  assert all(a['filename'] in modset for a in LOCK['additions']); print('[OK client]',out,len(modset),'mod JARs',flush=True)
 return out

def build_server(base,out,files):
 output_new(out)
 with tempfile.TemporaryDirectory(prefix='.server-build-',dir=out.parent) as stage_dir:
  stage=P(stage_dir)/'server';stage.mkdir()
  with zipfile.ZipFile(base) as z:
   safe_names(z);m=json.loads(z.read('manifest.json'));variables=z.read('variables.txt').decode('utf-8')
   if m['minecraftVersion']!=LOCK['minecraft'] or m['modloaderVersion']!=LOCK['forge'] or ('MODLOADER_VERSION='+LOCK['forge']) not in variables:raise ValueError('Original server Forge mismatch')
   z.extractall(stage)
  modpath=stage/'mods';existing={p.name.casefold() for p in modpath.glob('*.jar')}
  for a in LOCK['additions']:
   p=files[a['filename']];dest=modpath/a['filename']
   if dest.name.casefold() in existing:raise ValueError('Duplicate mod '+dest.name)
   if not verify(p,a):raise ValueError('Altered addition: '+str(p))
   shutil.copyfile(p,dest);existing.add(dest.name.casefold())
  if len(list(modpath.glob('*.jar')))!=93:raise ValueError('Unexpected server JAR count')
  # The original server pack had no eula.txt; never accept EULA for a player.
  if (stage/'eula.txt').exists():raise ValueError('Unexpected EULA in base')
  for script in stage.iterdir():
   if script.suffix in ('.sh','.fish'):script.chmod(script.stat().st_mode|0o100)
  shutil.copyfile(ROOT/'jurassic-industrialization.lock.json',stage/'jurassic-industrialization.lock.json')
  stage.rename(out)
 print('[OK server]',out,'93 mod JARs; original configs untouched, EULA not accepted',flush=True)
 return out

def main():
 ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('mode',choices=('client','server','both'),nargs='?',default='both');ap.add_argument('--out',type=P,default=ROOT/'Jurassic-Industrialization');ap.add_argument('--cache',type=P,default=ROOT/'downloads');ap.add_argument('--base-client',type=P);ap.add_argument('--base-server',type=P);ap.add_argument('--manual-dir',type=P,help='Directory containing exact files downloaded yourself from the official links.');ap.add_argument('--embed-cf',action='store_true',help='Make a local-only client MRPACK with the four CF addons embedded, if SKlauncher rejects CF links. Do not redistribute that local file.')
 args=ap.parse_args();out=args.out.resolve();out.mkdir(parents=True,exist_ok=True);cache=args.cache.resolve();manual=args.manual_dir.resolve() if args.manual_dir else None
 client_out=out/('Jurassic-Industrialization-3.1.7-local.mrpack' if args.embed_cf else 'Jurassic-Industrialization-3.1.7.mrpack');server_out=out/'server'
 if args.mode in ('client','both'):output_new(client_out)
 if args.mode in ('server','both'):output_new(server_out)
 additions=None
 if args.mode in ('server','both'):additions=get_additions(cache,manual)
 elif args.embed_cf:additions=get_additions(cache,manual,only_cf=True)
 if args.mode in ('client','both'):
  base=acquire(LOCK['base_client'],cache,args.base_client,manual);build_client(base,client_out,additions if args.embed_cf else None)
 if args.mode in ('server','both'):
  base=acquire(LOCK['base_server'],cache,args.base_server,manual);build_server(base,server_out,additions)
 print('Finished. Never overwrite an existing profile/world. Server EULA must be read and accepted by the user.')

if __name__=='__main__':
 try: main()
 except Exception as exc: print('\nERROR:',exc,file=sys.stderr);sys.exit(1)

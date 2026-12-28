"""Offline installed acceptance for ordinal collections."""
import hashlib, json, os, subprocess, sys, tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Assertions required")

bin_dir = Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(dir='.local') as folder:
    root = Path(folder)
    def cli(*args, rc=0, audit=False):
        tool = 'eidra-audit' if audit else 'eidra'
        exe = bin_dir / (tool + ('.exe' if os.name == 'nt' else ''))
        run = subprocess.run([exe, *args, *([] if audit else ['--json'])],
                             capture_output=True, cwd=root, timeout=15)
        assert run.returncode == rc, (args, run.stdout, run.stderr)
        return json.loads(run.stdout)

    def source(name, text):
        (root / (name+'.eidra')).write_bytes(text.encode())

    def compare(name, error=None, extra=()):
        src = name+'.eidra'
        cli('compile', src)
        reports = []
        for file, engine in [(src,'ref'),(name+'.eib','vm')]:
            r = cli('run', file, '--engine', engine, *extra, rc=int(error is not None))
            if error:
                assert r['diagnostic']['code'] == error, r
            else:
                assert r['data'].pop('engine') == engine
            reports.append(r)
        assert reports[0] == reports[1], reports
        return reports[0].get('data')

    fixtures={name:Path('examples/monitor',name+'.eidra').read_text(encoding='utf8')
              for name in ['monitor','sample','stats','policy']}
    for key,text in fixtures.items():
        source(key,text)
    def link(name,rc=0):
        return cli('link','monitor.eidra','--units','stats,policy,sample','--out',name+'.eidra',rc=rc)
    link('joined')
    for f,e in [('joined.eidra','ref'),('joined.eib','vm')]:
        if e=='ref':
            result=compare('joined')
            assert result['output']=='reject line 3\nreject line 5\nreject line 7\n'
            assert result['value']==[dict(station=k,count=n,invalid=bad,sum=s,last=l)
                for k,n,bad,s,l in [('A',3,0,60,8),('B',1,1,0,6),('CAL',0,1,0,5),('',0,1,0,7)]]
        cli('test',f,'--engine',e)
    target='policy.usable'
    cli('verify','joined.eidra','--function',target,'--out','policy.receipt.json')
    assert cli('joined.eidra',target,'policy.receipt.json',audit=True)['admissible']==201
    assert cli('verify','joined.eidra','--function','observed',rc=3)['status']=='proof_unknown'
    source('policy',fixtures['policy'].replace('n < 81','n < 80'))
    link('broken')
    assert cli('verify','broken.eidra','--function',target,rc=1)['data']['counterexample']['call']=='policy.usable(80)'
    compare('broken','E2101')
    source('policy',fixtures['policy'])
    for key,old,new,code in [
        ('sample','fn decode','task decode','E1401'),
        ('sample','fn retain','task retain','E1401'),
        ('monitor','sample.decode, lines','sample.decode, "abc"','E1318'),
        ('monitor','sample.retain','sample.rejected','E1319'),
        ('monitor','sample.decode','sample.retain','E1319'),
        ('monitor','sample.decode','sample.doesNotExist','E1207')]:
        source(key,fixtures[key].replace(old,new))
        err=link('invalid',1)
        assert err['diagnostic']['code']==code and err['data']['unit']=='monitor',err
        source(key,fixtures[key])
    source('policy',fixtures['policy'].replace('fn usable','fn keep(i:Int,n:Int)->Bool {return true;}\n    fn usable'))
    source('monitor',fixtures['monitor'].replace('sample.positive','policy.keep'))
    assert link('indirect',1)['diagnostic']['code']=='E1602'
    source('policy',fixtures['policy'])

    import random
    rng=random.Random(75417)
    for case in range(5):
        rows=[]
        grouped={}
        errors=''
        for i in range(1,201):
            key=rng.choice(['CAL','A','a','Z','测点','','B'])
            raw=rng.choice(['80','81','-40','-41','0','1','bad','+1','999999999999999999999'])
            rows.append(key+'|'+raw)
            ok=key and raw in ('80','-40','0','1')
            if key=='CAL' and ok:
                continue
            g=grouped.setdefault(key,dict(station=key,count=0,invalid=0,sum=0))
            g['last']=i
            if ok:
                g['sum']+=int(raw)
                g['count']+=1
            else:
                errors+=f'reject line {i}\n'
                g['invalid']+=1
        s=fixtures['monitor']
        source('monitor',s[:s.index('let lines =')]+'let lines = '+json.dumps(rows,ensure_ascii=False)+';\n    '+s[s.index('let rows ='):])
        name='batch'+str(case)
        link(name)
        result=compare(name)
        assert result['value']==list(grouped.values()) and result['output']==errors

    source('old','edition 1; fn collect(x:Int)->Int{return x;} fn main()->Int{return collect(7);}')
    assert compare('old')['value']==7
    for name,t,body in [('nested','List<Int>','[x]'),('bare','IntResult','okInt(x)')]:
        source(name,'edition 1; fn f(i:Int,x:Int)->'+t+'{return '+body+';} fn main()->Int{return len(collect(->f,[1]));}')
        assert cli('check',name+'.eidra',rc=1)['diagnostic']['code']=='E1319'
    prefix='edition 1; fn f(i:Int,x:Int)->Int{return x;} fn never(i:Int,x:Int)->Bool{return false;} '
    empty='collect(->f,[1,2],->never)'
    source('empty',prefix+'fn main()->Int{return '+empty+'[0];}')
    compare('empty','E2202')
    source('range',prefix.replace('fn f(i:Int','fn f(i:Int in 1..1')+'fn main()->Int{return len('+empty+');}')
    compare('range','E2100')
    # Predicate on the first row must fail before mapping row two.
    source('first',prefix.replace('return x;', 'return x/(2-i);').replace('->Bool{', '->Bool requires stop: false; {')+'fn main()->Int{return len('+empty+');}')
    compare('first','E2101')
    source('full','edition 1; fn f(i:Int,x:Text)->Int{return i;} fn main()->Int{return collect(->f,split("'+'|'*4095+'","|"))[4095];}')
    assert compare('full')['value']==4096
    print('collect OK | ordinal, predicate, grouping oracle, effects, direct imports, empty, 4096, 201-case audit and mutant')

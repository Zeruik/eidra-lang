"""Offline installed acceptance for exhaustive result expressions."""
import json, os, subprocess, sys, tempfile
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

    from itertools import product
    import re
    units = ['billing','ledger','policy']
    fixtures = {n:Path('examples/invoice',n+'.eidra').read_text(encoding='utf8') for n in ['invoice',*units]}
    for k,v in fixtures.items():
        source(k,v)

    def link(name):
        cli('link','invoice.eidra','--units',','.join(units),'--out',name+'.eidra')

    link('joined')
    actual = compare('joined')
    assert actual['output']=='line 3 qty_syntax\nline 5 price_range\nline 6 price_empty\nline 7 shape\nline 8 qty_range\n'
    assert actual['value']==[dict(account=k,accepted=a,rejected=r,cents=c)
                             for k,a,r,c in [('A',2,1,650),('B',1,1,0),('C',0,2,0),('',0,1,0)]]
    for file,engine in [('joined.eidra','ref'),('joined.eib','vm')]:
        cli('test',file,'--engine',engine)
    target='policy.allowed'
    cli('verify','joined.eidra','--function',target,'--out','units.receipt.json')
    assert cli('joined.eidra',target,'units.receipt.json',audit=True)['admissible']==111
    source('policy',fixtures['policy'].replace('units < 101','units < 100'))
    link('mutant')
    assert cli('verify','mutant.eidra','--function',target,rc=1)['data']['counterexample']['call']=='policy.allowed(100)'
    compare('mutant','E2101')
    source('policy',fixtures['policy'].replace('okInt(units * cents)','okInt(units * cents + 1)'))
    link('overcharge')
    compare('overcharge','E2101')
    source('policy',fixtures['policy'])

    def parse(s,maximum):
        if not s:
            return None,'empty'
        if not re.fullmatch(r'0|-?[1-9][0-9]*',s):
            return None,'syntax'
        n=int(s)
        if not -(2**63)<=n<2**63:
            return None,'overflow'
        if not 0<=n<=maximum:
            return None,'range'
        return n,None

    values=['0','1','-1','100','101','100000000','100000001','+2','-0','02','',
            '9223372036854775807','9223372036854775808','-9223372036854775808','-9223372036854775809','bad']
    rows,errors,groups=[],[],{}
    for line,(q,p) in enumerate(product(values,repeat=2),1):
        key=['B','A','测点','a','Z'][line%5]
        rows.append('|'.join((key,q,p)))
        count,qerr=parse(q,100)
        cents,perr=parse(p,100000000)
        g=groups.setdefault(key,dict(account=key,cents=0,accepted=0,rejected=0))
        if qerr or perr:
            errors.append('line '+str(line)+' '+('qty_'+qerr if qerr else 'price_'+perr)+'\n')
            g['rejected']+=1
        else:
            g['accepted']+=1
            g['cents']+=count*cents
    s=fixtures['invoice']
    source('invoice',s[:s.index('let lines =')]+'let lines = '+json.dumps(rows,ensure_ascii=False)+';\n    '+s[s.index('let rows ='):])
    link('grid')
    actual=compare('grid')
    assert actual['value']==list(groups.values()) and actual['output']==''.join(errors)
    print('oracle',len(rows),'rejected',len(errors),'total',sum(g['cents'] for g in groups.values()))

    prefix='edition 1; task log()->Int {show "side";return 1;} fn main()->Int {let x=0;return '
    for expr,code in [
        ('match(okInt(1),.ok(n)->n)','E1112'),
        ('match(okInt(1),.unknown(n)->n,.err(c)->0)','E1112'),
        ('match(okInt(1),.err(c)->0,.err(d)->1)','E1112'),
        ('match(okInt(1),.ok(n)->n,.err(c)->0,.ok(d)->1)','E1112'),
        ('match(1,.ok(n)->n,.err(c)->0)','E1320'),
        ('match(okInt(1),.ok(n)->n,.err(c)->c)','E1321'),
        ('match(okInt(1),.ok(x)->x,.err(c)->0)','E1203'),
        ('match(errInt("skip"),.err(c)->match(okInt(1),.ok(n)->n,.err(c)->0),.ok(x2)->x2)','E1203'),
        ('match(okInt(1),.ok(n)->n,.err(c)->n)','E1205'),
        ('match(okInt(1),.ok(n)->n,.err(c)->0)+n','E1205'),
        ('match(okInt(1),.ok(n)->n,.err(c)->log())','E1401'),
    ]:
        source('invalid',prefix+expr+';}')
        assert cli('check','invalid.eidra',rc=1)['diagnostic']['code']==code,expr
    source('impure','edition 1;task f()->Int{return 0;} task main()->Int ensures valid: match(okInt(1),.ok(n)->true,.err(c)->f()==0);{return 1;}')
    assert cli('check','impure.eidra',rc=1)['diagnostic']['code']=='E1401'
    source('scalar','edition 1;fn main()->Int ensures same: result==7;{return match(okInt(7),.ok(x)->x,.err(x)->1/0);}')
    assert cli('verify','scalar.eidra',rc=3)['status']=='proof_unknown'
    formatted=cli('fmt','scalar.eidra')['data']['source']
    source('formatted',formatted)
    cli('fmt','formatted.eidra','--check')
    assert compare('formatted')['value']==7
    source('legacy','edition 1;fn match(x:Int,y:Int)->Int{return x+y;} fn main()->Int{return match(2,3);}')
    assert compare('legacy')['value']==5
    print('match OK | invoice, diagnostics, effects, bounded policy, two mutants, proof_unknown, formatting')

    # Verification must refuse the whole function, including unreachable paths.
    import hashlib
    base='edition 1; fn rate(x:Int in 0..1)->Int ensures stable: result==x;{return x;}'
    source('base',base)
    cli('verify','base.eidra','--out','base.receipt.json')
    original=(root/'base.receipt.json').read_bytes()
    def digest(text):
        return hashlib.sha256(text.encode()).hexdigest().encode()
    branch='match(okInt(x),.err(c)->0,.ok(n)->n)'
    for kind,changed in [
        ('guard',base.replace('return x;', 'if false {return '+branch+';} return x;')),
        ('requires',base.replace('ensures','requires all: true || '+branch+'==x; ensures')),
        ('ensures',base.replace('result==x','result==x || '+branch+'==x')),
        ('assert',base.replace('return x;', 'assert same: '+branch+'==x; return x;')),
        ('nested',base.replace('return x;', 'return match(errInt("skip"),.err(outer)->'+branch+',.ok(n)->n);')),
    ]:
        source(kind,changed)
        result=cli('verify',kind+'.eidra','--out','unknown.receipt.json',rc=3)
        pos=changed.index('match(')
        assert result['status']=='proof_unknown' and result['trust']=='unproved',result
        assert result['diagnostic']['span']==dict(start=pos,end=pos+5)
        assert result['data']['visited']==0 and not result['data'].get('receiptSha256')
        assert not (root/'unknown.receipt.json').exists()
        candidate=original.replace(digest(base),digest(changed))
        assert candidate!=original
        (root/'candidate.receipt.json').write_bytes(candidate)
        refusal=cli(kind+'.eidra','rate','candidate.receipt.json',rc=1,audit=True)
        assert refusal['diagnostic']['code']=='E4100',refusal
    source('invoice',fixtures['invoice'].replace('-> reject(row.line, reason)','-> reject(row.line, reason + "_note")'))
    link('edited')
    assert cli('edited.eidra',target,'units.receipt.json',rc=1,audit=True)['diagnostic']['code']=='E4101'
    # A transitive dependency is forbidden even behind a constant success.
    source('invoice',fixtures['invoice'].replace('test priority {','test priority { assert hidden: match(okInt(0),.ok(n)->true,.err(c)->policy.allowed(0));'))
    err=cli('link','invoice.eidra','--units',','.join(units),'--out','invalid.eidra',rc=1)
    assert err['diagnostic']['code']=='E1602' and err['data']['unit']=='invoice',err

    # Turn the price helper into a tripwire, keeping its interface and effect.
    source('billing',fixtures['billing'].replace('raw: Text) -> IntResult {','raw: Text) -> IntResult requires disabled: false; {'))
    sample=fixtures['invoice']
    def single(raw,name):
        source('invoice',sample[:sample.index('let lines =')]+'let lines = ["'+raw+'"]; '+sample[sample.index('let rows ='):])
        link(name)
    single('A|bad|bad','skipped')
    assert compare('skipped')['output']=='line 1 qty_syntax\n'
    single('A|0|bad','selected')
    compare('selected','E2101')
    source('subject','edition 1;fn main()->Int{return match(errInt("!"),.ok(x)->0,.err(c)->1);}')
    compare('subject','E2211')
    print('refusal OK | 5 contexts, no receipt, independent rejection, stale snapshot, imports and selected-only pricing')

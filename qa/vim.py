from pathlib import Path
import subprocess, tempfile, json
exe=Path('.local/linux/eidra').resolve()
with tempfile.TemporaryDirectory(dir='.local') as tmp:
    p=Path(tmp)
    (p/'sample.eidra').write_text('edition 1;\nfn main() -> Int {\n    return "42";\n}\n')
    result=subprocess.run([exe,'check','sample.eidra','--json'],cwd=p,capture_output=True,timeout=30)
    assert result.returncode==1
    (p/'check.json').write_bytes(result.stdout)
    subprocess.run(['vim','-Nu','NONE','-i','NONE','-n','-es','-V1','-S',Path('qa/vim.vim').resolve(),'sample.eidra'],cwd=p,check=True,timeout=30)
    assert subprocess.check_output([exe,'run','sample.eidra'],cwd=p,timeout=30).strip()==b'42'
    print((p/'vim.json').read_text().strip(), 'fixed result 42')

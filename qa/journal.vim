" Consume an LSP diagnostic in an isolated copy. No subprocess inside Vim.
set nomodeline noswapfile
let diagnostic=json_decode(readfile('diagnostic.json')[0])
let start=diagnostic.range.start
call assert_equal('E1301',diagnostic.code)
call setqflist([{'bufnr':bufnr('%'),'lnum':start.line+1,'col':start.character+1,'text':diagnostic.message}])
cfirst
call assert_equal(16,line('.'))
call assert_equal('i',expand('<cword>'))
call setline('.',substitute(getline('.'),'agrees(i, i,','agrees(i, raw,',''))
if !empty(v:errors) | echom string(v:errors) | cquit 1 | endif
write
call writefile([json_encode({'vim':v:version,'line':line('.'),'column':col('.'),'diagnostic':diagnostic.code})],'edit.json')
qa!

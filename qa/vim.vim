" Consume a diagnostic produced outside Vim. No shell calls inside the editor.
set nomodeline noswapfile
let diag=json_decode(readfile('check.json')[0]).diagnostic
call assert_equal('E1301', diag.code)
call setqflist([{'bufnr':bufnr('%'),'lnum':diag.start.line,'col':diag.start.column,'text':diag.message}])
cfirst
call assert_equal(3, line('.'))
call assert_equal(12, col('.'))
call setline(3, '    return 42;')
write
if !empty(v:errors) | echom string(v:errors) | cquit 1 | endif
call writefile([json_encode({'vim':v:version,'diagnostic':diag.code,'line':line('.'),'col':col('.')})],'vim.json')
qa!

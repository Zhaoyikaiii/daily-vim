-- Run inside a temporary directory with its own draft.go.
vim.cmd("edit draft.go")
vim.bo.autoindent = true
vim.bo.expandtab = false
vim.bo.tabstop = 4
vim.bo.shiftwidth = 4

local line, column = tonumber(arg[1]), tonumber(arg[2])
local byte = vim.fn.byteidx(vim.fn.getline(line), column - 1)
assert(byte >= 0 and vim.fn.cursor(line, byte + 1) == 0, "invalid exercise cursor")
-- The TUI spells the modifier "Ctrl" for learners; Vim's termcode uses "C".
local notation = arg[3]:gsub("<Ctrl%-", "<C-")
local keys = vim.api.nvim_replace_termcodes(notation, true, true, true)
-- The typed flag lets q record these keys when the exercise teaches macros.
vim.api.nvim_feedkeys(keys, "xt", false)
assert(vim.v.errmsg == "", vim.v.errmsg)
assert(vim.fn.writefile(vim.api.nvim_buf_get_lines(0, 0, -1, true), "actual.go") == 0)

cd test
comby 'testFail(:[~\s*]:[code~("([^"\\]|\\.)*")|(`[^`]*`)|('\''([^'\''\\]|\\.)*'\'')]:[~\s*],:[~\s*(//[^\n]*)?\s*]:[message~("([^"\\]|\\.)*")|('\''([^'\''\\]|\\.)*'\'')]:[rest])' 'testFail(:[message], :[code]:[rest])' .js -in-place -match-newline-at-toplevel
comby 'function(code, message, options)' 'function(message, code, options)' driver.js -in-place

comby 'func DoTestCase(:[m],:[c],:[~\s*]:[t])' 'func DoTestCase(:[t], :[m],:[c])' .go -in-place
comby 'DoTestCase(:[m],:[c],:[~\s*]t:[~,?\s*])' 'DoTestCase(t, :[m],:[c])' .go -in-place -match-newline-at-toplevel

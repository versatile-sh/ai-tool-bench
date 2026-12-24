comby 'indexOf(:[x]) >= 0' 'includes(:[x])' .ts .mjs -in-place
comby ':[[s]].indexOf(:[x]) < 0' '!:[s].includes(:[x])' .ts .mjs -in-place
comby ':[[s]].indexOf(:[x]) === -1' '!:[s].includes(:[x])' .ts .mjs -in-place
comby '[:[s]].indexOf(:[x]) === -1' '![:[s]].includes(:[x])' .ts .mjs -in-place

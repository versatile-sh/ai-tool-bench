comby 'onError(:[source],:[code],:[rest])' 'onError(:[code],:[source],:[rest])' .ts -in-place -match-newline-at-toplevel -d src/compose
comby 'ErrorHandler = (:[source], :[code], :[rest]) =>' 'ErrorHandler = (:[code], :[source], :[rest]) =>' .ts -in-place -d src
comby 'source: ErrorSource, code: ErrorCode, message' 'code: ErrorCode, source: ErrorSource, message' .ts -in-place -match-newline-at-toplevel -d src/compose

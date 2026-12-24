/** Asks up to four more times for a stylesheet that a changing network dropped, so that no reader is left with a bare page. */
export const stylesAgainScript =
  "addEventListener('error',function(e){var l=e.target,n=(+l.tries||0)+1;if(l.rel==='stylesheet'&&n<5){l.tries=n;setTimeout(function(){l.href=l.href},n*300)}},true)"

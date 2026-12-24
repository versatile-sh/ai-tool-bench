README.md --- 1/7 --- Text
243 ripgrep from homebrew-core:          243 ripgrep from homebrew-core:
244                                      244 
245 ```                                  245 ```
246 $ brew install ripgrep               246 brew install ripgrep
247 ```                                  247 ```
248                                      248 
249 If you're a **MacPorts** user, then  249 If you're a **MacPorts** user, then
...  you can install ripgrep from the    ...  you can install ripgrep from the
250 [official ports](https://www.macpor  250 [official ports](https://www.macpor
... ts.org/ports.php?by=name&substr=rip  ... ts.org/ports.php?by=name&substr=rip
... grep):                               ... grep):
251                                      251 
252 ```                                  252 ```
253 $ sudo port install ripgrep          253 sudo port install ripgrep
254 ```                                  254 ```
255                                      255 
256 If you're a **Windows Chocolatey**   256 If you're a **Windows Chocolatey** 
... user, then you can install ripgrep   ... user, then you can install ripgrep 
... from the                             ... from the
257 [official repo](https://chocolatey.  257 [official repo](https://chocolatey.
... org/packages/ripgrep):               ... org/packages/ripgrep):
258                                      258 
259 ```                                  259 ```
260 $ choco install ripgrep              260 choco install ripgrep
261 ```                                  261 ```
262                                      262 
263 If you're a **Windows Scoop** user,  263 If you're a **Windows Scoop** user,
...  then you can install ripgrep from   ...  then you can install ripgrep from 
... the                                  ... the
264 [official bucket](https://github.co  264 [official bucket](https://github.co
... m/ScoopInstaller/Main/blob/master/b  ... m/ScoopInstaller/Main/blob/master/b
... ucket/ripgrep.json):                 ... ucket/ripgrep.json):
265                                      265 
266 ```                                  266 ```
267 $ scoop install ripgrep              267 scoop install ripgrep
268 ```                                  268 ```
269                                      269 
270 If you're a **Windows Winget** user  270 If you're a **Windows Winget** user
... , then you can install ripgrep from  ... , then you can install ripgrep from
...  the                                 ...  the
271 [winget-pkgs](https://github.com/mi  271 [winget-pkgs](https://github.com/mi
... crosoft/winget-pkgs/tree/master/man  ... crosoft/winget-pkgs/tree/master/man
... ifests/b/BurntSushi/ripgrep)         ... ifests/b/BurntSushi/ripgrep)
272 repository:                          272 repository:
273                                      273 
274 ```                                  274 ```
275 $ winget install BurntSushi.ripgrep  275 winget install BurntSushi.ripgrep.M
... .MSVC                                ... SVC
276 ```                                  276 ```
277                                      277 
278 If you're an **Arch Linux** user, t  278 If you're an **Arch Linux** user, t
... hen you can install ripgrep from th  ... hen you can install ripgrep from th
... e official repos:                    ... e official repos:
279                                      279 
280 ```                                  280 ```
281 $ sudo pacman -S ripgrep             281 sudo pacman -S ripgrep
282 ```                                  282 ```
283                                      283 
284 If you're a **Gentoo** user, you ca  284 If you're a **Gentoo** user, you ca
... n install ripgrep from the           ... n install ripgrep from the
285 [official repo](https://packages.ge  285 [official repo](https://packages.ge
... ntoo.org/packages/sys-apps/ripgrep)  ... ntoo.org/packages/sys-apps/ripgrep)
... :                                    ... :
286                                      286 
287 ```                                  287 ```
288 $ sudo emerge sys-apps/ripgrep       288 sudo emerge sys-apps/ripgrep
289 ```                                  289 ```
290                                      290 
291 If you're a **Fedora** user, you ca  291 If you're a **Fedora** user, you ca
... n install ripgrep from official      ... n install ripgrep from official
292 repositories.                        292 repositories.
293                                      293 
294 ```                                  294 ```
295 $ sudo dnf install ripgrep           295 sudo dnf install ripgrep
296 ```                                  296 ```
297                                      297 
298 If you're an **openSUSE** user, rip  298 If you're an **openSUSE** user, rip
... grep is included in **openSUSE Tumb  ... grep is included in **openSUSE Tumb
... leweed**                             ... leweed**
299 and **openSUSE Leap** since 15.1.    299 and **openSUSE Leap** since 15.1.
300                                      300 
301 ```                                  301 ```
302 $ sudo zypper install ripgrep        302 sudo zypper install ripgrep
303 ```                                  303 ```
304                                      304 
305 If you're a **CentOS Stream 10** us  305 If you're a **CentOS Stream 10** us
... er, you can install ripgrep from th  ... er, you can install ripgrep from th
... e                                    ... e
306 [EPEL](https://docs.fedoraproject.o  306 [EPEL](https://docs.fedoraproject.o
... rg/en-US/epel/getting-started/) rep  ... rg/en-US/epel/getting-started/) rep
... ository:                             ... ository:
307                                      307 
308 ```                                  308 ```
309 $ sudo dnf config-manager --set-ena  309 sudo dnf config-manager --set-enabl
... bled crb                             ... ed crb
310 $ sudo dnf install https://dl.fedor  310 sudo dnf install https://dl.fedorap
... aproject.org/pub/epel/epel-release-  ... roject.org/pub/epel/epel-release-la
... latest-10.noarch.rpm                 ... test-10.noarch.rpm
311 $ sudo dnf install ripgrep           311 sudo dnf install ripgrep
312 ```                                  312 ```
313                                      313 
314 If you're a **Red Hat 10** user, yo  314 If you're a **Red Hat 10** user, yo
... u can install ripgrep from the       ... u can install ripgrep from the
315 [EPEL](https://docs.fedoraproject.o  315 [EPEL](https://docs.fedoraproject.o
... rg/en-US/epel/getting-started/) rep  ... rg/en-US/epel/getting-started/) rep
... ository:                             ... ository:
316                                      316 
317 ```                                  317 ```
318 $ sudo subscription-manager repos -  318 sudo subscription-manager repos --e
... -enable codeready-builder-for-rhel-  ... nable codeready-builder-for-rhel-10
... 10-$(arch)-rpms                      ... -$(arch)-rpms
319 $ sudo dnf install https://dl.fedor  319 sudo dnf install https://dl.fedorap
... aproject.org/pub/epel/epel-release-  ... roject.org/pub/epel/epel-release-la
... latest-10.noarch.rpm                 ... test-10.noarch.rpm
320 $ sudo dnf install ripgrep           320 sudo dnf install ripgrep
321 ```                                  321 ```
322                                      322 
323 If you're a **Rocky Linux 10** user  323 If you're a **Rocky Linux 10** user
... , you can install ripgrep from the   ... , you can install ripgrep from the
324 [EPEL](https://docs.fedoraproject.o  324 [EPEL](https://docs.fedoraproject.o
... rg/en-US/epel/getting-started/) rep  ... rg/en-US/epel/getting-started/) rep
... ository:                             ... ository:
325                                      325 
326 ```                                  326 ```
327 $ sudo dnf install https://dl.fedor  327 sudo dnf install https://dl.fedorap
... aproject.org/pub/epel/epel-release-  ... roject.org/pub/epel/epel-release-la
... latest-10.noarch.rpm                 ... test-10.noarch.rpm
328 $ sudo dnf install ripgrep           328 sudo dnf install ripgrep
329 ```                                  329 ```
330                                      330 
331 If you're a **Nix** user, you can i  331 If you're a **Nix** user, you can i
... nstall ripgrep from                  ... nstall ripgrep from
332 [nixpkgs](https://github.com/NixOS/  332 [nixpkgs](https://github.com/NixOS/
... nixpkgs/blob/master/pkgs/by-name/ri  ... nixpkgs/blob/master/pkgs/by-name/ri
... /ripgrep/package.nix):               ... /ripgrep/package.nix):
333                                      333 
334 ```                                  334 ```
335 $ nix-env --install ripgrep          335 nix-env --install ripgrep
336 ```                                  336 ```
337                                      337 
338 If you're a **Flox** user, you can   338 If you're a **Flox** user, you can 
... install ripgrep as follows:          ... install ripgrep as follows:
339                                      339 
340 ```                                  340 ```
341 $ flox install ripgrep               341 flox install ripgrep
342 ```                                  342 ```
343                                      343 
344 If you're a **Guix** user, you can   344 If you're a **Guix** user, you can 
... install ripgrep from the official    ... install ripgrep from the official
345 package collection:                  345 package collection:
346                                      346 
347 ```                                  347 ```
348 $ guix install ripgrep               348 guix install ripgrep
349 ```                                  349 ```
350                                      350 
351 If you're a **Debian** user (or a u  351 If you're a **Debian** user (or a u
... ser of a Debian derivative like **U  ... ser of a Debian derivative like **U
... buntu**),                            ... buntu**),
352 then ripgrep can be installed using  352 then ripgrep can be installed using
...  a binary `.deb` file provided in e  ...  a binary `.deb` file provided in e
... ach                                  ... ach
353 [ripgrep release](https://github.co  353 [ripgrep release](https://github.co
... m/BurntSushi/ripgrep/releases).      ... m/BurntSushi/ripgrep/releases).
354                                      354 
355 ```                                  355 ```
356 $ curl -LO https://github.com/Burnt  356 curl -LO https://github.com/BurntSu
... Sushi/ripgrep/releases/download/14.  ... shi/ripgrep/releases/download/14.1.
... 1.1/ripgrep_14.1.1-1_amd64.deb       ... 1/ripgrep_14.1.1-1_amd64.deb
357 $ sudo dpkg -i ripgrep_14.1.1-1_amd  357 sudo dpkg -i ripgrep_14.1.1-1_amd64
... 64.deb                               ... .deb
358 ```                                  358 ```
359                                      359 
360 If you run Debian stable, ripgrep i  360 If you run Debian stable, ripgrep i
... s [officially maintained by          ... s [officially maintained by
361 Debian](https://tracker.debian.org/  361 Debian](https://tracker.debian.org/
... pkg/rust-ripgrep), although its ver  ... pkg/rust-ripgrep), although its ver
... sion may                             ... sion may
362 be older than the `deb` package ava  362 be older than the `deb` package ava
... ilable in the previous step.         ... ilable in the previous step.
363                                      363 
364 ```                                  364 ```
365 $ sudo apt-get install ripgrep       365 sudo apt-get install ripgrep
366 ```                                  366 ```
367                                      367 
368 If you're an **Ubuntu Cosmic (18.10  368 If you're an **Ubuntu Cosmic (18.10
... )** (or newer) user, ripgrep is      ... )** (or newer) user, ripgrep is
369 [available](https://launchpad.net/u  369 [available](https://launchpad.net/u
... buntu/+source/rust-ripgrep) using t  ... buntu/+source/rust-ripgrep) using t
... he same                              ... he same
370 packaging as Debian:                 370 packaging as Debian:
371                                      371 
372 ```                                  372 ```
373 $ sudo apt-get install ripgrep       373 sudo apt-get install ripgrep
374 ```                                  374 ```
375                                      375 
376 (N.B. Various snaps for ripgrep on   376 (N.B. Various snaps for ripgrep on 
... Ubuntu are also available, but none  ... Ubuntu are also available, but none
...  of them                             ...  of them

README.md --- 2/7 --- Text
382 [official repo](https://packages.al  382 [official repo](https://packages.al
... tlinux.org/en/search?name=ripgrep):  ... tlinux.org/en/search?name=ripgrep):
383                                      383 
384 ```                                  384 ```
385 $ sudo apt-get install ripgrep       385 sudo apt-get install ripgrep
386 ```                                  386 ```
387                                      387 
388 If you're a **FreeBSD** user, then   388 If you're a **FreeBSD** user, then 
... you can install ripgrep from the     ... you can install ripgrep from the
389 [official ports](https://www.freshp  389 [official ports](https://www.freshp
... orts.org/textproc/ripgrep/):         ... orts.org/textproc/ripgrep/):
390                                      390 
391 ```                                  391 ```
392 $ sudo pkg install ripgrep           392 sudo pkg install ripgrep
393 ```                                  393 ```
394                                      394 
395 If you're an **OpenBSD** user, then  395 If you're an **OpenBSD** user, then
...  you can install ripgrep from the    ...  you can install ripgrep from the
396 [official ports](https://openports.  396 [official ports](https://openports.
... se/textproc/ripgrep):                ... se/textproc/ripgrep):
397                                      397 
398 ```                                  398 ```
399 $ doas pkg_add ripgrep               399 doas pkg_add ripgrep
400 ```                                  400 ```
401                                      401 
402 If you're a **NetBSD** user, then y  402 If you're a **NetBSD** user, then y
... ou can install ripgrep from          ... ou can install ripgrep from
403 [pkgsrc](https://pkgsrc.se/textproc  403 [pkgsrc](https://pkgsrc.se/textproc
... /ripgrep):                           ... /ripgrep):
404                                      404 
405 ```                                  405 ```
406 $ sudo pkgin install ripgrep         406 sudo pkgin install ripgrep
407 ```                                  407 ```
408                                      408 
409 If you're a **Haiku x86_64** user,   409 If you're a **Haiku x86_64** user, 
... then you can install ripgrep from t  ... then you can install ripgrep from t
... he                                   ... he
410 [official ports](https://github.com  410 [official ports](https://github.com
... /haikuports/haikuports/tree/master/  ... /haikuports/haikuports/tree/master/
... sys-apps/ripgrep):                   ... sys-apps/ripgrep):
411                                      411 
412 ```                                  412 ```
413 $ sudo pkgman install ripgrep        413 sudo pkgman install ripgrep
414 ```                                  414 ```
415                                      415 
416 If you're a **Haiku x86_gcc2** user  416 If you're a **Haiku x86_gcc2** user
... , then you can install ripgrep from  ... , then you can install ripgrep from
...  the                                 ...  the
417 same port as Haiku x86_64 using the  417 same port as Haiku x86_64 using the
...  x86 secondary architecture build:   ...  x86 secondary architecture build:
418                                      418 
419 ```                                  419 ```
420 $ sudo pkgman install ripgrep_x86    420 sudo pkgman install ripgrep_x86
421 ```                                  421 ```
422                                      422 
423 If you're a **Void Linux** user, th  423 If you're a **Void Linux** user, th
... en you can install ripgrep from the  ... en you can install ripgrep from the
424 [official repository](https://voidl  424 [official repository](https://voidl
... inux.org/packages/?arch=x86_64&q=ri  ... inux.org/packages/?arch=x86_64&q=ri
... pgrep):                              ... pgrep):
425                                      425 
426 ```                                  426 ```
427 $ sudo xbps-install -Syv ripgrep     427 sudo xbps-install -Syv ripgrep
428 ```                                  428 ```
429                                      429 
430 If you're a **Rust programmer**, ri  430 If you're a **Rust programmer**, ri
... pgrep can be installed with `cargo`  ... pgrep can be installed with `cargo`
... .                                    ... .

README.md --- 3/7 --- Text
436   the file size, run `strip` on the  436   the file size, run `strip` on the
...  binary.                             ...  binary.
437                                      437 
438 ```                                  438 ```
439 $ cargo install ripgrep              439 cargo install ripgrep
440 ```                                  440 ```
441                                      441 
442 Alternatively, one can use [`cargo   442 Alternatively, one can use [`cargo
443 binstall`](https://github.com/cargo  443 binstall`](https://github.com/cargo
... -bins/cargo-binstall) to install a   ... -bins/cargo-binstall) to install a 
... ripgrep                              ... ripgrep
444 binary directly from GitHub:         444 binary directly from GitHub:
445                                      445 
446 ```                                  446 ```
447 $ cargo binstall ripgrep             447 cargo binstall ripgrep
448 ```                                  448 ```
449                                      449 
450                                      450 

README.md --- 4/7 --- Text
458 To build ripgrep:                    458 To build ripgrep:
459                                      459 
460 ```                                  460 ```
461 $ git clone https://github.com/Burn  461 git clone https://github.com/BurntS
... tSushi/ripgrep                       ... ushi/ripgrep
462 $ cd ripgrep                         462 cd ripgrep
463 $ cargo build --release              463 cargo build --release
464 $ ./target/release/rg --version      464 ./target/release/rg --version
465 0.1.3                                465 0.1.3
466 ```                                  466 ```
467                                      467 

README.md --- 5/7 --- Text
477 `pcre2` feature:                     477 `pcre2` feature:
478                                      478 
479 ```                                  479 ```
480 $ cargo build --release --features   480 cargo build --release --features 'p
... 'pcre2'                              ... cre2'
481 ```                                  481 ```
482                                      482 
483 Enabling the PCRE2 feature works wi  483 Enabling the PCRE2 feature works wi
... th a stable Rust compiler and will   ... th a stable Rust compiler and will

README.md --- 6/7 --- Text
494 ripgrep, which yields a fully stati  494 ripgrep, which yields a fully stati
... c executable:                        ... c executable:
495                                      495 
496 ```                                  496 ```
497 $ rustup target add x86_64-unknown-  497 rustup target add x86_64-unknown-li
... linux-musl                           ... nux-musl
498 $ cargo build --release --target x8  498 cargo build --release --target x86_
... 6_64-unknown-linux-musl              ... 64-unknown-linux-musl
499 ```                                  499 ```
500                                      500 
501 Applying the `--features` flag from  501 Applying the `--features` flag from
...  above works as expected. If you wa  ...  above works as expected. If you wa
... nt to                                ... nt to

README.md --- 7/7 --- Text
510 tests. To run the full test suite,   510 tests. To run the full test suite, 
... use:                                 ... use:
511                                      511 
512 ```                                  512 ```
513 $ cargo test --all                   513 cargo test --all
514 ```                                  514 ```
515                                      515 
516 from the repository root.            516 from the repository root.


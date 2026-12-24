README.md --- 1/7 --- Text
242    If you're a **macOS Homebrew** or a **Linuxbrew** user, then you can install
243    ripgrep from homebrew-core:
244    
245    ```
246    $ brew install ripgrep
247    ```
248    
249    If you're a **MacPorts** user, then you can install ripgrep from the
250    [official ports](https://www.macports.org/ports.php?by=name&substr=ripgrep):
251    
252    ```
253    $ sudo port install ripgrep
254    ```
255    
256    If you're a **Windows Chocolatey** user, then you can install ripgrep from the
257    [official repo](https://chocolatey.org/packages/ripgrep):
258    
259    ```
260    $ choco install ripgrep
261    ```
262    
263    If you're a **Windows Scoop** user, then you can install ripgrep from the
264    [official bucket](https://github.com/ScoopInstaller/Main/blob/master/bucket/ripgrep.json):
265    
266    ```
267    $ scoop install ripgrep
268    ```
269    
270    If you're a **Windows Winget** user, then you can install ripgrep from the
271    [winget-pkgs](https://github.com/microsoft/winget-pkgs/tree/master/manifests/b/BurntSushi/ripgrep)
272    repository:
273    
274    ```
275    $ winget install BurntSushi.ripgrep.MSVC
276    ```
277    
278    If you're an **Arch Linux** user, then you can install ripgrep from the official repos:
279    
280    ```
281    $ sudo pacman -S ripgrep
282    ```
283    
284    If you're a **Gentoo** user, you can install ripgrep from the
285    [official repo](https://packages.gentoo.org/packages/sys-apps/ripgrep):
286    
287    ```
288    $ sudo emerge sys-apps/ripgrep
289    ```
290    
291    If you're a **Fedora** user, you can install ripgrep from official
292    repositories.
293    
294    ```
295    $ sudo dnf install ripgrep
296    ```
297    
298    If you're an **openSUSE** user, ripgrep is included in **openSUSE Tumbleweed**
299    and **openSUSE Leap** since 15.1.
300    
301    ```
302    $ sudo zypper install ripgrep
303    ```
304    
305    If you're a **CentOS Stream 10** user, you can install ripgrep from the
306    [EPEL](https://docs.fedoraproject.org/en-US/epel/getting-started/) repository:
307    
308    ```
309    $ sudo dnf config-manager --set-enabled crb
310    $ sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
311    $ sudo dnf install ripgrep
312    ```
313    
314    If you're a **Red Hat 10** user, you can install ripgrep from the
315    [EPEL](https://docs.fedoraproject.org/en-US/epel/getting-started/) repository:
316    
317    ```
318    $ sudo subscription-manager repos --enable codeready-builder-for-rhel-10-$(arch)-rpms
319    $ sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
320    $ sudo dnf install ripgrep
321    ```
322    
323    If you're a **Rocky Linux 10** user, you can install ripgrep from the
324    [EPEL](https://docs.fedoraproject.org/en-US/epel/getting-started/) repository:
325    
326    ```
327    $ sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
328    $ sudo dnf install ripgrep
329    ```
330    
331    If you're a **Nix** user, you can install ripgrep from
332    [nixpkgs](https://github.com/NixOS/nixpkgs/blob/master/pkgs/by-name/ri/ripgrep/package.nix):
333    
334    ```
335    $ nix-env --install ripgrep
336    ```
337    
338    If you're a **Flox** user, you can install ripgrep as follows:
339    
340    ```
341    $ flox install ripgrep
342    ```
343    
344    If you're a **Guix** user, you can install ripgrep from the official
345    package collection:
346    
347    ```
348    $ guix install ripgrep
349    ```
350    
351    If you're a **Debian** user (or a user of a Debian derivative like **Ubuntu**),
352    then ripgrep can be installed using a binary `.deb` file provided in each
353    [ripgrep release](https://github.com/BurntSushi/ripgrep/releases).
354    
355    ```
356    $ curl -LO https://github.com/BurntSushi/ripgrep/releases/download/14.1.1/ripgrep_14.1.1-1_amd64.deb
357    $ sudo dpkg -i ripgrep_14.1.1-1_amd64.deb
358    ```
359    
360    If you run Debian stable, ripgrep is [officially maintained by
361    Debian](https://tracker.debian.org/pkg/rust-ripgrep), although its version may
362    be older than the `deb` package available in the previous step.
363    
364    ```
365    $ sudo apt-get install ripgrep
366    ```
367    
368    If you're an **Ubuntu Cosmic (18.10)** (or newer) user, ripgrep is
369    [available](https://launchpad.net/ubuntu/+source/rust-ripgrep) using the same
370    packaging as Debian:
371    
372    ```
373    $ sudo apt-get install ripgrep
   246 brew install ripgrep
   247 ```
   248 
   249 If you're a **MacPorts** user, then you can install ripgrep from the
   250 [official ports](https://www.macports.org/ports.php?by=name&substr=ripgrep):
   251 
   252 ```
   253 sudo port install ripgrep
   254 ```
   255 
   256 If you're a **Windows Chocolatey** user, then you can install ripgrep from the
   257 [official repo](https://chocolatey.org/packages/ripgrep):
   258 
   259 ```
   260 choco install ripgrep
   261 ```
   262 
   263 If you're a **Windows Scoop** user, then you can install ripgrep from the
   264 [official bucket](https://github.com/ScoopInstaller/Main/blob/master/bucket/ripgrep.json):
   265 
   266 ```
   267 scoop install ripgrep
   268 ```
   269 
   270 If you're a **Windows Winget** user, then you can install ripgrep from the
   271 [winget-pkgs](https://github.com/microsoft/winget-pkgs/tree/master/manifests/b/BurntSushi/ripgrep)
   272 repository:
   273 
   274 ```
   275 winget install BurntSushi.ripgrep.MSVC
   276 ```
   277 
   278 If you're an **Arch Linux** user, then you can install ripgrep from the official repos:
   279 
   280 ```
   281 sudo pacman -S ripgrep
   282 ```
   283 
   284 If you're a **Gentoo** user, you can install ripgrep from the
   285 [official repo](https://packages.gentoo.org/packages/sys-apps/ripgrep):
   286 
   287 ```
   288 sudo emerge sys-apps/ripgrep
   289 ```
   290 
   291 If you're a **Fedora** user, you can install ripgrep from official
   292 repositories.
   293 
   294 ```
   295 sudo dnf install ripgrep
   296 ```
   297 
   298 If you're an **openSUSE** user, ripgrep is included in **openSUSE Tumbleweed**
   299 and **openSUSE Leap** since 15.1.
   300 
   301 ```
   302 sudo zypper install ripgrep
   303 ```
   304 
   305 If you're a **CentOS Stream 10** user, you can install ripgrep from the
   306 [EPEL](https://docs.fedoraproject.org/en-US/epel/getting-started/) repository:
   307 
   308 ```
   309 sudo dnf config-manager --set-enabled crb
   310 sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
   311 sudo dnf install ripgrep
   312 ```
   313 
   314 If you're a **Red Hat 10** user, you can install ripgrep from the
   315 [EPEL](https://docs.fedoraproject.org/en-US/epel/getting-started/) repository:
   316 
   317 ```
   318 sudo subscription-manager repos --enable codeready-builder-for-rhel-10-$(arch)-rpms
   319 sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
   320 sudo dnf install ripgrep
   321 ```
   322 
   323 If you're a **Rocky Linux 10** user, you can install ripgrep from the
   324 [EPEL](https://docs.fedoraproject.org/en-US/epel/getting-started/) repository:
   325 
   326 ```
   327 sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
   328 sudo dnf install ripgrep
   329 ```
   330 
   331 If you're a **Nix** user, you can install ripgrep from
   332 [nixpkgs](https://github.com/NixOS/nixpkgs/blob/master/pkgs/by-name/ri/ripgrep/package.nix):
   333 
   334 ```
   335 nix-env --install ripgrep
   336 ```
   337 
   338 If you're a **Flox** user, you can install ripgrep as follows:
   339 
   340 ```
   341 flox install ripgrep
   342 ```
   343 
   344 If you're a **Guix** user, you can install ripgrep from the official
   345 package collection:
   346 
   347 ```
   348 guix install ripgrep
   349 ```
   350 
   351 If you're a **Debian** user (or a user of a Debian derivative like **Ubuntu**),
   352 then ripgrep can be installed using a binary `.deb` file provided in each
   353 [ripgrep release](https://github.com/BurntSushi/ripgrep/releases).
   354 
   355 ```
   356 curl -LO https://github.com/BurntSushi/ripgrep/releases/download/14.1.1/ripgrep_14.1.1-1_amd64.deb
   357 sudo dpkg -i ripgrep_14.1.1-1_amd64.deb
   358 ```
   359 
   360 If you run Debian stable, ripgrep is [officially maintained by
   361 Debian](https://tracker.debian.org/pkg/rust-ripgrep), although its version may
   362 be older than the `deb` package available in the previous step.
   363 
   364 ```
   365 sudo apt-get install ripgrep
   366 ```
   367 
   368 If you're an **Ubuntu Cosmic (18.10)** (or newer) user, ripgrep is
   369 [available](https://launchpad.net/ubuntu/+source/rust-ripgrep) using the same
   370 packaging as Debian:
   371 
   372 ```
   373 sudo apt-get install ripgrep
   374 ```
   375 
   376 (N.B. Various snaps for ripgrep on Ubuntu are also available, but none of them
   377 seem to work right and generate a number of very strange bug reports that I

README.md --- 2/7 --- Text
381    If you're an **ALT** user, you can install ripgrep from the
382    [official repo](https://packages.altlinux.org/en/search?name=ripgrep):
383    
384    ```
385    $ sudo apt-get install ripgrep
386    ```
387    
388    If you're a **FreeBSD** user, then you can install ripgrep from the
389    [official ports](https://www.freshports.org/textproc/ripgrep/):
390    
391    ```
392    $ sudo pkg install ripgrep
393    ```
394    
395    If you're an **OpenBSD** user, then you can install ripgrep from the
396    [official ports](https://openports.se/textproc/ripgrep):
397    
398    ```
399    $ doas pkg_add ripgrep
400    ```
401    
402    If you're a **NetBSD** user, then you can install ripgrep from
403    [pkgsrc](https://pkgsrc.se/textproc/ripgrep):
404    
405    ```
406    $ sudo pkgin install ripgrep
407    ```
408    
409    If you're a **Haiku x86_64** user, then you can install ripgrep from the
410    [official ports](https://github.com/haikuports/haikuports/tree/master/sys-apps/ripgrep):
411    
412    ```
413    $ sudo pkgman install ripgrep
414    ```
415    
416    If you're a **Haiku x86_gcc2** user, then you can install ripgrep from the
417    same port as Haiku x86_64 using the x86 secondary architecture build:
418    
419    ```
420    $ sudo pkgman install ripgrep_x86
421    ```
422    
423    If you're a **Void Linux** user, then you can install ripgrep from the
424    [official repository](https://voidlinux.org/packages/?arch=x86_64&q=ripgrep):
425    
426    ```
427    $ sudo xbps-install -Syv ripgrep
   385 sudo apt-get install ripgrep
   386 ```
   387 
   388 If you're a **FreeBSD** user, then you can install ripgrep from the
   389 [official ports](https://www.freshports.org/textproc/ripgrep/):
   390 
   391 ```
   392 sudo pkg install ripgrep
   393 ```
   394 
   395 If you're an **OpenBSD** user, then you can install ripgrep from the
   396 [official ports](https://openports.se/textproc/ripgrep):
   397 
   398 ```
   399 doas pkg_add ripgrep
   400 ```
   401 
   402 If you're a **NetBSD** user, then you can install ripgrep from
   403 [pkgsrc](https://pkgsrc.se/textproc/ripgrep):
   404 
   405 ```
   406 sudo pkgin install ripgrep
   407 ```
   408 
   409 If you're a **Haiku x86_64** user, then you can install ripgrep from the
   410 [official ports](https://github.com/haikuports/haikuports/tree/master/sys-apps/ripgrep):
   411 
   412 ```
   413 sudo pkgman install ripgrep
   414 ```
   415 
   416 If you're a **Haiku x86_gcc2** user, then you can install ripgrep from the
   417 same port as Haiku x86_64 using the x86 secondary architecture build:
   418 
   419 ```
   420 sudo pkgman install ripgrep_x86
   421 ```
   422 
   423 If you're a **Void Linux** user, then you can install ripgrep from the
   424 [official repository](https://voidlinux.org/packages/?arch=x86_64&q=ripgrep):
   425 
   426 ```
   427 sudo xbps-install -Syv ripgrep
   428 ```
   429 
   430 If you're a **Rust programmer**, ripgrep can be installed with `cargo`.
   431 

README.md --- 3/7 --- Text
435      symbols. This is intentional. To remove debug symbols and therefore reduce
436      the file size, run `strip` on the binary.
437    
438    ```
439    $ cargo install ripgrep
440    ```
441    
442    Alternatively, one can use [`cargo
443    binstall`](https://github.com/cargo-bins/cargo-binstall) to install a ripgrep
444    binary directly from GitHub:
445    
446    ```
447    $ cargo binstall ripgrep
   439 cargo install ripgrep
   440 ```
   441 
   442 Alternatively, one can use [`cargo
   443 binstall`](https://github.com/cargo-bins/cargo-binstall) to install a ripgrep
   444 binary directly from GitHub:
   445 
   446 ```
   447 cargo binstall ripgrep
   448 ```
   449 
   450 
   451 ### Building

README.md --- 4/7 --- Text
457    
458    To build ripgrep:
459    
460    ```
461    $ git clone https://github.com/BurntSushi/ripgrep
462    $ cd ripgrep
463    $ cargo build --release
464    $ ./target/release/rg --version
   461 git clone https://github.com/BurntSushi/ripgrep
   462 cd ripgrep
   463 cargo build --release
   464 ./target/release/rg --version
   465 0.1.3
   466 ```
   467 
   468 **NOTE:** In the past, ripgrep supported a `simd-accel` Cargo feature when

README.md --- 5/7 --- Text
476    Finally, optional PCRE2 support can be built with ripgrep by enabling the
477    `pcre2` feature:
478    
479    ```
480    $ cargo build --release --features 'pcre2'
   480 cargo build --release --features 'pcre2'
   481 ```
   482 
   483 Enabling the PCRE2 feature works with a stable Rust compiler and will
   484 attempt to automatically find and link with your system's PCRE2 library via

README.md --- 6/7 --- Text
493    Then you just need to add MUSL support to your Rust toolchain and rebuild
494    ripgrep, which yields a fully static executable:
495    
496    ```
497    $ rustup target add x86_64-unknown-linux-musl
498    $ cargo build --release --target x86_64-unknown-linux-musl
   497 rustup target add x86_64-unknown-linux-musl
   498 cargo build --release --target x86_64-unknown-linux-musl
   499 ```
   500 
   501 Applying the `--features` flag from above works as expected. If you want to
   502 build a static executable with MUSL and with PCRE2, then you will need to have

README.md --- 7/7 --- Text
509    ripgrep is relatively well-tested, including both unit tests and integration
510    tests. To run the full test suite, use:
511    
512    ```
513    $ cargo test --all
   513 cargo test --all
   514 ```
   515 
   516 from the repository root.
   517 


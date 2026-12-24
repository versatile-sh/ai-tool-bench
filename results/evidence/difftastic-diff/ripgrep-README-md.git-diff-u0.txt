diff --git a/README.md b/README.md
index 54a7158a56..a76da52c1e 100644
--- a/README.md
+++ b/README.md
@@ -246 +246 @@ ripgrep from homebrew-core:
-$ brew install ripgrep
+brew install ripgrep
@@ -253 +253 @@ If you're a **MacPorts** user, then you can install ripgrep from the
-$ sudo port install ripgrep
+sudo port install ripgrep
@@ -260 +260 @@ If you're a **Windows Chocolatey** user, then you can install ripgrep from the
-$ choco install ripgrep
+choco install ripgrep
@@ -267 +267 @@ If you're a **Windows Scoop** user, then you can install ripgrep from the
-$ scoop install ripgrep
+scoop install ripgrep
@@ -275 +275 @@ repository:
-$ winget install BurntSushi.ripgrep.MSVC
+winget install BurntSushi.ripgrep.MSVC
@@ -281 +281 @@ If you're an **Arch Linux** user, then you can install ripgrep from the official
-$ sudo pacman -S ripgrep
+sudo pacman -S ripgrep
@@ -288 +288 @@ If you're a **Gentoo** user, you can install ripgrep from the
-$ sudo emerge sys-apps/ripgrep
+sudo emerge sys-apps/ripgrep
@@ -295 +295 @@ repositories.
-$ sudo dnf install ripgrep
+sudo dnf install ripgrep
@@ -302 +302 @@ and **openSUSE Leap** since 15.1.
-$ sudo zypper install ripgrep
+sudo zypper install ripgrep
@@ -309,3 +309,3 @@ If you're a **CentOS Stream 10** user, you can install ripgrep from the
-$ sudo dnf config-manager --set-enabled crb
-$ sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
-$ sudo dnf install ripgrep
+sudo dnf config-manager --set-enabled crb
+sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
+sudo dnf install ripgrep
@@ -318,3 +318,3 @@ If you're a **Red Hat 10** user, you can install ripgrep from the
-$ sudo subscription-manager repos --enable codeready-builder-for-rhel-10-$(arch)-rpms
-$ sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
-$ sudo dnf install ripgrep
+sudo subscription-manager repos --enable codeready-builder-for-rhel-10-$(arch)-rpms
+sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
+sudo dnf install ripgrep
@@ -327,2 +327,2 @@ If you're a **Rocky Linux 10** user, you can install ripgrep from the
-$ sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
-$ sudo dnf install ripgrep
+sudo dnf install https://dl.fedoraproject.org/pub/epel/epel-release-latest-10.noarch.rpm
+sudo dnf install ripgrep
@@ -335 +335 @@ If you're a **Nix** user, you can install ripgrep from
-$ nix-env --install ripgrep
+nix-env --install ripgrep
@@ -341 +341 @@ If you're a **Flox** user, you can install ripgrep as follows:
-$ flox install ripgrep
+flox install ripgrep
@@ -348 +348 @@ package collection:
-$ guix install ripgrep
+guix install ripgrep
@@ -356,2 +356,2 @@ then ripgrep can be installed using a binary `.deb` file provided in each
-$ curl -LO https://github.com/BurntSushi/ripgrep/releases/download/14.1.1/ripgrep_14.1.1-1_amd64.deb
-$ sudo dpkg -i ripgrep_14.1.1-1_amd64.deb
+curl -LO https://github.com/BurntSushi/ripgrep/releases/download/14.1.1/ripgrep_14.1.1-1_amd64.deb
+sudo dpkg -i ripgrep_14.1.1-1_amd64.deb
@@ -365 +365 @@ be older than the `deb` package available in the previous step.
-$ sudo apt-get install ripgrep
+sudo apt-get install ripgrep
@@ -373 +373 @@ packaging as Debian:
-$ sudo apt-get install ripgrep
+sudo apt-get install ripgrep
@@ -385 +385 @@ If you're an **ALT** user, you can install ripgrep from the
-$ sudo apt-get install ripgrep
+sudo apt-get install ripgrep
@@ -392 +392 @@ If you're a **FreeBSD** user, then you can install ripgrep from the
-$ sudo pkg install ripgrep
+sudo pkg install ripgrep
@@ -399 +399 @@ If you're an **OpenBSD** user, then you can install ripgrep from the
-$ doas pkg_add ripgrep
+doas pkg_add ripgrep
@@ -406 +406 @@ If you're a **NetBSD** user, then you can install ripgrep from
-$ sudo pkgin install ripgrep
+sudo pkgin install ripgrep
@@ -413 +413 @@ If you're a **Haiku x86_64** user, then you can install ripgrep from the
-$ sudo pkgman install ripgrep
+sudo pkgman install ripgrep
@@ -420 +420 @@ same port as Haiku x86_64 using the x86 secondary architecture build:
-$ sudo pkgman install ripgrep_x86
+sudo pkgman install ripgrep_x86
@@ -427 +427 @@ If you're a **Void Linux** user, then you can install ripgrep from the
-$ sudo xbps-install -Syv ripgrep
+sudo xbps-install -Syv ripgrep
@@ -439 +439 @@ If you're a **Rust programmer**, ripgrep can be installed with `cargo`.
-$ cargo install ripgrep
+cargo install ripgrep
@@ -447 +447 @@ binary directly from GitHub:
-$ cargo binstall ripgrep
+cargo binstall ripgrep
@@ -461,4 +461,4 @@ To build ripgrep:
-$ git clone https://github.com/BurntSushi/ripgrep
-$ cd ripgrep
-$ cargo build --release
-$ ./target/release/rg --version
+git clone https://github.com/BurntSushi/ripgrep
+cd ripgrep
+cargo build --release
+./target/release/rg --version
@@ -480 +480 @@ Finally, optional PCRE2 support can be built with ripgrep by enabling the
-$ cargo build --release --features 'pcre2'
+cargo build --release --features 'pcre2'
@@ -497,2 +497,2 @@ ripgrep, which yields a fully static executable:
-$ rustup target add x86_64-unknown-linux-musl
-$ cargo build --release --target x86_64-unknown-linux-musl
+rustup target add x86_64-unknown-linux-musl
+cargo build --release --target x86_64-unknown-linux-musl
@@ -513 +513 @@ tests. To run the full test suite, use:
-$ cargo test --all
+cargo test --all

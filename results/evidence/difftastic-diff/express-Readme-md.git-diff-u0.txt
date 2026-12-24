diff --git a/Readme.md b/Readme.md
index d7e99de5c1..4c5b6f757f 100644
--- a/Readme.md
+++ b/Readme.md
@@ -5 +5 @@
-**This project has a [Code of Conduct][].**
+**This project has a [Code of Conduct].**
@@ -43 +43,3 @@ app.get('/', (req, res) => {
-app.listen(3000)
+app.listen(3000, () => {
+  console.log('Server is running on http://localhost:3000')
+})
@@ -151 +153 @@ tests, triaging incoming pull requests and issues, and more!
-See the [Contributing Guide](https://github.com/expressjs/.github/blob/HEAD/CONTRIBUTING.yml) for more technical details on contributing.
+See the [Contributing Guide] for more technical details on contributing.
@@ -209 +210,0 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-* [dpopp07](https://github.com/dpopp07) - **Dustin Popp**
@@ -211 +211,0 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-* [3imed-jaberi](https://github.com/3imed-jaberi) - **Imed Jaberi**
@@ -214,2 +214,2 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-* [Sushmeet](https://github.com/Sushmeet) - **Sushmeet Sunger**
-* [rxmarbles](https://github.com/rxmarbles) **Rick Markins** (He/him)
+* [efekrskl](https://github.com/efekrskl) - **Efe Karasakal**
+
@@ -253,0 +254,3 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
+  * [dpopp07](https://github.com/dpopp07) - **Dustin Popp**
+  * [Sushmeet](https://github.com/Sushmeet) - **Sushmeet Sunger**
+  * [3imed-jaberi](https://github.com/3imed-jaberi) - **Imed Jaberi**
@@ -262 +265 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-[coveralls-image]: https://badgen.net/coveralls/c/github/expressjs/express/master
+[coveralls-image]: https://img.shields.io/coverallsCoverage/github/expressjs/express?branch=master
@@ -264 +267 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-[github-actions-ci-image]: https://badgen.net/github/checks/expressjs/express/master?label=CI
+[github-actions-ci-image]: https://img.shields.io/github/actions/workflow/status/expressjs/express/ci.yml?branch=master&label=ci
@@ -266 +269 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-[npm-downloads-image]: https://badgen.net/npm/dm/express
+[npm-downloads-image]: https://img.shields.io/npm/dm/express
@@ -269 +272 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-[npm-version-image]: https://badgen.net/npm/v/express
+[npm-version-image]: https://img.shields.io/npm/v/express
@@ -272 +275,2 @@ The original author of Express is [TJ Holowaychuk](https://github.com/tj)
-[Code of Conduct]: https://github.com/expressjs/express/blob/master/Code-Of-Conduct.md
+[Code of Conduct]: https://github.com/expressjs/.github/blob/HEAD/CODE_OF_CONDUCT.md
+[Contributing Guide]: https://github.com/expressjs/.github/blob/HEAD/CONTRIBUTING.md

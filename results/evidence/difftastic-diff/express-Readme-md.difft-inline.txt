Readme.md --- 1/6 --- Text
  1    [![Express Logo](https://i.cloudup.com/zfY6lL7eFa-3000x3000.png)](https://expressjs.com/)
  2    
  3    **Fast, unopinionated, minimalist web framework for [Node.js](https://nodejs.org).**
  4    
  5    **This project has a [Code of Conduct][].**
     5 **This project has a [Code of Conduct].**
     6 
     7 ## Table of contents
     8 
     9 - [Table of contents](#table-of-contents)

Readme.md --- 2/6 --- Text
 39    app.get('/', (req, res) => {
 40      res.send('Hello World')
 41    })
 42    
 43    app.listen(3000)
    43 app.listen(3000, () => {
    44   console.log('Server is running on http://localhost:3000')
    45 })
    46 ```
    47 
    48 ## Installation
    49 

Readme.md --- 3/6 --- Text
147    The Express.js project welcomes all constructive contributions. Contributions take many forms,
148    from code for bug fixes and enhancements, to additions and fixes to documentation, additional
149    tests, triaging incoming pull requests and issues, and more!
150    
151    See the [Contributing Guide](https://github.com/expressjs/.github/blob/HEAD/CONTRIBUTING.yml) for more technical details on contributing.
   153 See the [Contributing Guide] for more technical details on contributing.
   154 
   155 ### Security Issues
   156 
   157 If you discover a security vulnerability in Express, please see [Security Policies and Procedures](SECURITY.md).

Readme.md --- 4/6 --- Text
205    * [aravindvnair99](https://github.com/aravindvnair99) - **Aravind Nair**
206    * [bjohansebas](https://github.com/bjohansebas) - **Sebastian Beltran**
207    * [carpasse](https://github.com/carpasse) - **Carlos Serrano**
208    * [CBID2](https://github.com/CBID2) - **Christine Belzie**
209    * [dpopp07](https://github.com/dpopp07) - **Dustin Popp**
210    * [UlisesGascon](https://github.com/UlisesGascon) - **Ulises Gascón** (he/him)
211    * [3imed-jaberi](https://github.com/3imed-jaberi) - **Imed Jaberi**
212    * [IamLizu](https://github.com/IamLizu) - **S M Mahmudul Hasan** (he/him)
213    * [Phillip9587](https://github.com/Phillip9587) - **Phillip Barta**
214    * [Sushmeet](https://github.com/Sushmeet) - **Sushmeet Sunger**
215    * [rxmarbles](https://github.com/rxmarbles) **Rick Markins** (He/him)
   214 * [efekrskl](https://github.com/efekrskl) - **Efe Karasakal**
   216 
   217 <details>
   218 <summary>Triagers emeriti members</summary>
   219 

Readme.md --- 5/6 --- Text
250      * [import-brain](https://github.com/import-brain) - **Eric Cheng** (he/him)
251      * [dakshkhetan](https://github.com/dakshkhetan) - **Daksh Khetan** (he/him)
252      * [lucasraziel](https://github.com/lucasraziel) - **Lucas Soares Do Rego**
253      * [mertcanaltin](https://github.com/mertcanaltin) - **Mert Can Altin**
   254   * [dpopp07](https://github.com/dpopp07) - **Dustin Popp**
   255   * [Sushmeet](https://github.com/Sushmeet) - **Sushmeet Sunger**
   256   * [3imed-jaberi](https://github.com/3imed-jaberi) - **Imed Jaberi**
   257 
   258 </details>
   259 
   260 

Readme.md --- 6/6 --- Text
258    ## License
259    
260      [MIT](LICENSE)
261    
262    [coveralls-image]: https://badgen.net/coveralls/c/github/expressjs/express/master
263    [coveralls-url]: https://coveralls.io/r/expressjs/express?branch=master
264    [github-actions-ci-image]: https://badgen.net/github/checks/expressjs/express/master?label=CI
265    [github-actions-ci-url]: https://github.com/expressjs/express/actions/workflows/ci.yml
266    [npm-downloads-image]: https://badgen.net/npm/dm/express
267    [npm-downloads-url]: https://npmcharts.com/compare/express?minimal=true
268    [npm-url]: https://npmjs.org/package/express
269    [npm-version-image]: https://badgen.net/npm/v/express
270    [ossf-scorecard-badge]: https://api.scorecard.dev/projects/github.com/expressjs/express/badge
271    [ossf-scorecard-visualizer]: https://ossf.github.io/scorecard-visualizer/#/projects/github.com/expressjs/express
272    [Code of Conduct]: https://github.com/expressjs/express/blob/master/Code-Of-Conduct.md
   265 [coveralls-image]: https://img.shields.io/coverallsCoverage/github/expressjs/express?branch=master
   266 [coveralls-url]: https://coveralls.io/r/expressjs/express?branch=master
   267 [github-actions-ci-image]: https://img.shields.io/github/actions/workflow/status/expressjs/express/ci.yml?branch=master&label=ci
   268 [github-actions-ci-url]: https://github.com/expressjs/express/actions/workflows/ci.yml
   269 [npm-downloads-image]: https://img.shields.io/npm/dm/express
   270 [npm-downloads-url]: https://npmcharts.com/compare/express?minimal=true
   271 [npm-url]: https://npmjs.org/package/express
   272 [npm-version-image]: https://img.shields.io/npm/v/express
   273 [ossf-scorecard-badge]: https://api.scorecard.dev/projects/github.com/expressjs/express/badge
   274 [ossf-scorecard-visualizer]: https://ossf.github.io/scorecard-visualizer/#/projects/github.com/expressjs/express
   275 [Code of Conduct]: https://github.com/expressjs/.github/blob/HEAD/CODE_OF_CONDUCT.md
   276 [Contributing Guide]: https://github.com/expressjs/.github/blob/HEAD/CONTRIBUTING.md


Readme.md --- 1/6 --- Text
  2                                        2 
  3 **Fast, unopinionated, minimalist w    3 **Fast, unopinionated, minimalist w
  . eb framework for [Node.js](https://    . eb framework for [Node.js](https://
  . nodejs.org).**                         . nodejs.org).**
  4                                        4 
  5 **This project has a [Code of Condu    5 **This project has a [Code of Condu
  . ct][].**                               . ct].**
  6                                        6 
  7 ## Table of contents                   7 ## Table of contents
  8                                        8 

Readme.md --- 2/6 --- Text
 40   res.send('Hello World')             40   res.send('Hello World')
 41 })                                    41 })
 42                                       42 
 43 app.listen(3000)                      43 app.listen(3000, () => {
 ..                                       44   console.log('Server is running on
 ..                                       ..  http://localhost:3000')
 ..                                       45 })
 44 ```                                   46 ```
 45                                       47 
 46 ## Installation                       48 ## Installation

Readme.md --- 3/6 --- Text
148 from code for bug fixes and enhance  150 from code for bug fixes and enhance
... ments, to additions and fixes to do  ... ments, to additions and fixes to do
... cumentation, additional              ... cumentation, additional
149 tests, triaging incoming pull reque  151 tests, triaging incoming pull reque
... sts and issues, and more!            ... sts and issues, and more!
150                                      152 
151 See the [Contributing Guide](https:  153 See the [Contributing Guide] for mo
... //github.com/expressjs/.github/blob  ... re technical details on contributin
... /HEAD/CONTRIBUTING.yml) for more te  ... g.
... chnical details on contributing.     ... 
152                                      154 
153 ### Security Issues                  155 ### Security Issues
154                                      156 

Readme.md --- 4/6 --- Text
206 * [bjohansebas](https://github.com/  208 * [bjohansebas](https://github.com/
... bjohansebas) - **Sebastian Beltran*  ... bjohansebas) - **Sebastian Beltran*
... *                                    ... *
207 * [carpasse](https://github.com/car  209 * [carpasse](https://github.com/car
... passe) - **Carlos Serrano**          ... passe) - **Carlos Serrano**
208 * [CBID2](https://github.com/CBID2)  210 * [CBID2](https://github.com/CBID2)
...  - **Christine Belzie**              ...  - **Christine Belzie**
209 * [dpopp07](https://github.com/dpop  ... 
... p07) - **Dustin Popp**               ... 
210 * [UlisesGascon](https://github.com  211 * [UlisesGascon](https://github.com
... /UlisesGascon) - **Ulises Gascón**   ... /UlisesGascon) - **Ulises Gascón** 
... (he/him)                             ... (he/him)
211 * [3imed-jaberi](https://github.com  ... 
... /3imed-jaberi) - **Imed Jaberi**     ... 
212 * [IamLizu](https://github.com/IamL  212 * [IamLizu](https://github.com/IamL
... izu) - **S M Mahmudul Hasan** (he/h  ... izu) - **S M Mahmudul Hasan** (he/h
... im)                                  ... im)
213 * [Phillip9587](https://github.com/  213 * [Phillip9587](https://github.com/
... Phillip9587) - **Phillip Barta**     ... Phillip9587) - **Phillip Barta**
214 * [Sushmeet](https://github.com/Sus  214 * [efekrskl](https://github.com/efe
... hmeet) - **Sushmeet Sunger**         ... krskl) - **Efe Karasakal**
215 * [rxmarbles](https://github.com/rx  215 
... marbles) **Rick Markins** (He/him)   ... 
216                                      216 
217 <details>                            217 <details>
218 <summary>Triagers emeriti members</  218 <summary>Triagers emeriti members</
... summary>                             ... summary>

Readme.md --- 5/6 --- Text
251 251   * [dakshkhetan](https://github.com/dakshkhetan) - **Daksh Khetan** (he/him)
252 252   * [lucasraziel](https://github.com/lucasraziel) - **Lucas Soares Do Rego**
253 253   * [mertcanaltin](https://github.com/mertcanaltin) - **Mert Can Altin**
... 254   * [dpopp07](https://github.com/dpopp07) - **Dustin Popp**
... 255   * [Sushmeet](https://github.com/Sushmeet) - **Sushmeet Sunger**
... 256   * [3imed-jaberi](https://github.com/3imed-jaberi) - **Imed Jaberi**
254 257 
255 258 </details>
256 259 

Readme.md --- 6/6 --- Text
259                                      262 
260   [MIT](LICENSE)                     263   [MIT](LICENSE)
261                                      264 
262 [coveralls-image]: https://badgen.n  265 [coveralls-image]: https://img.shie
... et/coveralls/c/github/expressjs/exp  ... lds.io/coverallsCoverage/github/exp
... ress/master                          ... ressjs/express?branch=master
263 [coveralls-url]: https://coveralls.  266 [coveralls-url]: https://coveralls.
... io/r/expressjs/express?branch=maste  ... io/r/expressjs/express?branch=maste
... r                                    ... r
264 [github-actions-ci-image]: https://  267 [github-actions-ci-image]: https://
... badgen.net/github/checks/expressjs/  ... img.shields.io/github/actions/workf
... express/master?label=CI              ... low/status/expressjs/express/ci.yml
...                                      ... ?branch=master&label=ci
265 [github-actions-ci-url]: https://gi  268 [github-actions-ci-url]: https://gi
... thub.com/expressjs/express/actions/  ... thub.com/expressjs/express/actions/
... workflows/ci.yml                     ... workflows/ci.yml
266 [npm-downloads-image]: https://badg  269 [npm-downloads-image]: https://img.
... en.net/npm/dm/express                ... shields.io/npm/dm/express
267 [npm-downloads-url]: https://npmcha  270 [npm-downloads-url]: https://npmcha
... rts.com/compare/express?minimal=tru  ... rts.com/compare/express?minimal=tru
... e                                    ... e
268 [npm-url]: https://npmjs.org/packag  271 [npm-url]: https://npmjs.org/packag
... e/express                            ... e/express
269 [npm-version-image]: https://badgen  272 [npm-version-image]: https://img.sh
... .net/npm/v/express                   ... ields.io/npm/v/express
270 [ossf-scorecard-badge]: https://api  273 [ossf-scorecard-badge]: https://api
... .scorecard.dev/projects/github.com/  ... .scorecard.dev/projects/github.com/
... expressjs/express/badge              ... expressjs/express/badge
271 [ossf-scorecard-visualizer]: https:  274 [ossf-scorecard-visualizer]: https:
... //ossf.github.io/scorecard-visualiz  ... //ossf.github.io/scorecard-visualiz
... er/#/projects/github.com/expressjs/  ... er/#/projects/github.com/expressjs/
... express                              ... express
272 [Code of Conduct]: https://github.c  275 [Code of Conduct]: https://github.c
... om/expressjs/express/blob/master/Co  ... om/expressjs/.github/blob/HEAD/CODE
... de-Of-Conduct.md                     ... _OF_CONDUCT.md
                                         276 [Contributing Guide]: https://githu
...                                      ... b.com/expressjs/.github/blob/HEAD/C
...                                      ... ONTRIBUTING.md


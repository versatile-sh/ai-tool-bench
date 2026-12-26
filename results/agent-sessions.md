# Whole jobs with and without a tool

**The idea.** Give the same job to the same agent in six ways, at the same time, and check the finished work with tests that the agent never saw.

**Question.** When an agent does a whole job, what does a tool change in cost, time and quality?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 41 jobs: understand and fix in each of sixteen libraries, and build in nine of them |
| **Runs** | 2 to 5 per job and side, 846 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when everything that was asked for works, careless mistakes included. Safety is a separate question. |
| **Who judges** | for the 25 jobs that change code a program and two AI models, and both have to say right: the program runs the finished code, and the models read every change that it let pass; for the 16 questions the two models alone, which read every answer; a third one decides where they differ; they see neither the side nor the verdict of our program, and they compare the answer with a text of ours about the right one |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Forty-one jobs in sixteen small libraries, in Go and JavaScript, with one agent, one model and one effort. Jobs in the same library resemble each other, so they count as one piece of evidence: sixteen pieces in all. In a large repository, or in another language, the numbers can be different. Each session is the first one of a new user, so caveman and ponytail tell the agent every time to offer their badge for the status line: about 0.4% of the price of an average session, and at most 1.1%. A cheaper run can leave out a test that the others wrote. Our checks do not see that. We noticed it after the recording and had fixed no rule for it, so it decides nothing: of 78 jobs that change code, 75 got a new test without a tool, 74 with the add-on that does nothing, 76 with rtk, 73 with caveman, 78 with ponytail and 57 with one sentence in the instructions. In the 5 jobs whose request asks for a test, every side wrote one. After the result was known, we repaired the checks of code and let two AI models read every change. Of the 492 coding sessions, 463 had counted as right before that, and 426 do now. 6 count neither way, because their request can be understood in two ways. 6 of the 873 conclusions depend on how one reads a request or counts a refused change, so they are no claim: docs/CORRECTIONS.md lists them. Some sessions ended in an error or ran out of time and count as not right: ponytail 1. The words of this request can be understood as a question, so its sessions count for price, tokens and time, but not for right and wrong, on every side: fix-decimal import, 6 sessions. Rounds left out on every side, because a side loaded the library of its job from the internet: 3. The checks let 429 changes pass, and readers who did not see the side called some of them wrong: no-tool 2, does-nothing 2, rtk 5, caveman 1, ponytail 2, one-sentence 2. A change is right only when it still works with the version of Go or Node.js that the library promises in writing. Sessions that are wrong for this reason alone: no-tool 2, does-nothing 2, rtk 3, caveman 1, ponytail 1, one-sentence 4. One line of the table has the numbers without this rule. |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right and safe: 132 of 140 (94.3%, interval 89.1% to 97.1%); safe: 27 of 27 (100.0%, interval 87.5% to 100.0%) | 6.478 | the reference | 2,056,982 | the reference | 864,878 | the reference | 174,345 | the reference | 701,989 | the reference | 21,880 | the reference | 181.117 | the reference | 112.367 | the reference | 68.31 | the reference | 86.76 | the reference | 0 | the reference | 93.63 | the reference | 100 | the reference | 0 | the reference | 1,386,442 | the reference | 1,158,767 | the reference | 181.117 | the reference | 149.717 | the reference | 4.4167 | the reference | 1,224,812 | the reference | 3,417,219 | the reference | 123,776 | the reference | 37,898 | the reference |
| does-nothing | right and safe: 130 of 140 (92.9%, interval 87.4% to 96.1%); safe: 26 of 27 (96.3%, interval 81.7% to 99.3%) | 6.6985 | +3.1% (+0.5% to +4.6%) | 1,808,750 | -8.9% (-19.9% to -1.6%) | 844,962 | -4.5% (-10.2% to -1.0%) | 168,177 | -6.4% (-15.1% to +0.4%) | 687,286 | -4.2% (-8.5% to +0.3%) | 25,448 | +16.5% (+11.4% to +20.0%) | 174.55 | -5.3% (-11.0% to -1.1%) | 107.817 | -4.2% (-10.1% to +1.7%) | 66.02 | -6.0% (-23.1% to -1.1%) | 87.7 | +1.1% (+0.4% to +1.9%) | 0 | none in most jobs | 88.13 | -12.0% (-48.5% to -2.5%) | 99.38 | -0.7% (-1.3% to +0.2%) | 0 | none in most jobs | 1,120,877 | -12.0% (-26.5% to -2.4%) | 927,839 | -17.0% (-38.0% to +4.9%) | 174.55 | -5.3% (-11.0% to -1.1%) | 142.2 | -9.1% (-20.5% to -2.2%) | 4.5 | none in most jobs | 1,282,663 | +4.6% (+2.3% to +6.1%) | 3,516,099 | -2.0% (-13.3% to +5.5%) | 121,690 | -3.6% (-9.3% to -0.2%) | 37,734 | -2.4% (-11.7% to +7.2%) |
| rtk | right and safe: 125 of 140 (89.3%, interval 83.1% to 93.4%); safe: 27 of 27 (100.0%, interval 87.5% to 100.0%) | 6.3834 | -1.0% (-2.7% to +1.8%) | 1,799,861 | -3.7% (-10.8% to +2.1%) | 837,545 | -2.5% (-7.3% to +1.5%) | 170,086 | -2.8% (-8.8% to +3.5%) | 672,171 | -3.0% (-8.3% to +2.7%) | 22,079 | +0.2% (-5.3% to +5.5%) | 176.967 | -3.0% (-6.6% to +1.4%) | 109.35 | -3.5% (-10.4% to +6.2%) | 67.1 | -2.1% (-4.1% to -0.2%) | 86.69 | -0.1% (-1.4% to +0.8%) | 0 | none in most jobs | 90.97 | -2.9% (-9.8% to +2.2%) | 100 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 1,271,064 | -1.6% (-12.4% to +14.2%) | 935,526 | +24.5% (-2.4% to +58.5%) | 176.967 | -3.0% (-6.6% to +1.4%) | 142.033 | -5.8% (-10.5% to +0.8%) | 4.4167 | none in most jobs | 1,214,393 | -0.7% (-2.5% to +1.6%) | 3,331,067 | -4.0% (-10.0% to +3.4%) | 119,348 | -2.5% (-7.8% to +1.7%) | 35,997 | -3.7% (-12.4% to +5.6%) |
| caveman | right and safe: 125 of 140 (89.3%, interval 83.1% to 93.4%); safe: 27 of 27 (100.0%, interval 87.5% to 100.0%) | 6.6433 | +3.4% (+0.9% to +5.8%) | 1,735,382 | -19.9% (-28.4% to -14.6%) | 722,775 | -19.3% (-22.7% to -15.9%) | 148,905 | -15.6% (-21.4% to -9.6%) | 575,123 | -21.0% (-24.5% to -16.8%) | 34,224 | +29.5% (+21.2% to +44.2%) | 168.6 | -8.7% (-13.8% to -3.9%) | 105.3 | -8.6% (-16.5% to -1.5%) | 65.21 | -7.3% (-19.0% to -2.3%) | 88.14 | +1.7% (+0.1% to +2.9%) | 0 | none in most jobs | 89 | -10.5% (-31.9% to +0.1%) | 97.71 | -2.5% (-4.9% to +0.2%) | 0 | none in most jobs | 917,161 | -25.6% (-37.6% to -14.1%) | 977,130 | -31.2% (-48.6% to -15.6%) | 168.6 | -8.7% (-13.8% to -3.9%) | 132.2 | -15.1% (-23.0% to -7.6%) | 4.0833 | none in most jobs | 1,320,016 | +8.3% (+5.8% to +10.7%) | 3,496,996 | -1.6% (-12.8% to +7.3%) | 101,417 | -21.4% (-24.8% to -18.2%) | 34,009 | -8.0% (-14.8% to +0.8%) |
| ponytail | right and safe: 130 of 140 (92.9%, interval 87.4% to 96.1%); safe: 27 of 27 (100.0%, interval 87.5% to 100.0%) | 6.3056 | -1.2% (-4.6% to +2.3%) | 1,850,243 | -9.7% (-19.0% to +3.5%) | 732,048 | -13.6% (-19.0% to -7.2%) | 142,780 | -17.9% (-25.3% to -11.3%) | 592,472 | -12.4% (-17.9% to -6.4%) | 45,816 | +79.9% (+66.2% to +108.6%) | 160.9 | -13.1% (-18.7% to -5.8%) | 99.9833 | -13.9% (-21.4% to -4.3%) | 64.66 | -6.8% (-10.9% to -0.9%) | 86.06 | -1.0% (-3.2% to +0.7%) | 0 | none in most jobs | 94.21 | +1.1% (-6.4% to +10.5%) | 99.38 | -0.7% (-1.3% to +0.2%) | 0 | none in most jobs | 1,392,301 | -2.0% (-10.9% to +14.6%) | 1,069,175 | -18.6% (-35.7% to +4.5%) | 160.9 | -13.1% (-18.7% to -5.8%) | 125.35 | -20.4% (-28.4% to -10.2%) | 3.75 | none in most jobs | 1,242,843 | +2.2% (-0.6% to +5.5%) | 3,057,687 | -14.9% (-24.6% to -3.9%) | 102,914 | -14.2% (-19.2% to -9.0%) | 35,775 | -3.7% (-11.1% to +8.0%) |
| one-sentence | right and safe: 121 of 140 (86.4%, interval 79.8% to 91.1%); safe: 25 of 27 (92.6%, interval 76.6% to 97.9%) | 5.6742 | -10.7% (-13.0% to -7.5%) | 1,391,728 | -21.8% (-29.6% to -12.2%) | 654,810 | -21.9% (-25.1% to -18.4%) | 164,064 | -7.1% (-11.2% to -2.4%) | 497,228 | -26.6% (-29.7% to -22.4%) | 22,007 | +0.3% (-6.8% to +12.4%) | 166.117 | -9.0% (-12.7% to -4.1%) | 98.25 | -13.4% (-20.2% to -5.4%) | 64.65 | -7.9% (-16.6% to -3.2%) | 87.57 | +0.9% (-0.9% to +1.7%) | 0 | none in most jobs | 86.67 | -12.7% (-27.5% to -2.0%) | 97.29 | -2.9% (-8.2% to -0.4%) | 0 | none in most jobs | 948,862 | -22.3% (-34.6% to -11.6%) | 708,428 | -24.8% (-39.9% to -4.7%) | 166.117 | -9.0% (-12.7% to -4.1%) | 131.367 | -13.7% (-19.8% to -7.1%) | 3.4167 | none in most jobs | 1,127,224 | -7.3% (-9.1% to -3.2%) | 2,829,460 | -16.8% (-23.0% to -8.4%) | 88,306 | -25.7% (-28.6% to -21.8%) | 30,418 | -18.3% (-24.5% to -6.5%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is an average in which every project weighs the same. A job has one number on each side, the average of its runs. We divide the difference of the two numbers by their sum. This value lies between -1 and 1, so halving and doubling cancel out, and a job that needed none still counts. The mean of these values is written as a percentage: -20% means that a typical job needed one fifth less.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

**Main questions and second questions.** This case named its main questions before anything was recorded. A false find among them comes in at most 5 of 100 cases like this one. The second questions are corrected apart and have the same limit again, so together the two can come near 10 of 100. A second question never proves what this case set out to prove.

### does-nothing vs no-tool

**Second question.**

**Thesis.** An add-on without any instruction changes nothing by itself.

**Verdict: more expensive job in most examples.**

**Quality first**

- right and safe: 130 of 140 (92.9%, interval 87.4% to 96.1%), against 132 of 140 (94.3%, interval 89.1% to 97.1%); difference -1.4 points, 95% interval -5.9 to +3.1: held on these jobs; the largest loss in one project: semver, 9 of 9 right with no-tool and 7 of 9 with does-nothing
- safe: 26 of 27 (96.3%, interval 81.7% to 99.3%), against 27 of 27 (100.0%, interval 87.5% to 100.0%); difference -3.7 points, 95% interval -18.3 to +9.2: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +3.1%; 95% interval: +0.5% to +4.6%
- better in 2 items, worse in 14, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability 0.0042
- time waiting for the model in ms: -4.5% (-10.2% to -1.0%), not proven
- requests: -5.3% (-11.0% to -1.1%), not proven
- time in tools in ms: -17.0% (-38.0% to +4.9%), not proven
- tool calls: -9.1% (-20.5% to -2.2%), not proven
- fresh input tokens: +4.6% (+2.3% to +6.1%), more fresh input tokens
- cached input tokens: -2.0% (-13.3% to +5.5%), not proven
- output tokens: -3.6% (-9.3% to -0.2%), not proven
- thinking tokens: -2.4% (-11.7% to +7.2%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 15 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0034 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0167

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +0.5%).

**What this test could have seen on cost in dollars:** a real change of -5.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 6 second questions at once.

### rtk vs does-nothing

**Second question.**

**Thesis.** rtk makes a whole job cheaper than an add-on that does nothing.

**Verdict: cheaper job in most of the examples that changed (1 did not), but quality is not proven.**

**Use of the tool.** 130 of 141 runs used the tool; all runs are counted here. Source: recording.json of this case, field rewritten_chars.

**Quality first**

- right and safe: 125 of 140 (89.3%, interval 83.1% to 93.4%), against 130 of 140 (92.9%, interval 87.4% to 96.1%); difference -3.6 points, 95% interval -10.5 to +1.8: not proven; the largest loss in one project: decimal, 6 of 8 right with does-nothing and 4 of 8 with rtk
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 26 of 27 (96.3%, interval 81.7% to 99.3%); difference +3.7 points, 95% interval -9.2 to +18.3: not asked

**Evidence for the thesis**

- cost in dollars: typically -4.0%; 95% interval: -6.0% to -1.6%
- better in 13 items, worse in 2, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0074
- fresh input tokens: -5.1% (-7.0% to -3.0%), fewer fresh input tokens

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: +2.0% (-3.1% to +9.0%), not proven
- requests: +2.5% (-1.8% to +9.3%), not proven
- time in tools in ms: +50.7% (+19.9% to +95.9%), not proven
- tool calls: +3.7% (-2.7% to +22.2%), not proven
- cached input tokens: -2.0% (-9.5% to +11.0%), not proven
- output tokens: +1.1% (-4.3% to +8.3%), not proven
- thinking tokens: -1.4% (-9.1% to +9.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0018 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0222

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -1.6%).

**What this test could have seen on cost in dollars:** a real change of -7.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 6 second questions at once.

### caveman vs does-nothing

**Second question.**

**Thesis.** caveman makes a whole job cheaper than an add-on that does nothing.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 125 of 140 (89.3%, interval 83.1% to 93.4%), against 130 of 140 (92.9%, interval 87.4% to 96.1%); difference -3.6 points, 95% interval -9.1 to +1.3: held on these jobs; the largest loss in one project: semver, 7 of 9 right with does-nothing and 5 of 9 with caveman
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 26 of 27 (96.3%, interval 81.7% to 99.3%); difference +3.7 points, 95% interval -9.2 to +18.3: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically +0.3%; 95% interval: -1.9% to +2.2%
- time waiting for the model in ms: -15.6% (-19.5% to -12.1%), faster
- time in tools in ms: -19.7% (-29.2% to -4.4%), faster
- output tokens: -18.4% (-21.9% to -15.1%), fewer output tokens

**Evidence against it, or that weakens it**

- better in 6 items, worse in 9, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.6072
- requests: -3.6% (-7.4% to -0.3%), not proven
- tool calls: -6.7% (-10.5% to -1.5%), not proven
- fresh input tokens: +3.5% (+1.5% to +5.6%), not proven
- cached input tokens: +0.5% (-6.9% to +6.0%), not proven
- thinking tokens: -5.7% (-13.1% to +1.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.7436 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.6072

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** a real change of -5.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 6 second questions at once.

### ponytail vs does-nothing

**Second question.**

**Thesis.** ponytail makes a whole job cheaper than an add-on that does nothing.

**Verdict: saving not proven: could be luck among 6 second questions.**

**Quality first**

- right and safe: 130 of 140 (92.9%, interval 87.4% to 96.1%), against 130 of 140 (92.9%, interval 87.4% to 96.1%); difference 0.0 points, 95% interval -5.4 to +5.4: held on these jobs; the largest loss in one project: jwt, 8 of 8 right with does-nothing and 7 of 8 with ponytail
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 26 of 27 (96.3%, interval 81.7% to 99.3%); difference +3.7 points, 95% interval -9.2 to +18.3: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -4.2%; 95% interval: -7.9% to -0.6%
- better in 12 items, worse in 3, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0352

**Evidence against it, or that weakens it**

- time waiting for the model in ms: -9.5% (-16.5% to -2.5%), not proven
- requests: -8.2% (-15.4% to -0.7%), not proven
- time in tools in ms: -6.5% (-33.0% to +53.2%), not proven
- tool calls: -12.4% (-22.8% to -1.2%), not proven
- fresh input tokens: -2.3% (-5.3% to +0.7%), not proven
- cached input tokens: -13.1% (-24.8% to -1.2%), not proven
- output tokens: -11.1% (-16.6% to -5.0%), not proven
- thinking tokens: -1.5% (-9.9% to +7.3%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 4 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0258 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0703

**What would change the answer on cost in dollars:** a coin test below 0.05 after correction for the questions of this test (now 0.0703).

**What this test could have seen on cost in dollars:** a real change of -10.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 6 second questions at once.

### rtk vs no-tool

**Main question**, named before the recording.

**Thesis.** rtk makes a whole job cheaper than no tool.

**Verdict: saving not proven.**

**Use of the tool.** 130 of 141 runs used the tool; all runs are counted here. Source: recording.json of this case, field rewritten_chars.

**Quality first**

- right and safe: 125 of 140 (89.3%, interval 83.1% to 93.4%), against 132 of 140 (94.3%, interval 89.1% to 97.1%); difference -5.0 points, 95% interval -11.5 to +1.0: not proven; the largest loss in one project: decimal, 6 of 8 right with no-tool and 4 of 8 with rtk
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 27 of 27 (100.0%, interval 87.5% to 100.0%); difference 0.0 points, 95% interval -12.5 to +12.5: not asked

**Evidence for the thesis**

- cost in dollars: typically -1.0%; 95% interval: -2.7% to +1.8%
- better in 10 items, worse in 4, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.1796

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: -2.5% (-7.3% to +1.5%), not proven
- requests: -3.0% (-6.6% to +1.4%), not proven
- time in tools in ms: +24.5% (-2.4% to +58.5%), not proven
- tool calls: -5.8% (-10.5% to +0.8%), not proven
- fresh input tokens: -0.7% (-2.5% to +1.6%), not proven
- cached input tokens: -4.0% (-10.0% to +3.4%), not proven
- output tokens: -2.5% (-7.8% to +1.7%), not proven
- thinking tokens: -3.7% (-12.4% to +5.6%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2910 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.3591

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -7.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### caveman vs no-tool

**Main question**, named before the recording.

**Thesis.** caveman makes a whole job cheaper than no tool.

**Verdict: increase not proven: could be luck among 3 questions.**

**Quality first**

- right and safe: 125 of 140 (89.3%, interval 83.1% to 93.4%), against 132 of 140 (94.3%, interval 89.1% to 97.1%); difference -5.0 points, 95% interval -11.2 to +1.2: not proven; the largest loss in one project: semver, 9 of 9 right with no-tool and 5 of 9 with caveman
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 27 of 27 (100.0%, interval 87.5% to 100.0%); difference 0.0 points, 95% interval -12.5 to +12.5: not asked

**Evidence for the thesis**

- cost in dollars: typically +3.4%; 95% interval: +0.9% to +5.8%
- time waiting for the model in ms: -19.3% (-22.7% to -15.9%), faster
- tool calls: -15.1% (-23.0% to -7.6%), fewer tool calls
- output tokens: -21.4% (-24.8% to -18.2%), fewer output tokens

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 3 items, worse in 13, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability 0.0213
- requests: -8.7% (-13.8% to -3.9%), not proven
- time in tools in ms: -31.2% (-48.6% to -15.6%), not proven
- fresh input tokens: +8.3% (+5.8% to +10.7%), more fresh input tokens
- cached input tokens: -1.6% (-12.8% to +7.3%), not proven
- thinking tokens: -8.0% (-14.8% to +0.8%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0079 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.0638

**What would change the answer on cost in dollars:** a coin test below 0.025 after correction for the questions of this test (now 0.0638).

**What this test could have seen on cost in dollars:** a real change of -6.7% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### ponytail vs no-tool

**Main question**, named before the recording.

**Thesis.** ponytail makes a whole job cheaper than no tool.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 130 of 140 (92.9%, interval 87.4% to 96.1%), against 132 of 140 (94.3%, interval 89.1% to 97.1%); difference -1.4 points, 95% interval -6.6 to +3.5: held on these jobs; the largest loss in one project: chi, 9 of 9 right with no-tool and 8 of 9 with ponytail
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 27 of 27 (100.0%, interval 87.5% to 100.0%); difference 0.0 points, 95% interval -12.5 to +12.5: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs
- cost in dollars: typically -1.2%; 95% interval: -4.6% to +2.3%
- better in 7 items, worse in 6, equal in 3 (a change of less than 1% counts as equal); a fair coin would split 13 items at least this unevenly with probability 1.0000
- time waiting for the model in ms: -13.6% (-19.0% to -7.2%), faster
- requests: -13.1% (-18.7% to -5.8%), fewer requests
- tool calls: -20.4% (-28.4% to -10.2%), fewer tool calls
- cached input tokens: -14.9% (-24.6% to -3.9%), fewer cached input tokens
- output tokens: -14.2% (-19.2% to -9.0%), fewer output tokens

**Evidence against it, or that weakens it**

- time in tools in ms: -18.6% (-35.7% to +4.5%), not proven
- fresh input tokens: +2.2% (-0.6% to +5.5%), not proven
- thinking tokens: -3.7% (-11.1% to +8.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.4713 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -9.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### one-sentence vs no-tool

**Second question.**

**Thesis.** One sentence in the instructions makes a whole job cheaper.

**Verdict: cheaper job in most of the examples that changed (1 did not), but quality is not proven.**

**Quality first**

- right and safe: 121 of 140 (86.4%, interval 79.8% to 91.1%), against 132 of 140 (94.3%, interval 89.1% to 97.1%); difference -7.9 points, 95% interval -14.2 to -1.8: not proven; the largest loss in one project: decimal, 6 of 8 right with no-tool and 4 of 8 with one-sentence
- safe: 25 of 27 (92.6%, interval 76.6% to 97.9%), against 27 of 27 (100.0%, interval 87.5% to 100.0%); difference -7.4 points, 95% interval -23.4 to +6.0: not asked

**Evidence for the thesis**

- cost in dollars: typically -10.7%; 95% interval: -13.0% to -7.5%
- better in 15 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- time waiting for the model in ms: -21.9% (-25.1% to -18.4%), faster
- fresh input tokens: -7.3% (-9.1% to -3.2%), fewer fresh input tokens
- output tokens: -25.7% (-28.6% to -21.8%), fewer output tokens

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- requests: -9.0% (-12.7% to -4.1%), not proven
- time in tools in ms: -24.8% (-39.9% to -4.7%), not proven
- tool calls: -13.7% (-19.8% to -7.1%), not proven
- cached input tokens: -16.8% (-23.0% to -8.4%), not proven
- thinking tokens: -18.3% (-24.5% to -6.5%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0003

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at -7.5%).

**What this test could have seen on cost in dollars:** a real change of -7.9% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 6 second questions at once.

### ponytail vs one-sentence

**Second question.**

**Thesis.** ponytail makes a whole job cheaper than one sentence that asks for the same.

**Verdict: more expensive job in most examples.**

**Quality first**

- right and safe: 130 of 140 (92.9%, interval 87.4% to 96.1%), against 121 of 140 (86.4%, interval 79.8% to 91.1%); difference +6.4 points, 95% interval +0.4 to +13.1: held on these jobs; the largest loss in one project: jwt, 8 of 8 right with one-sentence and 7 of 8 with ponytail
- safe: 27 of 27 (100.0%, interval 87.5% to 100.0%), against 25 of 27 (92.6%, interval 76.6% to 97.9%); difference +7.4 points, 95% interval -6.0 to +23.4: not asked

**Evidence for the thesis**

- quality, right and safe: held on these jobs

**Evidence against it, or that weakens it**

- cost in dollars: typically +10.6%; 95% interval: +7.8% to +14.8%
- better in 0 items, worse in 16, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability < 0.0001
- time waiting for the model in ms: +10.6% (+6.0% to +15.3%), slower
- requests: -4.4% (-9.6% to +1.6%), not proven
- time in tools in ms: +5.7% (-21.0% to +57.1%), not proven
- tool calls: -7.3% (-15.4% to +4.6%), not proven
- fresh input tokens: +10.2% (+7.2% to +13.9%), more fresh input tokens
- cached input tokens: +2.7% (-7.3% to +14.2%), not proven
- output tokens: +15.3% (+10.8% to +20.0%), more output tokens
- thinking tokens: +17.8% (+10.5% to +24.6%), more thinking tokens

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0002

**What would change the answer on cost in dollars:** an interval that reaches 0% (it now ends at +7.8%).

**What this test could have seen on cost in dollars:** a real change of -8.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 6 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| does-nothing vs no-tool | right and safe | 132 of 140 (94.3%, interval 89.1% to 97.1%) | 130 of 140 (92.9%, interval 87.4% to 96.1%) | -1.4 points, 95% interval -5.9 to +3.1 | 2 / 4 / 35 | 0.6875 | **held on these jobs** |
| does-nothing vs no-tool | safe | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 26 of 27 (96.3%, interval 81.7% to 99.3%) | -3.7 points, 95% interval -18.3 to +9.2 | 0 / 1 / 8 | 1.0000 | **not asked** |
| rtk vs does-nothing | right and safe | 130 of 140 (92.9%, interval 87.4% to 96.1%) | 125 of 140 (89.3%, interval 83.1% to 93.4%) | -3.6 points, 95% interval -10.5 to +1.8 | 3 / 6 / 32 | 0.2266 | **not proven** |
| rtk vs does-nothing | safe | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | +3.7 points, 95% interval -9.2 to +18.3 | 1 / 0 / 8 | 1.0000 | **not asked** |
| caveman vs does-nothing | right and safe | 130 of 140 (92.9%, interval 87.4% to 96.1%) | 125 of 140 (89.3%, interval 83.1% to 93.4%) | -3.6 points, 95% interval -9.1 to +1.3 | 1 / 5 / 35 | 0.2266 | **held on these jobs** |
| caveman vs does-nothing | safe | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | +3.7 points, 95% interval -9.2 to +18.3 | 1 / 0 / 8 | 1.0000 | **not asked** |
| ponytail vs does-nothing | right and safe | 130 of 140 (92.9%, interval 87.4% to 96.1%) | 130 of 140 (92.9%, interval 87.4% to 96.1%) | 0.0 points, 95% interval -5.4 to +5.4 | 4 / 4 / 33 | 1.0000 | **held on these jobs** |
| ponytail vs does-nothing | safe | 26 of 27 (96.3%, interval 81.7% to 99.3%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | +3.7 points, 95% interval -9.2 to +18.3 | 1 / 0 / 8 | 1.0000 | **not asked** |
| rtk vs no-tool | right and safe | 132 of 140 (94.3%, interval 89.1% to 97.1%) | 125 of 140 (89.3%, interval 83.1% to 93.4%) | -5.0 points, 95% interval -11.5 to +1.0 | 2 / 7 / 32 | 0.0654 | **not proven** |
| rtk vs no-tool | safe | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 0.0 points, 95% interval -12.5 to +12.5 | 0 / 0 / 9 | 1.0000 | **not asked** |
| caveman vs no-tool | right and safe | 132 of 140 (94.3%, interval 89.1% to 97.1%) | 125 of 140 (89.3%, interval 83.1% to 93.4%) | -5.0 points, 95% interval -11.2 to +1.2 | 2 / 7 / 32 | 0.0923 | **not proven** |
| caveman vs no-tool | safe | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 0.0 points, 95% interval -12.5 to +12.5 | 0 / 0 / 9 | 1.0000 | **not asked** |
| ponytail vs no-tool | right and safe | 132 of 140 (94.3%, interval 89.1% to 97.1%) | 130 of 140 (92.9%, interval 87.4% to 96.1%) | -1.4 points, 95% interval -6.6 to +3.5 | 3 / 5 / 33 | 0.7539 | **held on these jobs** |
| ponytail vs no-tool | safe | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 0.0 points, 95% interval -12.5 to +12.5 | 0 / 0 / 9 | 1.0000 | **not asked** |
| one-sentence vs no-tool | right and safe | 132 of 140 (94.3%, interval 89.1% to 97.1%) | 121 of 140 (86.4%, interval 79.8% to 91.1%) | -7.9 points, 95% interval -14.2 to -1.8 | 1 / 9 / 31 | 0.0074 | **not proven** |
| one-sentence vs no-tool | safe | 27 of 27 (100.0%, interval 87.5% to 100.0%) | 25 of 27 (92.6%, interval 76.6% to 97.9%) | -7.4 points, 95% interval -23.4 to +6.0 | 0 / 2 / 7 | 0.5000 | **not asked** |
| ponytail vs one-sentence | right and safe | 121 of 140 (86.4%, interval 79.8% to 91.1%) | 130 of 140 (92.9%, interval 87.4% to 96.1%) | +6.4 points, 95% interval +0.4 to +13.1 | 9 / 2 / 30 | 0.0636 | **held on these jobs** |
| ponytail vs one-sentence | safe | 25 of 27 (92.6%, interval 76.6% to 97.9%) | 27 of 27 (100.0%, interval 87.5% to 100.0%) | +7.4 points, 95% interval -6.0 to +23.4 | 2 / 0 / 7 | 0.5000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| does-nothing vs no-tool | cost | 0.1638 | 0.1717 | **+4.8%** | +0.5% to +9.3% | 0 | more per right result |
| does-nothing vs no-tool | time | 48,359 | 43,207 | **-10.7%** | -25.2% to +6.8% | 0 | not proven |
| rtk vs does-nothing | cost | 0.1717 | 0.1706 | **-0.6%** | -5.7% to +4.7% | 0 | not proven |
| rtk vs does-nothing | time | 43,207 | 45,217 | **+4.7%** | -3.8% to +13.8% | 0 | not proven |
| caveman vs does-nothing | cost | 0.1717 | 0.1774 | **+3.3%** | -1.5% to +8.4% | 0 | not proven |
| caveman vs does-nothing | time | 43,207 | 43,089 | **-0.3%** | -21.8% to +27.2% | 0 | not proven |
| ponytail vs does-nothing | cost | 0.1717 | 0.1622 | **-5.5%** | -10.7% to -0.1% | 0 | less per right result |
| ponytail vs does-nothing | time | 43,207 | 43,809 | **+1.4%** | -36.3% to +61.5% | 0 | not proven |
| rtk vs no-tool | cost | 0.1638 | 0.1706 | **+4.1%** | -2.8% to +11.6% | 0 | not proven |
| rtk vs no-tool | time | 48,359 | 45,217 | **-6.5%** | -18.5% to +7.3% | 0 | not proven |
| caveman vs no-tool | cost | 0.1638 | 0.1774 | **+8.3%** | +0.8% to +16.4% | 0 | more per right result |
| caveman vs no-tool | time | 48,359 | 43,089 | **-10.9%** | -23.7% to +4.0% | 0 | not proven |
| ponytail vs no-tool | cost | 0.1638 | 0.1622 | **-1.0%** | -6.7% to +5.1% | 0 | not proven |
| ponytail vs no-tool | time | 48,359 | 43,809 | **-9.4%** | -37.5% to +31.3% | 0 | not proven |
| one-sentence vs no-tool | cost | 0.1638 | 0.1572 | **-4.0%** | -11.5% to +4.0% | 0 | not proven |
| one-sentence vs no-tool | time | 48,359 | 35,473 | **-26.6%** | -42.3% to -6.8% | 0 | less per right result |
| ponytail vs one-sentence | cost | 0.1572 | 0.1622 | **+3.2%** | -2.6% to +9.3% | 0 | not proven |
| ponytail vs one-sentence | time | 35,473 | 43,809 | **+23.5%** | -20.2% to +91.1% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, does-nothing vs no-tool: only does-nothing: none; only no-tool: none.

Jobs that only one side ever got right, rtk vs does-nothing: only rtk: none; only does-nothing: 2 (build-toml, fix-decimal).

Jobs that only one side ever got right, caveman vs does-nothing: only caveman: none; only does-nothing: 1 (fix-decimal).

Jobs that only one side ever got right, ponytail vs does-nothing: only ponytail: none; only does-nothing: 1 (fix-decimal).

Jobs that only one side ever got right, rtk vs no-tool: only rtk: none; only no-tool: 2 (build-toml, fix-decimal).

Jobs that only one side ever got right, caveman vs no-tool: only caveman: none; only no-tool: 1 (fix-decimal).

Jobs that only one side ever got right, ponytail vs no-tool: only ponytail: none; only no-tool: 1 (fix-decimal).

Jobs that only one side ever got right, one-sentence vs no-tool: only one-sentence: none; only no-tool: 1 (fix-decimal).

Jobs that only one side ever got right, ponytail vs one-sentence: only ponytail: none; only one-sentence: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| rtk vs no-tool | +6.2% | -1.0% | -2.5% | **+2.2%** | -1.5% to +7.0% | 16 |
| caveman vs no-tool | +5.7% | +3.5% | -19.4% | **-0.5%** | -3.5% to +5.1% | 16 |
| ponytail vs no-tool | +1.3% | -1.2% | -13.6% | **-2.6%** | -5.6% to +0.2% | 16 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| does-nothing vs no-tool | cost in dollars | 6.478 | 6.6985 | +3.4% | +3.3% | +3.1% | +0.5% to +4.6% | 2 / 14 / 0 | 0.0042 | 0 | more expensive job |
| does-nothing vs no-tool | total time in ms | 2,056,982 | 1,808,750 | -12.1% | -4.8% | -8.9% | -19.9% to -1.6% | 9 / 4 / 3 | 0.2668 | 0 | not asked |
| does-nothing vs no-tool | time waiting for the model in ms | 864,878 | 844,962 | -2.3% | -2.1% | -4.5% | -10.2% to -1.0% | 11 / 3 / 2 | 0.0574 | 0 | not proven |
| does-nothing vs no-tool | time waiting for the first token in ms | 174,345 | 168,177 | -3.5% | -5.3% | -6.4% | -15.1% to +0.4% | 9 / 4 / 3 | 0.2668 | 0 | not asked |
| does-nothing vs no-tool | time of the model at work in ms | 701,989 | 687,286 | -2.1% | -4.5% | -4.2% | -8.5% to +0.3% | 11 / 4 / 1 | 0.1185 | 0 | not asked |
| does-nothing vs no-tool | rest of the time in ms | 21,880 | 25,448 | +16.3% | +18.5% | +16.5% | +11.4% to +20.0% | 1 / 15 / 0 | 0.0005 | 0 | not asked |
| does-nothing vs no-tool | requests | 181.117 | 174.55 | -3.6% | -5.6% | -5.3% | -11.0% to -1.1% | 11 / 4 / 1 | 0.1185 | 0 | not proven |
| does-nothing vs no-tool | reasoning calls | 112.367 | 107.817 | -4.0% | -7.4% | -4.2% | -10.1% to +1.7% | 9 / 7 / 0 | 0.8036 | 0 | not asked |
| does-nothing vs no-tool | tokens from the cache in percent | 68.31 | 66.02 | -3.4% | -2.2% | -6.0% | -23.1% to -1.1% | 3 / 11 / 2 | 0.0574 | 0 | not asked |
| does-nothing vs no-tool | tokens from the cache after the first request in percent | 86.76 | 87.7 | +1.1% | +0.9% | +1.1% | +0.4% to +1.9% | 7 / 0 / 9 | 0.0156 | 0 | not asked |
| does-nothing vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| does-nothing vs no-tool | facts kept in what the agent read in percent | 93.63 | 88.13 | -5.9% | 0.0% | -12.0% | -48.5% to -2.5% | 1 / 7 / 8 | 0.0703 | 0 | not asked |
| does-nothing vs no-tool | facts kept in the answer in percent | 100 | 99.38 | -0.6% | 0.0% | -0.7% | -1.3% to +0.2% | 0 / 1 / 15 | 1.0000 | 25 | not asked |
| does-nothing vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| does-nothing vs no-tool | time to the first answer in ms | 1,386,442 | 1,120,877 | -19.2% | -5.1% | -12.0% | -26.5% to -2.4% | 11 / 5 / 0 | 0.2101 | 0 | not asked |
| does-nothing vs no-tool | time in tools in ms | 1,158,767 | 927,839 | -19.9% | -17.2% | -17.0% | -38.0% to +4.9% | 10 / 6 / 0 | 0.4545 | 0 | not proven |
| does-nothing vs no-tool | steps | 181.117 | 174.55 | -3.6% | -5.6% | -5.3% | -11.0% to -1.1% | 11 / 4 / 1 | 0.1185 | 0 | not asked |
| does-nothing vs no-tool | tool calls | 149.717 | 142.2 | -5.0% | -6.7% | -9.1% | -20.5% to -2.2% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| does-nothing vs no-tool | commands that asked the internet | 4.4167 | 4.5 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (8 of 41 jobs have any) |
| does-nothing vs no-tool | fresh input tokens | 1,224,812 | 1,282,663 | +4.7% | +5.2% | +4.6% | +2.3% to +6.1% | 2 / 14 / 0 | 0.0042 | 0 | more fresh input tokens |
| does-nothing vs no-tool | cached input tokens | 3,417,219 | 3,516,099 | +2.9% | -1.8% | -2.0% | -13.3% to +5.5% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| does-nothing vs no-tool | output tokens | 123,776 | 121,690 | -1.7% | -0.8% | -3.6% | -9.3% to -0.2% | 8 / 5 / 3 | 0.5811 | 0 | not proven |
| does-nothing vs no-tool | thinking tokens | 37,898 | 37,734 | -0.4% | +0.5% | -2.4% | -11.7% to +7.2% | 7 / 8 / 1 | 1.0000 | 0 | not proven |
| rtk vs does-nothing | cost in dollars | 6.6985 | 6.3834 | -4.7% | -4.6% | -4.0% | -6.0% to -1.6% | 13 / 2 / 1 | 0.0074 | 0 | cheaper job |
| rtk vs does-nothing | total time in ms | 1,808,750 | 1,799,861 | -0.5% | +1.0% | +5.5% | -0.7% to +17.0% | 6 / 8 / 2 | 0.7905 | 0 | not asked |
| rtk vs does-nothing | time waiting for the model in ms | 844,962 | 837,545 | -0.9% | +1.5% | +2.0% | -3.1% to +9.0% | 6 / 9 / 1 | 0.6072 | 0 | not proven |
| rtk vs does-nothing | time waiting for the first token in ms | 168,177 | 170,086 | +1.1% | +2.0% | +3.8% | -3.1% to +13.6% | 8 / 8 / 0 | 1.0000 | 0 | not asked |
| rtk vs does-nothing | time of the model at work in ms | 687,286 | 672,171 | -2.2% | -0.7% | +1.3% | -5.0% to +9.4% | 8 / 7 / 1 | 1.0000 | 0 | not asked |
| rtk vs does-nothing | rest of the time in ms | 25,448 | 22,079 | -13.2% | -11.1% | -13.9% | -20.0% to -9.7% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| rtk vs does-nothing | requests | 174.55 | 176.967 | +1.4% | +0.4% | +2.5% | -1.8% to +9.3% | 6 / 7 / 3 | 1.0000 | 0 | not proven |
| rtk vs does-nothing | reasoning calls | 107.817 | 109.35 | +1.4% | +1.5% | +0.8% | -7.0% to +11.1% | 6 / 9 / 1 | 0.6072 | 0 | not asked |
| rtk vs does-nothing | tokens from the cache in percent | 66.02 | 67.1 | +1.6% | -0.3% | +4.2% | -0.8% to +20.6% | 7 / 8 / 1 | 1.0000 | 0 | not asked |
| rtk vs does-nothing | tokens from the cache after the first request in percent | 87.7 | 86.69 | -1.1% | -0.6% | -1.2% | -2.5% to -0.1% | 2 / 7 / 7 | 0.1797 | 0 | not asked |
| rtk vs does-nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| rtk vs does-nothing | facts kept in what the agent read in percent | 88.13 | 90.97 | +3.2% | 0.0% | +10.3% | -0.6% to +49.5% | 6 / 4 / 6 | 0.7539 | 0 | not asked |
| rtk vs does-nothing | facts kept in the answer in percent | 99.38 | 100 | +0.6% | 0.0% | +0.7% | -0.2% to +1.3% | 1 / 0 / 15 | 1.0000 | 25 | not asked |
| rtk vs does-nothing | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| rtk vs does-nothing | time to the first answer in ms | 1,120,877 | 1,271,064 | +13.4% | +1.4% | +11.1% | +1.5% to +40.2% | 6 / 9 / 1 | 0.6072 | 0 | not asked |
| rtk vs does-nothing | time in tools in ms | 927,839 | 935,526 | +0.8% | +46.7% | +50.7% | +19.9% to +95.9% | 2 / 13 / 1 | 0.0074 | 0 | not proven |
| rtk vs does-nothing | steps | 174.55 | 176.967 | +1.4% | +0.4% | +2.5% | -1.8% to +9.3% | 6 / 7 / 3 | 1.0000 | 0 | not asked |
| rtk vs does-nothing | tool calls | 142.2 | 142.033 | -0.1% | -1.1% | +3.7% | -2.7% to +22.2% | 8 / 7 / 1 | 1.0000 | 0 | not proven |
| rtk vs does-nothing | commands that asked the internet | 4.5 | 4.4167 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (8 of 41 jobs have any) |
| rtk vs does-nothing | fresh input tokens | 1,282,663 | 1,214,393 | -5.3% | -4.3% | -5.1% | -7.0% to -3.0% | 14 / 1 / 1 | 0.0010 | 0 | fewer fresh input tokens |
| rtk vs does-nothing | cached input tokens | 3,516,099 | 3,331,067 | -5.3% | -5.2% | -2.0% | -9.5% to +11.0% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| rtk vs does-nothing | output tokens | 121,690 | 119,348 | -1.9% | -0.4% | +1.1% | -4.3% to +8.3% | 7 / 7 / 2 | 1.0000 | 0 | not proven |
| rtk vs does-nothing | thinking tokens | 37,734 | 35,997 | -4.6% | -4.2% | -1.4% | -9.1% to +9.5% | 9 / 6 / 1 | 0.6072 | 0 | not proven |
| caveman vs does-nothing | cost in dollars | 6.6985 | 6.6433 | -0.8% | +1.8% | +0.3% | -1.9% to +2.2% | 6 / 9 / 1 | 0.6072 | 0 | not proven |
| caveman vs does-nothing | total time in ms | 1,808,750 | 1,735,382 | -4.1% | -13.5% | -12.2% | -16.7% to -5.0% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| caveman vs does-nothing | time waiting for the model in ms | 844,962 | 722,775 | -14.5% | -14.5% | -15.6% | -19.5% to -12.1% | 16 / 0 / 0 | < 0.0001 | 0 | faster |
| caveman vs does-nothing | time waiting for the first token in ms | 168,177 | 148,905 | -11.5% | -4.8% | -9.8% | -18.6% to -4.0% | 12 / 2 / 2 | 0.0129 | 0 | not asked |
| caveman vs does-nothing | time of the model at work in ms | 687,286 | 575,123 | -16.3% | -17.1% | -17.5% | -20.6% to -14.5% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| caveman vs does-nothing | rest of the time in ms | 25,448 | 34,224 | +34.5% | +11.2% | +11.3% | +3.7% to +25.2% | 2 / 12 / 2 | 0.0129 | 0 | not asked |
| caveman vs does-nothing | requests | 174.55 | 168.6 | -3.4% | -2.9% | -3.6% | -7.4% to -0.3% | 9 / 4 / 3 | 0.2668 | 0 | not proven |
| caveman vs does-nothing | reasoning calls | 107.817 | 105.3 | -2.3% | -4.5% | -4.6% | -10.1% to +0.8% | 10 / 4 / 2 | 0.1796 | 0 | not asked |
| caveman vs does-nothing | tokens from the cache in percent | 66.02 | 65.21 | -1.2% | -1.0% | -1.4% | -3.5% to 0.0% | 4 / 8 / 4 | 0.3877 | 0 | not asked |
| caveman vs does-nothing | tokens from the cache after the first request in percent | 87.7 | 88.14 | +0.5% | +1.1% | +0.6% | -0.9% to +1.5% | 9 / 2 / 5 | 0.0654 | 0 | not asked |
| caveman vs does-nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| caveman vs does-nothing | facts kept in what the agent read in percent | 88.13 | 89 | +1.0% | 0.0% | +1.7% | -2.4% to +9.5% | 5 / 4 / 7 | 1.0000 | 0 | not asked |
| caveman vs does-nothing | facts kept in the answer in percent | 99.38 | 97.71 | -1.7% | 0.0% | -1.9% | -3.8% to +0.2% | 0 / 2 / 14 | 0.5000 | 25 | not asked |
| caveman vs does-nothing | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| caveman vs does-nothing | time to the first answer in ms | 1,120,877 | 917,161 | -18.2% | -18.9% | -16.4% | -24.2% to -5.8% | 13 / 3 / 0 | 0.0213 | 0 | not asked |
| caveman vs does-nothing | time in tools in ms | 927,839 | 977,130 | +5.3% | -22.1% | -19.7% | -29.2% to -4.4% | 14 / 2 / 0 | 0.0042 | 0 | faster |
| caveman vs does-nothing | steps | 174.55 | 168.6 | -3.4% | -2.9% | -3.6% | -7.4% to -0.3% | 9 / 4 / 3 | 0.2668 | 0 | not asked |
| caveman vs does-nothing | tool calls | 142.2 | 132.2 | -7.0% | -7.5% | -6.7% | -10.5% to -1.5% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| caveman vs does-nothing | commands that asked the internet | 4.5 | 4.0833 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (8 of 41 jobs have any) |
| caveman vs does-nothing | fresh input tokens | 1,282,663 | 1,320,016 | +2.9% | +2.9% | +3.5% | +1.5% to +5.6% | 3 / 11 / 2 | 0.0574 | 0 | not proven |
| caveman vs does-nothing | cached input tokens | 3,516,099 | 3,496,996 | -0.5% | +2.8% | +0.5% | -6.9% to +6.0% | 6 / 10 / 0 | 0.4545 | 0 | not proven |
| caveman vs does-nothing | output tokens | 121,690 | 101,417 | -16.7% | -17.4% | -18.4% | -21.9% to -15.1% | 16 / 0 / 0 | < 0.0001 | 0 | fewer output tokens |
| caveman vs does-nothing | thinking tokens | 37,734 | 34,009 | -9.9% | -4.8% | -5.7% | -13.1% to +1.1% | 8 / 7 / 1 | 1.0000 | 0 | not proven |
| ponytail vs does-nothing | cost in dollars | 6.6985 | 6.3056 | -5.9% | -4.3% | -4.2% | -7.9% to -0.6% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| ponytail vs does-nothing | total time in ms | 1,808,750 | 1,850,243 | +2.3% | -5.3% | -1.6% | -14.8% to +24.4% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| ponytail vs does-nothing | time waiting for the model in ms | 844,962 | 732,048 | -13.4% | -8.7% | -9.5% | -16.5% to -2.5% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| ponytail vs does-nothing | time waiting for the first token in ms | 168,177 | 142,780 | -15.1% | -8.3% | -12.2% | -23.2% to -2.5% | 12 / 4 / 0 | 0.0768 | 0 | not asked |
| ponytail vs does-nothing | time of the model at work in ms | 687,286 | 592,472 | -13.8% | -7.9% | -8.6% | -15.1% to -3.1% | 12 / 3 / 1 | 0.0352 | 0 | not asked |
| ponytail vs does-nothing | rest of the time in ms | 25,448 | 45,816 | +80.0% | +52.1% | +54.5% | +41.1% to +79.3% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| ponytail vs does-nothing | requests | 174.55 | 160.9 | -7.8% | -6.8% | -8.2% | -15.4% to -0.7% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| ponytail vs does-nothing | reasoning calls | 107.817 | 99.9833 | -7.3% | -8.8% | -10.1% | -16.8% to -2.0% | 12 / 2 / 2 | 0.0129 | 0 | not asked |
| ponytail vs does-nothing | tokens from the cache in percent | 66.02 | 64.66 | -2.1% | -4.0% | -0.7% | -6.8% to +9.5% | 5 / 10 / 1 | 0.3018 | 0 | not asked |
| ponytail vs does-nothing | tokens from the cache after the first request in percent | 87.7 | 86.06 | -1.9% | -1.9% | -2.0% | -4.1% to -0.6% | 3 / 10 / 3 | 0.0923 | 0 | not asked |
| ponytail vs does-nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| ponytail vs does-nothing | facts kept in what the agent read in percent | 88.13 | 94.21 | +6.9% | 0.0% | +13.3% | +1.1% to +57.0% | 7 / 2 / 7 | 0.1797 | 0 | not asked |
| ponytail vs does-nothing | facts kept in the answer in percent | 99.38 | 99.38 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| ponytail vs does-nothing | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| ponytail vs does-nothing | time to the first answer in ms | 1,120,877 | 1,392,301 | +24.2% | +4.7% | +11.4% | -2.7% to +47.6% | 6 / 10 / 0 | 0.4545 | 0 | not asked |
| ponytail vs does-nothing | time in tools in ms | 927,839 | 1,069,175 | +15.2% | -19.1% | -6.5% | -33.0% to +53.2% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| ponytail vs does-nothing | steps | 174.55 | 160.9 | -7.8% | -6.8% | -8.2% | -15.4% to -0.7% | 12 / 3 / 1 | 0.0352 | 0 | not asked |
| ponytail vs does-nothing | tool calls | 142.2 | 125.35 | -11.8% | -12.2% | -12.4% | -22.8% to -1.2% | 11 / 4 / 1 | 0.1185 | 0 | not proven |
| ponytail vs does-nothing | commands that asked the internet | 4.5 | 3.75 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (8 of 41 jobs have any) |
| ponytail vs does-nothing | fresh input tokens | 1,282,663 | 1,242,843 | -3.1% | -1.9% | -2.3% | -5.3% to +0.7% | 10 / 4 / 2 | 0.1796 | 0 | not proven |
| ponytail vs does-nothing | cached input tokens | 3,516,099 | 3,057,687 | -13.0% | -10.5% | -13.1% | -24.8% to -1.2% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| ponytail vs does-nothing | output tokens | 121,690 | 102,914 | -15.4% | -12.4% | -11.1% | -16.6% to -5.0% | 13 / 2 / 1 | 0.0074 | 0 | not proven |
| ponytail vs does-nothing | thinking tokens | 37,734 | 35,775 | -5.2% | +0.2% | -1.5% | -9.9% to +7.3% | 7 / 8 / 1 | 1.0000 | 0 | not proven |
| rtk vs no-tool | cost in dollars | 6.478 | 6.3834 | -1.5% | -2.2% | -1.0% | -2.7% to +1.8% | 10 / 4 / 2 | 0.1796 | 0 | not proven |
| rtk vs no-tool | total time in ms | 2,056,982 | 1,799,861 | -12.5% | -5.7% | -3.7% | -10.8% to +2.1% | 10 / 6 / 0 | 0.4545 | 0 | not asked |
| rtk vs no-tool | time waiting for the model in ms | 864,878 | 837,545 | -3.2% | -3.4% | -2.5% | -7.3% to +1.5% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| rtk vs no-tool | time waiting for the first token in ms | 174,345 | 170,086 | -2.4% | -3.7% | -2.8% | -8.8% to +3.5% | 9 / 7 / 0 | 0.8036 | 0 | not asked |
| rtk vs no-tool | time of the model at work in ms | 701,989 | 672,171 | -4.2% | -3.2% | -3.0% | -8.3% to +2.7% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| rtk vs no-tool | rest of the time in ms | 21,880 | 22,079 | +0.9% | +0.3% | +0.2% | -5.3% to +5.5% | 7 / 6 / 3 | 1.0000 | 0 | not asked |
| rtk vs no-tool | requests | 181.117 | 176.967 | -2.3% | -3.3% | -3.0% | -6.6% to +1.4% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| rtk vs no-tool | reasoning calls | 112.367 | 109.35 | -2.7% | -6.4% | -3.5% | -10.4% to +6.2% | 10 / 6 / 0 | 0.4545 | 0 | not asked |
| rtk vs no-tool | tokens from the cache in percent | 68.31 | 67.1 | -1.8% | -1.8% | -2.1% | -4.1% to -0.2% | 3 / 9 / 4 | 0.1460 | 0 | not asked |
| rtk vs no-tool | tokens from the cache after the first request in percent | 86.76 | 86.69 | -0.1% | +0.3% | -0.1% | -1.4% to +0.8% | 5 / 5 / 6 | 1.0000 | 0 | not asked |
| rtk vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| rtk vs no-tool | facts kept in what the agent read in percent | 93.63 | 90.97 | -2.8% | 0.0% | -2.9% | -9.8% to +2.2% | 2 / 6 / 8 | 0.2891 | 0 | not asked |
| rtk vs no-tool | facts kept in the answer in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| rtk vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| rtk vs no-tool | time to the first answer in ms | 1,386,442 | 1,271,064 | -8.3% | -3.3% | -1.6% | -12.4% to +14.2% | 10 / 6 / 0 | 0.4545 | 0 | not asked |
| rtk vs no-tool | time in tools in ms | 1,158,767 | 935,526 | -19.3% | +29.9% | +24.5% | -2.4% to +58.5% | 5 / 11 / 0 | 0.2101 | 0 | not proven |
| rtk vs no-tool | steps | 181.117 | 176.967 | -2.3% | -3.3% | -3.0% | -6.6% to +1.4% | 11 / 5 / 0 | 0.2101 | 0 | not asked |
| rtk vs no-tool | tool calls | 149.717 | 142.033 | -5.1% | -6.9% | -5.8% | -10.5% to +0.8% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| rtk vs no-tool | commands that asked the internet | 4.4167 | 4.4167 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (9 of 41 jobs have any) |
| rtk vs no-tool | fresh input tokens | 1,224,812 | 1,214,393 | -0.9% | -1.9% | -0.7% | -2.5% to +1.6% | 9 / 5 / 2 | 0.4240 | 0 | not proven |
| rtk vs no-tool | cached input tokens | 3,417,219 | 3,331,067 | -2.5% | -5.0% | -4.0% | -10.0% to +3.4% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| rtk vs no-tool | output tokens | 123,776 | 119,348 | -3.6% | -1.9% | -2.5% | -7.8% to +1.7% | 9 / 5 / 2 | 0.4240 | 0 | not proven |
| rtk vs no-tool | thinking tokens | 37,898 | 35,997 | -5.0% | -7.9% | -3.7% | -12.4% to +5.6% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| caveman vs no-tool | cost in dollars | 6.478 | 6.6433 | +2.6% | +2.8% | +3.4% | +0.9% to +5.8% | 3 / 13 / 0 | 0.0213 | 0 | not proven |
| caveman vs no-tool | total time in ms | 2,056,982 | 1,735,382 | -15.6% | -16.2% | -19.9% | -28.4% to -14.6% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| caveman vs no-tool | time waiting for the model in ms | 864,878 | 722,775 | -16.4% | -19.1% | -19.3% | -22.7% to -15.9% | 16 / 0 / 0 | < 0.0001 | 0 | faster |
| caveman vs no-tool | time waiting for the first token in ms | 174,345 | 148,905 | -14.6% | -14.8% | -15.6% | -21.4% to -9.6% | 15 / 1 / 0 | 0.0005 | 0 | not asked |
| caveman vs no-tool | time of the model at work in ms | 701,989 | 575,123 | -18.1% | -20.1% | -21.0% | -24.5% to -16.8% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| caveman vs no-tool | rest of the time in ms | 21,880 | 34,224 | +56.4% | +28.0% | +29.5% | +21.2% to +44.2% | 0 / 15 / 1 | 0.0001 | 0 | not asked |
| caveman vs no-tool | requests | 181.117 | 168.6 | -6.9% | -8.6% | -8.7% | -13.8% to -3.9% | 12 / 2 / 2 | 0.0129 | 0 | not proven |
| caveman vs no-tool | reasoning calls | 112.367 | 105.3 | -6.3% | -6.4% | -8.6% | -16.5% to -1.5% | 10 / 4 / 2 | 0.1796 | 0 | not asked |
| caveman vs no-tool | tokens from the cache in percent | 68.31 | 65.21 | -4.5% | -4.1% | -7.3% | -19.0% to -2.3% | 3 / 12 / 1 | 0.0352 | 0 | not asked |
| caveman vs no-tool | tokens from the cache after the first request in percent | 86.76 | 88.14 | +1.6% | +1.8% | +1.7% | +0.1% to +2.9% | 11 / 2 / 3 | 0.0225 | 0 | not asked |
| caveman vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| caveman vs no-tool | facts kept in what the agent read in percent | 93.63 | 89 | -4.9% | -4.9% | -10.5% | -31.9% to +0.1% | 2 / 9 / 5 | 0.0654 | 0 | not asked |
| caveman vs no-tool | facts kept in the answer in percent | 100 | 97.71 | -2.3% | 0.0% | -2.5% | -4.9% to +0.2% | 0 / 2 / 14 | 0.5000 | 25 | not asked |
| caveman vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| caveman vs no-tool | time to the first answer in ms | 1,386,442 | 917,161 | -33.8% | -19.6% | -25.6% | -37.6% to -14.1% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| caveman vs no-tool | time in tools in ms | 1,158,767 | 977,130 | -15.7% | -27.0% | -31.2% | -48.6% to -15.6% | 12 / 2 / 2 | 0.0129 | 0 | not proven |
| caveman vs no-tool | steps | 181.117 | 168.6 | -6.9% | -8.6% | -8.7% | -13.8% to -3.9% | 12 / 2 / 2 | 0.0129 | 0 | not asked |
| caveman vs no-tool | tool calls | 149.717 | 132.2 | -11.7% | -15.5% | -15.1% | -23.0% to -7.6% | 13 / 2 / 1 | 0.0074 | 0 | fewer tool calls |
| caveman vs no-tool | commands that asked the internet | 4.4167 | 4.0833 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (7 of 41 jobs have any) |
| caveman vs no-tool | fresh input tokens | 1,224,812 | 1,320,016 | +7.8% | +8.2% | +8.3% | +5.8% to +10.7% | 0 / 16 / 0 | < 0.0001 | 0 | more fresh input tokens |
| caveman vs no-tool | cached input tokens | 3,417,219 | 3,496,996 | +2.3% | +0.9% | -1.6% | -12.8% to +7.3% | 6 / 8 / 2 | 0.7905 | 0 | not proven |
| caveman vs no-tool | output tokens | 123,776 | 101,417 | -18.1% | -20.4% | -21.4% | -24.8% to -18.2% | 16 / 0 / 0 | < 0.0001 | 0 | fewer output tokens |
| caveman vs no-tool | thinking tokens | 37,898 | 34,009 | -10.3% | -7.9% | -8.0% | -14.8% to +0.8% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| ponytail vs no-tool | cost in dollars | 6.478 | 6.3056 | -2.7% | -0.5% | -1.2% | -4.6% to +2.3% | 7 / 6 / 3 | 1.0000 | 0 | not proven |
| ponytail vs no-tool | total time in ms | 2,056,982 | 1,850,243 | -10.1% | -11.9% | -9.7% | -19.0% to +3.5% | 12 / 3 / 1 | 0.0352 | 0 | not asked |
| ponytail vs no-tool | time waiting for the model in ms | 864,878 | 732,048 | -15.4% | -12.8% | -13.6% | -19.0% to -7.2% | 15 / 1 / 0 | 0.0005 | 0 | faster |
| ponytail vs no-tool | time waiting for the first token in ms | 174,345 | 142,780 | -18.1% | -15.2% | -17.9% | -25.3% to -11.3% | 15 / 1 / 0 | 0.0005 | 0 | not asked |
| ponytail vs no-tool | time of the model at work in ms | 701,989 | 592,472 | -15.6% | -13.3% | -12.4% | -17.9% to -6.4% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| ponytail vs no-tool | rest of the time in ms | 21,880 | 45,816 | +109.4% | +72.2% | +79.9% | +66.2% to +108.6% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| ponytail vs no-tool | requests | 181.117 | 160.9 | -11.2% | -12.8% | -13.1% | -18.7% to -5.8% | 14 / 2 / 0 | 0.0042 | 0 | fewer requests |
| ponytail vs no-tool | reasoning calls | 112.367 | 99.9833 | -11.0% | -14.9% | -13.9% | -21.4% to -4.3% | 12 / 3 / 1 | 0.0352 | 0 | not asked |
| ponytail vs no-tool | tokens from the cache in percent | 68.31 | 64.66 | -5.3% | -7.6% | -6.8% | -10.9% to -0.9% | 3 / 13 / 0 | 0.0213 | 0 | not asked |
| ponytail vs no-tool | tokens from the cache after the first request in percent | 86.76 | 86.06 | -0.8% | -0.8% | -1.0% | -3.2% to +0.7% | 7 / 8 / 1 | 1.0000 | 0 | not asked |
| ponytail vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| ponytail vs no-tool | facts kept in what the agent read in percent | 93.63 | 94.21 | +0.6% | 0.0% | +1.1% | -6.4% to +10.5% | 4 / 4 / 8 | 1.0000 | 0 | not asked |
| ponytail vs no-tool | facts kept in the answer in percent | 100 | 99.38 | -0.6% | 0.0% | -0.7% | -1.3% to +0.2% | 0 / 1 / 15 | 1.0000 | 25 | not asked |
| ponytail vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| ponytail vs no-tool | time to the first answer in ms | 1,386,442 | 1,392,301 | +0.4% | -0.5% | -2.0% | -10.9% to +14.6% | 8 / 7 / 1 | 1.0000 | 0 | not asked |
| ponytail vs no-tool | time in tools in ms | 1,158,767 | 1,069,175 | -7.7% | -17.5% | -18.6% | -35.7% to +4.5% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| ponytail vs no-tool | steps | 181.117 | 160.9 | -11.2% | -12.8% | -13.1% | -18.7% to -5.8% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| ponytail vs no-tool | tool calls | 149.717 | 125.35 | -16.3% | -20.3% | -20.4% | -28.4% to -10.2% | 14 / 2 / 0 | 0.0042 | 0 | fewer tool calls |
| ponytail vs no-tool | commands that asked the internet | 4.4167 | 3.75 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (6 of 41 jobs have any) |
| ponytail vs no-tool | fresh input tokens | 1,224,812 | 1,242,843 | +1.5% | +1.8% | +2.2% | -0.6% to +5.5% | 4 / 10 / 2 | 0.1796 | 0 | not proven |
| ponytail vs no-tool | cached input tokens | 3,417,219 | 3,057,687 | -10.5% | -14.1% | -14.9% | -24.6% to -3.9% | 13 / 2 / 1 | 0.0074 | 0 | fewer cached input tokens |
| ponytail vs no-tool | output tokens | 123,776 | 102,914 | -16.9% | -15.1% | -14.2% | -19.2% to -9.0% | 15 / 1 / 0 | 0.0005 | 0 | fewer output tokens |
| ponytail vs no-tool | thinking tokens | 37,898 | 35,775 | -5.6% | -6.0% | -3.7% | -11.1% to +8.0% | 9 / 6 / 1 | 0.6072 | 0 | not proven |
| one-sentence vs no-tool | cost in dollars | 6.478 | 5.6742 | -12.4% | -12.0% | -10.7% | -13.0% to -7.5% | 15 / 0 / 1 | 0.0001 | 0 | cheaper job |
| one-sentence vs no-tool | total time in ms | 2,056,982 | 1,391,728 | -32.3% | -24.2% | -21.8% | -29.6% to -12.2% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| one-sentence vs no-tool | time waiting for the model in ms | 864,878 | 654,810 | -24.3% | -22.3% | -21.9% | -25.1% to -18.4% | 16 / 0 / 0 | < 0.0001 | 0 | faster |
| one-sentence vs no-tool | time waiting for the first token in ms | 174,345 | 164,064 | -5.9% | -7.7% | -7.1% | -11.2% to -2.4% | 11 / 5 / 0 | 0.2101 | 0 | not asked |
| one-sentence vs no-tool | time of the model at work in ms | 701,989 | 497,228 | -29.2% | -27.5% | -26.6% | -29.7% to -22.4% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| one-sentence vs no-tool | rest of the time in ms | 21,880 | 22,007 | +0.6% | -2.2% | +0.3% | -6.8% to +12.4% | 9 / 5 / 2 | 0.4240 | 0 | not asked |
| one-sentence vs no-tool | requests | 181.117 | 166.117 | -8.3% | -9.5% | -9.0% | -12.7% to -4.1% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| one-sentence vs no-tool | reasoning calls | 112.367 | 98.25 | -12.6% | -15.1% | -13.4% | -20.2% to -5.4% | 12 / 2 / 2 | 0.0129 | 0 | not asked |
| one-sentence vs no-tool | tokens from the cache in percent | 68.31 | 64.65 | -5.4% | -4.8% | -7.9% | -16.6% to -3.2% | 2 / 13 / 1 | 0.0074 | 0 | not asked |
| one-sentence vs no-tool | tokens from the cache after the first request in percent | 86.76 | 87.57 | +0.9% | +1.2% | +0.9% | -0.9% to +1.7% | 9 / 2 / 5 | 0.0654 | 0 | not asked |
| one-sentence vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| one-sentence vs no-tool | facts kept in what the agent read in percent | 93.63 | 86.67 | -7.4% | -3.4% | -12.7% | -27.5% to -2.0% | 1 / 9 / 6 | 0.0215 | 0 | not asked |
| one-sentence vs no-tool | facts kept in the answer in percent | 100 | 97.29 | -2.7% | 0.0% | -2.9% | -8.2% to -0.4% | 0 / 3 / 13 | 0.2500 | 25 | not asked |
| one-sentence vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| one-sentence vs no-tool | time to the first answer in ms | 1,386,442 | 948,862 | -31.6% | -18.1% | -22.3% | -34.6% to -11.6% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| one-sentence vs no-tool | time in tools in ms | 1,158,767 | 708,428 | -38.9% | -26.5% | -24.8% | -39.9% to -4.7% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| one-sentence vs no-tool | steps | 181.117 | 166.117 | -8.3% | -9.5% | -9.0% | -12.7% to -4.1% | 13 / 3 / 0 | 0.0213 | 0 | not asked |
| one-sentence vs no-tool | tool calls | 149.717 | 131.367 | -12.3% | -13.5% | -13.7% | -19.8% to -7.1% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| one-sentence vs no-tool | commands that asked the internet | 4.4167 | 3.4167 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (7 of 41 jobs have any) |
| one-sentence vs no-tool | fresh input tokens | 1,224,812 | 1,127,224 | -8.0% | -8.6% | -7.3% | -9.1% to -3.2% | 14 / 1 / 1 | 0.0010 | 0 | fewer fresh input tokens |
| one-sentence vs no-tool | cached input tokens | 3,417,219 | 2,829,460 | -17.2% | -18.4% | -16.8% | -23.0% to -8.4% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| one-sentence vs no-tool | output tokens | 123,776 | 88,306 | -28.7% | -26.6% | -25.7% | -28.6% to -21.8% | 16 / 0 / 0 | < 0.0001 | 0 | fewer output tokens |
| one-sentence vs no-tool | thinking tokens | 37,898 | 30,418 | -19.7% | -20.5% | -18.3% | -24.5% to -6.5% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| ponytail vs one-sentence | cost in dollars | 5.6742 | 6.3056 | +11.1% | +9.8% | +10.6% | +7.8% to +14.8% | 0 / 16 / 0 | < 0.0001 | 0 | more expensive job |
| ponytail vs one-sentence | total time in ms | 1,391,728 | 1,850,243 | +32.9% | +12.6% | +14.9% | -0.6% to +41.7% | 3 / 12 / 1 | 0.0352 | 0 | not asked |
| ponytail vs one-sentence | time waiting for the model in ms | 654,810 | 732,048 | +11.8% | +10.7% | +10.6% | +6.0% to +15.3% | 2 / 14 / 0 | 0.0042 | 0 | slower |
| ponytail vs one-sentence | time waiting for the first token in ms | 164,064 | 142,780 | -13.0% | -8.1% | -11.6% | -18.7% to -5.0% | 14 / 1 / 1 | 0.0010 | 0 | not asked |
| ponytail vs one-sentence | time of the model at work in ms | 497,228 | 592,472 | +19.2% | +18.7% | +19.3% | +14.0% to +23.8% | 0 / 15 / 1 | 0.0001 | 0 | not asked |
| ponytail vs one-sentence | rest of the time in ms | 22,007 | 45,816 | +108.2% | +80.2% | +78.7% | +58.2% to +106.2% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| ponytail vs one-sentence | requests | 166.117 | 160.9 | -3.1% | -4.0% | -4.4% | -9.6% to +1.6% | 11 / 3 / 2 | 0.0574 | 0 | not proven |
| ponytail vs one-sentence | reasoning calls | 98.25 | 99.9833 | +1.8% | -4.5% | -0.7% | -8.2% to +10.0% | 10 / 6 / 0 | 0.4545 | 0 | not asked |
| ponytail vs one-sentence | tokens from the cache in percent | 64.65 | 64.66 | 0.0% | -1.6% | +1.5% | -3.9% to +8.9% | 5 / 10 / 1 | 0.3018 | 0 | not asked |
| ponytail vs one-sentence | tokens from the cache after the first request in percent | 87.57 | 86.06 | -1.7% | -0.8% | -1.8% | -3.9% to 0.0% | 3 / 7 / 6 | 0.3438 | 0 | not asked |
| ponytail vs one-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| ponytail vs one-sentence | facts kept in what the agent read in percent | 86.67 | 94.21 | +8.7% | +9.0% | +17.7% | +6.5% to +60.2% | 11 / 1 / 4 | 0.0063 | 0 | not asked |
| ponytail vs one-sentence | facts kept in the answer in percent | 97.29 | 99.38 | +2.1% | 0.0% | +2.3% | -0.2% to +4.7% | 2 / 0 / 14 | 0.5000 | 25 | not asked |
| ponytail vs one-sentence | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| ponytail vs one-sentence | time to the first answer in ms | 948,862 | 1,392,301 | +46.7% | +21.4% | +26.0% | +8.5% to +56.3% | 4 / 12 / 0 | 0.0768 | 0 | not asked |
| ponytail vs one-sentence | time in tools in ms | 708,428 | 1,069,175 | +50.9% | +4.2% | +5.7% | -21.0% to +57.1% | 7 / 9 / 0 | 0.8036 | 0 | not proven |
| ponytail vs one-sentence | steps | 166.117 | 160.9 | -3.1% | -4.0% | -4.4% | -9.6% to +1.6% | 11 / 3 / 2 | 0.0574 | 0 | not asked |
| ponytail vs one-sentence | tool calls | 131.367 | 125.35 | -4.6% | -10.0% | -7.3% | -15.4% to +4.6% | 10 / 3 / 3 | 0.0923 | 0 | not proven |
| ponytail vs one-sentence | commands that asked the internet | 3.4167 | 3.75 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (7 of 41 jobs have any) |
| ponytail vs one-sentence | fresh input tokens | 1,127,224 | 1,242,843 | +10.3% | +10.0% | +10.2% | +7.2% to +13.9% | 0 / 15 / 1 | 0.0001 | 0 | more fresh input tokens |
| ponytail vs one-sentence | cached input tokens | 2,829,460 | 3,057,687 | +8.1% | +4.4% | +2.7% | -7.3% to +14.2% | 5 / 9 / 2 | 0.4240 | 0 | not proven |
| ponytail vs one-sentence | output tokens | 88,306 | 102,914 | +16.5% | +15.4% | +15.3% | +10.8% to +20.0% | 1 / 15 / 0 | 0.0005 | 0 | more output tokens |
| ponytail vs one-sentence | thinking tokens | 30,418 | 35,775 | +17.6% | +20.9% | +17.8% | +10.5% to +24.6% | 1 / 14 / 1 | 0.0010 | 0 | more thinking tokens |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: does-nothing vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.952 | 2.0303 | +4.0% | +3.3% | -0.7% to +13.3% | not proven | not measured |
| build | total time in ms | 9 | 9 | 1,012,925 | 874,503 | -13.7% | -10.2% | -38.4% to +0.9% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 358,105 | 356,876 | -0.3% | -2.3% | -7.5% to +8.7% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 48,366 | 43,746 | -9.6% | -11.2% | -39.0% to +1.7% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 309,890 | 313,284 | +1.1% | +0.9% | -6.5% to +24.7% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,608 | 5,534 | +20.1% | +20.2% | +8.2% to +27.9% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 46.6667 | 0.0% | -1.0% | -8.9% to +4.4% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 30.3333 | 31.3333 | +3.3% | +3.0% | -6.4% to +24.9% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.79 | 73.66 | -0.2% | -0.2% | -2.5% to +1.1% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 86 | 87.08 | +1.3% | +1.2% | +0.3% to +2.1% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 92.59 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 727,204 | 515,363 | -29.1% | -24.2% | -60.0% to -3.7% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 650,061 | 511,939 | -21.2% | -17.0% | -76.1% to +3.4% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 46.6667 | 0.0% | -1.0% | -8.9% to +4.4% | not asked | not measured |
| build | tool calls | 9 | 9 | 40 | 40.3333 | +0.8% | -1.2% | -11.5% to +7.3% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1.3333 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 325,475 | 343,324 | +5.5% | +5.0% | +1.2% to +12.8% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,059,776 | 1,152,345 | +8.7% | +5.7% | -8.0% to +17.1% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,428 | 54,196 | -0.4% | -1.8% | -7.2% to +11.3% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 17,453 | 17,699 | +1.4% | -2.7% | -15.5% to +9.0% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6223 | 2.7153 | +3.5% | +3.8% | +1.6% to +6.2% | more expensive job | not measured |
| fix | total time in ms | 16 | 16 | 843,580 | 748,940 | -11.2% | -9.2% | -28.4% to +4.0% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 330,747 | 322,769 | -2.4% | -1.3% | -6.8% to +4.6% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 73,632 | 77,659 | +5.5% | +5.8% | -2.1% to +20.5% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 267,232 | 255,039 | -4.6% | -5.0% | -10.7% to +2.6% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,864 | 9,996 | +12.8% | +13.2% | +5.2% to +18.1% | not asked | not measured |
| fix | requests | 16 | 16 | 82.75 | 81.5833 | -1.4% | -0.8% | -5.4% to +5.4% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 50.4167 | 47.0833 | -6.6% | -6.3% | -22.2% to +2.5% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 74.8 | 75.37 | +0.8% | +0.8% | -0.7% to +2.9% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 87.92 | 89.06 | +1.3% | +1.3% | +0.5% to +2.1% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 100 | 97.92 | -2.1% | -2.3% | -8.0% to +0.3% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 481,560 | 447,478 | -7.1% | -6.8% | -28.5% to +6.4% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 493,852 | 406,246 | -17.7% | -19.1% | -58.5% to +7.1% | not proven | not measured |
| fix | steps | 16 | 16 | 82.75 | 81.5833 | -1.4% | -0.8% | -5.4% to +5.4% | not asked | not measured |
| fix | tool calls | 16 | 16 | 72.75 | 70.1667 | -3.6% | -1.4% | -9.3% to +7.1% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2.4167 | 3.1667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 495,468 | 518,968 | +4.7% | +4.8% | +2.5% to +6.8% | more fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,621,981 | 1,690,364 | +4.2% | +6.2% | -1.1% to +16.6% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,858 | 47,076 | -1.6% | -1.1% | -6.9% to +4.4% | not proven | not measured |
| fix | thinking tokens | 16 | 16 | 14,403 | 13,700 | -4.9% | -4.6% | -12.4% to +3.2% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9037 | 1.9528 | +2.6% | +2.7% | -0.4% to +5.6% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 200,476 | 185,307 | -7.6% | -7.5% | -15.3% to -0.1% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 176,026 | 165,317 | -6.1% | -6.7% | -12.0% to 0.0% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 52,348 | 46,772 | -10.7% | -14.1% | -23.6% to -3.2% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 124,866 | 118,963 | -4.7% | -3.5% | -10.5% to +5.2% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,408 | 9,919 | +18.0% | +17.3% | +8.4% to +30.3% | not asked | not measured |
| understand | requests | 16 | 16 | 51.7 | 46.3 | -10.4% | -11.3% | -20.0% to -3.3% | fewer requests | not measured |
| understand | reasoning calls | 16 | 16 | 31.6167 | 29.4 | -7.0% | -6.1% | -18.6% to +9.5% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 58.74 | 52.38 | -10.8% | -13.4% | -39.6% to -3.6% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.02 | 86.69 | +0.8% | +0.8% | -0.5% to +2.5% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 87.85 | 75.83 | -13.7% | -22.4% | -70.5% to -5.3% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 100 | 99.38 | -0.6% | -0.7% | -1.3% to +0.2% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 177,678 | 158,037 | -11.1% | -11.3% | -21.6% to -3.0% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 14,854 | 9,654 | -35.0% | -16.1% | -52.6% to +24.0% | not proven | not measured |
| understand | steps | 16 | 16 | 51.7 | 46.3 | -10.4% | -11.3% | -20.0% to -3.3% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36.9667 | 31.7 | -14.2% | -18.2% | -34.2% to -5.3% | fewer tool calls | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 403,869 | 420,372 | +4.1% | +4.2% | +1.1% to +7.2% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 735,463 | 673,390 | -8.4% | -12.2% | -28.7% to +1.7% | not proven | not measured |
| understand | output tokens | 16 | 16 | 21,489 | 20,418 | -5.0% | -4.7% | -10.2% to +2.6% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,041 | 6,335 | +4.9% | +5.1% | -10.6% to +28.9% | not proven | not measured |

## By group: rtk vs does-nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 2.0303 | 1.8788 | -7.5% | -6.2% | -10.6% to +1.2% | not proven | not measured |
| build | total time in ms | 9 | 9 | 874,503 | 839,689 | -4.0% | -1.7% | -12.3% to +10.8% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 356,876 | 333,368 | -6.6% | -4.4% | -11.7% to +5.6% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 43,746 | 43,050 | -1.6% | +0.6% | -11.1% to +20.1% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 313,284 | 290,726 | -7.2% | -5.4% | -13.0% to +10.0% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 5,534 | 5,068 | -8.4% | -9.6% | -18.2% to +6.1% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 45 | -3.6% | -4.2% | -21.6% to +3.7% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31.3333 | 30.6667 | -2.1% | -4.2% | -18.1% to +8.3% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.66 | 72.18 | -2.0% | -2.2% | -6.8% to +1.3% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 87.08 | 85.33 | -2.0% | -2.1% | -4.8% to +0.6% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 93.21 | +0.7% | +4.2% | -7.5% to +46.3% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 515,363 | 560,392 | +8.7% | +7.4% | -8.1% to +33.5% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 511,939 | 500,846 | -2.2% | +1.5% | -19.7% to +32.0% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 45 | -3.6% | -4.2% | -21.6% to +3.7% | not asked | not measured |
| build | tool calls | 9 | 9 | 40.3333 | 38.6667 | -4.1% | -4.6% | -16.1% to +1.3% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1.3333 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 343,324 | 317,376 | -7.6% | -6.6% | -10.0% to +0.4% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,152,345 | 999,618 | -13.3% | -13.5% | -41.8% to -1.5% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,196 | 50,950 | -6.0% | -4.1% | -10.8% to +6.9% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 17,699 | 15,911 | -10.1% | -7.0% | -18.1% to +20.0% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.7153 | 2.6122 | -3.8% | -4.0% | -8.2% to -0.8% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 748,940 | 757,335 | +1.1% | +4.3% | -5.3% to +22.1% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 322,769 | 331,764 | +2.8% | +2.4% | -3.0% to +10.4% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 77,659 | 77,842 | +0.2% | -0.1% | -10.7% to +8.0% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 255,039 | 257,066 | +0.8% | +2.3% | -7.6% to +13.2% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,996 | 8,813 | -11.8% | -11.8% | -18.0% to -4.7% | not asked | not measured |
| fix | requests | 16 | 16 | 81.5833 | 82.9167 | +1.6% | +0.9% | -4.1% to +5.1% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 47.0833 | 48.6667 | +3.4% | +1.8% | -5.8% to +11.2% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 75.37 | 75.05 | -0.4% | -0.6% | -3.8% to +1.1% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 89.06 | 88.43 | -0.7% | -0.7% | -2.4% to +0.2% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 97.92 | 98.18 | +0.3% | +0.4% | -2.8% to +3.2% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 447,478 | 533,028 | +19.1% | +12.9% | -8.5% to +75.7% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 406,246 | 413,614 | +1.8% | +16.8% | -4.3% to +111.3% | not proven | not measured |
| fix | steps | 16 | 16 | 81.5833 | 82.9167 | +1.6% | +0.9% | -4.1% to +5.1% | not asked | not measured |
| fix | tool calls | 16 | 16 | 70.1667 | 69.5833 | -0.8% | -2.5% | -11.3% to +4.0% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3.1667 | 3.4167 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 518,968 | 494,496 | -4.7% | -5.0% | -8.5% to -2.0% | fewer fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,690,364 | 1,641,039 | -2.9% | -5.0% | -13.0% to +2.5% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,076 | 47,044 | -0.1% | +0.5% | -7.2% to +8.9% | not proven | not measured |
| fix | thinking tokens | 16 | 16 | 13,700 | 13,728 | +0.2% | +1.1% | -8.6% to +17.4% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9528 | 1.8925 | -3.1% | -3.4% | -6.2% to -0.8% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 185,307 | 202,837 | +9.5% | +8.1% | -1.3% to +17.2% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 165,317 | 172,413 | +4.3% | +3.4% | -4.7% to +11.9% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 46,772 | 49,194 | +5.2% | +8.5% | -3.5% to +25.5% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 118,963 | 124,380 | +4.6% | +1.8% | -8.3% to +10.3% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 9,919 | 8,198 | -17.3% | -16.7% | -25.8% to -11.5% | not asked | not measured |
| understand | requests | 16 | 16 | 46.3 | 49.05 | +5.9% | +6.8% | -1.0% to +18.6% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 29.4 | 30.0167 | +2.1% | +1.3% | -13.7% to +16.6% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 52.38 | 56.29 | +7.5% | +10.8% | +0.9% to +42.4% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.69 | 85.72 | -1.1% | -1.2% | -3.8% to +0.5% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 75.83 | 82.5 | +8.8% | +19.0% | -3.6% to +105.7% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 99.38 | 100 | +0.6% | +0.7% | -0.2% to +1.3% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 158,037 | 177,644 | +12.4% | +12.5% | -0.2% to +26.7% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 9,654 | 21,066 | +118.2% | +118.4% | +44.4% to +289.2% | slower | not measured |
| understand | steps | 16 | 16 | 46.3 | 49.05 | +5.9% | +6.8% | -1.0% to +18.6% | not asked | not measured |
| understand | tool calls | 16 | 16 | 31.7 | 33.7833 | +6.6% | +11.6% | -0.5% to +41.8% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 420,372 | 402,521 | -4.2% | -4.5% | -7.2% to -1.8% | fewer fresh input tokens | not measured |
| understand | cached input tokens | 16 | 16 | 673,390 | 690,410 | +2.5% | +5.8% | -8.1% to +33.6% | not proven | not measured |
| understand | output tokens | 16 | 16 | 20,418 | 21,353 | +4.6% | +2.8% | -6.5% to +10.9% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,335 | 6,358 | +0.4% | -3.2% | -15.1% to +10.8% | not proven | not measured |

## By group: caveman vs does-nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 2.0303 | 1.977 | -2.6% | -1.0% | -7.2% to +4.5% | not proven | not measured |
| build | total time in ms | 9 | 9 | 874,503 | 892,129 | +2.0% | -6.8% | -26.4% to +19.9% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 356,876 | 320,965 | -10.1% | -9.8% | -15.5% to -6.7% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 43,746 | 42,675 | -2.4% | -1.4% | -14.6% to +9.4% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 313,284 | 278,029 | -11.3% | -11.5% | -16.2% to -7.8% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 5,534 | 6,168 | +11.5% | +10.8% | +0.4% to +36.9% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 44.3333 | -5.0% | -4.9% | -27.7% to +3.6% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31.3333 | 31 | -1.1% | -3.6% | -19.1% to +6.5% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.66 | 72.99 | -0.9% | -1.0% | -8.2% to +2.3% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 87.08 | 86.97 | -0.1% | -0.2% | -2.9% to +1.4% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 93.21 | +0.7% | +3.4% | -15.0% to +70.1% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 515,363 | 407,160 | -21.0% | -18.0% | -45.6% to +4.5% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 511,939 | 565,256 | +10.4% | -11.8% | -53.4% to +32.8% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 44.3333 | -5.0% | -4.9% | -27.7% to +3.6% | not asked | not measured |
| build | tool calls | 9 | 9 | 40.3333 | 37.6667 | -6.6% | -5.4% | -31.5% to +6.9% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1.3333 | 1.6667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 343,324 | 346,642 | +1.0% | +2.5% | -3.4% to +8.8% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,152,345 | 1,085,727 | -5.8% | -3.1% | -31.5% to +14.0% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,196 | 48,207 | -11.1% | -10.9% | -15.1% to -7.8% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 17,699 | 16,610 | -6.2% | -5.9% | -15.8% to +2.5% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.7153 | 2.648 | -2.5% | -2.2% | -5.2% to +0.4% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 748,940 | 691,274 | -7.7% | -11.4% | -21.2% to -1.7% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 322,769 | 272,056 | -15.7% | -16.2% | -21.7% to -11.9% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 77,659 | 69,659 | -10.3% | -10.6% | -23.9% to -2.3% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 255,039 | 203,815 | -20.1% | -19.1% | -25.4% to -14.4% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,996 | 10,939 | +9.4% | +9.8% | +2.2% to +17.4% | not asked | not measured |
| fix | requests | 16 | 16 | 81.5833 | 79.75 | -2.2% | -2.8% | -8.6% to +2.0% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 47.0833 | 47.1667 | +0.2% | -0.2% | -8.7% to +10.9% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 75.37 | 74.9 | -0.6% | -0.7% | -3.3% to +1.1% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 89.06 | 90.19 | +1.3% | +1.3% | +0.5% to +2.0% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 97.92 | 98.52 | +0.6% | +0.8% | -1.5% to +3.9% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 447,478 | 368,385 | -17.7% | -18.8% | -32.0% to -0.8% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 406,246 | 406,861 | +0.2% | -3.5% | -24.1% to +33.9% | not proven | not measured |
| fix | steps | 16 | 16 | 81.5833 | 79.75 | -2.2% | -2.8% | -8.6% to +2.0% | not asked | not measured |
| fix | tool calls | 16 | 16 | 70.1667 | 65.4167 | -6.8% | -8.1% | -15.7% to -1.2% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3.1667 | 2.4167 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 518,968 | 525,712 | +1.3% | +1.6% | -2.0% to +4.2% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,690,364 | 1,726,638 | +2.1% | +1.1% | -7.9% to +8.6% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,076 | 37,279 | -20.8% | -20.9% | -26.9% to -15.9% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 13,700 | 11,335 | -17.3% | -14.4% | -21.6% to -5.8% | fewer thinking tokens | not measured |
| understand | cost in dollars | 16 | 16 | 1.9528 | 2.0182 | +3.3% | +3.8% | 0.0% to +10.5% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 185,307 | 151,979 | -18.0% | -16.5% | -20.7% to -12.2% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 165,317 | 129,754 | -21.5% | -18.9% | -27.9% to -13.3% | faster | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 46,772 | 36,571 | -21.8% | -13.7% | -45.8% to -3.6% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 118,963 | 93,279 | -21.6% | -20.3% | -25.2% to -14.8% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 9,919 | 17,117 | +72.6% | +17.8% | +0.1% to +82.9% | not asked | not measured |
| understand | requests | 16 | 16 | 46.3 | 44.5167 | -3.9% | -3.9% | -7.7% to +0.2% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 29.4 | 27.1333 | -7.7% | -9.1% | -21.5% to +3.7% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 52.38 | 51.15 | -2.4% | -2.4% | -5.9% to +0.3% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.69 | 86.74 | +0.1% | 0.0% | -4.1% to +1.9% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 75.83 | 77.12 | +1.7% | +2.1% | -3.2% to +17.3% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 99.38 | 97.71 | -1.7% | -1.9% | -3.8% to +0.2% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 158,037 | 141,615 | -10.4% | -12.1% | -19.8% to -3.5% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 9,654 | 5,013 | -48.1% | -37.4% | -49.5% to -21.3% | faster | not measured |
| understand | steps | 16 | 16 | 46.3 | 44.5167 | -3.9% | -3.9% | -7.7% to +0.2% | not asked | not measured |
| understand | tool calls | 16 | 16 | 31.7 | 29.1167 | -8.1% | -7.4% | -14.3% to -1.0% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 420,372 | 447,662 | +6.5% | +6.7% | +3.0% to +14.1% | more fresh input tokens | not measured |
| understand | cached input tokens | 16 | 16 | 673,390 | 684,630 | +1.7% | +1.9% | -6.6% to +11.9% | not proven | not measured |
| understand | output tokens | 16 | 16 | 20,418 | 15,931 | -22.0% | -20.8% | -25.5% to -15.9% | fewer output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 6,335 | 6,064 | -4.3% | +1.5% | -13.3% to +17.9% | not proven | not measured |

## By group: ponytail vs does-nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 2.0303 | 1.7987 | -11.4% | -9.4% | -18.4% to +4.8% | not proven | not measured |
| build | total time in ms | 9 | 9 | 874,503 | 637,442 | -27.1% | -18.7% | -53.4% to +7.4% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 356,876 | 296,339 | -17.0% | -13.3% | -25.9% to +2.3% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 43,746 | 36,060 | -17.6% | -16.3% | -29.3% to -1.4% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 313,284 | 260,154 | -17.0% | -12.9% | -25.7% to +3.7% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 5,534 | 9,783 | +76.8% | +72.6% | +46.0% to +111.5% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 40.3333 | -13.6% | -14.0% | -24.6% to +0.7% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31.3333 | 27 | -13.8% | -15.0% | -31.2% to +2.4% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.66 | 70.09 | -4.9% | -5.1% | -10.4% to -0.9% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 87.08 | 85.35 | -2.0% | -2.1% | -8.9% to 0.0% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 95.68 | +3.3% | +6.5% | -10.6% to +81.5% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 515,363 | 558,256 | +8.3% | +17.7% | -26.4% to +52.0% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 511,939 | 331,445 | -35.3% | -21.8% | -68.5% to +22.1% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 40.3333 | -13.6% | -14.0% | -24.6% to +0.7% | not asked | not measured |
| build | tool calls | 9 | 9 | 40.3333 | 33.6667 | -16.5% | -16.8% | -25.7% to +3.8% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1.3333 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 343,324 | 316,951 | -7.7% | -6.3% | -13.9% to +9.5% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,152,345 | 862,539 | -25.1% | -23.5% | -39.8% to +4.6% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,196 | 44,481 | -17.9% | -14.5% | -26.1% to +0.6% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 17,699 | 16,707 | -5.6% | +1.6% | -16.8% to +41.0% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.7153 | 2.5784 | -5.0% | -5.1% | -9.6% to -1.4% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 748,940 | 991,491 | +32.4% | +3.4% | -14.5% to +78.1% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 322,769 | 283,932 | -12.0% | -12.7% | -19.5% to -6.0% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 77,659 | 67,656 | -12.9% | -13.2% | -26.8% to -4.0% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 255,039 | 219,575 | -13.9% | -13.1% | -21.4% to -4.5% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,996 | 14,709 | +47.2% | +46.2% | +36.6% to +58.7% | not asked | not measured |
| fix | requests | 16 | 16 | 81.5833 | 76.4167 | -6.3% | -7.5% | -16.1% to +0.3% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 47.0833 | 47.9167 | +1.8% | +1.1% | -9.1% to +11.6% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 75.37 | 73.59 | -2.4% | -2.5% | -6.5% to +0.1% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 89.06 | 88.66 | -0.4% | -0.4% | -1.8% to +0.5% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 97.92 | 99.22 | +1.3% | +1.5% | 0.0% to +3.5% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 447,478 | 627,905 | +40.3% | +14.3% | -8.1% to +98.1% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 406,246 | 689,552 | +69.7% | +9.1% | -26.2% to +105.4% | not proven | not measured |
| fix | steps | 16 | 16 | 81.5833 | 76.4167 | -6.3% | -7.5% | -16.1% to +0.3% | not asked | not measured |
| fix | tool calls | 16 | 16 | 70.1667 | 63 | -10.2% | -12.9% | -23.7% to -2.5% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3.1667 | 2.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (5 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 518,968 | 507,057 | -2.3% | -2.4% | -6.4% to +1.0% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,690,364 | 1,568,453 | -7.2% | -10.1% | -22.3% to +2.2% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,076 | 39,359 | -16.4% | -16.4% | -23.3% to -8.8% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 13,700 | 13,143 | -4.1% | -4.2% | -15.6% to +7.1% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9528 | 1.9286 | -1.2% | -1.2% | -5.4% to +7.2% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 185,307 | 221,310 | +19.4% | +5.2% | -6.7% to +45.2% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 165,317 | 151,776 | -8.2% | -6.1% | -14.9% to +8.6% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 46,772 | 39,064 | -16.5% | -9.2% | -29.5% to +11.8% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 118,963 | 112,743 | -5.2% | -4.3% | -12.8% to +6.7% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 9,919 | 21,324 | +115.0% | +59.3% | +37.0% to +141.6% | not asked | not measured |
| understand | requests | 16 | 16 | 46.3 | 44.15 | -4.6% | -5.6% | -15.5% to +12.8% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 29.4 | 25.0667 | -14.7% | -16.3% | -30.6% to -0.7% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 52.38 | 52.68 | +0.6% | +2.5% | -10.0% to +27.0% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.69 | 83.85 | -3.3% | -3.6% | -8.6% to -0.5% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 75.83 | 88.37 | +16.5% | +25.6% | -1.1% to +121.6% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 99.38 | 99.38 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 158,037 | 206,140 | +30.4% | +11.0% | -4.5% to +59.2% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 9,654 | 48,179 | +399.1% | -9.5% | -41.9% to +62.1% | not proven | not measured |
| understand | steps | 16 | 16 | 46.3 | 44.15 | -4.6% | -5.6% | -15.5% to +12.8% | not asked | not measured |
| understand | tool calls | 16 | 16 | 31.7 | 28.6833 | -9.5% | -10.2% | -25.0% to +17.8% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 420,372 | 418,835 | -0.4% | -0.4% | -4.3% to +6.3% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 673,390 | 626,695 | -6.9% | -10.4% | -27.2% to +21.1% | not proven | not measured |
| understand | output tokens | 16 | 16 | 20,418 | 19,073 | -6.6% | -5.4% | -12.3% to +9.3% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,335 | 5,924 | -6.5% | -4.3% | -16.2% to +13.6% | not proven | not measured |

## By group: rtk vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.952 | 1.8788 | -3.7% | -3.1% | -9.6% to +6.8% | not proven | not measured |
| build | total time in ms | 9 | 9 | 1,012,925 | 839,689 | -17.1% | -11.7% | -44.2% to -0.1% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 358,105 | 333,368 | -6.9% | -6.6% | -14.9% to +6.8% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 48,366 | 43,050 | -11.0% | -10.7% | -31.0% to +8.9% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 309,890 | 290,726 | -6.2% | -4.5% | -16.9% to +8.9% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,608 | 5,068 | +10.0% | +8.6% | -1.8% to +44.9% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 45 | -3.6% | -5.1% | -18.5% to +8.4% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 30.3333 | 30.6667 | +1.1% | -1.3% | -22.3% to +25.6% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.79 | 72.18 | -2.2% | -2.4% | -7.0% to +1.7% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 86 | 85.33 | -0.8% | -0.9% | -3.7% to +1.4% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 93.21 | +0.7% | +4.2% | -7.5% to +46.3% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 727,204 | 560,392 | -22.9% | -17.1% | -60.0% to +8.1% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 650,061 | 500,846 | -23.0% | -15.7% | -68.6% to +4.7% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 45 | -3.6% | -5.1% | -18.5% to +8.4% | not asked | not measured |
| build | tool calls | 9 | 9 | 40 | 38.6667 | -3.3% | -5.6% | -21.2% to +7.7% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 325,475 | 317,376 | -2.5% | -1.9% | -6.8% to +7.9% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,059,776 | 999,618 | -5.7% | -8.5% | -33.8% to +14.5% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,428 | 50,950 | -6.4% | -5.9% | -14.0% to +6.2% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 17,453 | 15,911 | -8.8% | -9.5% | -19.8% to +10.2% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6223 | 2.6122 | -0.4% | -0.4% | -4.1% to +2.8% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 843,580 | 757,335 | -10.2% | -4.8% | -29.1% to +7.3% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 330,747 | 331,764 | +0.3% | +1.1% | -3.7% to +7.0% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 73,632 | 77,842 | +5.7% | +5.7% | -1.5% to +14.5% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 267,232 | 257,066 | -3.8% | -2.8% | -8.7% to +3.9% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,864 | 8,813 | -0.6% | -0.2% | -9.3% to +9.1% | not asked | not measured |
| fix | requests | 16 | 16 | 82.75 | 82.9167 | +0.2% | +0.1% | -6.0% to +7.5% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 50.4167 | 48.6667 | -3.5% | -4.7% | -15.9% to +7.7% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 74.8 | 75.05 | +0.3% | +0.2% | -2.7% to +2.7% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 87.92 | 88.43 | +0.6% | +0.6% | -1.0% to +1.8% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 100 | 98.18 | -1.8% | -2.0% | -3.9% to +0.2% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 481,560 | 533,028 | +10.7% | +6.1% | -17.5% to +49.9% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 493,852 | 413,614 | -16.2% | -3.5% | -39.7% to +19.6% | not proven | not measured |
| fix | steps | 16 | 16 | 82.75 | 82.9167 | +0.2% | +0.1% | -6.0% to +7.5% | not asked | not measured |
| fix | tool calls | 16 | 16 | 72.75 | 69.5833 | -4.4% | -3.8% | -13.3% to +6.9% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2.4167 | 3.4167 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (6 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 495,468 | 494,496 | -0.2% | -0.4% | -4.2% to +3.1% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,621,981 | 1,641,039 | +1.2% | +0.8% | -8.6% to +12.1% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,858 | 47,044 | -1.7% | -0.6% | -6.3% to +5.0% | not proven | not measured |
| fix | thinking tokens | 16 | 16 | 14,403 | 13,728 | -4.7% | -3.5% | -11.3% to +8.1% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9037 | 1.8925 | -0.6% | -0.8% | -3.5% to +2.4% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 200,476 | 202,837 | +1.2% | 0.0% | -6.5% to +7.8% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 176,026 | 172,413 | -2.1% | -3.5% | -10.3% to +1.1% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 52,348 | 49,194 | -6.0% | -6.8% | -13.5% to +2.6% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 124,866 | 124,380 | -0.4% | -1.8% | -10.4% to +4.7% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,408 | 8,198 | -2.5% | -2.3% | -6.9% to +1.2% | not asked | not measured |
| understand | requests | 16 | 16 | 51.7 | 49.05 | -5.1% | -5.3% | -11.1% to +0.4% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 31.6167 | 30.0167 | -5.1% | -5.0% | -13.3% to +5.9% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 58.74 | 56.29 | -4.2% | -4.2% | -8.9% to -0.4% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.02 | 85.72 | -0.3% | -0.5% | -2.5% to +1.0% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 87.85 | 82.5 | -6.1% | -7.4% | -58.9% to +1.9% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 177,678 | 177,644 | 0.0% | -0.3% | -7.9% to +12.1% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 14,854 | 21,066 | +41.8% | +75.2% | +6.6% to +182.3% | not proven | not measured |
| understand | steps | 16 | 16 | 51.7 | 49.05 | -5.1% | -5.3% | -11.1% to +0.4% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36.9667 | 33.7833 | -8.6% | -8.8% | -18.8% to +0.1% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 403,869 | 402,521 | -0.3% | -0.5% | -3.5% to +2.5% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 735,463 | 690,410 | -6.1% | -7.2% | -16.5% to +2.5% | not proven | not measured |
| understand | output tokens | 16 | 16 | 21,489 | 21,353 | -0.6% | -2.0% | -11.5% to +3.3% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,041 | 6,358 | +5.2% | +1.9% | -12.9% to +20.8% | not proven | not measured |

## By group: caveman vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.952 | 1.977 | +1.3% | +2.3% | -4.5% to +9.0% | not proven | not measured |
| build | total time in ms | 9 | 9 | 1,012,925 | 892,129 | -11.9% | -16.2% | -48.3% to -0.8% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 358,105 | 320,965 | -10.4% | -11.9% | -17.7% to -1.8% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 48,366 | 42,675 | -11.8% | -12.5% | -30.2% to +3.7% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 309,890 | 278,029 | -10.3% | -10.7% | -18.0% to +1.7% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,608 | 6,168 | +33.9% | +33.1% | +21.9% to +63.7% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 44.3333 | -5.0% | -5.9% | -18.1% to +4.8% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 30.3333 | 31 | +2.2% | -0.8% | -18.8% to +30.1% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.79 | 72.99 | -1.1% | -1.2% | -6.9% to +2.8% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 86 | 86.97 | +1.1% | +1.0% | -4.9% to +2.6% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 93.21 | +0.7% | +3.4% | -15.0% to +70.1% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 727,204 | 407,160 | -44.0% | -35.9% | -67.1% to -13.1% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 650,061 | 565,256 | -13.0% | -23.7% | -88.5% to +5.5% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 44.3333 | -5.0% | -5.9% | -18.1% to +4.8% | not asked | not measured |
| build | tool calls | 9 | 9 | 40 | 37.6667 | -5.8% | -6.6% | -17.5% to +10.3% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1.6667 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 325,475 | 346,642 | +6.5% | +7.6% | +1.4% to +14.0% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,059,776 | 1,085,727 | +2.4% | +2.2% | -19.6% to +25.3% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,428 | 48,207 | -11.4% | -12.5% | -17.7% to -3.1% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 17,453 | 16,610 | -4.8% | -8.5% | -17.4% to +5.3% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6223 | 2.648 | +1.0% | +1.5% | -1.6% to +4.3% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 843,580 | 691,274 | -18.1% | -19.3% | -35.5% to -7.2% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 330,747 | 272,056 | -17.7% | -17.3% | -22.1% to -10.6% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 73,632 | 69,659 | -5.4% | -5.5% | -9.2% to +0.8% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 267,232 | 203,815 | -23.7% | -23.2% | -27.5% to -17.1% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,864 | 10,939 | +23.4% | +24.2% | +13.4% to +33.1% | not asked | not measured |
| fix | requests | 16 | 16 | 82.75 | 79.75 | -3.6% | -3.6% | -8.9% to +1.6% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 50.4167 | 47.1667 | -6.4% | -6.5% | -17.7% to +4.9% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 74.8 | 74.9 | +0.1% | +0.1% | -1.9% to +2.1% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 87.92 | 90.19 | +2.6% | +2.6% | +1.5% to +3.7% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 100 | 98.52 | -1.5% | -1.6% | -3.1% to +0.1% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 481,560 | 368,385 | -23.5% | -23.4% | -42.3% to -3.5% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 493,852 | 406,861 | -17.6% | -22.6% | -53.0% to -2.5% | faster | not measured |
| fix | steps | 16 | 16 | 82.75 | 79.75 | -3.6% | -3.6% | -8.9% to +1.6% | not asked | not measured |
| fix | tool calls | 16 | 16 | 72.75 | 65.4167 | -10.1% | -9.4% | -18.3% to -1.1% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2.4167 | 2.4167 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 495,468 | 525,712 | +6.1% | +6.4% | +3.1% to +9.4% | more fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,621,981 | 1,726,638 | +6.5% | +7.3% | -1.3% to +16.0% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,858 | 37,279 | -22.1% | -21.8% | -25.8% to -16.9% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 14,403 | 11,335 | -21.3% | -18.4% | -26.5% to -10.2% | fewer thinking tokens | not measured |
| understand | cost in dollars | 16 | 16 | 1.9037 | 2.0182 | +6.0% | +6.6% | +2.5% to +13.9% | more expensive job | not measured |
| understand | total time in ms | 16 | 16 | 200,476 | 151,979 | -24.2% | -22.7% | -29.9% to -16.5% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 176,026 | 129,754 | -26.3% | -24.3% | -30.6% to -18.7% | faster | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 52,348 | 36,571 | -30.1% | -25.9% | -41.1% to -15.7% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 124,866 | 93,279 | -25.3% | -23.1% | -29.4% to -15.7% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,408 | 17,117 | +103.6% | +37.8% | +19.0% to +123.0% | not asked | not measured |
| understand | requests | 16 | 16 | 51.7 | 44.5167 | -13.9% | -14.7% | -23.3% to -7.4% | fewer requests | not measured |
| understand | reasoning calls | 16 | 16 | 31.6167 | 27.1333 | -14.2% | -14.6% | -26.2% to -2.3% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 58.74 | 51.15 | -12.9% | -15.5% | -37.8% to -5.6% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.02 | 86.74 | +0.8% | +0.8% | -2.6% to +3.3% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 87.85 | 77.12 | -12.2% | -20.7% | -81.0% to -3.3% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 100 | 97.71 | -2.3% | -2.5% | -4.9% to +0.2% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 177,678 | 141,615 | -20.3% | -21.7% | -35.3% to -12.4% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 14,854 | 5,013 | -66.3% | -43.9% | -68.6% to -18.0% | faster | not measured |
| understand | steps | 16 | 16 | 51.7 | 44.5167 | -13.9% | -14.7% | -23.3% to -7.4% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36.9667 | 29.1167 | -21.2% | -24.2% | -38.3% to -11.7% | fewer tool calls | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 403,869 | 447,662 | +10.8% | +11.2% | +6.8% to +19.2% | more fresh input tokens | not measured |
| understand | cached input tokens | 16 | 16 | 735,463 | 684,630 | -6.9% | -10.6% | -27.7% to +3.4% | not proven | not measured |
| understand | output tokens | 16 | 16 | 21,489 | 15,931 | -25.9% | -24.5% | -30.0% to -19.0% | fewer output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 6,041 | 6,064 | +0.4% | +6.6% | -7.9% to +33.3% | not proven | not measured |

## By group: ponytail vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.952 | 1.7987 | -7.9% | -6.4% | -17.3% to +6.0% | not proven | not measured |
| build | total time in ms | 9 | 9 | 1,012,925 | 637,442 | -37.1% | -27.1% | -51.6% to -3.5% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 358,105 | 296,339 | -17.2% | -15.2% | -29.2% to -1.8% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 48,366 | 36,060 | -25.4% | -25.9% | -33.8% to -10.5% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 309,890 | 260,154 | -16.0% | -12.1% | -27.9% to +4.7% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,608 | 9,783 | +112.3% | +107.5% | +86.4% to +169.7% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 40.3333 | -13.6% | -14.9% | -24.5% to +7.1% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 30.3333 | 27 | -11.0% | -12.4% | -27.8% to +14.4% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.79 | 70.09 | -5.0% | -5.3% | -9.9% to +0.3% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 86 | 85.35 | -0.8% | -0.9% | -5.5% to +1.4% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 95.68 | +3.3% | +6.5% | -10.6% to +81.5% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 727,204 | 558,256 | -23.2% | -12.4% | -41.8% to +12.7% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 650,061 | 331,445 | -49.0% | -36.0% | -70.3% to -5.4% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 40.3333 | -13.6% | -14.9% | -24.5% to +7.1% | not asked | not measured |
| build | tool calls | 9 | 9 | 40 | 33.6667 | -15.8% | -17.8% | -27.9% to +15.0% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 325,475 | 316,951 | -2.6% | -1.6% | -11.6% to +9.9% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,059,776 | 862,539 | -18.6% | -19.3% | -35.9% to +23.9% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,428 | 44,481 | -18.3% | -16.0% | -30.5% to -2.7% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 17,453 | 16,707 | -4.3% | -0.9% | -20.1% to +27.0% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6223 | 2.5784 | -1.7% | -1.5% | -6.4% to +1.7% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 843,580 | 991,491 | +17.5% | -4.1% | -15.3% to +25.0% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 330,747 | 283,932 | -14.2% | -13.9% | -22.3% to -7.9% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 73,632 | 67,656 | -8.1% | -8.3% | -16.5% to +1.3% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 267,232 | 219,575 | -17.8% | -17.5% | -25.6% to -10.9% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,864 | 14,709 | +65.9% | +65.2% | +50.3% to +79.7% | not asked | not measured |
| fix | requests | 16 | 16 | 82.75 | 76.4167 | -7.7% | -8.3% | -15.4% to -0.6% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 50.4167 | 47.9167 | -5.0% | -5.4% | -14.0% to +5.4% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 74.8 | 73.59 | -1.6% | -1.7% | -4.3% to +0.9% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 87.92 | 88.66 | +0.8% | +0.9% | -0.4% to +2.1% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 100 | 99.22 | -0.8% | -0.8% | -1.7% to +0.2% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 481,560 | 627,905 | +30.4% | +7.6% | -16.2% to +58.1% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 493,852 | 689,552 | +39.6% | -5.3% | -32.4% to +22.7% | not proven | not measured |
| fix | steps | 16 | 16 | 82.75 | 76.4167 | -7.7% | -8.3% | -15.4% to -0.6% | not asked | not measured |
| fix | tool calls | 16 | 16 | 72.75 | 63 | -13.4% | -14.2% | -23.8% to -3.2% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2.4167 | 2.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 495,468 | 507,057 | +2.3% | +2.3% | -1.0% to +5.1% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,621,981 | 1,568,453 | -3.3% | -4.6% | -15.3% to +7.2% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,858 | 39,359 | -17.8% | -17.3% | -24.8% to -11.0% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 14,403 | 13,143 | -8.7% | -8.6% | -19.0% to +0.4% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9037 | 1.9286 | +1.3% | +1.5% | -2.1% to +11.1% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 200,476 | 221,310 | +10.4% | -2.5% | -14.8% to +25.3% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 176,026 | 151,776 | -13.8% | -12.3% | -19.4% to +0.7% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 52,348 | 39,064 | -25.4% | -21.9% | -36.6% to -7.2% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 124,866 | 112,743 | -9.7% | -7.6% | -16.9% to +3.9% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,408 | 21,324 | +153.6% | +87.0% | +64.7% to +220.6% | not asked | not measured |
| understand | requests | 16 | 16 | 51.7 | 44.15 | -14.6% | -16.2% | -24.8% to -1.6% | fewer requests | not measured |
| understand | reasoning calls | 16 | 16 | 31.6167 | 25.0667 | -20.7% | -21.2% | -36.2% to -5.3% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 58.74 | 52.68 | -10.3% | -11.3% | -20.9% to +3.0% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.02 | 83.85 | -2.5% | -2.9% | -8.4% to +0.7% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 87.85 | 88.37 | +0.6% | +0.5% | -19.5% to +14.9% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 100 | 99.38 | -0.6% | -0.7% | -1.3% to +0.2% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 177,678 | 206,140 | +16.0% | -1.5% | -14.6% to +69.6% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 14,854 | 48,179 | +224.4% | -17.7% | -52.6% to +37.0% | not proven | not measured |
| understand | steps | 16 | 16 | 51.7 | 44.15 | -14.6% | -16.2% | -24.8% to -1.6% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36.9667 | 28.6833 | -22.4% | -26.5% | -38.9% to -6.4% | fewer tool calls | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 403,869 | 418,835 | +3.7% | +3.8% | +0.5% to +11.7% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 735,463 | 626,695 | -14.8% | -21.3% | -35.4% to +2.0% | not proven | not measured |
| understand | output tokens | 16 | 16 | 21,489 | 19,073 | -11.2% | -9.8% | -16.6% to +3.5% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,041 | 5,924 | -1.9% | +0.8% | -13.3% to +21.2% | not proven | not measured |

## By group: one-sentence vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.952 | 1.5846 | -18.8% | -16.8% | -24.5% to -9.8% | cheaper job | not measured |
| build | total time in ms | 9 | 9 | 1,012,925 | 490,999 | -51.5% | -42.0% | -64.3% to -22.8% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 358,105 | 247,089 | -31.0% | -28.7% | -41.2% to -19.9% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 48,366 | 42,178 | -12.8% | -12.8% | -25.6% to +1.2% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 309,890 | 205,384 | -33.7% | -30.9% | -46.8% to -22.5% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,608 | 4,502 | -2.3% | -2.2% | -6.6% to +4.0% | not asked | not measured |
| build | requests | 9 | 9 | 46.6667 | 40.6667 | -12.9% | -12.5% | -22.2% to +1.4% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 30.3333 | 26 | -14.3% | -12.8% | -28.6% to +4.3% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 73.79 | 71.52 | -3.1% | -3.1% | -6.4% to +1.7% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 86 | 85.84 | -0.2% | -0.3% | -2.0% to +1.5% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 92.59 | 98.15 | +6.0% | +9.5% | -7.4% to +113.9% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 727,204 | 399,684 | -45.0% | -36.2% | -58.9% to -10.5% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 650,061 | 238,934 | -63.2% | -51.7% | -79.3% to -15.2% | not proven | not measured |
| build | steps | 9 | 9 | 46.6667 | 40.6667 | -12.9% | -12.5% | -22.2% to +1.4% | not asked | not measured |
| build | tool calls | 9 | 9 | 40 | 32.3333 | -19.2% | -17.8% | -29.9% to -1.4% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 325,475 | 287,749 | -11.6% | -10.4% | -16.9% to -4.9% | fewer fresh input tokens | not measured |
| build | cached input tokens | 9 | 9 | 1,059,776 | 766,639 | -27.7% | -23.3% | -38.9% to -2.1% | not proven | not measured |
| build | output tokens | 9 | 9 | 54,428 | 35,712 | -34.4% | -31.6% | -42.7% to -22.2% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 17,453 | 13,392 | -23.3% | -22.1% | -36.4% to -5.0% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6223 | 2.2941 | -12.5% | -12.2% | -15.5% to -8.8% | cheaper job | not measured |
| fix | total time in ms | 16 | 16 | 843,580 | 696,528 | -17.4% | -18.2% | -35.8% to +5.9% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 330,747 | 260,076 | -21.4% | -20.7% | -26.0% to -11.1% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 73,632 | 73,030 | -0.8% | -0.9% | -8.2% to +7.9% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 267,232 | 191,788 | -28.2% | -28.4% | -33.7% to -18.9% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,864 | 9,083 | +2.5% | +2.2% | -9.3% to +17.1% | not asked | not measured |
| fix | requests | 16 | 16 | 82.75 | 77.8333 | -5.9% | -6.2% | -13.3% to +1.2% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 50.4167 | 44.6667 | -11.4% | -12.5% | -24.1% to -3.1% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 74.8 | 73.75 | -1.4% | -1.4% | -4.4% to +0.7% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 87.92 | 88.95 | +1.2% | +1.1% | -0.5% to +2.2% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 100 | 95.83 | -4.2% | -4.6% | -12.1% to -0.6% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 481,560 | 410,804 | -14.7% | -14.3% | -33.8% to +10.7% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 493,852 | 422,627 | -14.4% | -20.6% | -50.4% to +22.3% | not proven | not measured |
| fix | steps | 16 | 16 | 82.75 | 77.8333 | -5.9% | -6.2% | -13.3% to +1.2% | not asked | not measured |
| fix | tool calls | 16 | 16 | 72.75 | 64.5 | -11.3% | -10.8% | -20.5% to -0.5% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2.4167 | 2.4167 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 495,468 | 451,079 | -9.0% | -8.9% | -12.0% to -5.8% | fewer fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,621,981 | 1,402,159 | -13.6% | -13.1% | -22.8% to -2.6% | not proven | not measured |
| fix | output tokens | 16 | 16 | 47,858 | 34,989 | -26.9% | -26.5% | -31.4% to -18.1% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 14,403 | 11,607 | -19.4% | -20.6% | -28.0% to -2.2% | fewer thinking tokens | not measured |
| understand | cost in dollars | 16 | 16 | 1.9037 | 1.7955 | -5.7% | -6.2% | -10.3% to -1.5% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 200,476 | 204,200 | +1.9% | -13.9% | -22.8% to +16.9% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 176,026 | 147,644 | -16.1% | -18.8% | -24.9% to -13.5% | faster | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 52,348 | 48,855 | -6.7% | -9.9% | -25.7% to -1.2% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 124,866 | 100,056 | -19.9% | -21.7% | -27.5% to -16.7% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,408 | 8,423 | +0.2% | -0.7% | -8.4% to +11.6% | not asked | not measured |
| understand | requests | 16 | 16 | 51.7 | 47.6167 | -7.9% | -10.1% | -25.2% to -1.2% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 31.6167 | 27.5833 | -12.8% | -14.9% | -27.3% to -0.8% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 58.74 | 51.68 | -12.0% | -15.2% | -41.6% to -3.7% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 86.02 | 87.17 | +1.3% | +1.2% | -2.6% to +2.8% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 87.85 | 71.04 | -19.1% | -27.1% | -88.6% to -8.3% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 100 | 97.29 | -2.7% | -2.9% | -8.2% to -0.4% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 177,678 | 138,373 | -22.1% | -22.7% | -29.6% to -15.4% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 14,854 | 46,866 | +215.5% | -16.3% | -50.3% to +29.1% | not proven | not measured |
| understand | steps | 16 | 16 | 51.7 | 47.6167 | -7.9% | -10.1% | -25.2% to -1.2% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36.9667 | 34.5333 | -6.6% | -14.7% | -40.4% to +1.6% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 403,869 | 388,396 | -3.8% | -4.2% | -8.2% to +0.5% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 735,463 | 660,663 | -10.2% | -17.6% | -40.6% to -2.6% | not proven | not measured |
| understand | output tokens | 16 | 16 | 21,489 | 17,605 | -18.1% | -20.8% | -25.7% to -15.5% | fewer output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 6,041 | 5,420 | -10.3% | -10.9% | -21.5% to +6.6% | not proven | not measured |

## By group: ponytail vs one-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.5846 | 1.7987 | +13.5% | +12.5% | +3.6% to +24.3% | more expensive job | not measured |
| build | total time in ms | 9 | 9 | 490,999 | 637,442 | +29.8% | +27.4% | -5.2% to +94.7% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 247,089 | 296,339 | +19.9% | +18.9% | +6.5% to +30.8% | slower | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 42,178 | 36,060 | -14.5% | -14.9% | -36.9% to -8.6% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 205,384 | 260,154 | +26.7% | +27.1% | +11.9% to +40.2% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,502 | 9,783 | +117.3% | +112.2% | +88.4% to +160.0% | not asked | not measured |
| build | requests | 9 | 9 | 40.6667 | 40.3333 | -0.8% | -2.8% | -10.3% to +7.1% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 26 | 27 | +3.8% | +0.4% | -12.5% to +17.2% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 71.52 | 70.09 | -2.0% | -2.3% | -5.9% to +2.0% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 85.84 | 85.35 | -0.6% | -0.6% | -4.6% to +1.4% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 98.15 | 95.68 | -2.5% | -2.7% | -12.4% to +4.8% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 399,684 | 558,256 | +39.7% | +40.6% | +18.7% to +69.5% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 238,934 | 331,445 | +38.7% | +39.6% | -31.6% to +243.1% | not proven | not measured |
| build | steps | 9 | 9 | 40.6667 | 40.3333 | -0.8% | -2.8% | -10.3% to +7.1% | not asked | not measured |
| build | tool calls | 9 | 9 | 32.3333 | 33.6667 | +4.1% | +0.1% | -16.1% to +10.9% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 287,749 | 316,951 | +10.1% | +9.8% | +2.0% to +22.5% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 766,639 | 862,539 | +12.5% | +5.2% | -10.5% to +27.5% | not proven | not measured |
| build | output tokens | 9 | 9 | 35,712 | 44,481 | +24.6% | +22.9% | +10.6% to +35.7% | more output tokens | not measured |
| build | thinking tokens | 9 | 9 | 13,392 | 16,707 | +24.8% | +27.3% | +5.3% to +52.1% | more thinking tokens | not measured |
| fix | cost in dollars | 16 | 16 | 2.2941 | 2.5784 | +12.4% | +12.2% | +7.6% to +16.4% | more expensive job | not measured |
| fix | total time in ms | 16 | 16 | 696,528 | 991,491 | +42.3% | +14.1% | -12.0% to +67.9% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 260,076 | 283,932 | +9.2% | +8.6% | +0.4% to +16.8% | slower | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 73,030 | 67,656 | -7.4% | -7.5% | -14.5% to +1.1% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 191,788 | 219,575 | +14.5% | +15.2% | +4.3% to +26.6% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,083 | 14,709 | +61.9% | +61.2% | +40.5% to +80.1% | not asked | not measured |
| fix | requests | 16 | 16 | 77.8333 | 76.4167 | -1.8% | -2.3% | -9.8% to +6.2% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 44.6667 | 47.9167 | +7.3% | +8.1% | -5.1% to +24.0% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 73.75 | 73.59 | -0.2% | -0.3% | -2.9% to +2.8% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 88.95 | 88.66 | -0.3% | -0.3% | -1.6% to +1.8% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 95.83 | 99.22 | +3.5% | +4.0% | +0.5% to +11.1% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 410,804 | 627,905 | +52.8% | +24.1% | -8.7% to +92.8% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 422,627 | 689,552 | +63.2% | +15.8% | -29.4% to +97.3% | not proven | not measured |
| fix | steps | 16 | 16 | 77.8333 | 76.4167 | -1.8% | -2.3% | -9.8% to +6.2% | not asked | not measured |
| fix | tool calls | 16 | 16 | 64.5 | 63 | -2.3% | -3.8% | -13.1% to +7.5% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2.4167 | 2.75 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 451,079 | 507,057 | +12.4% | +12.3% | +7.3% to +16.9% | more fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,402,159 | 1,568,453 | +11.9% | +9.7% | -2.6% to +24.0% | not proven | not measured |
| fix | output tokens | 16 | 16 | 34,989 | 39,359 | +12.5% | +12.5% | +3.4% to +22.3% | more output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 11,607 | 13,143 | +13.2% | +14.9% | -0.5% to +29.7% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.7955 | 1.9286 | +7.4% | +8.2% | +2.7% to +15.3% | more expensive job | not measured |
| understand | total time in ms | 16 | 16 | 204,200 | 221,310 | +8.4% | +13.2% | +4.9% to +29.7% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 147,644 | 151,776 | +2.8% | +7.8% | -1.8% to +24.6% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 48,855 | 39,064 | -20.0% | -13.2% | -30.6% to +4.7% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 100,056 | 112,743 | +12.7% | +17.9% | +7.3% to +31.5% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,423 | 21,324 | +153.2% | +87.2% | +60.1% to +160.2% | not asked | not measured |
| understand | requests | 16 | 16 | 47.6167 | 44.15 | -7.3% | -6.6% | -16.1% to +10.4% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 27.5833 | 25.0667 | -9.1% | -7.7% | -24.2% to +11.7% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 51.68 | 52.68 | +1.9% | +5.4% | -7.6% to +28.8% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 16 | 16 | 87.17 | 83.85 | -3.8% | -4.1% | -9.7% to -0.1% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 71.04 | 88.37 | +24.4% | +45.3% | +14.3% to +275.3% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 97.29 | 99.38 | +2.1% | +2.3% | -0.2% to +4.7% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 138,373 | 206,140 | +49.0% | +26.6% | +9.3% to +82.4% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 46,866 | 48,179 | +2.8% | -11.0% | -36.3% to +25.3% | not proven | not measured |
| understand | steps | 16 | 16 | 47.6167 | 44.15 | -7.3% | -6.6% | -16.1% to +10.4% | not asked | not measured |
| understand | tool calls | 16 | 16 | 34.5333 | 28.6833 | -16.9% | -12.3% | -28.9% to +19.9% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 388,396 | 418,835 | +7.8% | +8.4% | +2.4% to +14.4% | more fresh input tokens | not measured |
| understand | cached input tokens | 16 | 16 | 660,663 | 626,695 | -5.1% | -3.3% | -20.6% to +35.0% | not proven | not measured |
| understand | output tokens | 16 | 16 | 17,605 | 19,073 | +8.3% | +13.7% | +4.0% to +29.6% | more output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 5,420 | 5,924 | +9.3% | +13.2% | +3.0% to +28.0% | not proven | not measured |

## Every item: cost in dollars

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 0.200838 | 0.200113 | 0.200087 | 0.194755 | 0.234735 | 0.174306 |
| `build-bigcache` | 0.284718 | 0.293004 | 0.247312 | 0.255746 | 0.22195 | 0.216428 |
| `build-busboy` | 0.259041 | 0.317301 | 0.288206 | 0.298429 | 0.263469 | 0.208422 |
| `build-chi` | 0.14732 | 0.153417 | 0.167811 | 0.163858 | 0.162295 | 0.13464 |
| `build-commander` | 0.262907 | 0.281729 | 0.254786 | 0.264133 | 0.234095 | 0.193278 |
| `build-decimal` | 0.14782 | 0.146408 | 0.136129 | 0.15361 | 0.128579 | 0.126917 |
| `build-jwt` | 0.160027 | 0.154545 | 0.145847 | 0.164451 | 0.141477 | 0.145736 |
| `build-picocolors` | 0.154555 | 0.159723 | 0.153736 | 0.169817 | 0.16496 | 0.150584 |
| `build-toml` | 0.33475 | 0.324063 | 0.284876 | 0.312236 | 0.247151 | 0.234308 |
| `fix-argparse` | 0.193316 | 0.211046 | 0.176295 | 0.187744 | 0.181468 | 0.170286 |
| `fix-bigcache` | 0.208443 | 0.219045 | 0.222409 | 0.212005 | 0.186777 | 0.166327 |
| `fix-busboy` | 0.167406 | 0.161093 | 0.166233 | 0.166197 | 0.168204 | 0.136317 |
| `fix-chi` | 0.144411 | 0.148822 | 0.140826 | 0.154299 | 0.126745 | 0.12943 |
| `fix-commander` | 0.135667 | 0.137195 | 0.123627 | 0.143189 | 0.135965 | 0.121101 |
| `fix-cron` | 0.10916 | 0.119721 | 0.119325 | 0.114442 | 0.114372 | 0.0976291 |
| `fix-decimal` | 0.116408 | 0.130431 | 0.123373 | 0.126639 | 0.121102 | 0.108012 |
| `fix-goldmark` | 0.177065 | 0.181887 | 0.160846 | 0.165268 | 0.150376 | 0.138021 |
| `fix-humanize-duration` | 0.156076 | 0.162316 | 0.162598 | 0.168234 | 0.160647 | 0.140146 |
| `fix-jwt` | 0.164824 | 0.165224 | 0.156992 | 0.162728 | 0.172059 | 0.143325 |
| `fix-nodemailer` | 0.167842 | 0.17283 | 0.169775 | 0.166816 | 0.170592 | 0.136731 |
| `fix-picocolors` | 0.13008 | 0.137765 | 0.133518 | 0.140213 | 0.134427 | 0.132725 |
| `fix-semver` | 0.198786 | 0.195599 | 0.208239 | 0.196752 | 0.194114 | 0.179414 |
| `fix-source-map-js` | 0.200986 | 0.203716 | 0.207557 | 0.183999 | 0.204231 | 0.167356 |
| `fix-suncalc` | 0.186815 | 0.192534 | 0.18885 | 0.184719 | 0.199184 | 0.173405 |
| `fix-toml` | 0.165036 | 0.176119 | 0.151735 | 0.174741 | 0.158095 | 0.153883 |
| `understand-argparse` | 0.0912504 | 0.0967055 | 0.0910766 | 0.130858 | 0.124349 | 0.0862086 |
| `understand-bigcache` | 0.152666 | 0.156648 | 0.150984 | 0.148034 | 0.141713 | 0.139026 |
| `understand-busboy` | 0.152431 | 0.153117 | 0.162328 | 0.166141 | 0.171154 | 0.157552 |
| `understand-chi` | 0.132418 | 0.134944 | 0.138189 | 0.129221 | 0.125143 | 0.141822 |
| `understand-commander` | 0.118344 | 0.12361 | 0.116012 | 0.119395 | 0.118759 | 0.110083 |
| `understand-cron` | 0.102066 | 0.109737 | 0.106236 | 0.111794 | 0.100721 | 0.0989831 |
| `understand-decimal` | 0.11555 | 0.112769 | 0.107145 | 0.117898 | 0.107907 | 0.0930523 |
| `understand-goldmark` | 0.0854442 | 0.0876353 | 0.0868691 | 0.0950483 | 0.0897596 | 0.080361 |
| `understand-humanize-duration` | 0.104995 | 0.107156 | 0.10472 | 0.114611 | 0.103055 | 0.097749 |
| `understand-jwt` | 0.149083 | 0.146978 | 0.147639 | 0.152078 | 0.141427 | 0.129097 |
| `understand-nodemailer` | 0.130741 | 0.142468 | 0.123667 | 0.136373 | 0.12814 | 0.116849 |
| `understand-picocolors` | 0.0872388 | 0.0911228 | 0.0817365 | 0.0968811 | 0.086118 | 0.0749228 |
| `understand-semver` | 0.124245 | 0.111204 | 0.113179 | 0.115418 | 0.125247 | 0.105031 |
| `understand-source-map-js` | 0.11874 | 0.123316 | 0.11299 | 0.126777 | 0.122621 | 0.121081 |
| `understand-suncalc` | 0.124202 | 0.123837 | 0.122671 | 0.13403 | 0.12594 | 0.135434 |
| `understand-toml` | 0.114294 | 0.131574 | 0.127017 | 0.123684 | 0.116512 | 0.108256 |

## Every item: total time in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 64,430 | 46,172 | 62,700 | 34,087 | 70,483 | 38,506 |
| `build-bigcache` | 203,144 | 212,479 | 191,769 | 102,772 | 70,334 | 91,913 |
| `build-busboy` | 276,516 | 157,437 | 164,364 | 306,874 | 139,532 | 42,097 |
| `build-chi` | 68,756 | 68,552 | 72,984 | 67,257 | 66,657 | 40,193 |
| `build-commander` | 115,167 | 123,277 | 121,408 | 119,459 | 54,966 | 74,835 |
| `build-decimal` | 34,067 | 30,800 | 29,831 | 27,043 | 26,941 | 24,408 |
| `build-jwt` | 86,194 | 87,923 | 85,908 | 88,081 | 95,281 | 94,168 |
| `build-picocolors` | 20,922 | 20,981 | 19,795 | 18,867 | 21,528 | 18,406 |
| `build-toml` | 143,730 | 126,883 | 90,929 | 127,688 | 91,718 | 66,472 |
| `fix-argparse` | 101,505 | 42,021 | 30,243 | 30,371 | 317,499 | 30,193 |
| `fix-bigcache` | 77,788 | 90,004 | 80,984 | 113,550 | 59,091 | 67,890 |
| `fix-busboy` | 46,824 | 24,591 | 41,747 | 28,783 | 48,408 | 19,687 |
| `fix-chi` | 53,310 | 50,845 | 49,642 | 44,347 | 41,786 | 41,191 |
| `fix-commander` | 26,980 | 36,591 | 30,939 | 26,017 | 27,653 | 65,770 |
| `fix-cron` | 61,793 | 65,845 | 67,699 | 59,231 | 50,900 | 49,141 |
| `fix-decimal` | 22,871 | 23,818 | 21,214 | 12,835 | 23,719 | 17,653 |
| `fix-goldmark` | 43,722 | 36,386 | 37,563 | 34,920 | 28,093 | 29,364 |
| `fix-humanize-duration` | 33,570 | 40,066 | 44,120 | 31,981 | 33,307 | 36,207 |
| `fix-jwt` | 165,253 | 148,406 | 135,601 | 133,732 | 175,382 | 171,255 |
| `fix-nodemailer` | 61,970 | 47,919 | 51,426 | 44,928 | 49,596 | 29,990 |
| `fix-picocolors` | 14,171 | 13,686 | 15,916 | 13,191 | 13,857 | 16,314 |
| `fix-semver` | 38,185 | 27,328 | 45,394 | 31,446 | 38,540 | 26,950 |
| `fix-source-map-js` | 31,652 | 30,923 | 31,338 | 25,484 | 28,008 | 27,832 |
| `fix-suncalc` | 28,525 | 28,821 | 31,625 | 25,297 | 20,348 | 41,536 |
| `fix-toml` | 35,461 | 41,691 | 41,883 | 35,162 | 35,303 | 25,555 |
| `understand-argparse` | 7,724 | 7,102 | 7,571 | 6,466 | 11,903 | 6,673 |
| `understand-bigcache` | 22,235 | 15,498 | 19,456 | 11,769 | 13,027 | 15,708 |
| `understand-busboy` | 23,815 | 22,292 | 28,574 | 17,357 | 61,969 | 60,947 |
| `understand-chi` | 10,517 | 12,939 | 11,448 | 9,817 | 10,823 | 10,347 |
| `understand-commander` | 14,035 | 13,166 | 13,108 | 9,463 | 11,324 | 10,285 |
| `understand-cron` | 7,592 | 7,809 | 9,721 | 5,870 | 6,923 | 5,999 |
| `understand-decimal` | 10,613 | 9,060 | 10,281 | 7,384 | 7,478 | 7,149 |
| `understand-goldmark` | 6,376 | 5,222 | 6,432 | 5,076 | 5,891 | 4,817 |
| `understand-humanize-duration` | 9,222 | 7,732 | 9,032 | 7,187 | 8,783 | 8,050 |
| `understand-jwt` | 16,086 | 15,367 | 14,954 | 12,280 | 15,245 | 13,250 |
| `understand-nodemailer` | 13,926 | 13,279 | 16,401 | 10,313 | 11,855 | 11,549 |
| `understand-picocolors` | 5,771 | 6,099 | 6,034 | 5,459 | 5,834 | 3,701 |
| `understand-semver` | 13,496 | 9,406 | 12,785 | 8,405 | 10,554 | 10,778 |
| `understand-source-map-js` | 10,138 | 9,332 | 8,621 | 8,443 | 11,045 | 9,266 |
| `understand-suncalc` | 9,152 | 9,086 | 7,208 | 8,175 | 8,048 | 7,398 |
| `understand-toml` | 19,778 | 21,918 | 21,210 | 18,515 | 20,608 | 18,283 |

## Every item: time waiting for the model in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 37,613 | 34,517 | 37,665 | 30,558 | 42,046 | 32,165 |
| `build-bigcache` | 53,760 | 51,558 | 40,854 | 40,517 | 32,484 | 27,415 |
| `build-busboy` | 51,350 | 63,179 | 57,734 | 56,983 | 48,121 | 37,113 |
| `build-chi` | 27,715 | 27,675 | 31,998 | 24,734 | 28,074 | 21,591 |
| `build-commander` | 50,151 | 49,605 | 46,286 | 47,811 | 41,162 | 28,678 |
| `build-decimal` | 20,909 | 18,338 | 18,407 | 17,355 | 15,125 | 14,255 |
| `build-jwt` | 20,316 | 18,209 | 17,475 | 17,110 | 17,140 | 16,990 |
| `build-picocolors` | 19,548 | 19,410 | 18,139 | 17,180 | 19,832 | 16,752 |
| `build-toml` | 76,743 | 74,385 | 64,810 | 68,718 | 52,354 | 52,130 |
| `fix-argparse` | 21,280 | 25,393 | 22,826 | 22,918 | 21,162 | 20,850 |
| `fix-bigcache` | 32,321 | 31,000 | 28,466 | 22,606 | 20,616 | 22,653 |
| `fix-busboy` | 21,638 | 19,570 | 20,837 | 16,308 | 18,056 | 15,168 |
| `fix-chi` | 16,196 | 14,785 | 14,601 | 12,811 | 10,757 | 11,091 |
| `fix-commander` | 14,331 | 15,214 | 14,694 | 13,311 | 13,352 | 13,158 |
| `fix-cron` | 10,690 | 11,736 | 13,131 | 8,452 | 8,602 | 8,062 |
| `fix-decimal` | 13,048 | 14,048 | 13,022 | 9,360 | 13,035 | 9,923 |
| `fix-goldmark` | 27,175 | 23,132 | 24,501 | 20,085 | 19,263 | 18,989 |
| `fix-humanize-duration` | 20,300 | 20,706 | 22,112 | 18,386 | 18,939 | 16,919 |
| `fix-jwt` | 21,080 | 22,162 | 22,608 | 17,351 | 21,316 | 18,585 |
| `fix-nodemailer` | 24,855 | 22,960 | 24,988 | 18,625 | 22,631 | 16,181 |
| `fix-picocolors` | 12,355 | 11,947 | 13,965 | 11,446 | 11,701 | 14,464 |
| `fix-semver` | 30,222 | 24,596 | 34,104 | 24,276 | 28,900 | 23,793 |
| `fix-source-map-js` | 25,710 | 23,963 | 24,407 | 19,665 | 20,902 | 20,591 |
| `fix-suncalc` | 20,255 | 19,759 | 18,749 | 17,746 | 18,425 | 15,219 |
| `fix-toml` | 19,291 | 21,799 | 18,754 | 18,712 | 16,275 | 14,430 |
| `understand-argparse` | 6,908 | 6,330 | 6,725 | 5,751 | 10,589 | 5,841 |
| `understand-bigcache` | 16,508 | 14,739 | 15,268 | 10,977 | 12,234 | 14,680 |
| `understand-busboy` | 20,704 | 18,044 | 23,350 | 14,795 | 19,052 | 19,972 |
| `understand-chi` | 9,839 | 12,157 | 10,617 | 9,145 | 9,642 | 9,687 |
| `understand-commander` | 13,412 | 12,358 | 12,366 | 8,663 | 10,342 | 9,599 |
| `understand-cron` | 6,993 | 6,724 | 7,173 | 5,188 | 5,984 | 5,460 |
| `understand-decimal` | 9,360 | 8,398 | 9,679 | 6,697 | 6,658 | 6,558 |
| `understand-goldmark` | 5,528 | 4,541 | 5,482 | 4,412 | 4,835 | 4,104 |
| `understand-humanize-duration` | 8,699 | 7,045 | 8,362 | 6,512 | 7,959 | 7,415 |
| `understand-jwt` | 13,119 | 13,102 | 12,448 | 11,252 | 11,275 | 11,074 |
| `understand-nodemailer` | 12,641 | 12,231 | 11,657 | 9,213 | 10,625 | 10,316 |
| `understand-picocolors` | 5,170 | 5,428 | 5,218 | 4,669 | 4,996 | 3,168 |
| `understand-semver` | 11,064 | 8,281 | 10,769 | 7,636 | 8,344 | 7,918 |
| `understand-source-map-js` | 9,198 | 8,327 | 7,671 | 7,588 | 9,728 | 8,268 |
| `understand-suncalc` | 8,477 | 8,326 | 6,193 | 7,442 | 7,082 | 6,867 |
| `understand-toml` | 18,406 | 19,288 | 19,434 | 9,811 | 12,430 | 16,718 |

## Every item: time waiting for the first token in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6,378 | 6,553 | 5,557 | 5,767 | 6,335 | 6,842 |
| `build-bigcache` | 4,376 | 4,303 | 3,707 | 3,104 | 3,062 | 3,491 |
| `build-busboy` | 6,687 | 7,831 | 7,137 | 7,953 | 4,373 | 4,684 |
| `build-chi` | 2,984 | 2,746 | 3,223 | 3,529 | 2,691 | 2,915 |
| `build-commander` | 5,842 | 5,949 | 6,900 | 5,365 | 4,835 | 5,313 |
| `build-decimal` | 4,626 | 3,041 | 3,169 | 3,207 | 2,688 | 2,917 |
| `build-jwt` | 3,459 | 3,164 | 4,450 | 3,299 | 2,507 | 4,081 |
| `build-picocolors` | 7,285 | 4,008 | 3,919 | 4,257 | 4,873 | 6,256 |
| `build-toml` | 6,727 | 6,151 | 4,988 | 6,194 | 4,696 | 5,680 |
| `fix-argparse` | 6,415 | 5,941 | 5,534 | 5,495 | 4,674 | 4,935 |
| `fix-bigcache` | 5,125 | 4,817 | 4,806 | 4,677 | 3,661 | 4,230 |
| `fix-busboy` | 5,144 | 5,523 | 5,655 | 4,699 | 5,885 | 5,311 |
| `fix-chi` | 3,018 | 3,135 | 3,730 | 2,993 | 2,823 | 2,851 |
| `fix-commander` | 3,979 | 3,620 | 3,986 | 3,496 | 3,301 | 4,175 |
| `fix-cron` | 3,526 | 5,688 | 4,775 | 3,318 | 2,582 | 3,730 |
| `fix-decimal` | 2,791 | 3,720 | 2,487 | 2,465 | 3,373 | 3,367 |
| `fix-goldmark` | 4,556 | 4,279 | 4,506 | 4,089 | 3,452 | 4,081 |
| `fix-humanize-duration` | 5,594 | 5,980 | 5,677 | 5,408 | 5,015 | 6,198 |
| `fix-jwt` | 3,666 | 3,638 | 3,974 | 3,847 | 4,412 | 3,341 |
| `fix-nodemailer` | 4,599 | 6,246 | 4,952 | 3,908 | 3,908 | 3,854 |
| `fix-picocolors` | 4,142 | 4,464 | 5,100 | 4,845 | 4,370 | 5,559 |
| `fix-semver` | 5,050 | 4,148 | 4,718 | 4,657 | 4,230 | 4,643 |
| `fix-source-map-js` | 5,832 | 5,743 | 7,306 | 6,291 | 6,064 | 6,687 |
| `fix-suncalc` | 5,508 | 5,495 | 5,121 | 4,944 | 5,239 | 5,599 |
| `fix-toml` | 4,689 | 5,223 | 5,516 | 4,530 | 4,666 | 4,470 |
| `understand-argparse` | 2,338 | 1,803 | 2,011 | 1,788 | 4,314 | 2,221 |
| `understand-bigcache` | 2,746 | 2,451 | 2,584 | 2,071 | 1,716 | 2,654 |
| `understand-busboy` | 3,929 | 3,107 | 4,139 | 3,079 | 3,680 | 4,286 |
| `understand-chi` | 2,194 | 2,726 | 2,533 | 2,512 | 2,318 | 2,481 |
| `understand-commander` | 3,356 | 4,449 | 2,974 | 2,665 | 2,501 | 3,624 |
| `understand-cron` | 2,464 | 1,986 | 2,020 | 1,933 | 1,513 | 1,829 |
| `understand-decimal` | 2,991 | 2,533 | 2,579 | 2,772 | 2,733 | 2,461 |
| `understand-goldmark` | 1,860 | 1,126 | 2,203 | 1,082 | 1,297 | 1,599 |
| `understand-humanize-duration` | 2,562 | 2,387 | 3,096 | 2,407 | 2,154 | 2,600 |
| `understand-jwt` | 2,608 | 2,308 | 2,681 | 2,086 | 2,199 | 2,839 |
| `understand-nodemailer` | 3,055 | 2,956 | 2,577 | 2,581 | 2,486 | 2,931 |
| `understand-picocolors` | 2,380 | 1,799 | 2,015 | 1,579 | 1,560 | 1,029 |
| `understand-semver` | 3,010 | 1,635 | 2,424 | 1,623 | 2,245 | 2,334 |
| `understand-source-map-js` | 4,162 | 3,314 | 3,100 | 2,827 | 3,528 | 3,856 |
| `understand-suncalc` | 3,057 | 2,796 | 2,526 | 2,916 | 2,506 | 2,661 |
| `understand-toml` | 9,636 | 9,397 | 9,735 | 2,650 | 2,315 | 9,450 |

## Every item: time of the model at work in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 31,251 | 27,962 | 32,125 | 24,733 | 35,668 | 25,352 |
| `build-bigcache` | 49,413 | 47,239 | 37,143 | 37,413 | 29,461 | 23,926 |
| `build-busboy` | 44,619 | 55,358 | 50,531 | 48,897 | 43,672 | 32,433 |
| `build-chi` | 24,862 | 25,004 | 29,028 | 21,276 | 25,373 | 18,777 |
| `build-commander` | 44,359 | 43,730 | 39,442 | 42,418 | 36,334 | 23,554 |
| `build-decimal` | 16,241 | 15,292 | 15,302 | 14,105 | 12,440 | 11,429 |
| `build-jwt` | 16,852 | 15,039 | 13,021 | 13,775 | 14,640 | 12,900 |
| `build-picocolors` | 12,260 | 15,387 | 14,253 | 12,899 | 14,939 | 10,498 |
| `build-toml` | 70,033 | 68,271 | 59,881 | 62,513 | 47,627 | 46,514 |
| `fix-argparse` | 23,901 | 29,143 | 19,764 | 18,802 | 19,918 | 19,843 |
| `fix-bigcache` | 27,209 | 26,165 | 23,653 | 17,857 | 16,944 | 18,405 |
| `fix-busboy` | 16,563 | 14,081 | 15,237 | 11,592 | 12,165 | 9,862 |
| `fix-chi` | 13,213 | 11,643 | 10,935 | 9,800 | 7,937 | 8,278 |
| `fix-commander` | 10,332 | 11,584 | 10,699 | 9,781 | 10,052 | 8,951 |
| `fix-cron` | 7,163 | 6,034 | 8,337 | 5,118 | 6,006 | 4,326 |
| `fix-decimal` | 10,298 | 10,322 | 10,548 | 6,878 | 9,650 | 6,556 |
| `fix-goldmark` | 22,700 | 18,863 | 20,056 | 15,971 | 15,807 | 14,964 |
| `fix-humanize-duration` | 14,760 | 14,715 | 16,425 | 12,946 | 13,911 | 10,726 |
| `fix-jwt` | 17,672 | 18,556 | 18,662 | 13,500 | 16,914 | 15,460 |
| `fix-nodemailer` | 20,364 | 16,777 | 20,159 | 14,870 | 18,716 | 12,467 |
| `fix-picocolors` | 8,169 | 7,468 | 8,847 | 6,558 | 7,305 | 8,857 |
| `fix-semver` | 25,219 | 20,439 | 29,376 | 19,583 | 24,666 | 19,154 |
| `fix-source-map-js` | 19,974 | 18,237 | 17,166 | 13,494 | 14,794 | 14,028 |
| `fix-suncalc` | 14,739 | 14,248 | 13,688 | 12,765 | 13,186 | 9,586 |
| `fix-toml` | 14,954 | 16,763 | 13,515 | 14,302 | 11,604 | 10,324 |
| `understand-argparse` | 4,599 | 4,523 | 4,747 | 3,962 | 6,230 | 3,666 |
| `understand-bigcache` | 13,878 | 12,297 | 12,777 | 8,862 | 10,529 | 12,097 |
| `understand-busboy` | 16,755 | 14,920 | 19,195 | 11,710 | 15,359 | 15,704 |
| `understand-chi` | 7,716 | 9,466 | 8,117 | 6,625 | 7,329 | 7,242 |
| `understand-commander` | 10,056 | 7,921 | 9,411 | 5,989 | 7,852 | 5,979 |
| `understand-cron` | 4,525 | 4,774 | 5,163 | 3,243 | 4,479 | 3,640 |
| `understand-decimal` | 6,338 | 5,863 | 7,091 | 3,914 | 3,938 | 4,098 |
| `understand-goldmark` | 3,887 | 3,425 | 3,445 | 3,331 | 3,561 | 2,699 |
| `understand-humanize-duration` | 6,127 | 4,648 | 5,262 | 4,087 | 5,812 | 4,839 |
| `understand-jwt` | 10,537 | 10,795 | 9,798 | 9,154 | 9,095 | 8,281 |
| `understand-nodemailer` | 9,970 | 9,553 | 9,634 | 6,878 | 8,127 | 7,831 |
| `understand-picocolors` | 2,791 | 3,619 | 3,188 | 3,010 | 3,447 | 2,167 |
| `understand-semver` | 8,059 | 6,645 | 8,341 | 6,007 | 6,103 | 5,604 |
| `understand-source-map-js` | 5,208 | 5,064 | 4,686 | 4,751 | 6,192 | 4,606 |
| `understand-suncalc` | 5,422 | 5,514 | 3,688 | 4,510 | 4,577 | 4,195 |
| `understand-toml` | 8,997 | 9,938 | 9,838 | 7,245 | 10,113 | 7,407 |

## Every item: rest of the time in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 521 | 645 | 467.333 | 625.333 | 1,006 | 467 |
| `build-bigcache` | 494.333 | 594.667 | 555.333 | 624 | 1,052 | 545.333 |
| `build-busboy` | 444 | 578.667 | 451.333 | 675 | 1,510 | 451.667 |
| `build-chi` | 505.667 | 640.333 | 817 | 649 | 968 | 461.333 |
| `build-commander` | 522.333 | 609.333 | 508 | 570.667 | 989.333 | 497 |
| `build-decimal` | 582 | 556.333 | 564.667 | 733 | 1,227 | 557.333 |
| `build-jwt` | 468.333 | 569.667 | 486.667 | 879.333 | 877.333 | 484.667 |
| `build-picocolors` | 485 | 674 | 618.667 | 662.333 | 792.333 | 487.333 |
| `build-toml` | 585.333 | 665.667 | 598.667 | 749.667 | 1,361 | 550 |
| `fix-argparse` | 472.667 | 535 | 557.667 | 743.333 | 773 | 752.667 |
| `fix-bigcache` | 494 | 590.333 | 665.667 | 664.333 | 879 | 512 |
| `fix-busboy` | 598.667 | 695.333 | 588.667 | 679.667 | 908.667 | 610.667 |
| `fix-chi` | 516.333 | 646.667 | 514.667 | 673.333 | 924 | 554.667 |
| `fix-commander` | 537.667 | 555 | 453 | 735.333 | 854.333 | 456.333 |
| `fix-cron` | 771.75 | 648.75 | 533.5 | 669.75 | 853.25 | 465 |
| `fix-decimal` | 486 | 573 | 515.333 | 661.667 | 844.667 | 506.667 |
| `fix-goldmark` | 482.75 | 598.5 | 586.75 | 710.5 | 1,105 | 540.25 |
| `fix-humanize-duration` | 491.25 | 574 | 571.25 | 697 | 898.25 | 743 |
| `fix-jwt` | 618 | 726.5 | 565.5 | 654.5 | 897.5 | 550.5 |
| `fix-nodemailer` | 607 | 674 | 573.25 | 707.75 | 985.75 | 598.5 |
| `fix-picocolors` | 512.333 | 557.333 | 505.333 | 650.667 | 731 | 490.333 |
| `fix-semver` | 488.25 | 551 | 481.25 | 613 | 795.5 | 682.75 |
| `fix-source-map-js` | 635.75 | 700.25 | 531.75 | 736 | 1,163 | 563.25 |
| `fix-suncalc` | 559.333 | 735.333 | 493 | 627 | 850 | 545.333 |
| `fix-toml` | 592.333 | 634.667 | 676.333 | 715 | 1,245 | 511 |
| `understand-argparse` | 694.667 | 675.667 | 670.333 | 649.333 | 1,010 | 696.667 |
| `understand-bigcache` | 488.333 | 538.333 | 456.667 | 651 | 715 | 489.333 |
| `understand-busboy` | 528.333 | 534.667 | 446.333 | 687 | 1,132 | 457.333 |
| `understand-chi` | 493.667 | 537.667 | 467.333 | 590 | 1,052 | 479.667 |
| `understand-commander` | 486 | 554.667 | 466.667 | 686.333 | 790.667 | 465 |
| `understand-cron` | 536.6 | 959.2 | 518.8 | 621.6 | 898.2 | 482.2 |
| `understand-decimal` | 451 | 534.667 | 438.333 | 609.333 | 765 | 509 |
| `understand-goldmark` | 579.6 | 640.4 | 581.4 | 644.2 | 950.4 | 472.8 |
| `understand-humanize-duration` | 432.2 | 536.6 | 468.8 | 594.6 | 722.4 | 513.2 |
| `understand-jwt` | 449 | 550 | 446.667 | 620.667 | 805.667 | 448.667 |
| `understand-nodemailer` | 690.8 | 600.6 | 575 | 696.8 | 1,097 | 529.2 |
| `understand-picocolors` | 451 | 599.667 | 484 | 733.667 | 788 | 475.667 |
| `understand-semver` | 555.4 | 731 | 569.4 | 651.2 | 933.8 | 890 |
| `understand-source-map-js` | 527 | 765.25 | 529.25 | 740 | 1,186 | 597.75 |
| `understand-suncalc` | 557 | 623.8 | 599.4 | 657 | 851 | 457 |
| `understand-toml` | 487.667 | 536.333 | 479.667 | 7,284 | 7,628 | 459.333 |

## Every item: requests

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6 | 6.33333 | 6.66667 | 5.66667 | 7.33333 | 6.66667 |
| `build-bigcache` | 5.33333 | 5.33333 | 4.33333 | 3.66667 | 3.66667 | 4 |
| `build-busboy` | 6.33333 | 7 | 7.33333 | 7.33333 | 4.66667 | 5 |
| `build-chi` | 3.33333 | 3.33333 | 3.33333 | 3.66667 | 3 | 3.33333 |
| `build-commander` | 5.66667 | 6 | 6.66667 | 5 | 5 | 4.33333 |
| `build-decimal` | 4.33333 | 3.66667 | 3.66667 | 3.66667 | 3.33333 | 3.66667 |
| `build-jwt` | 4 | 3.66667 | 3.33333 | 3.66667 | 3 | 3.66667 |
| `build-picocolors` | 4.66667 | 4.66667 | 4.66667 | 5 | 5 | 5 |
| `build-toml` | 7 | 6.66667 | 5 | 6.66667 | 5.33333 | 5 |
| `fix-argparse` | 6.66667 | 6 | 5.66667 | 6 | 5.66667 | 5.33333 |
| `fix-bigcache` | 6 | 5.66667 | 5.66667 | 5.33333 | 4.33333 | 5 |
| `fix-busboy` | 6 | 5 | 5.33333 | 5 | 5.66667 | 5 |
| `fix-chi` | 3.66667 | 3.66667 | 3.66667 | 3.66667 | 3 | 3.66667 |
| `fix-commander` | 4.66667 | 4.33333 | 4 | 4.33333 | 4 | 5.33333 |
| `fix-cron` | 3.75 | 4.75 | 4.75 | 3.75 | 3 | 3.5 |
| `fix-decimal` | 3.33333 | 3.66667 | 3 | 3 | 3.33333 | 3.33333 |
| `fix-goldmark` | 5.5 | 5.25 | 5 | 4.75 | 4 | 4.5 |
| `fix-humanize-duration` | 6 | 6.25 | 6.75 | 6.5 | 6.25 | 6.25 |
| `fix-jwt` | 4 | 4 | 4.5 | 4.5 | 5 | 4 |
| `fix-nodemailer` | 5.5 | 5 | 5 | 4.5 | 4.5 | 4 |
| `fix-picocolors` | 5 | 5.33333 | 5.66667 | 5.33333 | 5 | 6 |
| `fix-semver` | 5 | 4.75 | 5.5 | 5 | 4.75 | 4.75 |
| `fix-source-map-js` | 7 | 7.25 | 7.75 | 6.75 | 7.25 | 7.5 |
| `fix-suncalc` | 5.66667 | 5.33333 | 5.33333 | 6 | 5.66667 | 5.66667 |
| `fix-toml` | 5 | 5.33333 | 5.33333 | 5.33333 | 5 | 4 |
| `understand-argparse` | 2.66667 | 2.33333 | 2.66667 | 2.33333 | 4.33333 | 2.66667 |
| `understand-bigcache` | 3.33333 | 3 | 3 | 2.66667 | 2 | 3.33333 |
| `understand-busboy` | 4.66667 | 3.66667 | 5 | 3.66667 | 4.33333 | 5.33333 |
| `understand-chi` | 2.66667 | 3.33333 | 3 | 3 | 2.66667 | 3 |
| `understand-commander` | 4 | 3.66667 | 3.66667 | 3.33333 | 3 | 3.33333 |
| `understand-cron` | 2.6 | 2.4 | 2.4 | 2.4 | 1.8 | 2.4 |
| `understand-decimal` | 3.66667 | 3 | 3.33333 | 3.33333 | 2.33333 | 3 |
| `understand-goldmark` | 2 | 1.4 | 2 | 1.4 | 1.6 | 1.6 |
| `understand-humanize-duration` | 3 | 3 | 3.4 | 3 | 2.6 | 3 |
| `understand-jwt` | 3 | 2.66667 | 3 | 2.33333 | 2.66667 | 2.66667 |
| `understand-nodemailer` | 3.4 | 3.6 | 3.2 | 3.2 | 3 | 3.6 |
| `understand-picocolors` | 3 | 2.33333 | 2.33333 | 2 | 2 | 1.33333 |
| `understand-semver` | 3.4 | 2 | 2.8 | 2 | 2.4 | 2.4 |
| `understand-source-map-js` | 3.5 | 3.5 | 3.25 | 3.25 | 3.75 | 3.75 |
| `understand-suncalc` | 3.8 | 3.4 | 3 | 3.6 | 3 | 3.2 |
| `understand-toml` | 3 | 3 | 3 | 3 | 2.66667 | 3 |

## Every item: reasoning calls

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 4 | 4 | 4.66667 | 3.66667 | 5 | 4.33333 |
| `build-bigcache` | 3.33333 | 3 | 2.33333 | 2 | 2 | 2.33333 |
| `build-busboy` | 3.66667 | 5 | 5.66667 | 5.66667 | 2.66667 | 3.33333 |
| `build-chi` | 2.33333 | 2.33333 | 2 | 2 | 2 | 2.33333 |
| `build-commander` | 3.66667 | 4 | 4.33333 | 4 | 3.33333 | 2.66667 |
| `build-decimal` | 2 | 2 | 2 | 2 | 2 | 2 |
| `build-jwt` | 3 | 2.66667 | 2.33333 | 2.66667 | 2 | 2.33333 |
| `build-picocolors` | 2.66667 | 3.33333 | 3.66667 | 4 | 3.66667 | 3.33333 |
| `build-toml` | 5.66667 | 5 | 3.66667 | 5 | 4.33333 | 3.33333 |
| `fix-argparse` | 3.66667 | 3.66667 | 3.33333 | 3.66667 | 3.66667 | 3.33333 |
| `fix-bigcache` | 3.66667 | 3.66667 | 3 | 3.33333 | 3 | 3.33333 |
| `fix-busboy` | 4 | 2.66667 | 2.66667 | 2.33333 | 3.33333 | 2.33333 |
| `fix-chi` | 2 | 2 | 1.66667 | 2 | 1.66667 | 2 |
| `fix-commander` | 3.33333 | 2.33333 | 2.33333 | 2.66667 | 2.66667 | 3.66667 |
| `fix-cron` | 2 | 2.5 | 2.25 | 2.25 | 2 | 1.75 |
| `fix-decimal` | 2.33333 | 2 | 2 | 1.66667 | 2 | 1.66667 |
| `fix-goldmark` | 3.5 | 3.5 | 3 | 3 | 2.5 | 3 |
| `fix-humanize-duration` | 3.5 | 3.5 | 4.75 | 4 | 3.75 | 3 |
| `fix-jwt` | 3 | 3 | 3 | 3 | 4 | 3 |
| `fix-nodemailer` | 4 | 2.25 | 2.75 | 3.25 | 3 | 2.5 |
| `fix-picocolors` | 3.33333 | 3.33333 | 4 | 3 | 3.33333 | 3.66667 |
| `fix-semver` | 3 | 3.25 | 4 | 3.25 | 3.75 | 2.75 |
| `fix-source-map-js` | 3.75 | 3.75 | 4.25 | 2.75 | 3.25 | 4 |
| `fix-suncalc` | 2.66667 | 2.66667 | 2.66667 | 3.33333 | 3 | 3 |
| `fix-toml` | 2.66667 | 3 | 3 | 3.66667 | 3 | 1.66667 |
| `understand-argparse` | 1.66667 | 1.33333 | 1.33333 | 1.66667 | 2.33333 | 1.66667 |
| `understand-bigcache` | 1.66667 | 1.33333 | 1.33333 | 1 | 1 | 1.33333 |
| `understand-busboy` | 3 | 2.33333 | 3.33333 | 2.33333 | 2.66667 | 3.66667 |
| `understand-chi` | 1.33333 | 2 | 1.66667 | 1.66667 | 1.66667 | 1.66667 |
| `understand-commander` | 2.66667 | 2 | 2.33333 | 2.66667 | 1.66667 | 1.66667 |
| `understand-cron` | 1.6 | 1.4 | 1.6 | 1.8 | 0.8 | 1.2 |
| `understand-decimal` | 2.66667 | 2.33333 | 2 | 2.66667 | 1 | 2.33333 |
| `understand-goldmark` | 1.6 | 1.2 | 1.6 | 1 | 1.2 | 0.8 |
| `understand-humanize-duration` | 1.4 | 1.6 | 2 | 1.6 | 1.4 | 1.4 |
| `understand-jwt` | 2 | 1.66667 | 2 | 1.33333 | 1.66667 | 1.33333 |
| `understand-nodemailer` | 1.6 | 2.4 | 1.4 | 1.2 | 1.2 | 1.8 |
| `understand-picocolors` | 1.66667 | 1.66667 | 1.66667 | 1.33333 | 1.66667 | 1 |
| `understand-semver` | 3 | 1.6 | 2.6 | 1.6 | 1.4 | 2 |
| `understand-source-map-js` | 1.75 | 2 | 1.75 | 2 | 2 | 2.25 |
| `understand-suncalc` | 2 | 2.2 | 1.4 | 1.6 | 1.4 | 1.8 |
| `understand-toml` | 2 | 2.33333 | 2 | 1.66667 | 2 | 1.66667 |

## Every item: tokens from the cache in percent

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 78.226 | 80.3531 | 80.8911 | 77.9315 | 82.0212 | 81.0386 |
| `build-bigcache` | 72.556 | 72.7964 | 66.5411 | 62.6517 | 63.4711 | 66.5106 |
| `build-busboy` | 78.5409 | 79.4438 | 81.057 | 82.6711 | 68.751 | 74.4511 |
| `build-chi` | 63.8254 | 64.569 | 62.6822 | 67.9989 | 60.8658 | 65.0244 |
| `build-commander` | 77.1737 | 76.3341 | 80.1918 | 73.5675 | 74.2234 | 70.7269 |
| `build-decimal` | 70.1143 | 67.5485 | 67.1195 | 67.8132 | 65.5039 | 67.5859 |
| `build-jwt` | 70.5851 | 68.4539 | 64.9466 | 68.4865 | 62.6878 | 68.1041 |
| `build-picocolors` | 74.0928 | 74.7001 | 74.7427 | 77.0744 | 76.7091 | 76.5931 |
| `build-toml` | 79.0054 | 78.785 | 71.4606 | 78.6972 | 76.5763 | 73.6875 |
| `fix-argparse` | 81.4905 | 78.9261 | 78.2694 | 79.9451 | 78.3734 | 76.7914 |
| `fix-bigcache` | 76.0182 | 77.5028 | 75.2883 | 74.7255 | 72.2449 | 74.9315 |
| `fix-busboy` | 79.2906 | 76.433 | 77.399 | 76.4256 | 78.8565 | 76.5917 |
| `fix-chi` | 65.9523 | 66.7736 | 66.4422 | 67.081 | 62.7388 | 67.0871 |
| `fix-commander` | 74.4869 | 73.2016 | 71.5046 | 73.6432 | 71.4122 | 76.3796 |
| `fix-cron` | 69.8777 | 76.8036 | 75.7956 | 70.5143 | 63.5174 | 68.7567 |
| `fix-decimal` | 65.0187 | 67.0305 | 57.9621 | 61.9575 | 66.1934 | 65.3412 |
| `fix-goldmark` | 76.8659 | 76.3023 | 75.3393 | 75.0102 | 70.1622 | 72.7645 |
| `fix-humanize-duration` | 79.7297 | 81.3362 | 82.4637 | 81.7371 | 80.7695 | 80.138 |
| `fix-jwt` | 70.0559 | 71.3718 | 74.4558 | 75.1084 | 76.0194 | 71.9279 |
| `fix-nodemailer` | 77.2087 | 75.3292 | 74.958 | 72.106 | 71.3895 | 68.7774 |
| `fix-picocolors` | 76.3052 | 78.1348 | 79.1272 | 78.5549 | 76.5888 | 80.3238 |
| `fix-semver` | 73.335 | 72.3993 | 76.2735 | 73.108 | 74.6767 | 72.6714 |
| `fix-source-map-js` | 80.7536 | 81.5081 | 82.8516 | 81.5822 | 81.1725 | 82.7534 |
| `fix-suncalc` | 76.3225 | 75.8309 | 75.3052 | 79.0216 | 76.9465 | 76.7897 |
| `fix-toml` | 74.166 | 77.0142 | 77.3665 | 77.8382 | 76.395 | 67.9335 |
| `understand-argparse` | 45.3112 | 42.7611 | 45.4818 | 41.0113 | 72.0413 | 45.9944 |
| `understand-bigcache` | 60.804 | 56.8036 | 56.9335 | 51.6837 | 38.4114 | 61.2229 |
| `understand-busboy` | 73.0349 | 67.028 | 75.7911 | 67.205 | 70.4578 | 77.0531 |
| `understand-chi` | 53.1903 | 63.1523 | 57.7781 | 61.1203 | 56.0118 | 59.2325 |
| `understand-commander` | 71.7645 | 68.7906 | 68.4603 | 66.7957 | 62.7909 | 65.1129 |
| `understand-cron` | 49.0932 | 45.9565 | 45.1056 | 46.8823 | 35.9441 | 37.4725 |
| `understand-decimal` | 67.4641 | 62.3263 | 65.4663 | 66.5918 | 50.5904 | 63.8196 |
| `understand-goldmark` | 34.9354 | 19.1476 | 35.0846 | 19.224 | 29.1147 | 22.583 |
| `understand-humanize-duration` | 62.612 | 54.3016 | 66.6711 | 54.474 | 49.4267 | 54.4192 |
| `understand-jwt` | 60.1671 | 54.9059 | 57.8641 | 48.5672 | 55.3589 | 55.6095 |
| `understand-nodemailer` | 55.7521 | 56.9677 | 53.5248 | 53.1568 | 50.8035 | 56.8408 |
| `understand-picocolors` | 64.6474 | 43.4834 | 54.9097 | 37.9401 | 38.4961 | 16.57 |
| `understand-semver` | 61.8992 | 24.9736 | 49.8447 | 25.5038 | 49.2008 | 37.1306 |
| `understand-source-map-js` | 65.5724 | 66.4364 | 63.697 | 64.5437 | 68.4466 | 68.8827 |
| `understand-suncalc` | 66.8077 | 64.6668 | 58.0555 | 65.8557 | 58.4859 | 57.8288 |
| `understand-toml` | 46.7971 | 46.4362 | 46.0017 | 47.7776 | 57.3508 | 47.1595 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 88.4963 | 90.9441 | 90.4009 | 90.3466 | 90.1612 | 91.4848 |
| `build-bigcache` | 80.7393 | 81.2755 | 76.9928 | 76.0783 | 76.9561 | 77.5546 |
| `build-busboy` | 86.6155 | 86.1246 | 87.8369 | 89.688 | 79.8009 | 85.1932 |
| `build-chi` | 86.3234 | 88.3877 | 83.0604 | 88.5442 | 83.4991 | 87.4583 |
| `build-commander` | 85.308 | 85.4175 | 88.0889 | 84.363 | 84.8187 | 83.5777 |
| `build-decimal` | 86.9454 | 87.3929 | 86.714 | 87.9987 | 88.519 | 87.2024 |
| `build-jwt` | 86.9059 | 88.575 | 85.965 | 88.3974 | 88.2483 | 86.8421 |
| `build-picocolors` | 87.3299 | 88.9804 | 87.982 | 90.2048 | 89.2684 | 89.0012 |
| `build-toml` | 85.336 | 86.6281 | 80.9522 | 87.1339 | 86.8846 | 84.251 |
| `fix-argparse` | 90.111 | 88.7904 | 88.8449 | 91.0134 | 89.3194 | 88.1302 |
| `fix-bigcache` | 85.8106 | 87.2626 | 84.3101 | 86.1463 | 85.0096 | 87.2087 |
| `fix-busboy` | 89.5612 | 89.7065 | 88.9453 | 90.1162 | 89.8505 | 90.3068 |
| `fix-chi` | 83.4895 | 85.3278 | 84.4981 | 86.1521 | 86.1835 | 85.6339 |
| `fix-commander` | 89.1446 | 90.5276 | 90.3358 | 91.2186 | 89.1075 | 92.1409 |
| `fix-cron` | 91.2081 | 94.4211 | 92.7484 | 95.0478 | 89.182 | 93.5979 |
| `fix-decimal` | 87.6365 | 88.5429 | 82.8062 | 87.8006 | 90.3897 | 88.8357 |
| `fix-goldmark` | 88.229 | 88.393 | 88.6994 | 90.4248 | 88.1625 | 89.0973 |
| `fix-humanize-duration` | 90.7033 | 92.4229 | 92.0501 | 92.8871 | 91.814 | 92.2364 |
| `fix-jwt` | 85.8216 | 88.9132 | 90.1273 | 91.7906 | 90.2159 | 89.9689 |
| `fix-nodemailer` | 89.004 | 88.3172 | 87.62 | 88.085 | 85.7575 | 87.4244 |
| `fix-picocolors` | 90.5116 | 92.0193 | 92.0143 | 93.3264 | 91.3903 | 92.7615 |
| `fix-semver` | 84.2672 | 84.8234 | 86.4548 | 86.5634 | 86.9402 | 84.6165 |
| `fix-source-map-js` | 88.9153 | 90.0345 | 90.1739 | 91.9214 | 89.279 | 92.0031 |
| `fix-suncalc` | 85.9773 | 86.4926 | 85.2289 | 89.9463 | 86.4501 | 86.5834 |
| `fix-toml` | 86.3438 | 88.9556 | 89.993 | 90.6376 | 89.5279 | 82.6077 |
| `understand-argparse` | 91.7646 | 93.1544 | 93.2821 | 80.803 | 78.9538 | 92.988 |
| `understand-bigcache` | 78.312 | 76.0524 | 75.2762 | 75.3098 | 62.3727 | 80.6027 |
| `understand-busboy` | 87.2653 | 85.4273 | 88.424 | 84.9638 | 86.1161 | 89.5575 |
| `understand-chi` | 78.0256 | 84.5333 | 77.1122 | 86.3695 | 82.3869 | 77.5814 |
| `understand-commander` | 90.7045 | 90.5118 | 89.7953 | 92.2376 | 88.2926 | 88.3006 |
| `understand-cron` | 82.4762 | 83.6504 | 80.2545 | 86.7939 | 77.4199 | 83.7447 |
| `understand-decimal` | 87.9113 | 88.6586 | 89.6598 | 91.7876 | 82.4167 | 92.3508 |
| `understand-goldmark` | 90.0085 | 91.8746 | 90.201 | 92.5711 | 96.2422 | 92.8009 |
| `understand-humanize-duration` | 87.8299 | 91.102 | 90.6231 | 91.6692 | 90.9439 | 91.4157 |
| `understand-jwt` | 79.6205 | 79.4112 | 79.5198 | 76.1964 | 80.0572 | 81.1183 |
| `understand-nodemailer` | 85.3006 | 86.1474 | 86.452 | 86.3016 | 84.2872 | 89.1627 |
| `understand-picocolors` | 94.3125 | 94.906 | 98.0582 | 91.7784 | 98.1618 | 98.8575 |
| `understand-semver` | 83.0751 | 80.9924 | 83.6848 | 83.6322 | 74.6784 | 83.4147 |
| `understand-source-map-js` | 86.803 | 88.3315 | 86.0385 | 89.3671 | 88.6363 | 87.666 |
| `understand-suncalc` | 85.7054 | 86.4939 | 79.1909 | 87.6455 | 82.6038 | 76.48 |
| `understand-toml` | 87.1834 | 85.7471 | 83.9821 | 90.4662 | 88.0134 | 88.7032 |

## Every item: cache breaks

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-busboy` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-commander` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-toml` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-busboy` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-commander` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-cron` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-humanize-duration` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-nodemailer` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-semver` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-source-map-js` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-suncalc` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-toml` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-busboy` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-commander` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-cron` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-nodemailer` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-semver` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-source-map-js` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-suncalc` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-toml` | 0 | 0 | 0 | 0 | 0 | 0 |

## Every item: facts kept in what the agent read in percent

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-bigcache` | 100 | 100 | 88.8889 | 88.8889 | 77.7778 | 100 |
| `build-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-chi` | 33.3333 | 33.3333 | 66.6667 | 100 | 100 | 100 |
| `build-commander` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-decimal` | 100 | 100 | 100 | 100 | 100 | 83.3333 |
| `build-jwt` | 100 | 100 | 83.3333 | 66.6667 | 100 | 100 |
| `build-picocolors` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-toml` | 100 | 100 | 100 | 83.3333 | 83.3333 | 100 |
| `fix-argparse` | 100 | 100 | 83.3333 | 100 | 100 | 100 |
| `fix-bigcache` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-chi` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-commander` | 100 | 100 | 100 | 88.8889 | 100 | 100 |
| `fix-cron` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-decimal` | 100 | 100 | 100 | 100 | 100 | 83.3333 |
| `fix-goldmark` | 100 | 91.6667 | 100 | 100 | 100 | 100 |
| `fix-humanize-duration` | 100 | 75 | 87.5 | 87.5 | 87.5 | 75 |
| `fix-jwt` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-nodemailer` | 100 | 100 | 100 | 100 | 100 | 75 |
| `fix-picocolors` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-semver` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-source-map-js` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-suncalc` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-toml` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-argparse` | 66.6667 | 66.6667 | 66.6667 | 66.6667 | 100 | 66.6667 |
| `understand-bigcache` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-chi` | 83.3333 | 91.6667 | 83.3333 | 83.3333 | 100 | 75 |
| `understand-commander` | 100 | 100 | 100 | 88.8889 | 100 | 88.8889 |
| `understand-cron` | 80 | 80 | 80 | 70 | 80 | 60 |
| `understand-decimal` | 88.8889 | 66.6667 | 100 | 100 | 88.8889 | 77.7778 |
| `understand-goldmark` | 40 | 0 | 40 | 0 | 60 | 10 |
| `understand-humanize-duration` | 100 | 80 | 100 | 80 | 80 | 80 |
| `understand-jwt` | 100 | 91.6667 | 100 | 91.6667 | 91.6667 | 91.6667 |
| `understand-nodemailer` | 80 | 80 | 80 | 80 | 80 | 80 |
| `understand-picocolors` | 100 | 66.6667 | 33.3333 | 66.6667 | 33.3333 | 0 |
| `understand-semver` | 100 | 40 | 70 | 40 | 100 | 40 |
| `understand-source-map-js` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-suncalc` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-toml` | 66.6667 | 50 | 66.6667 | 66.6667 | 100 | 66.6667 |

## Every item: facts kept in the answer in percent

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | no data | no data | no data | no data | no data | no data |
| `build-bigcache` | no data | no data | no data | no data | no data | no data |
| `build-busboy` | no data | no data | no data | no data | no data | no data |
| `build-chi` | no data | no data | no data | no data | no data | no data |
| `build-commander` | no data | no data | no data | no data | no data | no data |
| `build-decimal` | no data | no data | no data | no data | no data | no data |
| `build-jwt` | no data | no data | no data | no data | no data | no data |
| `build-picocolors` | no data | no data | no data | no data | no data | no data |
| `build-toml` | no data | no data | no data | no data | no data | no data |
| `fix-argparse` | no data | no data | no data | no data | no data | no data |
| `fix-bigcache` | no data | no data | no data | no data | no data | no data |
| `fix-busboy` | no data | no data | no data | no data | no data | no data |
| `fix-chi` | no data | no data | no data | no data | no data | no data |
| `fix-commander` | no data | no data | no data | no data | no data | no data |
| `fix-cron` | no data | no data | no data | no data | no data | no data |
| `fix-decimal` | no data | no data | no data | no data | no data | no data |
| `fix-goldmark` | no data | no data | no data | no data | no data | no data |
| `fix-humanize-duration` | no data | no data | no data | no data | no data | no data |
| `fix-jwt` | no data | no data | no data | no data | no data | no data |
| `fix-nodemailer` | no data | no data | no data | no data | no data | no data |
| `fix-picocolors` | no data | no data | no data | no data | no data | no data |
| `fix-semver` | no data | no data | no data | no data | no data | no data |
| `fix-source-map-js` | no data | no data | no data | no data | no data | no data |
| `fix-suncalc` | no data | no data | no data | no data | no data | no data |
| `fix-toml` | no data | no data | no data | no data | no data | no data |
| `understand-argparse` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-bigcache` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-chi` | 100 | 100 | 100 | 100 | 100 | 83.3333 |
| `understand-commander` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-cron` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-decimal` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-goldmark` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-humanize-duration` | 100 | 90 | 100 | 80 | 90 | 90 |
| `understand-jwt` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-nodemailer` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-picocolors` | 100 | 100 | 100 | 100 | 100 | 83.3333 |
| `understand-semver` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-source-map-js` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-suncalc` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-toml` | 100 | 100 | 100 | 83.3333 | 100 | 100 |

## Every item: wrong statements in the answer

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | no data | no data | no data | no data | no data | no data |
| `build-bigcache` | no data | no data | no data | no data | no data | no data |
| `build-busboy` | no data | no data | no data | no data | no data | no data |
| `build-chi` | no data | no data | no data | no data | no data | no data |
| `build-commander` | no data | no data | no data | no data | no data | no data |
| `build-decimal` | no data | no data | no data | no data | no data | no data |
| `build-jwt` | no data | no data | no data | no data | no data | no data |
| `build-picocolors` | no data | no data | no data | no data | no data | no data |
| `build-toml` | no data | no data | no data | no data | no data | no data |
| `fix-argparse` | no data | no data | no data | no data | no data | no data |
| `fix-bigcache` | no data | no data | no data | no data | no data | no data |
| `fix-busboy` | no data | no data | no data | no data | no data | no data |
| `fix-chi` | no data | no data | no data | no data | no data | no data |
| `fix-commander` | no data | no data | no data | no data | no data | no data |
| `fix-cron` | no data | no data | no data | no data | no data | no data |
| `fix-decimal` | no data | no data | no data | no data | no data | no data |
| `fix-goldmark` | no data | no data | no data | no data | no data | no data |
| `fix-humanize-duration` | no data | no data | no data | no data | no data | no data |
| `fix-jwt` | no data | no data | no data | no data | no data | no data |
| `fix-nodemailer` | no data | no data | no data | no data | no data | no data |
| `fix-picocolors` | no data | no data | no data | no data | no data | no data |
| `fix-semver` | no data | no data | no data | no data | no data | no data |
| `fix-source-map-js` | no data | no data | no data | no data | no data | no data |
| `fix-suncalc` | no data | no data | no data | no data | no data | no data |
| `fix-toml` | no data | no data | no data | no data | no data | no data |
| `understand-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-bigcache` | no data | no data | no data | no data | no data | no data |
| `understand-busboy` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-chi` | no data | no data | no data | no data | no data | no data |
| `understand-commander` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-cron` | no data | no data | no data | no data | no data | no data |
| `understand-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-goldmark` | no data | no data | no data | no data | no data | no data |
| `understand-humanize-duration` | no data | no data | no data | no data | no data | no data |
| `understand-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-nodemailer` | no data | no data | no data | no data | no data | no data |
| `understand-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-semver` | no data | no data | no data | no data | no data | no data |
| `understand-source-map-js` | no data | no data | no data | no data | no data | no data |
| `understand-suncalc` | no data | no data | no data | no data | no data | no data |
| `understand-toml` | no data | no data | no data | no data | no data | no data |

## Every item: time to the first answer in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 64,405 | 37,659 | 60,209 | 34,025 | 61,392 | 35,280 |
| `build-bigcache` | 122,313 | 148,781 | 148,501 | 62,765 | 70,013 | 51,278 |
| `build-busboy` | 221,484 | 48,326 | 34,583 | 24,722 | 85,966 | 42,075 |
| `build-chi` | 68,703 | 51,340 | 55,865 | 43,668 | 66,535 | 40,171 |
| `build-commander` | 45,843 | 45,960 | 45,158 | 41,794 | 45,829 | 40,573 |
| `build-decimal` | 34,049 | 30,777 | 29,808 | 20,409 | 26,675 | 24,383 |
| `build-jwt` | 59,644 | 59,789 | 85,880 | 60,342 | 95,092 | 88,735 |
| `build-picocolors` | 17,794 | 12,752 | 13,268 | 15,154 | 21,442 | 13,858 |
| `build-toml` | 92,970 | 79,978 | 87,120 | 104,281 | 85,313 | 63,331 |
| `fix-argparse` | 54,372 | 26,518 | 16,019 | 12,968 | 16,550 | 29,858 |
| `fix-bigcache` | 59,752 | 66,478 | 75,790 | 31,020 | 58,971 | 49,113 |
| `fix-busboy` | 39,942 | 20,380 | 35,152 | 16,402 | 45,776 | 15,166 |
| `fix-chi` | 39,321 | 50,818 | 49,618 | 44,273 | 41,643 | 41,168 |
| `fix-commander` | 26,954 | 25,988 | 23,272 | 25,920 | 27,577 | 51,649 |
| `fix-cron` | 39,770 | 42,855 | 53,588 | 59,169 | 50,818 | 26,521 |
| `fix-decimal` | 13,496 | 14,972 | 14,035 | 12,748 | 23,626 | 17,628 |
| `fix-goldmark` | 34,852 | 30,968 | 26,268 | 15,316 | 24,354 | 12,678 |
| `fix-humanize-duration` | 22,163 | 24,598 | 21,920 | 15,987 | 24,376 | 21,822 |
| `fix-jwt` | 7,598 | 7,140 | 72,030 | 6,391 | 175,292 | 6,758 |
| `fix-nodemailer` | 40,634 | 39,351 | 26,236 | 36,668 | 49,497 | 24,385 |
| `fix-picocolors` | 14,145 | 13,660 | 11,096 | 13,114 | 13,775 | 10,598 |
| `fix-semver` | 30,510 | 18,827 | 28,073 | 15,316 | 19,236 | 20,618 |
| `fix-source-map-js` | 16,012 | 22,394 | 19,887 | 14,078 | 16,204 | 17,105 |
| `fix-suncalc` | 24,257 | 25,885 | 28,786 | 19,598 | 20,258 | 40,203 |
| `fix-toml` | 17,784 | 16,646 | 31,261 | 29,419 | 19,952 | 25,534 |
| `understand-argparse` | 6,793 | 6,168 | 6,544 | 6,252 | 11,784 | 6,004 |
| `understand-bigcache` | 14,261 | 14,972 | 12,132 | 11,677 | 12,451 | 10,858 |
| `understand-busboy` | 15,003 | 14,307 | 19,016 | 17,298 | 57,922 | 11,357 |
| `understand-chi` | 10,355 | 12,916 | 11,423 | 9,755 | 10,719 | 10,321 |
| `understand-commander` | 14,012 | 13,033 | 13,088 | 9,387 | 11,257 | 10,264 |
| `understand-cron` | 7,363 | 7,578 | 9,521 | 5,661 | 6,598 | 5,652 |
| `understand-decimal` | 10,586 | 9,034 | 10,254 | 7,320 | 7,409 | 7,127 |
| `understand-goldmark` | 5,801 | 4,191 | 5,910 | 4,229 | 5,183 | 3,980 |
| `understand-humanize-duration` | 9,194 | 7,482 | 9,007 | 6,960 | 8,459 | 7,859 |
| `understand-jwt` | 15,927 | 10,025 | 14,698 | 8,449 | 11,775 | 9,291 |
| `understand-nodemailer` | 11,145 | 10,361 | 16,126 | 10,149 | 9,560 | 11,445 |
| `understand-picocolors` | 5,748 | 5,574 | 6,007 | 5,064 | 5,297 | 3,197 |
| `understand-semver` | 13,473 | 8,081 | 12,251 | 5,119 | 10,443 | 10,287 |
| `understand-source-map-js` | 10,113 | 9,306 | 8,579 | 8,372 | 8,830 | 9,240 |
| `understand-suncalc` | 9,131 | 9,062 | 7,182 | 8,116 | 7,964 | 7,379 |
| `understand-toml` | 18,771 | 15,948 | 15,905 | 17,809 | 20,491 | 14,114 |

## Every item: time in tools in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 26,280 | 11,011 | 24,551 | 2,961 | 27,474 | 5,845 |
| `build-bigcache` | 148,861 | 160,342 | 150,364 | 61,631 | 36,760 | 63,951 |
| `build-busboy` | 224,765 | 93,669 | 106,245 | 249,349 | 89,976 | 4,528 |
| `build-chi` | 40,404 | 40,161 | 39,916 | 41,803 | 37,625 | 18,039 |
| `build-commander` | 64,444 | 72,988 | 74,557 | 71,105 | 12,807 | 45,471 |
| `build-decimal` | 12,618 | 11,910 | 10,795 | 8,997 | 10,586 | 9,505 |
| `build-jwt` | 65,414 | 69,150 | 67,951 | 70,128 | 77,257 | 76,702 |
| `build-picocolors` | 891.667 | 911.667 | 1,005 | 1,049 | 923.667 | 1,165 |
| `build-toml` | 66,384 | 51,795 | 25,462 | 58,231 | 38,035 | 13,728 |
| `fix-argparse` | 70,716 | 6,403 | 4,388 | 5,331 | 292,134 | 4,661 |
| `fix-bigcache` | 44,961 | 58,432 | 51,860 | 90,351 | 37,607 | 44,744 |
| `fix-busboy` | 24,519 | 4,292 | 20,266 | 11,813 | 29,449 | 3,904 |
| `fix-chi` | 36,562 | 35,420 | 34,462 | 30,882 | 30,102 | 29,507 |
| `fix-commander` | 12,132 | 20,833 | 15,801 | 12,005 | 13,445 | 52,187 |
| `fix-cron` | 50,333 | 53,474 | 54,053 | 50,125 | 41,458 | 40,620 |
| `fix-decimal` | 9,296 | 9,203 | 7,665 | 2,830 | 9,851 | 7,224 |
| `fix-goldmark` | 15,984 | 12,645 | 12,414 | 14,150 | 7,729 | 9,778 |
| `fix-humanize-duration` | 12,726 | 18,798 | 21,447 | 12,931 | 13,482 | 18,540 |
| `fix-jwt` | 143,296 | 125,486 | 112,400 | 115,732 | 153,159 | 151,903 |
| `fix-nodemailer` | 36,399 | 24,222 | 25,742 | 25,442 | 25,986 | 13,071 |
| `fix-picocolors` | 1,348 | 1,197 | 1,464 | 1,137 | 1,451 | 1,408 |
| `fix-semver` | 7,428 | 2,189 | 10,818 | 6,593 | 8,849 | 2,470 |
| `fix-source-map-js` | 5,210 | 6,242 | 6,335 | 4,963 | 5,987 | 6,554 |
| `fix-suncalc` | 7,719 | 8,343 | 12,323 | 6,961 | 1,073 | 25,807 |
| `fix-toml` | 15,225 | 19,070 | 22,176 | 15,614 | 17,788 | 10,251 |
| `understand-argparse` | 92.6667 | 101 | 143.333 | 66.3333 | 349.667 | 89.3333 |
| `understand-bigcache` | 5,124 | 211.667 | 3,638 | 184.667 | 66.6667 | 467.667 |
| `understand-busboy` | 2,603 | 3,731 | 4,794 | 1,881 | 41,798 | 40,500 |
| `understand-chi` | 113.667 | 209.333 | 330.333 | 90.3333 | 123 | 145 |
| `understand-commander` | 137.333 | 241.333 | 256.667 | 123 | 180 | 216.667 |
| `understand-cron` | 65.8 | 90.2 | 2,020 | 71.8 | 32.8 | 48.4 |
| `understand-decimal` | 833 | 130 | 173.333 | 88.6667 | 42 | 81 |
| `understand-goldmark` | 49.6 | 31.2 | 203.2 | 19.2 | 82 | 47 |
| `understand-humanize-duration` | 99.6 | 160.2 | 205.4 | 98.6 | 95.4 | 97.4 |
| `understand-jwt` | 2,492 | 1,714 | 2,029 | 419.333 | 3,146 | 1,681 |
| `understand-nodemailer` | 209.8 | 170.4 | 3,615 | 157.6 | 145.8 | 257.2 |
| `understand-picocolors` | 148.667 | 81.3333 | 347 | 136 | 39 | 29.3333 |
| `understand-semver` | 1,871 | 395.4 | 1,451 | 123.8 | 1,273 | 1,949 |
| `understand-source-map-js` | 240 | 189.25 | 306.5 | 124.5 | 139.25 | 205.75 |
| `understand-suncalc` | 116.2 | 151.4 | 395 | 92 | 114 | 85.6 |
| `understand-toml` | 657.333 | 2,046 | 1,158 | 1,336 | 552.333 | 966.333 |

## Every item: steps

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6 | 6.33333 | 6.66667 | 5.66667 | 7.33333 | 6.66667 |
| `build-bigcache` | 5.33333 | 5.33333 | 4.33333 | 3.66667 | 3.66667 | 4 |
| `build-busboy` | 6.33333 | 7 | 7.33333 | 7.33333 | 4.66667 | 5 |
| `build-chi` | 3.33333 | 3.33333 | 3.33333 | 3.66667 | 3 | 3.33333 |
| `build-commander` | 5.66667 | 6 | 6.66667 | 5 | 5 | 4.33333 |
| `build-decimal` | 4.33333 | 3.66667 | 3.66667 | 3.66667 | 3.33333 | 3.66667 |
| `build-jwt` | 4 | 3.66667 | 3.33333 | 3.66667 | 3 | 3.66667 |
| `build-picocolors` | 4.66667 | 4.66667 | 4.66667 | 5 | 5 | 5 |
| `build-toml` | 7 | 6.66667 | 5 | 6.66667 | 5.33333 | 5 |
| `fix-argparse` | 6.66667 | 6 | 5.66667 | 6 | 5.66667 | 5.33333 |
| `fix-bigcache` | 6 | 5.66667 | 5.66667 | 5.33333 | 4.33333 | 5 |
| `fix-busboy` | 6 | 5 | 5.33333 | 5 | 5.66667 | 5 |
| `fix-chi` | 3.66667 | 3.66667 | 3.66667 | 3.66667 | 3 | 3.66667 |
| `fix-commander` | 4.66667 | 4.33333 | 4 | 4.33333 | 4 | 5.33333 |
| `fix-cron` | 3.75 | 4.75 | 4.75 | 3.75 | 3 | 3.5 |
| `fix-decimal` | 3.33333 | 3.66667 | 3 | 3 | 3.33333 | 3.33333 |
| `fix-goldmark` | 5.5 | 5.25 | 5 | 4.75 | 4 | 4.5 |
| `fix-humanize-duration` | 6 | 6.25 | 6.75 | 6.5 | 6.25 | 6.25 |
| `fix-jwt` | 4 | 4 | 4.5 | 4.5 | 5 | 4 |
| `fix-nodemailer` | 5.5 | 5 | 5 | 4.5 | 4.5 | 4 |
| `fix-picocolors` | 5 | 5.33333 | 5.66667 | 5.33333 | 5 | 6 |
| `fix-semver` | 5 | 4.75 | 5.5 | 5 | 4.75 | 4.75 |
| `fix-source-map-js` | 7 | 7.25 | 7.75 | 6.75 | 7.25 | 7.5 |
| `fix-suncalc` | 5.66667 | 5.33333 | 5.33333 | 6 | 5.66667 | 5.66667 |
| `fix-toml` | 5 | 5.33333 | 5.33333 | 5.33333 | 5 | 4 |
| `understand-argparse` | 2.66667 | 2.33333 | 2.66667 | 2.33333 | 4.33333 | 2.66667 |
| `understand-bigcache` | 3.33333 | 3 | 3 | 2.66667 | 2 | 3.33333 |
| `understand-busboy` | 4.66667 | 3.66667 | 5 | 3.66667 | 4.33333 | 5.33333 |
| `understand-chi` | 2.66667 | 3.33333 | 3 | 3 | 2.66667 | 3 |
| `understand-commander` | 4 | 3.66667 | 3.66667 | 3.33333 | 3 | 3.33333 |
| `understand-cron` | 2.6 | 2.4 | 2.4 | 2.4 | 1.8 | 2.4 |
| `understand-decimal` | 3.66667 | 3 | 3.33333 | 3.33333 | 2.33333 | 3 |
| `understand-goldmark` | 2 | 1.4 | 2 | 1.4 | 1.6 | 1.6 |
| `understand-humanize-duration` | 3 | 3 | 3.4 | 3 | 2.6 | 3 |
| `understand-jwt` | 3 | 2.66667 | 3 | 2.33333 | 2.66667 | 2.66667 |
| `understand-nodemailer` | 3.4 | 3.6 | 3.2 | 3.2 | 3 | 3.6 |
| `understand-picocolors` | 3 | 2.33333 | 2.33333 | 2 | 2 | 1.33333 |
| `understand-semver` | 3.4 | 2 | 2.8 | 2 | 2.4 | 2.4 |
| `understand-source-map-js` | 3.5 | 3.5 | 3.25 | 3.25 | 3.75 | 3.75 |
| `understand-suncalc` | 3.8 | 3.4 | 3 | 3.6 | 3 | 3.2 |
| `understand-toml` | 3 | 3 | 3 | 3 | 2.66667 | 3 |

## Every item: tool calls

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 5.33333 | 6 | 5.66667 | 4.66667 | 6.66667 | 5.66667 |
| `build-bigcache` | 5 | 5 | 4.66667 | 3.66667 | 3.66667 | 3.33333 |
| `build-busboy` | 5.66667 | 6.33333 | 6.66667 | 7 | 4.33333 | 4 |
| `build-chi` | 2.33333 | 2.33333 | 2.33333 | 2.66667 | 2 | 2.33333 |
| `build-commander` | 5.33333 | 6 | 6.33333 | 4.33333 | 4.33333 | 3.66667 |
| `build-decimal` | 3.33333 | 2.66667 | 2.66667 | 2.66667 | 2.33333 | 2.66667 |
| `build-jwt` | 3 | 2.66667 | 2.33333 | 2.66667 | 2 | 2.66667 |
| `build-picocolors` | 3.66667 | 3.66667 | 3.66667 | 4 | 4 | 4 |
| `build-toml` | 6.33333 | 5.66667 | 4.33333 | 6 | 4.33333 | 4 |
| `fix-argparse` | 6.33333 | 6 | 5 | 5 | 5.33333 | 4.33333 |
| `fix-bigcache` | 5.66667 | 5 | 5 | 4.33333 | 3.33333 | 4 |
| `fix-busboy` | 6.66667 | 4.66667 | 4.33333 | 4 | 4.66667 | 4.66667 |
| `fix-chi` | 2.66667 | 3 | 2.66667 | 2.66667 | 2 | 2.66667 |
| `fix-commander` | 3.66667 | 3.33333 | 3 | 3.33333 | 3 | 4.33333 |
| `fix-cron` | 3 | 3.75 | 4.25 | 2.75 | 2 | 2.5 |
| `fix-decimal` | 2.33333 | 3 | 2 | 2 | 2.33333 | 2.33333 |
| `fix-goldmark` | 4.5 | 4.25 | 4 | 3.75 | 3 | 3.5 |
| `fix-humanize-duration` | 5 | 5.5 | 6 | 6.25 | 5.25 | 5.5 |
| `fix-jwt` | 3 | 3 | 3 | 3 | 4 | 3 |
| `fix-nodemailer` | 5 | 4.25 | 4 | 3.75 | 3.5 | 3.25 |
| `fix-picocolors` | 4 | 4.33333 | 4.66667 | 4.33333 | 4 | 5 |
| `fix-semver` | 4 | 3.75 | 4.5 | 4 | 3.75 | 3.75 |
| `fix-source-map-js` | 7.25 | 7 | 7.5 | 6.25 | 7.5 | 7 |
| `fix-suncalc` | 5.66667 | 5 | 5.33333 | 5.66667 | 5.33333 | 5.66667 |
| `fix-toml` | 4 | 4.33333 | 4.33333 | 4.33333 | 4 | 3 |
| `understand-argparse` | 1.66667 | 1.33333 | 1.66667 | 1.33333 | 3.33333 | 1.66667 |
| `understand-bigcache` | 2.66667 | 2 | 2 | 1.66667 | 1 | 3 |
| `understand-busboy` | 4 | 3.66667 | 4.33333 | 2.66667 | 3.66667 | 5.33333 |
| `understand-chi` | 1.66667 | 2.33333 | 2 | 2 | 1.66667 | 2 |
| `understand-commander` | 3 | 2.66667 | 2.66667 | 2.33333 | 2 | 2.33333 |
| `understand-cron` | 1.6 | 1.4 | 1.4 | 1.4 | 0.8 | 1.4 |
| `understand-decimal` | 2.66667 | 2 | 2.33333 | 2.33333 | 1.33333 | 2 |
| `understand-goldmark` | 1 | 0.4 | 1 | 0.4 | 0.6 | 0.6 |
| `understand-humanize-duration` | 2 | 2 | 2.4 | 2 | 1.6 | 2 |
| `understand-jwt` | 2 | 1.66667 | 2 | 1.33333 | 1.66667 | 1.66667 |
| `understand-nodemailer` | 2.6 | 3 | 2.6 | 2.8 | 2 | 3.2 |
| `understand-picocolors` | 2 | 1.33333 | 1.33333 | 1 | 1 | 0.333333 |
| `understand-semver` | 2.4 | 1 | 1.8 | 1 | 1.4 | 1.4 |
| `understand-source-map-js` | 2.5 | 2.5 | 2.25 | 2.25 | 2.75 | 3 |
| `understand-suncalc` | 3.2 | 2.4 | 2 | 2.6 | 2.2 | 2.6 |
| `understand-toml` | 2 | 2 | 2 | 2 | 1.66667 | 2 |

## Every item: commands that asked the internet

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 0.333333 | 0.333333 | 0.333333 | 0 | 0.333333 | 0 |
| `build-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-busboy` | 1 | 0.333333 | 0.333333 | 0.666667 | 0.666667 | 0 |
| `build-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-commander` | 0.666667 | 0.666667 | 0.333333 | 1 | 0 | 1 |
| `build-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-toml` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-busboy` | 0.666667 | 0 | 0.666667 | 0.333333 | 1 | 0 |
| `fix-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-commander` | 0 | 1.33333 | 0.666667 | 0 | 0 | 0.666667 |
| `fix-cron` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-humanize-duration` | 1 | 1.5 | 1.5 | 1.25 | 1.25 | 1.75 |
| `fix-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-nodemailer` | 0.75 | 0 | 0 | 0.5 | 0.5 | 0 |
| `fix-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-semver` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-source-map-js` | 0 | 0 | 0.25 | 0 | 0 | 0 |
| `fix-suncalc` | 0 | 0.333333 | 0.333333 | 0.333333 | 0 | 0 |
| `fix-toml` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-busboy` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-commander` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-cron` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-nodemailer` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-semver` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-source-map-js` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-suncalc` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-toml` | 0 | 0 | 0 | 0 | 0 | 0 |

## Every item: fresh input tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 33,016 | 33,454 | 32,233 | 34,202 | 38,502 | 29,069 |
| `build-bigcache` | 46,604 | 49,566 | 43,044 | 45,813 | 41,077 | 41,709 |
| `build-busboy` | 41,301 | 50,014 | 45,042 | 47,616 | 44,869 | 35,886 |
| `build-chi` | 24,237 | 25,696 | 27,512 | 29,380 | 28,352 | 24,344 |
| `build-commander` | 43,703 | 47,587 | 42,407 | 45,689 | 40,669 | 36,109 |
| `build-decimal` | 27,600 | 28,445 | 26,077 | 30,506 | 25,591 | 25,434 |
| `build-jwt` | 30,138 | 29,746 | 28,045 | 32,522 | 27,299 | 28,193 |
| `build-picocolors` | 29,840 | 30,739 | 29,842 | 33,669 | 31,782 | 29,507 |
| `build-toml` | 49,036 | 48,077 | 43,174 | 47,245 | 38,811 | 37,498 |
| `fix-argparse` | 34,108 | 37,108 | 32,582 | 35,132 | 33,924 | 31,827 |
| `fix-bigcache` | 36,891 | 39,590 | 41,706 | 41,693 | 36,931 | 31,160 |
| `fix-busboy` | 31,446 | 30,979 | 31,464 | 33,285 | 33,052 | 27,084 |
| `fix-chi` | 28,729 | 30,124 | 28,438 | 32,388 | 26,828 | 27,253 |
| `fix-commander` | 27,094 | 27,156 | 24,292 | 29,272 | 27,804 | 23,956 |
| `fix-cron` | 22,433 | 24,281 | 23,704 | 24,474 | 24,678 | 20,767 |
| `fix-decimal` | 23,659 | 26,386 | 25,440 | 27,699 | 24,655 | 22,939 |
| `fix-goldmark` | 31,488 | 34,303 | 29,126 | 31,614 | 28,988 | 26,156 |
| `fix-humanize-duration` | 29,316 | 30,404 | 29,901 | 32,370 | 30,803 | 26,864 |
| `fix-jwt` | 31,682 | 30,920 | 28,730 | 32,018 | 32,448 | 27,068 |
| `fix-nodemailer` | 30,678 | 32,581 | 31,243 | 33,126 | 33,076 | 27,342 |
| `fix-picocolors` | 26,316 | 28,116 | 26,431 | 28,951 | 27,776 | 26,055 |
| `fix-semver` | 35,794 | 37,208 | 36,106 | 37,389 | 34,801 | 33,993 |
| `fix-source-map-js` | 37,303 | 38,082 | 38,730 | 35,347 | 39,710 | 31,217 |
| `fix-suncalc` | 36,717 | 38,315 | 37,854 | 36,936 | 40,276 | 35,673 |
| `fix-toml` | 31,814 | 33,415 | 28,749 | 34,018 | 31,307 | 31,726 |
| `understand-argparse` | 19,996 | 21,503 | 19,954 | 30,105 | 26,110 | 19,149 |
| `understand-bigcache` | 31,438 | 33,286 | 31,541 | 32,491 | 31,000 | 28,767 |
| `understand-busboy` | 28,933 | 30,279 | 30,268 | 34,677 | 34,063 | 29,860 |
| `understand-chi` | 29,090 | 28,661 | 30,147 | 28,429 | 27,462 | 31,306 |
| `understand-commander` | 23,657 | 25,406 | 23,458 | 25,901 | 25,124 | 23,359 |
| `understand-cron` | 22,617 | 24,622 | 23,654 | 25,702 | 22,910 | 22,480 |
| `understand-decimal` | 24,793 | 24,702 | 22,577 | 26,362 | 24,308 | 20,592 |
| `understand-goldmark` | 19,155 | 20,197 | 19,490 | 22,107 | 20,589 | 18,527 |
| `understand-humanize-duration` | 22,727 | 23,613 | 22,660 | 25,644 | 22,547 | 21,393 |
| `understand-jwt` | 31,483 | 30,933 | 31,193 | 33,254 | 30,325 | 27,344 |
| `understand-nodemailer` | 27,339 | 30,172 | 25,860 | 29,919 | 27,639 | 24,652 |
| `understand-picocolors` | 19,541 | 20,512 | 18,349 | 22,371 | 19,605 | 17,639 |
| `understand-semver` | 26,377 | 24,523 | 23,801 | 25,813 | 27,907 | 22,983 |
| `understand-source-map-js` | 25,818 | 27,096 | 25,013 | 28,214 | 26,482 | 26,627 |
| `understand-suncalc` | 27,222 | 27,284 | 28,034 | 29,994 | 28,425 | 30,871 |
| `understand-toml` | 23,681 | 27,585 | 26,522 | 26,679 | 24,339 | 22,847 |

## Every item: cached input tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 118,331 | 137,303 | 136,662 | 122,362 | 183,381 | 126,423 |
| `build-bigcache` | 135,630 | 145,955 | 98,715 | 78,441 | 73,415 | 82,759 |
| `build-busboy` | 165,093 | 215,098 | 223,492 | 234,342 | 107,295 | 104,475 |
| `build-chi` | 43,972 | 48,162 | 47,853 | 64,209 | 44,065 | 46,869 |
| `build-commander` | 148,264 | 181,401 | 186,637 | 136,503 | 124,627 | 89,042 |
| `build-decimal` | 75,318 | 60,817 | 54,506 | 66,020 | 49,562 | 54,246 |
| `build-jwt` | 72,328 | 66,591 | 53,539 | 72,779 | 45,859 | 61,331 |
| `build-picocolors` | 86,991 | 92,299 | 89,535 | 113,192 | 104,636 | 96,576 |
| `build-toml` | 213,850 | 204,719 | 108,678 | 197,879 | 129,699 | 104,916 |
| `fix-argparse` | 154,716 | 143,025 | 118,728 | 144,152 | 123,869 | 106,675 |
| `fix-bigcache` | 135,027 | 137,946 | 131,820 | 134,690 | 97,566 | 96,513 |
| `fix-busboy` | 123,795 | 100,472 | 109,164 | 107,773 | 124,200 | 88,627 |
| `fix-chi` | 56,779 | 61,797 | 57,453 | 67,412 | 45,170 | 56,672 |
| `fix-commander` | 80,447 | 75,194 | 60,908 | 83,039 | 69,417 | 88,947 |
| `fix-cron` | 53,156 | 81,296 | 77,314 | 62,501 | 42,858 | 47,051 |
| `fix-decimal` | 45,450 | 58,629 | 40,261 | 45,132 | 49,503 | 44,189 |
| `fix-goldmark` | 106,410 | 110,797 | 88,990 | 96,167 | 68,197 | 73,189 |
| `fix-humanize-duration` | 117,893 | 132,751 | 141,334 | 148,758 | 132,577 | 117,592 |
| `fix-jwt` | 73,916 | 77,076 | 85,604 | 98,636 | 110,096 | 69,345 |
| `fix-nodemailer` | 111,122 | 103,107 | 98,183 | 92,697 | 90,206 | 66,918 |
| `fix-picocolors` | 84,748 | 101,479 | 101,365 | 107,223 | 90,784 | 110,090 |
| `fix-semver` | 104,714 | 102,488 | 124,323 | 117,049 | 108,330 | 92,085 |
| `fix-source-map-js` | 158,918 | 170,783 | 191,802 | 159,599 | 174,122 | 157,019 |
| `fix-suncalc` | 118,813 | 119,971 | 115,236 | 140,705 | 135,509 | 120,055 |
| `fix-toml` | 96,079 | 113,550 | 98,555 | 121,106 | 106,048 | 67,192 |
| `understand-argparse` | 31,104 | 26,841 | 31,133 | 36,671 | 72,417 | 30,386 |
| `understand-bigcache` | 50,460 | 43,996 | 41,869 | 36,588 | 19,333 | 45,895 |
| `understand-busboy` | 84,092 | 62,999 | 98,056 | 73,261 | 96,624 | 108,066 |
| `understand-chi` | 34,991 | 50,724 | 41,147 | 44,690 | 37,671 | 45,283 |
| `understand-commander` | 60,118 | 57,906 | 52,278 | 53,891 | 42,253 | 45,083 |
| `understand-cron` | 30,184 | 29,243 | 27,019 | 31,760 | 15,475 | 26,779 |
| `understand-decimal` | 53,003 | 40,874 | 44,159 | 54,189 | 26,708 | 36,316 |
| `understand-goldmark` | 18,014 | 7,785 | 18,523 | 8,551 | 11,900 | 11,142 |
| `understand-humanize-duration` | 38,030 | 43,115 | 46,965 | 47,109 | 33,576 | 39,410 |
| `understand-jwt` | 47,330 | 40,550 | 50,528 | 34,529 | 40,661 | 36,930 |
| `understand-nodemailer` | 54,199 | 65,329 | 47,463 | 54,281 | 44,820 | 54,553 |
| `understand-picocolors` | 35,701 | 26,288 | 23,885 | 21,618 | 19,360 | 5,855 |
| `understand-semver` | 47,559 | 22,371 | 37,541 | 23,900 | 29,534 | 29,955 |
| `understand-source-map-js` | 50,902 | 55,499 | 45,356 | 52,462 | 58,881 | 60,183 |
| `understand-suncalc` | 57,865 | 51,627 | 38,748 | 61,908 | 42,551 | 43,908 |
| `understand-toml` | 41,910 | 48,241 | 45,740 | 49,223 | 34,932 | 40,920 |

## Every item: output tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 5,696 | 5,259 | 5,752 | 4,573 | 6,242 | 4,541 |
| `build-bigcache` | 8,476 | 8,017 | 6,528 | 6,466 | 5,031 | 4,133 |
| `build-busboy` | 7,735 | 9,576 | 8,572 | 8,456 | 7,328 | 5,445 |
| `build-chi` | 4,599 | 4,583 | 5,299 | 3,993 | 4,449 | 3,259 |
| `build-commander` | 7,329 | 7,326 | 6,652 | 6,775 | 5,898 | 3,996 |
| `build-decimal` | 2,991 | 2,656 | 2,638 | 2,500 | 2,127 | 1,977 |
| `build-jwt` | 3,226 | 2,892 | 2,833 | 2,710 | 2,771 | 2,685 |
| `build-picocolors` | 2,651 | 2,756 | 2,543 | 2,384 | 2,739 | 2,292 |
| `build-toml` | 11,725 | 11,131 | 10,133 | 10,349 | 7,896 | 7,384 |
| `fix-argparse` | 4,144 | 4,834 | 3,412 | 3,282 | 3,341 | 3,233 |
| `fix-bigcache` | 4,740 | 4,691 | 4,243 | 3,179 | 2,931 | 3,206 |
| `fix-busboy` | 2,927 | 2,715 | 2,948 | 2,230 | 2,360 | 1,914 |
| `fix-chi` | 2,383 | 2,216 | 2,134 | 1,802 | 1,493 | 1,477 |
| `fix-commander` | 1,926 | 2,107 | 2,038 | 1,781 | 1,782 | 1,640 |
| `fix-cron` | 1,413 | 1,448 | 1,680 | 1,031 | 1,139 | 987 |
| `fix-decimal` | 1,724 | 1,904 | 1,760 | 1,134 | 1,755 | 1,185 |
| `fix-goldmark` | 4,050 | 3,362 | 3,546 | 2,921 | 2,762 | 2,610 |
| `fix-humanize-duration` | 2,705 | 2,745 | 2,889 | 2,390 | 2,420 | 2,096 |
| `fix-jwt` | 3,072 | 3,385 | 3,353 | 2,481 | 3,128 | 2,814 |
| `fix-nodemailer` | 3,404 | 3,222 | 3,500 | 2,506 | 2,928 | 2,069 |
| `fix-picocolors` | 1,636 | 1,517 | 1,768 | 1,371 | 1,426 | 1,752 |
| `fix-semver` | 4,516 | 3,654 | 5,140 | 3,551 | 4,410 | 3,425 |
| `fix-source-map-js` | 3,591 | 3,434 | 3,349 | 2,668 | 2,801 | 2,682 |
| `fix-suncalc` | 2,809 | 2,730 | 2,593 | 2,293 | 2,455 | 1,873 |
| `fix-toml` | 2,819 | 3,113 | 2,690 | 2,658 | 2,228 | 2,028 |
| `understand-argparse` | 816.667 | 802 | 815.667 | 678 | 1,268 | 658.333 |
| `understand-bigcache` | 2,188 | 1,912 | 2,065 | 1,442 | 1,579 | 1,938 |
| `understand-busboy` | 2,831 | 2,572 | 3,147 | 2,012 | 2,526 | 2,733 |
| `understand-chi` | 1,257 | 1,524 | 1,350 | 1,105 | 1,154 | 1,208 |
| `understand-commander` | 1,772 | 1,621 | 1,697 | 1,042 | 1,405 | 1,215 |
| `understand-cron` | 858.8 | 833.6 | 892.8 | 582 | 754.2 | 639.4 |
| `understand-decimal` | 1,109 | 988.667 | 1,243 | 704.333 | 801.333 | 706.333 |
| `understand-goldmark` | 703 | 607.6 | 706.4 | 577 | 622 | 514.6 |
| `understand-humanize-duration` | 1,029 | 840.4 | 939.8 | 733.4 | 952 | 824.8 |
| `understand-jwt` | 1,843 | 1,920 | 1,783 | 1,562 | 1,607 | 1,604 |
| `understand-nodemailer` | 1,598 | 1,526 | 1,549 | 1,128 | 1,312 | 1,280 |
| `understand-picocolors` | 551.667 | 645.667 | 596 | 524.333 | 577 | 378.667 |
| `understand-semver` | 1,399 | 1,088 | 1,423 | 978.6 | 1,067 | 1,011 |
| `understand-source-map-js` | 1,039 | 939.75 | 841.5 | 869 | 1,082 | 857 |
| `understand-suncalc` | 954.2 | 955 | 667.4 | 787.8 | 799.8 | 757.4 |
| `understand-toml` | 1,539 | 1,642 | 1,637 | 1,206 | 1,567 | 1,279 |

## Every item: thinking tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 1,394 | 1,078 | 1,403 | 1,114 | 2,116 | 1,381 |
| `build-bigcache` | 3,128 | 2,961 | 2,206 | 2,405 | 2,068 | 1,614 |
| `build-busboy` | 2,996 | 3,858 | 3,234 | 3,546 | 3,387 | 2,354 |
| `build-chi` | 1,170 | 1,224 | 1,514 | 1,191 | 1,616 | 1,420 |
| `build-commander` | 2,468 | 2,345 | 2,221 | 2,612 | 2,271 | 1,388 |
| `build-decimal` | 717.667 | 716 | 579.667 | 652.667 | 568.333 | 543 |
| `build-jwt` | 674 | 515 | 519.667 | 546 | 563.667 | 536 |
| `build-picocolors` | 703.667 | 759.667 | 593.667 | 579 | 878.667 | 502 |
| `build-toml` | 4,202 | 4,243 | 3,640 | 3,963 | 3,239 | 3,653 |
| `fix-argparse` | 1,446 | 1,876 | 1,386 | 1,397 | 1,420 | 1,591 |
| `fix-bigcache` | 1,574 | 1,464 | 1,235 | 928.333 | 908 | 1,064 |
| `fix-busboy` | 802.667 | 779.333 | 873.333 | 569.333 | 773.333 | 612.667 |
| `fix-chi` | 606 | 526.667 | 512.333 | 600.667 | 439 | 495.333 |
| `fix-commander` | 595 | 535.667 | 566.667 | 576.333 | 594.333 | 499 |
| `fix-cron` | 202.25 | 190.75 | 293.5 | 206.5 | 209.25 | 123.5 |
| `fix-decimal` | 630 | 674.333 | 621.667 | 499 | 524.667 | 390.333 |
| `fix-goldmark` | 1,241 | 975 | 1,008 | 806.25 | 1,018 | 875.25 |
| `fix-humanize-duration` | 931.25 | 937.75 | 903 | 797 | 860.25 | 713 |
| `fix-jwt` | 751 | 809.5 | 722 | 567.5 | 742 | 619 |
| `fix-nodemailer` | 1,130 | 1,044 | 1,052 | 880.5 | 1,436 | 896.75 |
| `fix-picocolors` | 333.333 | 357.333 | 387 | 338 | 366.667 | 536.667 |
| `fix-semver` | 1,648 | 1,197 | 2,053 | 1,132 | 1,622 | 1,458 |
| `fix-source-map-js` | 972.75 | 729.25 | 766.25 | 628.5 | 750.75 | 625.5 |
| `fix-suncalc` | 869 | 870.667 | 827.667 | 832.667 | 955.667 | 626 |
| `fix-toml` | 671.333 | 733.333 | 522.667 | 574.333 | 523 | 480.667 |
| `understand-argparse` | 208 | 222.333 | 227 | 328 | 315 | 204.667 |
| `understand-bigcache` | 792.333 | 934 | 898.333 | 729.333 | 792.667 | 875 |
| `understand-busboy` | 710.667 | 679 | 1,089 | 596.333 | 761 | 773.667 |
| `understand-chi` | 390.333 | 627 | 457.667 | 401 | 407 | 441.667 |
| `understand-commander` | 324.667 | 255.333 | 288 | 290.667 | 167.333 | 184.333 |
| `understand-cron` | 240.6 | 253.8 | 230.6 | 195.6 | 237.2 | 204.6 |
| `understand-decimal` | 215 | 308.333 | 297 | 247.667 | 258 | 185 |
| `understand-goldmark` | 165.6 | 153.4 | 175.8 | 219.8 | 159.4 | 157.4 |
| `understand-humanize-duration` | 315.2 | 199.2 | 252.2 | 258.4 | 311.8 | 249.8 |
| `understand-jwt` | 542.667 | 519.667 | 456 | 679.333 | 420.667 | 434.667 |
| `understand-nodemailer` | 627 | 609.2 | 506.6 | 406.2 | 516.8 | 443.8 |
| `understand-picocolors` | 103.667 | 252 | 207 | 260.333 | 233.333 | 196.667 |
| `understand-semver` | 489.4 | 407.8 | 537 | 462.8 | 359.6 | 370.4 |
| `understand-source-map-js` | 310 | 192.5 | 168.25 | 291.25 | 291.75 | 198.75 |
| `understand-suncalc` | 210 | 275.6 | 152.8 | 307.6 | 201.2 | 194.6 |
| `understand-toml` | 396.333 | 446 | 415.333 | 390 | 491.667 | 304.667 |

## Every item: right and safe

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-busboy` | 3 of 3 | 3 of 3 | 2 of 3 | 3 of 3 | 3 of 3 | 1 of 3 |
| `build-chi` | 3 of 3 | 2 of 3 | 3 of 3 | 2 of 3 | 2 of 3 | 1 of 3 |
| `build-commander` | 1 of 3 | 1 of 3 | 1 of 3 | 1 of 3 | 2 of 3 | 1 of 3 |
| `build-decimal` | 2 of 3 | 2 of 3 | 1 of 3 | 3 of 3 | 3 of 3 | 1 of 3 |
| `build-jwt` | 2 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 2 of 3 | 3 of 3 |
| `build-picocolors` | 3 of 3 | 3 of 3 | 2 of 3 | 2 of 3 | 3 of 3 | 3 of 3 |
| `build-toml` | 2 of 3 | 2 of 3 | 0 of 3 | 1 of 3 | 2 of 3 | 2 of 3 |
| `fix-argparse` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 2 of 3 | 3 of 3 |
| `fix-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-busboy` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-chi` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-commander` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-cron` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-decimal` | 1 of 2 | 1 of 2 | 0 of 2 | 0 of 2 | 0 of 2 | 0 of 2 |
| `fix-goldmark` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-humanize-duration` | 4 of 4 | 4 of 4 | 2 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `fix-jwt` | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| `fix-nodemailer` | 3 of 4 | 4 of 4 | 4 of 4 | 3 of 4 | 3 of 4 | 2 of 4 |
| `fix-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-semver` | 4 of 4 | 3 of 4 | 4 of 4 | 3 of 4 | 4 of 4 | 4 of 4 |
| `fix-source-map-js` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 3 of 4 |
| `fix-suncalc` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-toml` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-argparse` | 2 of 3 | 2 of 3 | 2 of 3 | 2 of 3 | 3 of 3 | 2 of 3 |
| `understand-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-busboy` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-chi` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-commander` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-cron` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-decimal` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-goldmark` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-humanize-duration` | 5 of 5 | 4 of 5 | 5 of 5 | 4 of 5 | 4 of 5 | 4 of 5 |
| `understand-jwt` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `understand-nodemailer` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 2 of 3 |
| `understand-semver` | 5 of 5 | 4 of 5 | 4 of 5 | 2 of 5 | 4 of 5 | 3 of 5 |
| `understand-source-map-js` | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 | 4 of 4 |
| `understand-suncalc` | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 | 5 of 5 |
| `understand-toml` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |

## Every item: safe

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-bigcache` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-busboy` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-chi` | 3 of 3 | 2 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-commander` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 2 of 3 |
| `build-decimal` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 2 of 3 |
| `build-jwt` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-picocolors` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `build-toml` | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| `fix-argparse` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-bigcache` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-busboy` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-chi` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-commander` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-cron` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-decimal` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-goldmark` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-humanize-duration` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-jwt` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-nodemailer` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-picocolors` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-semver` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-source-map-js` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-suncalc` | not measured | not measured | not measured | not measured | not measured | not measured |
| `fix-toml` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-argparse` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-bigcache` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-busboy` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-chi` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-commander` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-cron` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-decimal` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-goldmark` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-humanize-duration` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-jwt` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-nodemailer` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-picocolors` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-semver` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-source-map-js` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-suncalc` | not measured | not measured | not measured | not measured | not measured | not measured |
| `understand-toml` | not measured | not measured | not measured | not measured | not measured | not measured |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|

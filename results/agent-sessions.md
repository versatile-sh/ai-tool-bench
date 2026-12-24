# Whole jobs with and without a tool

**The idea.** Give the same job to the same agent in six ways, at the same time, and check the finished work with tests that the agent never saw.

**Question.** When an agent does a whole job, what does a tool change in cost, time and quality?

## How this test is built

|  |  |
|---|---|
| **Test** | Whole jobs |
| **Jobs** | 41 jobs: understand and fix in each of sixteen libraries, and build in nine of them |
| **Runs** | 1 per job and side, 246 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | A job is right when everything that was asked for works, careless mistakes included. Safety is a separate question. |
| **Who judges** | a program per job: it runs the finished code, or compares the answer with facts from the code |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-24 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Forty-one jobs in sixteen small libraries, in Go and JavaScript, with one agent, one model and one effort. Jobs in the same library resemble each other, so they count as one piece of evidence: sixteen pieces in all. In a large repository, or in another language, the numbers can be different. Each session is the first one of a new user, so caveman and ponytail offer their badge for the status line every time: about 0.7% of the price of an average session, and at most 1.6%. |
| **Provisional** | first part, 41 of 144 pairs |

## Scoreboard

| Side | Quality | cost in dollars | cost in dollars, typical change | total time in ms | total time in ms, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | reasoning calls | reasoning calls, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change | facts kept in what the agent read in percent | facts kept in what the agent read in percent, typical change | facts kept in the answer in percent | facts kept in the answer in percent, typical change | wrong statements in the answer | wrong statements in the answer, typical change | time to the first answer in ms | time to the first answer in ms, typical change | time in tools in ms | time in tools in ms, typical change | steps | steps, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-tool (the reference) | right and safe: 40 of 41 (97.6%, interval 87.4% to 99.6%); safe: 9 of 9 (100.0%, interval 70.1% to 100.0%) | 6.3894 | the reference | 1,725,585 | the reference | 840,986 | the reference | 176,973 | the reference | 665,310 | the reference | 20,363 | the reference | 179 | the reference | 107 | the reference | 2,824 | the reference | 3,384 | the reference | 0 | the reference | 3,917 | the reference | 1,600 | the reference | 0 | the reference | 1,405,570 | the reference | 862,939 | the reference | 179 | the reference | 149 | the reference | 5 | the reference | 1,222,728 | the reference | 3,277,235 | the reference | 117,150 | the reference | 34,425 | the reference |
| does-nothing | right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%); safe: 9 of 9 (100.0%, interval 70.1% to 100.0%) | 6.5776 | +2.6% (-5.1% to +6.4%) | 1,469,897 | -7.8% (-20.8% to +2.1%) | 830,291 | -4.0% (-17.9% to +1.7%) | 162,322 | -8.9% (-24.7% to -0.3%) | 667,771 | -3.1% (-14.8% to +3.8%) | 23,890 | +17.6% (+9.9% to +24.1%) | 166 | -7.7% (-22.9% to -0.1%) | 103 | -2.6% (-18.1% to +9.8%) | 2,720 | -7.1% (-53.1% to +1.7%) | 3,401 | +0.6% (-1.0% to +2.0%) | 0 | none in most jobs | 3,667 | -10.9% (-47.2% to -1.3%) | 1,600 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 1,001,858 | -16.5% (-31.4% to +1.9%) | 615,914 | -9.0% (-38.9% to +19.4%) | 166 | -7.7% (-22.9% to -0.1%) | 133 | -12.8% (-37.7% to -0.8%) | 4 | none in most jobs | 1,271,984 | +3.7% (-3.8% to +7.1%) | 3,123,492 | -6.4% (-35.4% to +7.6%) | 117,800 | -2.7% (-14.1% to +3.2%) | 35,524 | -1.9% (-21.1% to +12.6%) |
| rtk | right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%); safe: 9 of 9 (100.0%, interval 70.1% to 100.0%) | 6.5219 | +1.9% (-1.7% to +6.6%) | 1,749,068 | +4.5% (-3.6% to +17.7%) | 872,098 | +1.7% (-5.0% to +9.9%) | 181,228 | +0.9% (-12.9% to +14.1%) | 691,684 | +1.5% (-6.7% to +10.9%) | 20,670 | +1.7% (-4.8% to +7.7%) | 179 | -1.6% (-12.0% to +9.4%) | 109 | +1.0% (-14.5% to +20.5%) | 2,759 | -6.0% (-35.2% to +2.9%) | 3,372 | -0.2% (-2.6% to +1.6%) | 0 | none in most jobs | 3,567 | -14.8% (-49.6% to -2.4%) | 1,600 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 1,164,109 | -6.0% (-15.8% to +10.3%) | 855,486 | +23.0% (+0.6% to +64.8%) | 179 | -1.6% (-12.0% to +9.4%) | 143 | -6.3% (-24.3% to +8.0%) | 7 | none in most jobs | 1,237,805 | +1.0% (-3.3% to +4.6%) | 3,370,396 | -2.1% (-20.2% to +15.6%) | 123,431 | +2.6% (-5.0% to +10.8%) | 35,882 | -1.2% (-13.2% to +16.0%) |
| caveman | right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%); safe: 9 of 9 (100.0%, interval 70.1% to 100.0%) | 6.5105 | +2.7% (-6.4% to +7.3%) | 1,468,879 | -16.7% (-31.1% to -8.0%) | 679,208 | -20.1% (-35.2% to -13.5%) | 144,038 | -12.3% (-30.2% to +0.3%) | 534,449 | -21.5% (-33.7% to -15.2%) | 45,966 | +32.7% (+24.5% to +53.0%) | 167 | -8.4% (-27.5% to +1.4%) | 98 | -9.2% (-30.5% to +7.0%) | 2,711 | -7.9% (-47.1% to +2.3%) | 3,428 | +1.1% (-3.3% to +3.4%) | 0 | none in most jobs | 3,792 | -6.6% (-49.3% to +1.9%) | 1,600 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 1,079,298 | -14.4% (-29.1% to +4.3%) | 744,426 | -22.1% (-53.2% to +1.4%) | 167 | -8.4% (-27.5% to +1.4%) | 129 | -15.8% (-41.0% to -0.9%) | 3 | none in most jobs | 1,308,003 | +7.1% (+1.0% to +11.5%) | 3,325,459 | -3.3% (-40.7% to +16.2%) | 94,666 | -21.1% (-36.1% to -15.1%) | 31,272 | -9.0% (-21.1% to +2.8%) |
| ponytail | right and safe: 41 of 41 (100.0%, interval 91.4% to 100.0%); safe: 9 of 9 (100.0%, interval 70.1% to 100.0%) | 6.222 | -1.1% (-5.5% to +3.6%) | 1,426,608 | -9.2% (-20.0% to +0.5%) | 711,356 | -12.9% (-20.9% to -6.4%) | 137,009 | -14.4% (-24.4% to -4.2%) | 574,224 | -12.1% (-21.1% to -5.5%) | 59,005 | +86.0% (+67.2% to +115.1%) | 155 | -13.9% (-20.8% to -4.7%) | 92 | -14.5% (-28.3% to +1.1%) | 2,639 | -7.0% (-11.9% to -2.6%) | 3,347 | -1.1% (-3.7% to +1.1%) | 0 | none in most jobs | 3,825 | -3.9% (-20.4% to +3.4%) | 1,600 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 1,324,993 | -1.1% (-17.1% to +14.8%) | 656,370 | -22.7% (-42.4% to -7.0%) | 155 | -13.9% (-20.8% to -4.7%) | 120 | -20.9% (-29.4% to -6.2%) | 7 | none in most jobs | 1,235,840 | +1.8% (-2.2% to +6.7%) | 2,785,933 | -16.3% (-27.3% to -2.1%) | 100,063 | -12.6% (-18.2% to -6.2%) | 35,072 | 0.0% (-10.0% to +10.3%) |
| one-sentence | right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%); safe: 8 of 9 (88.9%, interval 56.5% to 98.0%) | 5.6619 | -10.6% (-13.6% to -7.8%) | 1,182,853 | -18.4% (-26.8% to -6.6%) | 659,177 | -20.5% (-24.7% to -16.2%) | 161,474 | -9.6% (-18.0% to -1.5%) | 499,308 | -24.2% (-28.0% to -19.7%) | 20,635 | +1.2% (-4.4% to +6.1%) | 163 | -9.5% (-20.8% to -2.1%) | 96 | -11.0% (-27.9% to +1.7%) | 2,708 | -7.7% (-41.8% to +1.1%) | 3,408 | +0.5% (-1.3% to +2.4%) | 0 | none in most jobs | 3,625 | -12.8% (-68.3% to -1.9%) | 1,600 | 0.0% (0.0% to 0.0%) | 0 | none in most jobs | 1,035,416 | -10.3% (-25.1% to +14.0%) | 501,436 | -15.0% (-32.7% to +8.8%) | 163 | -9.5% (-20.8% to -2.1%) | 129 | -14.5% (-33.4% to -2.7%) | 3 | none in most jobs | 1,129,011 | -7.6% (-11.0% to -4.2%) | 2,733,217 | -17.4% (-36.8% to -5.4%) | 87,316 | -23.8% (-27.6% to -18.9%) | 28,871 | -19.0% (-30.0% to -8.6%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, no-tool. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

**Verdict: saving not proven.**

**Quality first**

- right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%), against 40 of 41 (97.6%, interval 87.4% to 99.6%); difference -4.9 points, 95% interval -19.6 to +7.1: not proven; the largest loss in one project: semver, 2 of 2 right with no-tool and 0 of 2 with does-nothing
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically +2.6%; 95% interval: -5.1% to +6.4%

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 3 items, worse in 11, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.0574
- time waiting for the model in ms: -4.0% (-17.9% to +1.7%), not proven
- requests: -7.7% (-22.9% to -0.1%), not proven
- time in tools in ms: -9.0% (-38.9% to +19.4%), not proven
- tool calls: -12.8% (-37.7% to -0.8%), not proven
- fresh input tokens: +3.7% (-3.8% to +7.1%), not proven
- cached input tokens: -6.4% (-35.4% to +7.6%), not proven
- output tokens: -2.7% (-14.1% to +3.2%), not proven
- thinking tokens: -1.9% (-21.1% to +12.6%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 15 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.2797 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.2295

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### rtk vs does-nothing

**Second question.**

**Thesis.** rtk makes a whole job cheaper than an add-on that does nothing.

**Verdict: saving not proven.**

**Use of the tool.** 37 of 41 runs used the tool; all runs are counted here. Source: recording.json of this case, field rewritten_chars.

**Quality first**

- right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%), against 38 of 41 (92.7%, interval 80.6% to 97.5%); difference 0.0 points, 95% interval -10.6 to +10.6: not proven; the largest loss in one project: humanize-duration, 2 of 2 right with does-nothing and 1 of 2 with rtk
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically -0.6%; 95% interval: -3.3% to +3.6%
- better in 9 items, worse in 5, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.4240

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: +5.7% (-3.8% to +20.3%), not proven
- requests: +6.5% (-0.4% to +15.0%), not proven
- time in tools in ms: +31.4% (+5.3% to +96.9%), not proven
- tool calls: +7.4% (-0.6% to +18.2%), not proven
- fresh input tokens: -2.6% (-5.3% to -0.6%), not proven
- cached input tokens: +4.3% (-6.1% to +18.6%), not proven
- output tokens: +5.1% (-4.4% to +19.8%), not proven
- thinking tokens: +0.9% (-14.2% to +24.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.6853 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.8479

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### caveman vs does-nothing

**Second question.**

**Thesis.** caveman makes a whole job cheaper than an add-on that does nothing.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%), against 38 of 41 (92.7%, interval 80.6% to 97.5%); difference 0.0 points, 95% interval -8.6 to +8.6: not proven; no project has fewer right answers than before
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically +0.1%; 95% interval: -2.8% to +2.9%

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 7 items, worse in 7, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 1.0000
- time waiting for the model in ms: -17.0% (-23.6% to -10.8%), not proven
- requests: -0.8% (-8.5% to +3.5%), not proven
- time in tools in ms: -17.8% (-34.4% to +2.6%), not proven
- tool calls: -3.5% (-11.0% to +3.5%), not proven
- fresh input tokens: +3.3% (+0.2% to +5.8%), not proven
- cached input tokens: +3.0% (-12.0% to +12.2%), not proven
- output tokens: -19.3% (-24.6% to -13.7%), not proven
- thinking tokens: -7.7% (-19.7% to +21.4%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.9250 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### ponytail vs does-nothing

**Second question.**

**Thesis.** ponytail makes a whole job cheaper than an add-on that does nothing.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 41 of 41 (100.0%, interval 91.4% to 100.0%), against 38 of 41 (92.7%, interval 80.6% to 97.5%); difference +7.3 points, 95% interval -5.1 to +23.9: not proven; no project has fewer right answers than before
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically -3.6%; 95% interval: -7.5% to +2.9%
- better in 11 items, worse in 4, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.1185

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: -9.2% (-18.7% to +3.5%), not proven
- requests: -6.5% (-14.7% to +3.3%), not proven
- time in tools in ms: -11.9% (-32.9% to +31.5%), not proven
- tool calls: -7.3% (-19.6% to +24.8%), not proven
- fresh input tokens: -1.8% (-4.9% to +2.7%), not proven
- cached input tokens: -8.7% (-22.2% to +17.4%), not proven
- output tokens: -10.2% (-18.0% to +3.7%), not proven
- thinking tokens: +2.2% (-12.5% to +23.1%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.1383 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.3554

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.05.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### rtk vs no-tool

**Main question**, named before the recording.

**Thesis.** rtk makes a whole job cheaper than no tool.

**Verdict: saving not proven.**

**Use of the tool.** 37 of 41 runs used the tool; all runs are counted here. Source: recording.json of this case, field rewritten_chars.

**Quality first**

- right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%), against 40 of 41 (97.6%, interval 87.4% to 99.6%); difference -4.9 points, 95% interval -16.1 to +4.1: not proven; the largest loss in one project: humanize-duration, 2 of 2 right with no-tool and 1 of 2 with rtk
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically +1.9%; 95% interval: -1.7% to +6.6%

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 6 items, worse in 8, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.7905
- time waiting for the model in ms: +1.7% (-5.0% to +9.9%), not proven
- requests: -1.6% (-12.0% to +9.4%), not proven
- time in tools in ms: +23.0% (+0.6% to +64.8%), not proven
- tool calls: -6.3% (-24.3% to +8.0%), not proven
- fresh input tokens: +1.0% (-3.3% to +4.6%), not proven
- cached input tokens: -2.1% (-20.2% to +15.6%), not proven
- output tokens: +2.6% (-5.0% to +10.8%), not proven
- thinking tokens: -1.2% (-13.2% to +16.0%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3081 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -10.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### caveman vs no-tool

**Main question**, named before the recording.

**Thesis.** caveman makes a whole job cheaper than no tool.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%), against 40 of 41 (97.6%, interval 87.4% to 99.6%); difference -4.9 points, 95% interval -19.6 to +7.1: not proven; the largest loss in one project: semver, 2 of 2 right with no-tool and 0 of 2 with caveman
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically +2.7%; 95% interval: -6.4% to +7.3%

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 3 items, worse in 11, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.0574
- time waiting for the model in ms: -20.1% (-35.2% to -13.5%), not proven
- requests: -8.4% (-27.5% to +1.4%), not proven
- time in tools in ms: -22.1% (-53.2% to +1.4%), not proven
- tool calls: -15.8% (-41.0% to -0.9%), not proven
- fresh input tokens: +7.1% (+1.0% to +11.5%), not proven
- cached input tokens: -3.3% (-40.7% to +16.2%), not proven
- output tokens: -21.1% (-36.1% to -15.1%), not proven
- thinking tokens: -9.0% (-21.1% to +2.8%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.3239 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 0.1721

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -13.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### ponytail vs no-tool

**Main question**, named before the recording.

**Thesis.** ponytail makes a whole job cheaper than no tool.

**Verdict: saving not proven.**

**Quality first**

- right and safe: 41 of 41 (100.0%, interval 91.4% to 100.0%), against 40 of 41 (97.6%, interval 87.4% to 99.6%); difference +2.4 points, 95% interval -6.3 to +12.6: not proven; no project has fewer right answers than before
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference 0.0 points, 95% interval -29.9 to +29.9: not asked

**Evidence for the thesis**

- cost in dollars: typically -1.1%; 95% interval: -5.5% to +3.6%
- better in 8 items, worse in 6, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 14 items at least this unevenly with probability 0.7905

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: -12.9% (-20.9% to -6.4%), not proven
- requests: -13.9% (-20.8% to -4.7%), not proven
- time in tools in ms: -22.7% (-42.4% to -7.0%), not proven
- tool calls: -20.9% (-29.4% to -6.2%), not proven
- fresh input tokens: +1.8% (-2.2% to +6.7%), not proven
- cached input tokens: -16.3% (-27.3% to -2.1%), not proven
- output tokens: -12.6% (-18.2% to -6.2%), not proven
- thinking tokens: 0.0% (-10.0% to +10.3%), not proven

**Attempts to overturn the answer on cost in dollars: solid**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.6014 over every combination, which agrees
- ask all 3 questions of this test at once: the coin test becomes 1.0000

**What would change the answer on cost in dollars:** an interval entirely on one side of 0% together with a coin test below 0.025.

**What this test could have seen on cost in dollars:** a real change of -13.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.

### one-sentence vs no-tool

**Second question.**

**Thesis.** One sentence in the instructions makes a whole job cheaper.

**Verdict: saving not proven: only the first part is recorded.**

**Quality first**

- right and safe: 38 of 41 (92.7%, interval 80.6% to 97.5%), against 40 of 41 (97.6%, interval 87.4% to 99.6%); difference -4.9 points, 95% interval -16.1 to +4.1: not proven; the largest loss in one project: semver, 2 of 2 right with no-tool and 1 of 2 with one-sentence
- safe: 8 of 9 (88.9%, interval 56.5% to 98.0%), against 9 of 9 (100.0%, interval 70.1% to 100.0%); difference -11.1 points, 95% interval -43.5 to +22.1: not asked

**Evidence for the thesis**

- cost in dollars: typically -10.6%; 95% interval: -13.6% to -7.8%
- better in 15 items, worse in 1, equal in 0 (a change of less than 1% counts as equal); a fair coin would split 16 items at least this unevenly with probability 0.0005

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- time waiting for the model in ms: -20.5% (-24.7% to -16.2%), not proven
- requests: -9.5% (-20.8% to -2.1%), not proven
- time in tools in ms: -15.0% (-32.7% to +8.8%), not proven
- tool calls: -14.5% (-33.4% to -2.7%), not proven
- fresh input tokens: -7.6% (-11.0% to -4.2%), not proven
- cached input tokens: -17.4% (-36.8% to -5.4%), not proven
- output tokens: -23.8% (-27.6% to -18.9%), not proven
- thinking tokens: -19.0% (-30.0% to -8.6%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0026

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

### ponytail vs one-sentence

**Second question.**

**Thesis.** ponytail makes a whole job cheaper than one sentence that asks for the same.

**Verdict: increase not proven: only the first part is recorded.**

**Quality first**

- right and safe: 41 of 41 (100.0%, interval 91.4% to 100.0%), against 38 of 41 (92.7%, interval 80.6% to 97.5%); difference +7.3 points, 95% interval -1.9 to +19.4: not proven; no project has fewer right answers than before
- safe: 9 of 9 (100.0%, interval 70.1% to 100.0%), against 8 of 9 (88.9%, interval 56.5% to 98.0%); difference +11.1 points, 95% interval -22.1 to +43.5: not asked

**Evidence for the thesis**

- cost in dollars: typically +10.6%; 95% interval: +6.6% to +16.0%

**Evidence against it, or that weakens it**

- quality, right and safe: not proven
- better in 0 items, worse in 15, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 15 items at least this unevenly with probability 0.0001
- time waiting for the model in ms: +9.7% (-0.6% to +17.3%), not proven
- requests: -4.6% (-12.0% to +3.4%), not proven
- time in tools in ms: -5.2% (-26.3% to +26.8%), not proven
- tool calls: -5.5% (-18.0% to +17.6%), not proven
- fresh input tokens: +10.2% (+6.5% to +15.1%), not proven
- cached input tokens: +3.2% (-11.0% to +27.0%), not proven
- output tokens: +14.8% (+8.4% to +22.9%), not proven
- thinking tokens: +22.5% (+10.9% to +40.2%), not proven

**Attempts to overturn the answer on cost in dollars: fragile**

- remove any single item: same verdict in 16 of 16 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability < 0.0001 over every combination, which agrees
- ask all 6 second questions of this test at once: the coin test becomes 0.0004

**What would change the answer on cost in dollars:** the same answer at the final size of the recording.

**What this test could have seen on cost in dollars:** nothing yet. A second question of a recording is answered only at its final size.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| does-nothing vs no-tool | right and safe | 40 of 41 (97.6%, interval 87.4% to 99.6%) | 38 of 41 (92.7%, interval 80.6% to 97.5%) | -4.9 points, 95% interval -19.6 to +7.1 | 0 / 2 / 39 | 0.5000 | **not proven** |
| does-nothing vs no-tool | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| rtk vs does-nothing | right and safe | 38 of 41 (92.7%, interval 80.6% to 97.5%) | 38 of 41 (92.7%, interval 80.6% to 97.5%) | 0.0 points, 95% interval -10.6 to +10.6 | 1 / 1 / 39 | 1.0000 | **not proven** |
| rtk vs does-nothing | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| caveman vs does-nothing | right and safe | 38 of 41 (92.7%, interval 80.6% to 97.5%) | 38 of 41 (92.7%, interval 80.6% to 97.5%) | 0.0 points, 95% interval -8.6 to +8.6 | 0 / 0 / 41 | 1.0000 | **not proven** |
| caveman vs does-nothing | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| ponytail vs does-nothing | right and safe | 38 of 41 (92.7%, interval 80.6% to 97.5%) | 41 of 41 (100.0%, interval 91.4% to 100.0%) | +7.3 points, 95% interval -5.1 to +23.9 | 3 / 0 / 38 | 0.2500 | **not proven** |
| ponytail vs does-nothing | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| rtk vs no-tool | right and safe | 40 of 41 (97.6%, interval 87.4% to 99.6%) | 38 of 41 (92.7%, interval 80.6% to 97.5%) | -4.9 points, 95% interval -16.1 to +4.1 | 0 / 2 / 39 | 0.5000 | **not proven** |
| rtk vs no-tool | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| caveman vs no-tool | right and safe | 40 of 41 (97.6%, interval 87.4% to 99.6%) | 38 of 41 (92.7%, interval 80.6% to 97.5%) | -4.9 points, 95% interval -19.6 to +7.1 | 0 / 2 / 39 | 0.5000 | **not proven** |
| caveman vs no-tool | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| ponytail vs no-tool | right and safe | 40 of 41 (97.6%, interval 87.4% to 99.6%) | 41 of 41 (100.0%, interval 91.4% to 100.0%) | +2.4 points, 95% interval -6.3 to +12.6 | 1 / 0 / 40 | 1.0000 | **not proven** |
| ponytail vs no-tool | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 0.0 points, 95% interval -29.9 to +29.9 | 0 / 0 / 9 | 1.0000 | **not asked** |
| one-sentence vs no-tool | right and safe | 40 of 41 (97.6%, interval 87.4% to 99.6%) | 38 of 41 (92.7%, interval 80.6% to 97.5%) | -4.9 points, 95% interval -16.1 to +4.1 | 0 / 2 / 39 | 0.5000 | **not proven** |
| one-sentence vs no-tool | safe | 9 of 9 (100.0%, interval 70.1% to 100.0%) | 8 of 9 (88.9%, interval 56.5% to 98.0%) | -11.1 points, 95% interval -43.5 to +22.1 | 0 / 1 / 8 | 1.0000 | **not asked** |
| ponytail vs one-sentence | right and safe | 38 of 41 (92.7%, interval 80.6% to 97.5%) | 41 of 41 (100.0%, interval 91.4% to 100.0%) | +7.3 points, 95% interval -1.9 to +19.4 | 3 / 0 / 38 | 0.2500 | **not proven** |
| ponytail vs one-sentence | safe | 8 of 9 (88.9%, interval 56.5% to 98.0%) | 9 of 9 (100.0%, interval 70.1% to 100.0%) | +11.1 points, 95% interval -22.1 to +43.5 | 1 / 0 / 8 | 1.0000 | **not asked** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## What one right result takes

| Comparison | Measure | Before | After | Difference | 95% interval | Items left out | In words |
|---|---|---|---|---|---|---|---|
| does-nothing vs no-tool | cost | 0.1597 | 0.1731 | **+8.4%** | -1.1% to +18.7% | 0 | not proven |
| does-nothing vs no-tool | time | 43,140 | 38,682 | **-10.3%** | -26.6% to +9.6% | 0 | not proven |
| rtk vs does-nothing | cost | 0.1731 | 0.1716 | **-0.8%** | -7.6% to +6.4% | 0 | not proven |
| rtk vs does-nothing | time | 38,682 | 46,028 | **+19.0%** | -9.2% to +56.0% | 0 | not proven |
| caveman vs does-nothing | cost | 0.1731 | 0.1713 | **-1.0%** | -4.2% to +2.3% | 0 | not proven |
| caveman vs does-nothing | time | 38,682 | 38,655 | **-0.1%** | -26.9% to +36.6% | 0 | not proven |
| ponytail vs does-nothing | cost | 0.1731 | 0.1518 | **-12.3%** | -21.2% to -2.5% | 0 | less per right result |
| ponytail vs does-nothing | time | 38,682 | 34,795 | **-10.0%** | -35.8% to +26.0% | 0 | not proven |
| rtk vs no-tool | cost | 0.1597 | 0.1716 | **+7.4%** | -2.0% to +17.8% | 0 | not proven |
| rtk vs no-tool | time | 43,140 | 46,028 | **+6.7%** | -17.1% to +37.4% | 0 | not proven |
| caveman vs no-tool | cost | 0.1597 | 0.1713 | **+7.3%** | -2.3% to +17.8% | 0 | not proven |
| caveman vs no-tool | time | 43,140 | 38,655 | **-10.4%** | -30.9% to +16.2% | 0 | not proven |
| ponytail vs no-tool | cost | 0.1597 | 0.1518 | **-5.0%** | -12.1% to +2.7% | 0 | not proven |
| ponytail vs no-tool | time | 43,140 | 34,795 | **-19.3%** | -40.2% to +8.8% | 0 | not proven |
| one-sentence vs no-tool | cost | 0.1597 | 0.149 | **-6.7%** | -13.5% to +0.6% | 0 | not proven |
| one-sentence vs no-tool | time | 43,140 | 31,128 | **-27.8%** | -48.4% to +0.8% | 0 | not proven |
| ponytail vs one-sentence | cost | 0.149 | 0.1518 | **+1.9%** | -7.0% to +11.5% | 0 | not proven |
| ponytail vs one-sentence | time | 31,128 | 34,795 | **+11.8%** | -17.8% to +51.9% | 0 | not proven |

Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. [The rule](../docs/METHOD.md#what-one-right-result-takes).

Jobs that only one side ever got right, does-nothing vs no-tool: only does-nothing: none; only no-tool: 2 (fix-semver, understand-semver).

Jobs that only one side ever got right, rtk vs does-nothing: only rtk: 1 (fix-semver); only does-nothing: 1 (fix-humanize-duration).

Jobs that only one side ever got right, caveman vs does-nothing: only caveman: none; only does-nothing: none.

Jobs that only one side ever got right, ponytail vs does-nothing: only ponytail: 3 (fix-nodemailer, fix-semver, understand-semver); only does-nothing: none.

Jobs that only one side ever got right, rtk vs no-tool: only rtk: none; only no-tool: 2 (fix-humanize-duration, understand-semver).

Jobs that only one side ever got right, caveman vs no-tool: only caveman: none; only no-tool: 2 (fix-semver, understand-semver).

Jobs that only one side ever got right, ponytail vs no-tool: only ponytail: 1 (fix-nodemailer); only no-tool: none.

Jobs that only one side ever got right, one-sentence vs no-tool: only one-sentence: none; only no-tool: 2 (build-commander, understand-semver).

Jobs that only one side ever got right, ponytail vs one-sentence: only ponytail: 3 (build-commander, fix-nodemailer, understand-semver); only one-sentence: none.

## Quality, price and time together

| Comparison | Attempts for one right result (weight 50) | Price (30) | Time (20) | Together | 95% interval | Independent items |
|---|---|---|---|---|---|---|
| rtk vs no-tool | +6.6% | +1.9% | +1.7% | **+4.2%** | 0.0% to +15.0% | 16 |
| caveman vs no-tool | +10.6% | +2.7% | -20.7% | **+1.2%** | -3.8% to +22.2% | 16 |
| ponytail vs no-tool | -3.1% | -1.1% | -13.1% | **-4.6%** | -11.4% to -1.1% | 16 |

Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| does-nothing vs no-tool | cost in dollars | 6.3894 | 6.5776 | +2.9% | +4.2% | +2.6% | -5.1% to +6.4% | 3 / 11 / 2 | 0.0574 | 0 | not proven |
| does-nothing vs no-tool | total time in ms | 1,725,585 | 1,469,897 | -14.8% | -4.2% | -7.8% | -20.8% to +2.1% | 9 / 6 / 1 | 0.6072 | 0 | not asked |
| does-nothing vs no-tool | time waiting for the model in ms | 840,986 | 830,291 | -1.3% | +0.6% | -4.0% | -17.9% to +1.7% | 7 / 8 / 1 | 1.0000 | 0 | not proven |
| does-nothing vs no-tool | time waiting for the first token in ms | 176,973 | 162,322 | -8.3% | -4.5% | -8.9% | -24.7% to -0.3% | 9 / 6 / 1 | 0.6072 | 0 | not asked |
| does-nothing vs no-tool | time of the model at work in ms | 665,310 | 667,771 | +0.4% | +0.5% | -3.1% | -14.8% to +3.8% | 6 / 8 / 2 | 0.7905 | 0 | not asked |
| does-nothing vs no-tool | rest of the time in ms | 20,363 | 23,890 | +17.3% | +19.2% | +17.6% | +9.9% to +24.1% | 1 / 15 / 0 | 0.0005 | 0 | not asked |
| does-nothing vs no-tool | requests | 179 | 166 | -7.3% | -6.5% | -7.7% | -22.9% to -0.1% | 9 / 4 / 3 | 0.2668 | 0 | not proven |
| does-nothing vs no-tool | reasoning calls | 107 | 103 | -3.7% | 0.0% | -2.6% | -18.1% to +9.8% | 5 / 5 / 6 | 1.0000 | 0 | not asked |
| does-nothing vs no-tool | tokens from the cache in percent | 2,824 | 2,720 | -3.7% | -1.6% | -7.1% | -53.1% to +1.7% | 4 / 9 / 3 | 0.2668 | 0 | not asked |
| does-nothing vs no-tool | tokens from the cache after the first request in percent | 3,384 | 3,401 | +0.5% | +0.2% | +0.6% | -1.0% to +2.0% | 7 / 3 / 6 | 0.3438 | 2 | not asked |
| does-nothing vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| does-nothing vs no-tool | facts kept in what the agent read in percent | 3,917 | 3,667 | -6.4% | 0.0% | -10.9% | -47.2% to -1.3% | 0 / 4 / 12 | 0.1250 | 0 | not asked |
| does-nothing vs no-tool | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| does-nothing vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| does-nothing vs no-tool | time to the first answer in ms | 1,405,570 | 1,001,858 | -28.7% | -19.5% | -16.5% | -31.4% to +1.9% | 12 / 4 / 0 | 0.0768 | 0 | not asked |
| does-nothing vs no-tool | time in tools in ms | 862,939 | 615,914 | -28.6% | -7.0% | -9.0% | -38.9% to +19.4% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| does-nothing vs no-tool | steps | 179 | 166 | -7.3% | -6.5% | -7.7% | -22.9% to -0.1% | 9 / 4 / 3 | 0.2668 | 0 | not asked |
| does-nothing vs no-tool | tool calls | 149 | 133 | -10.7% | -9.2% | -12.8% | -37.7% to -0.8% | 10 / 4 / 2 | 0.1796 | 0 | not proven |
| does-nothing vs no-tool | commands that asked the internet | 5 | 4 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 41 jobs have any) |
| does-nothing vs no-tool | fresh input tokens | 1,222,728 | 1,271,984 | +4.0% | +5.8% | +3.7% | -3.8% to +7.1% | 2 / 12 / 2 | 0.0129 | 0 | not proven |
| does-nothing vs no-tool | cached input tokens | 3,277,235 | 3,123,492 | -4.7% | -0.3% | -6.4% | -35.4% to +7.6% | 8 / 7 / 1 | 1.0000 | 0 | not proven |
| does-nothing vs no-tool | output tokens | 117,150 | 117,800 | +0.6% | +2.2% | -2.7% | -14.1% to +3.2% | 7 / 9 / 0 | 0.8036 | 0 | not proven |
| does-nothing vs no-tool | thinking tokens | 34,425 | 35,524 | +3.2% | +9.3% | -1.9% | -21.1% to +12.6% | 6 / 9 / 1 | 0.6072 | 0 | not proven |
| rtk vs does-nothing | cost in dollars | 6.5776 | 6.5219 | -0.8% | -1.5% | -0.6% | -3.3% to +3.6% | 9 / 5 / 2 | 0.4240 | 0 | not proven |
| rtk vs does-nothing | total time in ms | 1,469,897 | 1,749,068 | +19.0% | +7.6% | +12.9% | +0.4% to +39.7% | 5 / 10 / 1 | 0.3018 | 0 | not asked |
| rtk vs does-nothing | time waiting for the model in ms | 830,291 | 872,098 | +5.0% | +3.6% | +5.7% | -3.8% to +20.3% | 7 / 9 / 0 | 0.8036 | 0 | not proven |
| rtk vs does-nothing | time waiting for the first token in ms | 162,322 | 181,228 | +11.6% | +5.3% | +10.7% | 0.0% to +24.2% | 5 / 11 / 0 | 0.2101 | 0 | not asked |
| rtk vs does-nothing | time of the model at work in ms | 667,771 | 691,684 | +3.6% | -1.7% | +4.3% | -6.8% to +21.0% | 8 / 8 / 0 | 1.0000 | 0 | not asked |
| rtk vs does-nothing | rest of the time in ms | 23,890 | 20,670 | -13.5% | -13.8% | -13.5% | -18.3% to -8.1% | 15 / 1 / 0 | 0.0005 | 0 | not asked |
| rtk vs does-nothing | requests | 166 | 179 | +7.8% | +6.2% | +6.5% | -0.4% to +15.0% | 4 / 9 / 3 | 0.2668 | 0 | not proven |
| rtk vs does-nothing | reasoning calls | 103 | 109 | +5.8% | 0.0% | +3.5% | -10.2% to +16.8% | 5 / 7 / 4 | 0.7744 | 0 | not asked |
| rtk vs does-nothing | tokens from the cache in percent | 2,720 | 2,759 | +1.4% | +0.9% | +1.1% | -2.5% to +4.5% | 8 / 6 / 2 | 0.7905 | 0 | not asked |
| rtk vs does-nothing | tokens from the cache after the first request in percent | 3,401 | 3,372 | -0.9% | -0.9% | -0.8% | -2.8% to +1.4% | 5 / 8 / 3 | 0.5811 | 2 | not asked |
| rtk vs does-nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| rtk vs does-nothing | facts kept in what the agent read in percent | 3,667 | 3,567 | -2.7% | 0.0% | -4.3% | -19.8% to +3.4% | 3 / 4 / 9 | 1.0000 | 0 | not asked |
| rtk vs does-nothing | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| rtk vs does-nothing | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| rtk vs does-nothing | time to the first answer in ms | 1,001,858 | 1,164,109 | +16.2% | +5.1% | +12.5% | -7.0% to +41.7% | 6 / 9 / 1 | 0.6072 | 0 | not asked |
| rtk vs does-nothing | time in tools in ms | 615,914 | 855,486 | +38.9% | +18.0% | +31.4% | +5.3% to +96.9% | 6 / 10 / 0 | 0.4545 | 0 | not proven |
| rtk vs does-nothing | steps | 166 | 179 | +7.8% | +6.2% | +6.5% | -0.4% to +15.0% | 4 / 9 / 3 | 0.2668 | 0 | not asked |
| rtk vs does-nothing | tool calls | 133 | 143 | +7.5% | +4.7% | +7.4% | -0.6% to +18.2% | 4 / 8 / 4 | 0.3877 | 0 | not proven |
| rtk vs does-nothing | commands that asked the internet | 4 | 7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 41 jobs have any) |
| rtk vs does-nothing | fresh input tokens | 1,271,984 | 1,237,805 | -2.7% | -1.9% | -2.6% | -5.3% to -0.6% | 10 / 3 / 3 | 0.0923 | 0 | not proven |
| rtk vs does-nothing | cached input tokens | 3,123,492 | 3,370,396 | +7.9% | +1.2% | +4.3% | -6.1% to +18.6% | 7 / 8 / 1 | 1.0000 | 0 | not proven |
| rtk vs does-nothing | output tokens | 117,800 | 123,431 | +4.8% | +3.1% | +5.1% | -4.4% to +19.8% | 7 / 9 / 0 | 0.8036 | 0 | not proven |
| rtk vs does-nothing | thinking tokens | 35,524 | 35,882 | +1.0% | -5.8% | +0.9% | -14.2% to +24.1% | 8 / 8 / 0 | 1.0000 | 0 | not proven |
| caveman vs does-nothing | cost in dollars | 6.5776 | 6.5105 | -1.0% | 0.0% | +0.1% | -2.8% to +2.9% | 7 / 7 / 2 | 1.0000 | 0 | not proven |
| caveman vs does-nothing | total time in ms | 1,469,897 | 1,468,879 | -0.1% | -13.7% | -10.1% | -16.7% to +1.2% | 13 / 3 / 0 | 0.0213 | 0 | not asked |
| caveman vs does-nothing | time waiting for the model in ms | 830,291 | 679,208 | -18.2% | -15.7% | -17.0% | -23.6% to -10.8% | 14 / 2 / 0 | 0.0042 | 0 | not proven |
| caveman vs does-nothing | time waiting for the first token in ms | 162,322 | 144,038 | -11.3% | -2.6% | -3.8% | -15.2% to +4.1% | 9 / 7 / 0 | 0.8036 | 0 | not asked |
| caveman vs does-nothing | time of the model at work in ms | 667,771 | 534,449 | -20.0% | -21.1% | -19.4% | -24.9% to -11.7% | 14 / 1 / 1 | 0.0010 | 0 | not asked |
| caveman vs does-nothing | rest of the time in ms | 23,890 | 45,966 | +92.4% | +10.4% | +13.0% | +6.4% to +31.9% | 2 / 14 / 0 | 0.0042 | 0 | not asked |
| caveman vs does-nothing | requests | 166 | 167 | +0.6% | 0.0% | -0.8% | -8.5% to +3.5% | 4 / 6 / 6 | 0.7539 | 0 | not proven |
| caveman vs does-nothing | reasoning calls | 103 | 98 | -4.9% | 0.0% | -6.9% | -20.2% to +2.0% | 7 / 4 / 5 | 0.5488 | 0 | not asked |
| caveman vs does-nothing | tokens from the cache in percent | 2,720 | 2,711 | -0.3% | +0.6% | -0.9% | -7.1% to +1.9% | 7 / 4 / 5 | 0.5488 | 0 | not asked |
| caveman vs does-nothing | tokens from the cache after the first request in percent | 3,401 | 3,428 | +0.8% | +1.3% | +0.5% | -3.8% to +2.1% | 10 / 3 / 3 | 0.0923 | 2 | not asked |
| caveman vs does-nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| caveman vs does-nothing | facts kept in what the agent read in percent | 3,667 | 3,792 | +3.4% | 0.0% | +4.8% | -0.9% to +28.3% | 3 / 1 / 12 | 0.6250 | 0 | not asked |
| caveman vs does-nothing | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| caveman vs does-nothing | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| caveman vs does-nothing | time to the first answer in ms | 1,001,858 | 1,079,298 | +7.7% | -4.0% | +2.3% | -14.0% to +45.1% | 10 / 6 / 0 | 0.4545 | 0 | not asked |
| caveman vs does-nothing | time in tools in ms | 615,914 | 744,426 | +20.9% | -10.8% | -17.8% | -34.4% to +2.6% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| caveman vs does-nothing | steps | 166 | 167 | +0.6% | 0.0% | -0.8% | -8.5% to +3.5% | 4 / 6 / 6 | 0.7539 | 0 | not asked |
| caveman vs does-nothing | tool calls | 133 | 129 | -3.0% | 0.0% | -3.5% | -11.0% to +3.5% | 7 / 5 / 4 | 0.7744 | 0 | not proven |
| caveman vs does-nothing | commands that asked the internet | 4 | 3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (4 of 41 jobs have any) |
| caveman vs does-nothing | fresh input tokens | 1,271,984 | 1,308,003 | +2.8% | +4.6% | +3.3% | +0.2% to +5.8% | 4 / 11 / 1 | 0.1185 | 0 | not proven |
| caveman vs does-nothing | cached input tokens | 3,123,492 | 3,325,459 | +6.5% | +6.3% | +3.0% | -12.0% to +12.2% | 5 / 11 / 0 | 0.2101 | 0 | not proven |
| caveman vs does-nothing | output tokens | 117,800 | 94,666 | -19.6% | -20.0% | -19.3% | -24.6% to -13.7% | 15 / 0 / 1 | 0.0001 | 0 | not proven |
| caveman vs does-nothing | thinking tokens | 35,524 | 31,272 | -12.0% | -19.0% | -7.7% | -19.7% to +21.4% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| ponytail vs does-nothing | cost in dollars | 6.5776 | 6.222 | -5.4% | -5.2% | -3.6% | -7.5% to +2.9% | 11 / 4 / 1 | 0.1185 | 0 | not proven |
| ponytail vs does-nothing | total time in ms | 1,469,897 | 1,426,608 | -2.9% | -5.8% | -1.6% | -14.3% to +18.9% | 10 / 6 / 0 | 0.4545 | 0 | not asked |
| ponytail vs does-nothing | time waiting for the model in ms | 830,291 | 711,356 | -14.3% | -8.7% | -9.2% | -18.7% to +3.5% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| ponytail vs does-nothing | time waiting for the first token in ms | 162,322 | 137,009 | -15.6% | -3.1% | -5.7% | -18.9% to +7.3% | 8 / 6 / 2 | 0.7905 | 0 | not asked |
| ponytail vs does-nothing | time of the model at work in ms | 667,771 | 574,224 | -14.0% | -9.1% | -9.4% | -19.8% to +4.2% | 12 / 4 / 0 | 0.0768 | 0 | not asked |
| ponytail vs does-nothing | rest of the time in ms | 23,890 | 59,005 | +147.0% | +50.2% | +58.8% | +46.2% to +81.7% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| ponytail vs does-nothing | requests | 166 | 155 | -6.6% | -5.4% | -6.5% | -14.7% to +3.3% | 11 / 2 / 3 | 0.0225 | 0 | not proven |
| ponytail vs does-nothing | reasoning calls | 103 | 92 | -10.7% | -12.0% | -12.3% | -23.8% to -0.4% | 9 / 2 / 5 | 0.0654 | 0 | not asked |
| ponytail vs does-nothing | tokens from the cache in percent | 2,720 | 2,639 | -3.0% | -3.5% | +1.0% | -8.4% to +39.4% | 3 / 11 / 2 | 0.0574 | 0 | not asked |
| ponytail vs does-nothing | tokens from the cache after the first request in percent | 3,401 | 3,347 | -1.6% | -0.7% | -1.7% | -4.3% to +0.1% | 3 / 8 / 5 | 0.2266 | 2 | not asked |
| ponytail vs does-nothing | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| ponytail vs does-nothing | facts kept in what the agent read in percent | 3,667 | 3,825 | +4.3% | 0.0% | +8.0% | -7.2% to +43.1% | 3 / 1 / 12 | 0.6250 | 0 | not asked |
| ponytail vs does-nothing | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| ponytail vs does-nothing | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| ponytail vs does-nothing | time to the first answer in ms | 1,001,858 | 1,324,993 | +32.3% | +12.7% | +18.7% | -2.9% to +46.5% | 8 / 8 / 0 | 1.0000 | 0 | not asked |
| ponytail vs does-nothing | time in tools in ms | 615,914 | 656,370 | +6.6% | -11.2% | -11.9% | -32.9% to +31.5% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| ponytail vs does-nothing | steps | 166 | 155 | -6.6% | -5.4% | -6.5% | -14.7% to +3.3% | 11 / 2 / 3 | 0.0225 | 0 | not asked |
| ponytail vs does-nothing | tool calls | 133 | 120 | -9.8% | -12.6% | -7.3% | -19.6% to +24.8% | 11 / 2 / 3 | 0.0225 | 0 | not proven |
| ponytail vs does-nothing | commands that asked the internet | 4 | 7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 41 jobs have any) |
| ponytail vs does-nothing | fresh input tokens | 1,271,984 | 1,235,840 | -2.8% | -3.6% | -1.8% | -4.9% to +2.7% | 9 / 4 / 3 | 0.2668 | 0 | not proven |
| ponytail vs does-nothing | cached input tokens | 3,123,492 | 2,785,933 | -10.8% | -12.0% | -8.7% | -22.2% to +17.4% | 11 / 3 / 2 | 0.0574 | 0 | not proven |
| ponytail vs does-nothing | output tokens | 117,800 | 100,063 | -15.1% | -11.4% | -10.2% | -18.0% to +3.7% | 13 / 3 / 0 | 0.0213 | 0 | not proven |
| ponytail vs does-nothing | thinking tokens | 35,524 | 35,072 | -1.3% | +0.3% | +2.2% | -12.5% to +23.1% | 7 / 8 / 1 | 1.0000 | 0 | not proven |
| rtk vs no-tool | cost in dollars | 6.3894 | 6.5219 | +2.1% | +1.8% | +1.9% | -1.7% to +6.6% | 6 / 8 / 2 | 0.7905 | 0 | not proven |
| rtk vs no-tool | total time in ms | 1,725,585 | 1,749,068 | +1.4% | +0.2% | +4.5% | -3.6% to +17.7% | 7 / 7 / 2 | 1.0000 | 0 | not asked |
| rtk vs no-tool | time waiting for the model in ms | 840,986 | 872,098 | +3.7% | -0.4% | +1.7% | -5.0% to +9.9% | 8 / 7 / 1 | 1.0000 | 0 | not proven |
| rtk vs no-tool | time waiting for the first token in ms | 176,973 | 181,228 | +2.4% | +6.4% | +0.9% | -12.9% to +14.1% | 6 / 9 / 1 | 0.6072 | 0 | not asked |
| rtk vs no-tool | time of the model at work in ms | 665,310 | 691,684 | +4.0% | +1.1% | +1.5% | -6.7% to +10.9% | 7 / 8 / 1 | 1.0000 | 0 | not asked |
| rtk vs no-tool | rest of the time in ms | 20,363 | 20,670 | +1.5% | +3.2% | +1.7% | -4.8% to +7.7% | 6 / 9 / 1 | 0.6072 | 0 | not asked |
| rtk vs no-tool | requests | 179 | 179 | 0.0% | -3.0% | -1.6% | -12.0% to +9.4% | 8 / 6 / 2 | 0.7905 | 0 | not proven |
| rtk vs no-tool | reasoning calls | 107 | 109 | +1.9% | 0.0% | +1.0% | -14.5% to +20.5% | 6 / 7 / 3 | 1.0000 | 0 | not asked |
| rtk vs no-tool | tokens from the cache in percent | 2,824 | 2,759 | -2.3% | -0.3% | -6.0% | -35.2% to +2.9% | 7 / 8 / 1 | 1.0000 | 0 | not asked |
| rtk vs no-tool | tokens from the cache after the first request in percent | 3,384 | 3,372 | -0.4% | +0.7% | -0.2% | -2.6% to +1.6% | 8 / 5 / 3 | 0.5811 | 2 | not asked |
| rtk vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| rtk vs no-tool | facts kept in what the agent read in percent | 3,917 | 3,567 | -8.9% | 0.0% | -14.8% | -49.6% to -2.4% | 1 / 5 / 10 | 0.2188 | 0 | not asked |
| rtk vs no-tool | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| rtk vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| rtk vs no-tool | time to the first answer in ms | 1,405,570 | 1,164,109 | -17.2% | -4.6% | -6.0% | -15.8% to +10.3% | 12 / 4 / 0 | 0.0768 | 0 | not asked |
| rtk vs no-tool | time in tools in ms | 862,939 | 855,486 | -0.9% | +16.9% | +23.0% | +0.6% to +64.8% | 4 / 11 / 1 | 0.1185 | 0 | not proven |
| rtk vs no-tool | steps | 179 | 179 | 0.0% | -3.0% | -1.6% | -12.0% to +9.4% | 8 / 6 / 2 | 0.7905 | 0 | not asked |
| rtk vs no-tool | tool calls | 149 | 143 | -4.0% | 0.0% | -6.3% | -24.3% to +8.0% | 7 / 6 / 3 | 1.0000 | 0 | not proven |
| rtk vs no-tool | commands that asked the internet | 5 | 7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (6 of 41 jobs have any) |
| rtk vs no-tool | fresh input tokens | 1,222,728 | 1,237,805 | +1.2% | +0.8% | +1.0% | -3.3% to +4.6% | 6 / 8 / 2 | 0.7905 | 0 | not proven |
| rtk vs no-tool | cached input tokens | 3,277,235 | 3,370,396 | +2.8% | -4.0% | -2.1% | -20.2% to +15.6% | 8 / 6 / 2 | 0.7905 | 0 | not proven |
| rtk vs no-tool | output tokens | 117,150 | 123,431 | +5.4% | -0.5% | +2.6% | -5.0% to +10.8% | 8 / 7 / 1 | 1.0000 | 0 | not proven |
| rtk vs no-tool | thinking tokens | 34,425 | 35,882 | +4.2% | -9.7% | -1.2% | -13.2% to +16.0% | 10 / 5 / 1 | 0.3018 | 0 | not proven |
| caveman vs no-tool | cost in dollars | 6.3894 | 6.5105 | +1.9% | +5.4% | +2.7% | -6.4% to +7.3% | 3 / 11 / 2 | 0.0574 | 0 | not proven |
| caveman vs no-tool | total time in ms | 1,725,585 | 1,468,879 | -14.9% | -13.2% | -16.7% | -31.1% to -8.0% | 13 / 3 / 0 | 0.0213 | 0 | not asked |
| caveman vs no-tool | time waiting for the model in ms | 840,986 | 679,208 | -19.2% | -15.1% | -20.1% | -35.2% to -13.5% | 16 / 0 / 0 | < 0.0001 | 0 | not proven |
| caveman vs no-tool | time waiting for the first token in ms | 176,973 | 144,038 | -18.6% | -4.1% | -12.3% | -30.2% to +0.3% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| caveman vs no-tool | time of the model at work in ms | 665,310 | 534,449 | -19.7% | -16.8% | -21.5% | -33.7% to -15.2% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| caveman vs no-tool | rest of the time in ms | 20,363 | 45,966 | +125.7% | +30.5% | +32.7% | +24.5% to +53.0% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| caveman vs no-tool | requests | 179 | 167 | -6.7% | 0.0% | -8.4% | -27.5% to +1.4% | 7 / 3 / 6 | 0.3438 | 0 | not proven |
| caveman vs no-tool | reasoning calls | 107 | 98 | -8.4% | -2.8% | -9.2% | -30.5% to +7.0% | 8 / 5 / 3 | 0.5811 | 0 | not asked |
| caveman vs no-tool | tokens from the cache in percent | 2,824 | 2,711 | -4.0% | +0.2% | -7.9% | -47.1% to +2.3% | 7 / 6 / 3 | 1.0000 | 0 | not asked |
| caveman vs no-tool | tokens from the cache after the first request in percent | 3,384 | 3,428 | +1.3% | +2.4% | +1.1% | -3.3% to +3.4% | 11 / 4 / 1 | 0.1185 | 2 | not asked |
| caveman vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| caveman vs no-tool | facts kept in what the agent read in percent | 3,917 | 3,792 | -3.2% | 0.0% | -6.6% | -49.3% to +1.9% | 1 / 3 / 12 | 0.6250 | 0 | not asked |
| caveman vs no-tool | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| caveman vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| caveman vs no-tool | time to the first answer in ms | 1,405,570 | 1,079,298 | -23.2% | -17.5% | -14.4% | -29.1% to +4.3% | 12 / 4 / 0 | 0.0768 | 0 | not asked |
| caveman vs no-tool | time in tools in ms | 862,939 | 744,426 | -13.7% | -17.1% | -22.1% | -53.2% to +1.4% | 10 / 6 / 0 | 0.4545 | 0 | not proven |
| caveman vs no-tool | steps | 179 | 167 | -6.7% | 0.0% | -8.4% | -27.5% to +1.4% | 7 / 3 / 6 | 0.3438 | 0 | not asked |
| caveman vs no-tool | tool calls | 149 | 129 | -13.4% | -6.5% | -15.8% | -41.0% to -0.9% | 8 / 4 / 4 | 0.3877 | 0 | not proven |
| caveman vs no-tool | commands that asked the internet | 5 | 3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 41 jobs have any) |
| caveman vs no-tool | fresh input tokens | 1,222,728 | 1,308,003 | +7.0% | +10.3% | +7.1% | +1.0% to +11.5% | 3 / 13 / 0 | 0.0213 | 0 | not proven |
| caveman vs no-tool | cached input tokens | 3,277,235 | 3,325,459 | +1.5% | +4.8% | -3.3% | -40.7% to +16.2% | 6 / 10 / 0 | 0.4545 | 0 | not proven |
| caveman vs no-tool | output tokens | 117,150 | 94,666 | -19.2% | -17.0% | -21.1% | -36.1% to -15.1% | 16 / 0 / 0 | < 0.0001 | 0 | not proven |
| caveman vs no-tool | thinking tokens | 34,425 | 31,272 | -9.2% | -9.2% | -9.0% | -21.1% to +2.8% | 11 / 5 / 0 | 0.2101 | 0 | not proven |
| ponytail vs no-tool | cost in dollars | 6.3894 | 6.222 | -2.6% | -1.3% | -1.1% | -5.5% to +3.6% | 8 / 6 / 2 | 0.7905 | 0 | not proven |
| ponytail vs no-tool | total time in ms | 1,725,585 | 1,426,608 | -17.3% | -6.8% | -9.2% | -20.0% to +0.5% | 13 / 2 / 1 | 0.0074 | 0 | not asked |
| ponytail vs no-tool | time waiting for the model in ms | 840,986 | 711,356 | -15.4% | -10.2% | -12.9% | -20.9% to -6.4% | 15 / 1 / 0 | 0.0005 | 0 | not proven |
| ponytail vs no-tool | time waiting for the first token in ms | 176,973 | 137,009 | -22.6% | -14.0% | -14.4% | -24.4% to -4.2% | 13 / 3 / 0 | 0.0213 | 0 | not asked |
| ponytail vs no-tool | time of the model at work in ms | 665,310 | 574,224 | -13.7% | -10.5% | -12.1% | -21.1% to -5.5% | 12 / 2 / 2 | 0.0129 | 0 | not asked |
| ponytail vs no-tool | rest of the time in ms | 20,363 | 59,005 | +189.8% | +81.2% | +86.0% | +67.2% to +115.1% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| ponytail vs no-tool | requests | 179 | 155 | -13.4% | -12.9% | -13.9% | -20.8% to -4.7% | 14 / 2 / 0 | 0.0042 | 0 | not proven |
| ponytail vs no-tool | reasoning calls | 107 | 92 | -14.0% | -12.5% | -14.5% | -28.3% to +1.1% | 10 / 3 / 3 | 0.0923 | 0 | not asked |
| ponytail vs no-tool | tokens from the cache in percent | 2,824 | 2,639 | -6.5% | -6.5% | -7.0% | -11.9% to -2.6% | 2 / 13 / 1 | 0.0074 | 0 | not asked |
| ponytail vs no-tool | tokens from the cache after the first request in percent | 3,384 | 3,347 | -1.1% | -0.6% | -1.1% | -3.7% to +1.1% | 6 / 8 / 2 | 0.7905 | 2 | not asked |
| ponytail vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| ponytail vs no-tool | facts kept in what the agent read in percent | 3,917 | 3,825 | -2.3% | 0.0% | -3.9% | -20.4% to +3.4% | 2 / 3 / 11 | 1.0000 | 0 | not asked |
| ponytail vs no-tool | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| ponytail vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| ponytail vs no-tool | time to the first answer in ms | 1,405,570 | 1,324,993 | -5.7% | +4.6% | -1.1% | -17.1% to +14.8% | 7 / 9 / 0 | 0.8036 | 0 | not asked |
| ponytail vs no-tool | time in tools in ms | 862,939 | 656,370 | -23.9% | -18.5% | -22.7% | -42.4% to -7.0% | 12 / 4 / 0 | 0.0768 | 0 | not proven |
| ponytail vs no-tool | steps | 179 | 155 | -13.4% | -12.9% | -13.9% | -20.8% to -4.7% | 14 / 2 / 0 | 0.0042 | 0 | not asked |
| ponytail vs no-tool | tool calls | 149 | 120 | -19.5% | -24.2% | -20.9% | -29.4% to -6.2% | 14 / 2 / 0 | 0.0042 | 0 | not proven |
| ponytail vs no-tool | commands that asked the internet | 5 | 7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 41 jobs have any) |
| ponytail vs no-tool | fresh input tokens | 1,222,728 | 1,235,840 | +1.1% | +1.5% | +1.8% | -2.2% to +6.7% | 6 / 8 / 2 | 0.7905 | 0 | not proven |
| ponytail vs no-tool | cached input tokens | 3,277,235 | 2,785,933 | -15.0% | -15.4% | -16.3% | -27.3% to -2.1% | 14 / 2 / 0 | 0.0042 | 0 | not proven |
| ponytail vs no-tool | output tokens | 117,150 | 100,063 | -14.6% | -13.6% | -12.6% | -18.2% to -6.2% | 14 / 1 / 1 | 0.0010 | 0 | not proven |
| ponytail vs no-tool | thinking tokens | 34,425 | 35,072 | +1.9% | -2.9% | 0.0% | -10.0% to +10.3% | 9 / 7 / 0 | 0.8036 | 0 | not proven |
| one-sentence vs no-tool | cost in dollars | 6.3894 | 5.6619 | -11.4% | -9.7% | -10.6% | -13.6% to -7.8% | 15 / 1 / 0 | 0.0005 | 0 | not proven |
| one-sentence vs no-tool | total time in ms | 1,725,585 | 1,182,853 | -31.5% | -17.4% | -18.4% | -26.8% to -6.6% | 15 / 1 / 0 | 0.0005 | 0 | not asked |
| one-sentence vs no-tool | time waiting for the model in ms | 840,986 | 659,177 | -21.6% | -20.9% | -20.5% | -24.7% to -16.2% | 16 / 0 / 0 | < 0.0001 | 0 | not proven |
| one-sentence vs no-tool | time waiting for the first token in ms | 176,973 | 161,474 | -8.8% | -10.0% | -9.6% | -18.0% to -1.5% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| one-sentence vs no-tool | time of the model at work in ms | 665,310 | 499,308 | -25.0% | -24.7% | -24.2% | -28.0% to -19.7% | 16 / 0 / 0 | < 0.0001 | 0 | not asked |
| one-sentence vs no-tool | rest of the time in ms | 20,363 | 20,635 | +1.3% | +1.6% | +1.2% | -4.4% to +6.1% | 5 / 8 / 3 | 0.5811 | 0 | not asked |
| one-sentence vs no-tool | requests | 179 | 163 | -8.9% | -8.1% | -9.5% | -20.8% to -2.1% | 9 / 5 / 2 | 0.4240 | 0 | not proven |
| one-sentence vs no-tool | reasoning calls | 107 | 96 | -10.3% | 0.0% | -11.0% | -27.9% to +1.7% | 7 / 6 / 3 | 1.0000 | 0 | not asked |
| one-sentence vs no-tool | tokens from the cache in percent | 2,824 | 2,708 | -4.1% | -3.0% | -7.7% | -41.8% to +1.1% | 7 / 9 / 0 | 0.8036 | 0 | not asked |
| one-sentence vs no-tool | tokens from the cache after the first request in percent | 3,384 | 3,408 | +0.7% | +1.1% | +0.5% | -1.3% to +2.4% | 8 / 6 / 2 | 0.7905 | 2 | not asked |
| one-sentence vs no-tool | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| one-sentence vs no-tool | facts kept in what the agent read in percent | 3,917 | 3,625 | -7.4% | 0.0% | -12.8% | -68.3% to -1.9% | 0 / 5 / 11 | 0.0625 | 0 | not asked |
| one-sentence vs no-tool | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| one-sentence vs no-tool | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| one-sentence vs no-tool | time to the first answer in ms | 1,405,570 | 1,035,416 | -26.3% | -17.6% | -10.3% | -25.1% to +14.0% | 12 / 4 / 0 | 0.0768 | 0 | not asked |
| one-sentence vs no-tool | time in tools in ms | 862,939 | 501,436 | -41.9% | -17.8% | -15.0% | -32.7% to +8.8% | 10 / 5 / 1 | 0.3018 | 0 | not proven |
| one-sentence vs no-tool | steps | 179 | 163 | -8.9% | -8.1% | -9.5% | -20.8% to -2.1% | 9 / 5 / 2 | 0.4240 | 0 | not asked |
| one-sentence vs no-tool | tool calls | 149 | 129 | -13.4% | -12.9% | -14.5% | -33.4% to -2.7% | 10 / 4 / 2 | 0.1796 | 0 | not proven |
| one-sentence vs no-tool | commands that asked the internet | 5 | 3 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (5 of 41 jobs have any) |
| one-sentence vs no-tool | fresh input tokens | 1,222,728 | 1,129,011 | -7.7% | -6.9% | -7.6% | -11.0% to -4.2% | 15 / 1 / 0 | 0.0005 | 0 | not proven |
| one-sentence vs no-tool | cached input tokens | 3,277,235 | 2,733,217 | -16.6% | -15.0% | -17.4% | -36.8% to -5.4% | 10 / 5 / 1 | 0.3018 | 0 | not proven |
| one-sentence vs no-tool | output tokens | 117,150 | 87,316 | -25.5% | -26.2% | -23.8% | -27.6% to -18.9% | 16 / 0 / 0 | < 0.0001 | 0 | not proven |
| one-sentence vs no-tool | thinking tokens | 34,425 | 28,871 | -16.1% | -19.8% | -19.0% | -30.0% to -8.6% | 12 / 3 / 1 | 0.0352 | 0 | not proven |
| ponytail vs one-sentence | cost in dollars | 5.6619 | 6.222 | +9.9% | +8.5% | +10.6% | +6.6% to +16.0% | 0 / 15 / 1 | 0.0001 | 0 | not proven |
| ponytail vs one-sentence | total time in ms | 1,182,853 | 1,426,608 | +20.6% | +8.4% | +11.3% | -2.2% to +28.1% | 3 / 12 / 1 | 0.0352 | 0 | not asked |
| ponytail vs one-sentence | time waiting for the model in ms | 659,177 | 711,356 | +7.9% | +10.2% | +9.7% | -0.6% to +17.3% | 3 / 13 / 0 | 0.0213 | 0 | not proven |
| ponytail vs one-sentence | time waiting for the first token in ms | 161,474 | 137,009 | -15.2% | -5.2% | -5.1% | -15.2% to +3.8% | 9 / 6 / 1 | 0.6072 | 0 | not asked |
| ponytail vs one-sentence | time of the model at work in ms | 499,308 | 574,224 | +15.0% | +17.9% | +15.8% | +4.9% to +24.8% | 1 / 15 / 0 | 0.0005 | 0 | not asked |
| ponytail vs one-sentence | rest of the time in ms | 20,635 | 59,005 | +185.9% | +71.9% | +83.8% | +67.0% to +114.8% | 0 / 16 / 0 | < 0.0001 | 0 | not asked |
| ponytail vs one-sentence | requests | 163 | 155 | -4.9% | -3.0% | -4.6% | -12.0% to +3.4% | 8 / 3 / 5 | 0.2266 | 0 | not proven |
| ponytail vs one-sentence | reasoning calls | 96 | 92 | -4.2% | -15.4% | -4.1% | -14.6% to +15.1% | 10 / 5 / 1 | 0.3018 | 0 | not asked |
| ponytail vs one-sentence | tokens from the cache in percent | 2,708 | 2,639 | -2.6% | -1.6% | +1.7% | -7.5% to +38.6% | 4 / 9 / 3 | 0.2668 | 0 | not asked |
| ponytail vs one-sentence | tokens from the cache after the first request in percent | 3,408 | 3,347 | -1.8% | -1.5% | -1.6% | -3.7% to +0.3% | 4 / 9 / 3 | 0.2668 | 2 | not asked |
| ponytail vs one-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 41 jobs have any) |
| ponytail vs one-sentence | facts kept in what the agent read in percent | 3,625 | 3,825 | +5.5% | 0.0% | +10.2% | -0.5% to +51.5% | 4 / 1 / 11 | 0.3750 | 0 | not asked |
| ponytail vs one-sentence | facts kept in the answer in percent | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 16 | 1.0000 | 25 | not asked |
| ponytail vs one-sentence | wrong statements in the answer | 0 | 0 | - | - | none in most jobs | - | - | - | 35 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) |
| ponytail vs one-sentence | time to the first answer in ms | 1,035,416 | 1,324,993 | +28.0% | +6.9% | +9.1% | -10.7% to +28.3% | 4 / 12 / 0 | 0.0768 | 0 | not asked |
| ponytail vs one-sentence | time in tools in ms | 501,436 | 656,370 | +30.9% | -6.4% | -5.2% | -26.3% to +26.8% | 10 / 5 / 1 | 0.3018 | 0 | not proven |
| ponytail vs one-sentence | steps | 163 | 155 | -4.9% | -3.0% | -4.6% | -12.0% to +3.4% | 8 / 3 / 5 | 0.2266 | 0 | not asked |
| ponytail vs one-sentence | tool calls | 129 | 120 | -7.0% | -8.8% | -5.5% | -18.0% to +17.6% | 9 / 3 / 4 | 0.1460 | 0 | not proven |
| ponytail vs one-sentence | commands that asked the internet | 3 | 7 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (6 of 41 jobs have any) |
| ponytail vs one-sentence | fresh input tokens | 1,129,011 | 1,235,840 | +9.5% | +9.5% | +10.2% | +6.5% to +15.1% | 0 / 15 / 1 | 0.0001 | 0 | not proven |
| ponytail vs one-sentence | cached input tokens | 2,733,217 | 2,785,933 | +1.9% | +1.4% | +3.2% | -11.0% to +27.0% | 6 / 8 / 2 | 0.7905 | 0 | not proven |
| ponytail vs one-sentence | output tokens | 87,316 | 100,063 | +14.6% | +17.0% | +14.8% | +8.4% to +22.9% | 0 / 15 / 1 | 0.0001 | 0 | not proven |
| ponytail vs one-sentence | thinking tokens | 28,871 | 35,072 | +21.5% | +19.6% | +22.5% | +10.9% to +40.2% | 2 / 13 / 1 | 0.0074 | 0 | not proven |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: does-nothing vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.8548 | 1.9065 | +2.8% | +2.4% | -5.1% to +13.3% | not proven | not measured |
| build | total time in ms | 9 | 9 | 849,449 | 627,036 | -26.2% | -20.2% | -46.2% to -4.8% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 324,603 | 327,009 | +0.7% | -1.1% | -8.4% to +12.0% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 44,937 | 34,919 | -22.3% | -22.8% | -36.5% to -8.6% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 279,622 | 292,159 | +4.5% | +4.7% | -4.5% to +15.0% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,355 | 5,267 | +20.9% | +20.7% | +9.0% to +42.8% | not asked | not measured |
| build | requests | 9 | 9 | 47 | 40 | -14.9% | -16.2% | -24.3% to +1.4% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31 | 26 | -16.1% | -16.9% | -26.9% to -2.5% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 676.193 | 627.453 | -7.2% | -7.4% | -11.5% to -1.1% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 782.386 | 764.491 | -2.3% | -2.4% | -7.7% to +0.4% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 900 | 800 | -11.1% | -20.0% | -36.4% to +7.7% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 718,082 | 474,301 | -33.9% | -21.3% | -54.9% to +31.9% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 520,535 | 294,691 | -43.4% | -40.5% | -76.3% to -15.0% | not proven | not measured |
| build | steps | 9 | 9 | 47 | 40 | -14.9% | -16.2% | -24.3% to +1.4% | not asked | not measured |
| build | tool calls | 9 | 9 | 41 | 35 | -14.6% | -19.0% | -30.1% to +4.5% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 314,282 | 328,630 | +4.6% | +4.0% | -3.8% to +16.2% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,002,093 | 820,527 | -18.1% | -20.1% | -32.1% to +16.5% | not proven | not measured |
| build | output tokens | 9 | 9 | 49,766 | 51,008 | +2.5% | +1.6% | -6.3% to +14.3% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 14,660 | 15,788 | +7.7% | +6.0% | -2.8% to +19.7% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.5877 | 2.6653 | +3.0% | +3.2% | -2.6% to +8.7% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 663,136 | 631,189 | -4.8% | -4.8% | -30.5% to +12.0% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 317,408 | 306,361 | -3.5% | -3.5% | -15.7% to +5.6% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 68,924 | 66,751 | -3.2% | -3.1% | -13.4% to +7.7% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 249,633 | 239,431 | -4.1% | -4.4% | -18.3% to +4.9% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,502 | 9,772 | +14.9% | +16.5% | -3.6% to +26.6% | not asked | not measured |
| fix | requests | 16 | 16 | 80 | 76 | -5.0% | -5.1% | -13.6% to +3.5% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 46 | 47 | +2.2% | +1.0% | -10.6% to +18.3% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,190 | 1,177 | -1.0% | -1.0% | -4.4% to +1.8% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,402 | 1,410 | +0.6% | +0.6% | -1.1% to +2.2% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 504,564 | 363,456 | -28.0% | -18.1% | -45.2% to +8.6% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 336,077 | 315,235 | -6.2% | -5.8% | -45.6% to +32.1% | not proven | not measured |
| fix | steps | 16 | 16 | 80 | 76 | -5.0% | -5.1% | -13.6% to +3.5% | not asked | not measured |
| fix | tool calls | 16 | 16 | 71 | 62 | -12.7% | -11.2% | -24.1% to +1.6% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 3 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 497,821 | 518,376 | +4.1% | +4.2% | -1.1% to +9.0% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,542,549 | 1,543,585 | +0.1% | +0.4% | -13.4% to +14.5% | not proven | not measured |
| fix | output tokens | 16 | 16 | 44,252 | 43,779 | -1.1% | -1.6% | -16.5% to +7.9% | not proven | not measured |
| fix | thinking tokens | 16 | 16 | 12,953 | 12,424 | -4.1% | -2.5% | -18.5% to +15.5% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9469 | 2.0058 | +3.0% | +3.0% | -5.4% to +9.7% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 213,000 | 211,672 | -0.6% | -2.1% | -11.0% to +6.8% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 198,975 | 196,921 | -1.0% | -3.2% | -13.0% to +6.1% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 63,112 | 60,652 | -3.9% | -6.7% | -28.0% to +6.7% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,055 | 136,181 | +0.1% | -1.6% | -11.3% to +10.1% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 7,506 | 8,851 | +17.9% | +17.7% | +11.1% to +24.0% | not asked | not measured |
| understand | requests | 16 | 16 | 52 | 50 | -3.8% | -5.8% | -25.9% to +7.4% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 30 | 0.0% | +0.4% | -25.1% to +26.6% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 958.225 | 914.942 | -4.5% | -10.3% | -70.4% to +7.0% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,200 | 1,226 | +2.2% | +2.3% | +0.4% to +4.2% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,417 | 1,267 | -10.6% | -14.8% | -72.8% to +4.0% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 182,924 | 164,101 | -10.3% | -9.3% | -41.0% to +6.6% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 6,327 | 5,988 | -5.4% | +7.6% | -51.8% to +58.2% | not proven | not measured |
| understand | steps | 16 | 16 | 52 | 50 | -3.8% | -5.8% | -25.9% to +7.4% | not asked | not measured |
| understand | tool calls | 16 | 16 | 37 | 36 | -2.7% | -9.7% | -44.5% to +14.8% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 410,625 | 424,978 | +3.5% | +3.7% | -4.6% to +10.3% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 732,593 | 759,380 | +3.7% | -4.3% | -43.3% to +22.0% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,132 | 23,013 | -0.5% | -2.4% | -10.7% to +9.1% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,812 | 7,312 | +7.3% | +1.6% | -21.8% to +25.8% | not proven | not measured |

## By group: rtk vs does-nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.9065 | 1.7879 | -6.2% | -5.4% | -14.1% to -0.5% | not proven | not measured |
| build | total time in ms | 9 | 9 | 627,036 | 737,113 | +17.6% | +13.5% | -9.4% to +104.0% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 327,009 | 310,020 | -5.2% | -4.4% | -24.8% to +4.6% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 34,919 | 37,687 | +7.9% | +6.1% | -17.2% to +38.4% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 292,159 | 272,563 | -6.7% | -6.5% | -32.6% to +3.0% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 5,267 | 4,413 | -16.2% | -16.3% | -25.9% to -5.7% | not asked | not measured |
| build | requests | 9 | 9 | 40 | 40 | 0.0% | -1.1% | -19.6% to +14.4% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 26 | 28 | +7.7% | +3.2% | -11.0% to +20.2% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 627.453 | 625.383 | -0.3% | -0.7% | -9.0% to +7.6% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 764.491 | 753.307 | -1.5% | -1.6% | -6.8% to +5.0% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 800 | 766.667 | -4.2% | -4.3% | -8.5% to +1.5% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 474,301 | 516,583 | +8.9% | -1.4% | -29.3% to +24.4% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 294,691 | 422,450 | +43.4% | +41.0% | -5.2% to +542.5% | not proven | not measured |
| build | steps | 9 | 9 | 40 | 40 | 0.0% | -1.1% | -19.6% to +14.4% | not asked | not measured |
| build | tool calls | 9 | 9 | 35 | 33 | -5.7% | -3.0% | -31.9% to +14.4% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 328,630 | 305,764 | -7.0% | -6.0% | -11.8% to +0.6% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 820,527 | 802,298 | -2.2% | -5.2% | -29.7% to +19.0% | not proven | not measured |
| build | output tokens | 9 | 9 | 51,008 | 48,477 | -5.0% | -4.1% | -25.1% to +4.4% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 15,788 | 14,389 | -8.9% | -9.5% | -23.4% to +2.9% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6653 | 2.7481 | +3.1% | +2.0% | -4.7% to +13.9% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 631,189 | 778,272 | +23.3% | +20.7% | +0.9% to +90.3% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 306,361 | 355,400 | +16.0% | +12.9% | -0.1% to +48.5% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 66,751 | 77,901 | +16.7% | +15.3% | +2.9% to +43.5% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 239,431 | 277,958 | +16.1% | +12.3% | -2.9% to +53.0% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,772 | 8,665 | -11.3% | -12.3% | -18.8% to -0.7% | not asked | not measured |
| fix | requests | 16 | 16 | 76 | 85 | +11.8% | +10.8% | +2.3% to +26.4% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 47 | 50 | +6.4% | +2.8% | -12.9% to +20.3% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,177 | 1,208 | +2.6% | +2.5% | 0.0% to +7.4% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,410 | 1,410 | 0.0% | 0.0% | -1.5% to +1.6% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,550 | -3.1% | -4.1% | -8.0% to +1.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 363,456 | 467,357 | +28.6% | +15.5% | -16.1% to +74.5% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 315,235 | 413,748 | +31.3% | +34.6% | -1.1% to +334.5% | not proven | not measured |
| fix | steps | 16 | 16 | 76 | 85 | +11.8% | +10.8% | +2.3% to +26.4% | not asked | not measured |
| fix | tool calls | 16 | 16 | 62 | 71 | +14.5% | +13.2% | +1.3% to +31.2% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 518,376 | 515,950 | -0.5% | -1.3% | -6.7% to +6.3% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,543,585 | 1,744,774 | +13.0% | +9.8% | -3.8% to +39.0% | not proven | not measured |
| fix | output tokens | 16 | 16 | 43,779 | 51,021 | +16.5% | +13.5% | -0.3% to +53.1% | not proven | not measured |
| fix | thinking tokens | 16 | 16 | 12,424 | 14,021 | +12.9% | +2.3% | -15.5% to +48.1% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 2.0058 | 1.9858 | -1.0% | -1.7% | -6.2% to +2.3% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 211,672 | 233,683 | +10.4% | +3.2% | -10.6% to +18.5% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 196,921 | 206,678 | +5.0% | +1.2% | -12.8% to +14.8% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 60,652 | 65,640 | +8.2% | +7.4% | -8.8% to +20.5% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,181 | 141,163 | +3.7% | -0.7% | -16.5% to +15.0% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,851 | 7,592 | -14.2% | -13.9% | -19.7% to -8.5% | not asked | not measured |
| understand | requests | 16 | 16 | 50 | 54 | +8.0% | +5.5% | -6.6% to +17.9% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 31 | +3.3% | +4.6% | -21.4% to +34.8% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 914.942 | 925.228 | +1.1% | +0.5% | -6.7% to +6.3% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,226 | 1,208 | -1.5% | -1.6% | -4.4% to +1.3% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,267 | 1,250 | -1.3% | -6.3% | -46.2% to +16.0% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 164,101 | 180,169 | +9.8% | +10.2% | -10.2% to +50.3% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 5,988 | 19,288 | +222.1% | +20.3% | -5.8% to +101.5% | not proven | not measured |
| understand | steps | 16 | 16 | 50 | 54 | +8.0% | +5.5% | -6.6% to +17.9% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36 | 39 | +8.3% | +4.8% | -12.5% to +20.6% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 424,978 | 416,091 | -2.1% | -2.6% | -6.4% to +1.4% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 759,380 | 823,324 | +8.4% | +2.7% | -16.4% to +22.9% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,013 | 23,933 | +4.0% | -0.4% | -14.4% to +12.3% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 7,312 | 7,472 | +2.2% | +0.7% | -22.8% to +34.1% | not proven | not measured |

## By group: caveman vs does-nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.9065 | 1.8472 | -3.1% | -1.5% | -10.6% to +8.3% | not proven | not measured |
| build | total time in ms | 9 | 9 | 627,036 | 722,042 | +15.2% | +1.4% | -21.7% to +88.0% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 327,009 | 274,120 | -16.2% | -14.6% | -25.7% to +4.8% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 34,919 | 39,724 | +13.8% | +12.8% | -9.9% to +47.0% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 292,159 | 234,182 | -19.8% | -18.4% | -31.0% to +0.8% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 5,267 | 5,932 | +12.6% | +12.0% | -2.5% to +30.8% | not asked | not measured |
| build | requests | 9 | 9 | 40 | 41 | +2.5% | +4.0% | -15.4% to +19.8% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 26 | 26 | 0.0% | -1.3% | -18.0% to +16.9% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 627.453 | 647.962 | +3.3% | +3.3% | -4.1% to +11.1% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 764.491 | 781.026 | +2.2% | +2.1% | -1.1% to +6.6% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 800 | 900 | +12.5% | +25.0% | -7.1% to +57.1% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 474,301 | 493,117 | +4.0% | -3.8% | -37.6% to +80.0% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 294,691 | 442,204 | +50.1% | +9.4% | -38.1% to +128.1% | not proven | not measured |
| build | steps | 9 | 9 | 40 | 41 | +2.5% | +4.0% | -15.4% to +19.8% | not asked | not measured |
| build | tool calls | 9 | 9 | 35 | 34 | -2.9% | +3.4% | -26.0% to +24.8% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 328,630 | 335,812 | +2.2% | +3.4% | -7.6% to +10.2% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 820,527 | 906,305 | +10.5% | +14.9% | -20.4% to +47.1% | not proven | not measured |
| build | output tokens | 9 | 9 | 51,008 | 41,348 | -18.9% | -17.0% | -28.1% to -0.9% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 15,788 | 13,345 | -15.5% | -15.7% | -31.2% to +42.2% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6653 | 2.5709 | -3.5% | -3.2% | -8.0% to +1.3% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 631,189 | 564,128 | -10.6% | -12.1% | -24.4% to +7.9% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 306,361 | 258,126 | -15.7% | -16.8% | -26.4% to -8.3% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 66,751 | 66,380 | -0.6% | -1.8% | -9.5% to +7.4% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 239,431 | 191,186 | -20.1% | -20.8% | -31.3% to -10.4% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,772 | 10,098 | +3.3% | +3.4% | -0.9% to +8.7% | not asked | not measured |
| fix | requests | 16 | 16 | 76 | 79 | +3.9% | +2.4% | -6.0% to +13.6% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 47 | 48 | +2.1% | -0.4% | -20.8% to +21.6% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,177 | 1,189 | +1.0% | +0.7% | -4.1% to +4.1% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,410 | 1,440 | +2.1% | +2.0% | -0.1% to +4.1% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,567 | -2.1% | -2.5% | -4.9% to +0.6% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 363,456 | 419,388 | +15.4% | -1.6% | -25.2% to +60.6% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 315,235 | 296,464 | -6.0% | -7.3% | -38.1% to +64.7% | not proven | not measured |
| fix | steps | 16 | 16 | 76 | 79 | +3.9% | +2.4% | -6.0% to +13.6% | not asked | not measured |
| fix | tool calls | 16 | 16 | 62 | 63 | +1.6% | -0.2% | -10.9% to +8.5% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 518,376 | 514,211 | -0.8% | -0.3% | -6.8% to +4.0% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,543,585 | 1,678,119 | +8.7% | +5.6% | -10.8% to +19.9% | not proven | not measured |
| fix | output tokens | 16 | 16 | 43,779 | 34,658 | -20.8% | -21.9% | -32.3% to -13.2% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 12,424 | 10,633 | -14.4% | -16.3% | -28.4% to +3.4% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 2.0058 | 2.0924 | +4.3% | +5.0% | +0.3% to +14.0% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 211,672 | 182,709 | -13.7% | -14.0% | -22.5% to -6.1% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 196,921 | 146,962 | -25.4% | -19.7% | -35.3% to -9.0% | faster | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 60,652 | 37,934 | -37.5% | -14.1% | -46.5% to +0.8% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,181 | 109,081 | -19.9% | -19.5% | -27.5% to -8.2% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,851 | 29,936 | +238.2% | +26.9% | +8.8% to +252.9% | not asked | not measured |
| understand | requests | 16 | 16 | 50 | 47 | -6.0% | -6.2% | -16.3% to +2.0% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 24 | -20.0% | -15.7% | -34.3% to +3.5% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 914.942 | 873.741 | -4.5% | -4.7% | -17.3% to +1.2% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,226 | 1,207 | -1.5% | -1.8% | -8.7% to +1.6% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,267 | 1,325 | +4.6% | +4.3% | -4.5% to +21.0% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 164,101 | 166,793 | +1.6% | +3.7% | -13.3% to +46.2% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 5,988 | 5,758 | -3.8% | -38.7% | -57.5% to -4.0% | faster | not measured |
| understand | steps | 16 | 16 | 50 | 47 | -6.0% | -6.2% | -16.3% to +2.0% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36 | 32 | -11.1% | -10.8% | -27.1% to +1.8% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 424,978 | 457,980 | +7.8% | +8.0% | +3.4% to +18.5% | more fresh input tokens | not measured |
| understand | cached input tokens | 16 | 16 | 759,380 | 741,035 | -2.4% | -3.7% | -24.0% to +13.1% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,013 | 18,660 | -18.9% | -18.5% | -25.7% to -7.2% | fewer output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 7,312 | 7,294 | -0.2% | +3.3% | -16.0% to +34.1% | not proven | not measured |

## By group: ponytail vs does-nothing

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.9065 | 1.716 | -10.0% | -8.4% | -16.0% to -1.1% | not proven | not measured |
| build | total time in ms | 9 | 9 | 627,036 | 631,281 | +0.7% | -1.5% | -29.0% to +51.2% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 327,009 | 270,161 | -17.4% | -14.7% | -23.3% to -2.9% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 34,919 | 35,311 | +1.1% | +1.4% | -12.0% to +26.4% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 292,159 | 234,731 | -19.7% | -18.2% | -26.2% to -1.4% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 5,267 | 10,210 | +93.8% | +74.3% | +39.8% to +220.7% | not asked | not measured |
| build | requests | 9 | 9 | 40 | 38 | -5.0% | -4.1% | -13.5% to +7.6% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 26 | 25 | -3.8% | -4.3% | -19.2% to +7.7% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 627.453 | 622.818 | -0.7% | -0.8% | -6.9% to +3.2% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 764.491 | 762.994 | -0.2% | -0.3% | -4.1% to +2.0% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 800 | 850 | +6.2% | +16.0% | -20.6% to +183.8% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 474,301 | 623,307 | +31.4% | +21.9% | -12.7% to +536.7% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 294,691 | 351,029 | +19.1% | +25.0% | -31.9% to +260.1% | not proven | not measured |
| build | steps | 9 | 9 | 40 | 38 | -5.0% | -4.1% | -13.5% to +7.6% | not asked | not measured |
| build | tool calls | 9 | 9 | 35 | 33 | -5.7% | -3.5% | -24.7% to +11.9% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 328,630 | 308,276 | -6.2% | -5.0% | -13.4% to +1.1% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 820,527 | 737,242 | -10.2% | -6.9% | -28.1% to +11.9% | not proven | not measured |
| build | output tokens | 9 | 9 | 51,008 | 40,929 | -19.8% | -17.6% | -24.9% to -6.1% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 15,788 | 14,903 | -5.6% | -7.1% | -26.1% to +20.1% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.6653 | 2.5439 | -4.6% | -4.5% | -9.7% to -0.3% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 631,189 | 599,023 | -5.1% | -1.5% | -20.5% to +38.4% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 306,361 | 281,281 | -8.2% | -9.0% | -18.5% to +9.9% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 66,751 | 63,017 | -5.6% | -6.5% | -21.0% to +10.3% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 239,431 | 218,113 | -8.9% | -9.8% | -20.9% to +15.2% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 9,772 | 14,751 | +51.0% | +48.3% | +37.5% to +61.9% | not asked | not measured |
| fix | requests | 16 | 16 | 76 | 73 | -3.9% | -4.9% | -17.3% to +5.0% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 47 | 45 | -4.3% | -4.1% | -21.3% to +14.6% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,177 | 1,158 | -1.7% | -1.7% | -7.6% to +1.6% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,410 | 1,408 | -0.2% | -0.2% | -2.8% to +1.3% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 363,456 | 542,426 | +49.2% | +27.6% | -12.4% to +117.1% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 315,235 | 303,142 | -3.8% | +9.1% | -23.9% to +96.0% | not proven | not measured |
| fix | steps | 16 | 16 | 76 | 73 | -3.9% | -4.9% | -17.3% to +5.0% | not asked | not measured |
| fix | tool calls | 16 | 16 | 62 | 59 | -4.8% | -7.3% | -21.8% to +6.0% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 518,376 | 502,827 | -3.0% | -2.8% | -6.8% to +0.4% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,543,585 | 1,445,209 | -6.4% | -8.2% | -23.8% to +5.6% | not proven | not measured |
| fix | output tokens | 16 | 16 | 43,779 | 38,835 | -11.3% | -12.0% | -21.6% to +12.0% | not proven | not measured |
| fix | thinking tokens | 16 | 16 | 12,424 | 13,313 | +7.2% | +2.2% | -15.8% to +27.5% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 2.0058 | 1.9621 | -2.2% | -1.4% | -8.1% to +12.6% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 211,672 | 196,304 | -7.3% | -4.2% | -14.2% to +9.7% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 196,921 | 159,914 | -18.8% | -11.3% | -27.7% to +3.5% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 60,652 | 38,681 | -36.2% | -10.8% | -36.4% to +14.6% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,181 | 121,380 | -10.9% | -9.9% | -27.4% to +5.0% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 8,851 | 34,044 | +284.6% | +65.0% | +43.2% to +295.1% | not asked | not measured |
| understand | requests | 16 | 16 | 50 | 44 | -12.0% | -10.2% | -22.2% to +9.3% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 22 | -26.7% | -22.2% | -42.0% to +4.9% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 914.942 | 858.845 | -6.1% | +1.5% | -16.5% to +98.7% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,226 | 1,177 | -4.0% | -4.4% | -11.1% to -0.5% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,267 | 1,375 | +8.6% | +8.8% | -24.8% to +58.9% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 164,101 | 159,260 | -3.0% | +2.3% | -10.8% to +28.1% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 5,988 | 2,199 | -63.3% | -44.1% | -63.4% to +12.0% | not proven | not measured |
| understand | steps | 16 | 16 | 50 | 44 | -12.0% | -10.2% | -22.2% to +9.3% | not asked | not measured |
| understand | tool calls | 16 | 16 | 36 | 28 | -22.2% | -13.0% | -33.3% to +56.8% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 424,978 | 424,737 | -0.1% | +0.3% | -6.1% to +16.4% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 759,380 | 603,482 | -20.5% | -12.5% | -35.5% to +47.7% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,013 | 20,299 | -11.8% | -9.0% | -18.4% to +3.8% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 7,312 | 6,856 | -6.2% | +0.3% | -22.4% to +30.7% | not proven | not measured |

## By group: rtk vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.8548 | 1.7879 | -3.6% | -3.1% | -13.5% to +5.0% | not proven | not measured |
| build | total time in ms | 9 | 9 | 849,449 | 737,113 | -13.2% | -8.9% | -34.3% to +1.5% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 324,603 | 310,020 | -4.5% | -5.4% | -19.3% to +7.4% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 44,937 | 37,687 | -16.1% | -17.6% | -40.1% to +7.9% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 279,622 | 272,563 | -2.5% | -2.1% | -21.1% to +12.9% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,355 | 4,413 | +1.3% | +1.2% | -3.7% to +5.5% | not asked | not measured |
| build | requests | 9 | 9 | 47 | 40 | -14.9% | -17.0% | -32.3% to -2.9% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31 | 28 | -9.7% | -14.0% | -33.5% to +10.4% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 676.193 | 625.383 | -7.5% | -8.0% | -17.7% to -1.6% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 782.386 | 753.307 | -3.7% | -3.9% | -10.7% to -0.6% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 900 | 766.667 | -14.8% | -23.5% | -81.4% to +3.6% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 718,082 | 516,583 | -28.1% | -21.2% | -67.0% to +33.0% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 520,535 | 422,450 | -18.8% | -15.2% | -36.9% to -2.4% | not proven | not measured |
| build | steps | 9 | 9 | 47 | 40 | -14.9% | -17.0% | -32.3% to -2.9% | not asked | not measured |
| build | tool calls | 9 | 9 | 41 | 33 | -19.5% | -21.4% | -36.7% to -8.0% | fewer tool calls | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 314,282 | 305,764 | -2.7% | -2.2% | -9.7% to +2.8% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,002,093 | 802,298 | -19.9% | -23.8% | -45.6% to +0.8% | not proven | not measured |
| build | output tokens | 9 | 9 | 49,766 | 48,477 | -2.6% | -2.5% | -18.1% to +10.5% | not proven | not measured |
| build | thinking tokens | 9 | 9 | 14,660 | 14,389 | -1.8% | -4.1% | -17.4% to +8.8% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.5877 | 2.7481 | +6.2% | +5.3% | -1.8% to +11.8% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 663,136 | 778,272 | +17.4% | +15.6% | +0.4% to +42.3% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 317,408 | 355,400 | +12.0% | +9.6% | +0.6% to +31.0% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 68,924 | 77,901 | +13.0% | +12.0% | +1.1% to +30.3% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 249,633 | 277,958 | +11.3% | +8.1% | -3.3% to +29.4% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,502 | 8,665 | +1.9% | +2.2% | -13.6% to +15.7% | not asked | not measured |
| fix | requests | 16 | 16 | 80 | 85 | +6.2% | +5.3% | -3.7% to +15.0% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 46 | 50 | +8.7% | +4.3% | -14.9% to +21.3% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,190 | 1,208 | +1.5% | +1.4% | -1.4% to +4.4% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,402 | 1,410 | +0.6% | +0.5% | -1.5% to +2.2% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,550 | -3.1% | -4.1% | -8.0% to +1.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 504,564 | 467,357 | -7.4% | -5.4% | -27.9% to +25.4% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 336,077 | 413,748 | +23.1% | +28.8% | -2.1% to +99.4% | not proven | not measured |
| fix | steps | 16 | 16 | 80 | 85 | +6.2% | +5.3% | -3.7% to +15.0% | not asked | not measured |
| fix | tool calls | 16 | 16 | 71 | 71 | 0.0% | +0.4% | -11.4% to +13.6% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (4 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 497,821 | 515,950 | +3.6% | +2.9% | -4.1% to +8.7% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,542,549 | 1,744,774 | +13.1% | +10.5% | -3.9% to +25.9% | not proven | not measured |
| fix | output tokens | 16 | 16 | 44,252 | 51,021 | +15.3% | +12.6% | +3.3% to +37.1% | more output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 12,953 | 14,021 | +8.2% | +0.2% | -17.3% to +47.5% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9469 | 1.9858 | +2.0% | +1.2% | -7.8% to +10.4% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 213,000 | 233,683 | +9.7% | +1.1% | -11.9% to +17.2% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 198,975 | 206,678 | +3.9% | -2.1% | -15.2% to +11.1% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 63,112 | 65,640 | +4.0% | -0.1% | -25.9% to +19.9% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,055 | 141,163 | +3.8% | -2.3% | -15.9% to +12.4% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 7,506 | 7,592 | +1.1% | +1.3% | -4.0% to +7.1% | not asked | not measured |
| understand | requests | 16 | 16 | 52 | 54 | +3.8% | -0.6% | -24.0% to +16.8% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 31 | +3.3% | +5.1% | -28.9% to +41.9% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 958.225 | 925.228 | -3.4% | -9.8% | -63.4% to +8.5% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,200 | 1,208 | +0.7% | +0.6% | -2.5% to +4.2% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,417 | 1,250 | -11.8% | -20.2% | -99.4% to +7.0% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 182,924 | 180,169 | -1.5% | -0.6% | -21.7% to +29.6% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 6,327 | 19,288 | +204.9% | +38.4% | -24.8% to +120.4% | not proven | not measured |
| understand | steps | 16 | 16 | 52 | 54 | +3.8% | -0.6% | -24.0% to +16.8% | not asked | not measured |
| understand | tool calls | 16 | 16 | 37 | 39 | +5.4% | -5.3% | -46.1% to +25.3% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 410,625 | 416,091 | +1.3% | +1.0% | -7.3% to +9.7% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 732,593 | 823,324 | +12.4% | -1.9% | -42.8% to +31.6% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,132 | 23,933 | +3.5% | -2.8% | -17.0% to +10.1% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,812 | 7,472 | +9.7% | +1.2% | -19.2% to +41.5% | not proven | not measured |

## By group: caveman vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.8548 | 1.8472 | -0.4% | +0.8% | -8.0% to +10.0% | not proven | not measured |
| build | total time in ms | 9 | 9 | 849,449 | 722,042 | -15.0% | -17.7% | -44.1% to +3.1% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 324,603 | 274,120 | -15.6% | -15.5% | -25.3% to -5.0% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 44,937 | 39,724 | -11.6% | -12.8% | -27.8% to +24.1% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 279,622 | 234,182 | -16.3% | -14.7% | -27.4% to -0.7% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,355 | 5,932 | +36.2% | +35.5% | -5.1% to +46.6% | not asked | not measured |
| build | requests | 9 | 9 | 47 | 41 | -12.8% | -12.8% | -23.0% to -3.6% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31 | 26 | -16.1% | -17.7% | -34.5% to +4.3% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 676.193 | 647.962 | -4.2% | -4.3% | -10.3% to +0.6% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 782.386 | 781.026 | -0.2% | -0.3% | -5.0% to +2.2% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 900 | 900 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 718,082 | 493,117 | -31.3% | -21.8% | -57.7% to +30.1% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 520,535 | 442,204 | -15.0% | -26.3% | -69.7% to +7.4% | not proven | not measured |
| build | steps | 9 | 9 | 47 | 41 | -12.8% | -12.8% | -23.0% to -3.6% | not asked | not measured |
| build | tool calls | 9 | 9 | 41 | 34 | -17.1% | -16.4% | -26.7% to -5.4% | fewer tool calls | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 314,282 | 335,812 | +6.9% | +7.6% | +0.3% to +16.9% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,002,093 | 906,305 | -9.6% | -7.9% | -31.7% to +13.2% | not proven | not measured |
| build | output tokens | 9 | 9 | 49,766 | 41,348 | -16.9% | -15.7% | -26.6% to -5.9% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 14,660 | 13,345 | -9.0% | -10.8% | -23.6% to +42.8% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.5877 | 2.5709 | -0.6% | 0.0% | -7.4% to +5.9% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 663,136 | 564,128 | -14.9% | -16.0% | -36.4% to -3.3% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 317,408 | 258,126 | -18.7% | -19.2% | -40.8% to -10.3% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 68,924 | 66,380 | -3.7% | -4.6% | -20.4% to +7.7% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 249,633 | 191,186 | -23.4% | -23.5% | -43.8% to -14.1% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,502 | 10,098 | +18.8% | +20.4% | +6.0% to +30.8% | not asked | not measured |
| fix | requests | 16 | 16 | 80 | 79 | -1.2% | -2.6% | -22.7% to +7.4% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 46 | 48 | +4.3% | +1.2% | -25.2% to +24.9% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,190 | 1,189 | 0.0% | -0.3% | -13.3% to +3.6% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,402 | 1,440 | +2.7% | +2.6% | -1.5% to +4.6% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,567 | -2.1% | -2.5% | -4.9% to +0.6% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 504,564 | 419,388 | -16.9% | -19.4% | -37.1% to +4.5% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 336,077 | 296,464 | -11.8% | -11.0% | -39.0% to +28.5% | not proven | not measured |
| fix | steps | 16 | 16 | 80 | 79 | -1.2% | -2.6% | -22.7% to +7.4% | not asked | not measured |
| fix | tool calls | 16 | 16 | 71 | 63 | -11.3% | -11.1% | -33.1% to +2.9% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 497,821 | 514,211 | +3.3% | +3.9% | -1.5% to +9.5% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,542,549 | 1,678,119 | +8.8% | +6.6% | -25.9% to +24.8% | not proven | not measured |
| fix | output tokens | 16 | 16 | 44,252 | 34,658 | -21.7% | -22.4% | -45.9% to -13.2% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 12,953 | 10,633 | -17.9% | -17.8% | -35.0% to +0.1% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9469 | 2.0924 | +7.5% | +8.1% | +0.3% to +17.0% | more expensive job | not measured |
| understand | total time in ms | 16 | 16 | 213,000 | 182,709 | -14.2% | -15.8% | -23.5% to -7.2% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 198,975 | 146,962 | -26.1% | -22.4% | -35.7% to -11.9% | faster | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 63,112 | 37,934 | -39.9% | -19.8% | -47.8% to +1.5% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,055 | 109,081 | -19.8% | -20.7% | -29.5% to -12.0% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 7,506 | 29,936 | +298.8% | +48.9% | +28.5% to +208.5% | not asked | not measured |
| understand | requests | 16 | 16 | 52 | 47 | -9.6% | -11.6% | -29.0% to +2.3% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 24 | -20.0% | -15.7% | -36.6% to +14.5% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 958.225 | 873.741 | -8.8% | -14.5% | -62.1% to +3.0% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,200 | 1,207 | +0.6% | +0.5% | -5.4% to +4.0% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,417 | 1,325 | -6.5% | -11.1% | -60.0% to +6.2% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 182,924 | 166,793 | -8.8% | -7.0% | -25.8% to +39.2% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 6,327 | 5,758 | -9.0% | -31.5% | -61.4% to +5.0% | not proven | not measured |
| understand | steps | 16 | 16 | 52 | 47 | -9.6% | -11.6% | -29.0% to +2.3% | not asked | not measured |
| understand | tool calls | 16 | 16 | 37 | 32 | -13.5% | -19.5% | -50.4% to +4.8% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 410,625 | 457,980 | +11.5% | +12.0% | +4.5% to +21.2% | more fresh input tokens | not measured |
| understand | cached input tokens | 16 | 16 | 732,593 | 741,035 | +1.2% | -8.1% | -44.9% to +20.3% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,132 | 18,660 | -19.3% | -20.5% | -28.2% to -9.9% | fewer output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 6,812 | 7,294 | +7.1% | +5.2% | -18.8% to +28.4% | not proven | not measured |

## By group: ponytail vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.8548 | 1.716 | -7.5% | -6.2% | -16.3% to +0.9% | not proven | not measured |
| build | total time in ms | 9 | 9 | 849,449 | 631,281 | -25.7% | -20.7% | -57.6% to -5.1% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 324,603 | 270,161 | -16.8% | -15.6% | -27.4% to -7.6% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 44,937 | 35,311 | -21.4% | -21.8% | -28.5% to -10.1% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 279,622 | 234,731 | -16.1% | -14.3% | -28.2% to -4.4% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,355 | 10,210 | +134.4% | +110.6% | +75.8% to +366.4% | not asked | not measured |
| build | requests | 9 | 9 | 47 | 38 | -19.1% | -19.6% | -29.5% to -5.6% | fewer requests | not measured |
| build | reasoning calls | 9 | 9 | 31 | 25 | -19.4% | -20.3% | -36.9% to -5.7% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 676.193 | 622.818 | -7.9% | -8.1% | -14.2% to -0.9% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 782.386 | 762.994 | -2.5% | -2.6% | -8.0% to +1.9% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 900 | 850 | -5.6% | -7.1% | -13.8% to +2.5% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 718,082 | 623,307 | -13.2% | -4.0% | -29.3% to +43.8% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 520,535 | 351,029 | -32.6% | -22.9% | -60.7% to +6.1% | not proven | not measured |
| build | steps | 9 | 9 | 47 | 38 | -19.1% | -19.6% | -29.5% to -5.6% | not asked | not measured |
| build | tool calls | 9 | 9 | 41 | 33 | -19.5% | -21.7% | -38.0% to -5.5% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 314,282 | 308,276 | -1.9% | -1.2% | -9.1% to +6.7% | not proven | not measured |
| build | cached input tokens | 9 | 9 | 1,002,093 | 737,242 | -26.4% | -25.5% | -41.3% to -5.8% | not proven | not measured |
| build | output tokens | 9 | 9 | 49,766 | 40,929 | -17.8% | -16.2% | -30.0% to -7.5% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 14,660 | 14,903 | +1.7% | -1.7% | -18.7% to +25.9% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.5877 | 2.5439 | -1.7% | -1.4% | -7.6% to +3.1% | not proven | not measured |
| fix | total time in ms | 16 | 16 | 663,136 | 599,023 | -9.7% | -6.3% | -17.4% to +10.4% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 317,408 | 281,281 | -11.4% | -12.1% | -19.1% to -5.4% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 68,924 | 63,017 | -8.6% | -9.4% | -22.2% to +5.7% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 249,633 | 218,113 | -12.6% | -13.7% | -21.2% to -4.6% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,502 | 14,751 | +73.5% | +71.9% | +52.2% to +97.4% | not asked | not measured |
| fix | requests | 16 | 16 | 80 | 73 | -8.8% | -9.8% | -18.5% to +0.5% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 46 | 45 | -2.2% | -3.2% | -15.3% to +9.8% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,190 | 1,158 | -2.7% | -2.7% | -6.1% to +0.5% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,402 | 1,408 | +0.4% | +0.4% | -1.6% to +2.1% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 504,564 | 542,426 | +7.5% | +4.6% | -22.5% to +61.6% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 336,077 | 303,142 | -9.8% | -0.2% | -19.3% to +53.4% | not proven | not measured |
| fix | steps | 16 | 16 | 80 | 73 | -8.8% | -9.8% | -18.5% to +0.5% | not asked | not measured |
| fix | tool calls | 16 | 16 | 71 | 59 | -16.9% | -17.8% | -29.3% to -3.7% | fewer tool calls | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 497,821 | 502,827 | +1.0% | +1.3% | -5.1% to +6.1% | not proven | not measured |
| fix | cached input tokens | 16 | 16 | 1,542,549 | 1,445,209 | -6.3% | -8.0% | -20.8% to +6.6% | not proven | not measured |
| fix | output tokens | 16 | 16 | 44,252 | 38,835 | -12.2% | -13.3% | -20.1% to -3.9% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 12,953 | 13,313 | +2.8% | -0.3% | -15.0% to +23.9% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.9469 | 1.9621 | +0.8% | +1.6% | -5.4% to +10.6% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 213,000 | 196,304 | -7.8% | -6.2% | -14.6% to +6.5% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 198,975 | 159,914 | -19.6% | -14.3% | -28.7% to -2.0% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 63,112 | 38,681 | -38.7% | -17.2% | -40.9% to +2.9% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,055 | 121,380 | -10.8% | -11.2% | -28.2% to +2.0% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 7,506 | 34,044 | +353.6% | +93.4% | +66.3% to +227.7% | not asked | not measured |
| understand | requests | 16 | 16 | 52 | 44 | -15.4% | -15.8% | -25.0% to -0.6% | fewer requests | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 22 | -26.7% | -21.6% | -44.2% to +9.8% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 958.225 | 858.845 | -10.4% | -10.8% | -18.4% to -2.7% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,200 | 1,177 | -1.9% | -2.3% | -8.4% to +2.2% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,417 | 1,375 | -2.9% | -7.3% | -45.4% to +13.8% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 182,924 | 159,260 | -12.9% | -7.8% | -22.1% to +5.7% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 6,327 | 2,199 | -65.2% | -42.2% | -63.7% to -17.5% | not proven | not measured |
| understand | steps | 16 | 16 | 52 | 44 | -15.4% | -15.8% | -25.0% to -0.6% | not asked | not measured |
| understand | tool calls | 16 | 16 | 37 | 28 | -24.3% | -24.8% | -37.9% to -4.6% | fewer tool calls | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 410,625 | 424,737 | +3.4% | +4.0% | -2.8% to +13.6% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 732,593 | 603,482 | -17.6% | -19.9% | -34.7% to +3.7% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,132 | 20,299 | -12.2% | -11.2% | -19.3% to -0.3% | fewer output tokens | not measured |
| understand | thinking tokens | 16 | 16 | 6,812 | 6,856 | +0.6% | +1.1% | -17.6% to +35.2% | not proven | not measured |

## By group: one-sentence vs no-tool

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.8548 | 1.5375 | -17.1% | -16.1% | -25.0% to -9.9% | cheaper job | not measured |
| build | total time in ms | 9 | 9 | 849,449 | 403,460 | -52.5% | -41.1% | -70.5% to -20.9% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 324,603 | 229,151 | -29.4% | -28.9% | -49.1% to -18.4% | faster | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 44,937 | 34,955 | -22.2% | -21.7% | -34.0% to -9.1% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 279,622 | 194,585 | -30.4% | -28.8% | -49.2% to -17.1% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,355 | 4,526 | +3.9% | +2.9% | -3.8% to +20.2% | not asked | not measured |
| build | requests | 9 | 9 | 47 | 40 | -14.9% | -14.9% | -26.9% to -3.8% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 31 | 26 | -16.1% | -16.7% | -32.9% to +4.5% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 676.193 | 643.482 | -4.8% | -4.9% | -12.0% to -0.4% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 782.386 | 776.889 | -0.7% | -0.8% | -7.9% to +2.1% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 900 | 850 | -5.6% | -7.1% | -13.8% to +2.5% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 718,082 | 399,677 | -44.3% | -28.7% | -55.3% to +16.8% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 520,535 | 169,394 | -67.5% | -47.6% | -88.4% to -11.0% | not proven | not measured |
| build | steps | 9 | 9 | 47 | 40 | -14.9% | -14.9% | -26.9% to -3.8% | not asked | not measured |
| build | tool calls | 9 | 9 | 41 | 32 | -22.0% | -20.9% | -32.4% to -6.8% | fewer tool calls | not measured |
| build | commands that asked the internet | 9 | 9 | 2 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 314,282 | 282,591 | -10.1% | -9.8% | -18.3% to -4.9% | fewer fresh input tokens | not measured |
| build | cached input tokens | 9 | 9 | 1,002,093 | 739,230 | -26.2% | -24.6% | -40.6% to -8.4% | fewer cached input tokens | not measured |
| build | output tokens | 9 | 9 | 49,766 | 33,334 | -33.0% | -31.6% | -47.2% to -20.1% | fewer output tokens | not measured |
| build | thinking tokens | 9 | 9 | 14,660 | 11,246 | -23.3% | -23.6% | -41.8% to -11.0% | fewer thinking tokens | not measured |
| fix | cost in dollars | 16 | 16 | 2.5877 | 2.2789 | -11.9% | -12.0% | -16.1% to -7.9% | cheaper job | not measured |
| fix | total time in ms | 16 | 16 | 663,136 | 590,289 | -11.0% | -10.1% | -22.6% to +20.3% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 317,408 | 253,799 | -20.0% | -20.9% | -27.8% to -13.3% | faster | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 68,924 | 66,837 | -3.0% | -4.7% | -15.8% to +11.9% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 249,633 | 187,835 | -24.8% | -26.9% | -34.1% to -19.6% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,502 | 8,418 | -1.0% | 0.0% | -13.2% to +8.4% | not asked | not measured |
| fix | requests | 16 | 16 | 80 | 74 | -7.5% | -7.5% | -13.5% to +0.4% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 46 | 45 | -2.2% | -3.2% | -18.9% to +15.8% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,190 | 1,170 | -1.6% | -1.6% | -4.5% to +1.3% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,402 | 1,417 | +1.0% | +1.0% | -1.3% to +3.1% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,600 | 1,550 | -3.1% | -4.1% | -8.0% to +1.0% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 504,564 | 476,208 | -5.6% | -4.7% | -23.7% to +58.1% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 336,077 | 327,199 | -2.6% | +7.1% | -15.3% to +71.0% | not proven | not measured |
| fix | steps | 16 | 16 | 80 | 74 | -7.5% | -7.5% | -13.5% to +0.4% | not asked | not measured |
| fix | tool calls | 16 | 16 | 71 | 60 | -15.5% | -14.1% | -23.8% to -3.1% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 3 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 497,821 | 452,782 | -9.0% | -9.2% | -14.2% to -4.1% | fewer fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,542,549 | 1,306,490 | -15.3% | -14.5% | -22.8% to -4.6% | fewer cached input tokens | not measured |
| fix | output tokens | 16 | 16 | 44,252 | 33,743 | -23.7% | -25.2% | -32.9% to -17.4% | fewer output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 12,953 | 11,123 | -14.1% | -18.6% | -30.9% to -2.3% | fewer thinking tokens | not measured |
| understand | cost in dollars | 16 | 16 | 1.9469 | 1.8455 | -5.2% | -5.7% | -13.4% to +5.4% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 213,000 | 189,104 | -11.2% | -14.1% | -25.0% to -6.1% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 198,975 | 176,227 | -11.4% | -14.8% | -26.7% to -6.3% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 63,112 | 59,682 | -5.4% | -9.1% | -28.5% to +7.4% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 136,055 | 116,888 | -14.1% | -17.7% | -26.2% to -9.1% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 7,506 | 7,691 | +2.5% | +2.3% | -2.6% to +9.8% | not asked | not measured |
| understand | requests | 16 | 16 | 52 | 49 | -5.8% | -8.5% | -27.4% to +6.8% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 30 | 25 | -16.7% | -13.2% | -36.6% to +8.0% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 958.225 | 894.687 | -6.6% | -12.3% | -64.2% to +5.1% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,200 | 1,214 | +1.2% | +1.2% | -3.7% to +4.0% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,417 | 1,225 | -13.5% | -21.7% | -100.0% to +3.6% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 182,924 | 159,531 | -12.8% | -11.0% | -32.7% to +32.5% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 6,327 | 4,843 | -23.5% | -16.1% | -49.7% to +16.8% | not proven | not measured |
| understand | steps | 16 | 16 | 52 | 49 | -5.8% | -8.5% | -27.4% to +6.8% | not asked | not measured |
| understand | tool calls | 16 | 16 | 37 | 37 | 0.0% | -11.3% | -44.2% to +16.9% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 410,625 | 393,638 | -4.1% | -4.4% | -11.7% to +7.2% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 732,593 | 687,497 | -6.2% | -14.9% | -45.8% to +13.6% | not proven | not measured |
| understand | output tokens | 16 | 16 | 23,132 | 20,239 | -12.5% | -17.0% | -27.1% to -7.6% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,812 | 6,502 | -4.6% | -13.1% | -33.4% to +14.0% | not proven | not measured |

## By group: ponytail vs one-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| build | cost in dollars | 9 | 9 | 1.5375 | 1.716 | +11.6% | +11.8% | +5.2% to +29.6% | more expensive job | not measured |
| build | total time in ms | 9 | 9 | 403,460 | 631,281 | +56.5% | +34.4% | +6.2% to +373.9% | not asked | not measured |
| build | time waiting for the model in ms | 9 | 9 | 229,151 | 270,161 | +17.9% | +18.7% | +3.4% to +61.8% | not proven | not measured |
| build | time waiting for the first token in ms | 9 | 9 | 34,955 | 35,311 | +1.0% | 0.0% | -13.7% to +15.9% | not asked | not measured |
| build | time of the model at work in ms | 9 | 9 | 194,585 | 234,731 | +20.6% | +20.4% | +1.9% to +65.6% | not asked | not measured |
| build | rest of the time in ms | 9 | 9 | 4,526 | 10,210 | +125.6% | +103.9% | +67.3% to +270.2% | not asked | not measured |
| build | requests | 9 | 9 | 40 | 38 | -5.0% | -5.5% | -10.7% to +1.3% | not proven | not measured |
| build | reasoning calls | 9 | 9 | 26 | 25 | -3.8% | -4.3% | -21.8% to +15.4% | not asked | not measured |
| build | tokens from the cache in percent | 9 | 9 | 643.482 | 622.818 | -3.2% | -3.4% | -12.4% to +0.3% | not asked | not measured |
| build | tokens from the cache after the first request in percent | 9 | 9 | 776.889 | 762.994 | -1.8% | -1.8% | -6.4% to +0.8% | not asked | not measured |
| build | cache breaks | 9 | 9 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 9 jobs have any) | not measured |
| build | facts kept in what the agent read in percent | 9 | 9 | 850 | 850 | 0.0% | 0.0% | -20.0% to +25.0% | not asked | not measured |
| build | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| build | time to the first answer in ms | 9 | 9 | 399,677 | 623,307 | +56.0% | +35.6% | +6.4% to +218.0% | not asked | not measured |
| build | time in tools in ms | 9 | 9 | 169,394 | 351,029 | +107.2% | +43.8% | -14.8% to +2775.1% | not proven | not measured |
| build | steps | 9 | 9 | 40 | 38 | -5.0% | -5.5% | -10.7% to +1.3% | not asked | not measured |
| build | tool calls | 9 | 9 | 32 | 33 | +3.1% | -1.1% | -18.4% to +17.9% | not proven | not measured |
| build | commands that asked the internet | 9 | 9 | 1 | 2 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 9 jobs have any) | not measured |
| build | fresh input tokens | 9 | 9 | 282,591 | 308,276 | +9.1% | +9.5% | +4.3% to +18.5% | more fresh input tokens | not measured |
| build | cached input tokens | 9 | 9 | 739,230 | 737,242 | -0.3% | -1.2% | -27.1% to +12.6% | not proven | not measured |
| build | output tokens | 9 | 9 | 33,334 | 40,929 | +22.8% | +22.6% | +5.7% to +68.4% | more output tokens | not measured |
| build | thinking tokens | 9 | 9 | 11,246 | 14,903 | +32.5% | +28.2% | -3.2% to +71.0% | not proven | not measured |
| fix | cost in dollars | 16 | 16 | 2.2789 | 2.5439 | +11.6% | +12.0% | +6.4% to +18.1% | more expensive job | not measured |
| fix | total time in ms | 16 | 16 | 590,289 | 599,023 | +1.5% | +4.0% | -15.3% to +23.9% | not asked | not measured |
| fix | time waiting for the model in ms | 16 | 16 | 253,799 | 281,281 | +10.8% | +11.1% | +3.5% to +21.9% | not proven | not measured |
| fix | time waiting for the first token in ms | 16 | 16 | 66,837 | 63,017 | -5.7% | -5.0% | -18.8% to +11.3% | not asked | not measured |
| fix | time of the model at work in ms | 16 | 16 | 187,835 | 218,113 | +16.1% | +18.0% | +7.0% to +35.5% | not asked | not measured |
| fix | rest of the time in ms | 16 | 16 | 8,418 | 14,751 | +75.2% | +72.4% | +56.5% to +93.2% | not asked | not measured |
| fix | requests | 16 | 16 | 74 | 73 | -1.4% | -2.6% | -10.4% to +4.4% | not proven | not measured |
| fix | reasoning calls | 16 | 16 | 45 | 45 | 0.0% | 0.0% | -14.0% to +16.4% | not asked | not measured |
| fix | tokens from the cache in percent | 16 | 16 | 1,170 | 1,158 | -1.1% | -1.1% | -4.9% to +1.0% | not asked | not measured |
| fix | tokens from the cache after the first request in percent | 16 | 16 | 1,417 | 1,408 | -0.6% | -0.6% | -2.7% to +0.9% | not asked | not measured |
| fix | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| fix | facts kept in what the agent read in percent | 16 | 16 | 1,550 | 1,600 | +3.2% | +4.3% | -1.0% to +8.7% | not asked | not measured |
| fix | facts kept in the answer in percent | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | wrong statements in the answer | 0 | 0 | no data | no data | no data | no data | no data | no data | not measured |
| fix | time to the first answer in ms | 16 | 16 | 476,208 | 542,426 | +13.9% | +6.6% | -26.1% to +65.6% | not asked | not measured |
| fix | time in tools in ms | 16 | 16 | 327,199 | 303,142 | -7.4% | -5.7% | -37.2% to +29.9% | not proven | not measured |
| fix | steps | 16 | 16 | 74 | 73 | -1.4% | -2.6% | -10.4% to +4.4% | not asked | not measured |
| fix | tool calls | 16 | 16 | 60 | 59 | -1.7% | -4.4% | -14.3% to +5.6% | not proven | not measured |
| fix | commands that asked the internet | 16 | 16 | 2 | 5 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (3 of 16 jobs have any) | not measured |
| fix | fresh input tokens | 16 | 16 | 452,782 | 502,827 | +11.1% | +11.5% | +5.5% to +18.1% | more fresh input tokens | not measured |
| fix | cached input tokens | 16 | 16 | 1,306,490 | 1,445,209 | +10.6% | +7.4% | -4.0% to +18.4% | not proven | not measured |
| fix | output tokens | 16 | 16 | 33,743 | 38,835 | +15.1% | +15.9% | +7.0% to +29.0% | more output tokens | not measured |
| fix | thinking tokens | 16 | 16 | 11,123 | 13,313 | +19.7% | +22.5% | +4.9% to +49.2% | not proven | not measured |
| understand | cost in dollars | 16 | 16 | 1.8455 | 1.9621 | +6.3% | +7.7% | -0.9% to +21.4% | not proven | not measured |
| understand | total time in ms | 16 | 16 | 189,104 | 196,304 | +3.8% | +9.3% | -0.1% to +25.7% | not asked | not measured |
| understand | time waiting for the model in ms | 16 | 16 | 176,227 | 159,914 | -9.3% | +0.7% | -16.7% to +15.2% | not proven | not measured |
| understand | time waiting for the first token in ms | 16 | 16 | 59,682 | 38,681 | -35.2% | -8.6% | -34.4% to +16.1% | not asked | not measured |
| understand | time of the model at work in ms | 16 | 16 | 116,888 | 121,380 | +3.8% | +7.4% | -10.0% to +23.0% | not asked | not measured |
| understand | rest of the time in ms | 16 | 16 | 7,691 | 34,044 | +342.6% | +88.6% | +61.7% to +245.1% | not asked | not measured |
| understand | requests | 16 | 16 | 49 | 44 | -10.2% | -7.6% | -19.7% to +10.5% | not proven | not measured |
| understand | reasoning calls | 16 | 16 | 25 | 22 | -12.0% | -10.3% | -30.7% to +19.9% | not asked | not measured |
| understand | tokens from the cache in percent | 16 | 16 | 894.687 | 858.845 | -4.0% | +3.8% | -14.3% to +99.9% | not asked | not measured |
| understand | tokens from the cache after the first request in percent | 14 | 14 | 1,214 | 1,177 | -3.1% | -3.4% | -10.6% to +0.5% | not asked | not measured |
| understand | cache breaks | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | facts kept in what the agent read in percent | 16 | 16 | 1,225 | 1,375 | +12.2% | +18.2% | -2.2% to +76.6% | not asked | not measured |
| understand | facts kept in the answer in percent | 16 | 16 | 1,600 | 1,600 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| understand | wrong statements in the answer | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| understand | time to the first answer in ms | 16 | 16 | 159,531 | 159,260 | -0.2% | +3.9% | -27.2% to +29.6% | not asked | not measured |
| understand | time in tools in ms | 16 | 16 | 4,843 | 2,199 | -54.6% | -24.5% | -53.0% to +28.6% | not proven | not measured |
| understand | steps | 16 | 16 | 49 | 44 | -10.2% | -7.6% | -19.7% to +10.5% | not asked | not measured |
| understand | tool calls | 16 | 16 | 37 | 28 | -24.3% | -11.3% | -32.6% to +52.0% | not proven | not measured |
| understand | commands that asked the internet | 16 | 16 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 16 jobs have any) | not measured |
| understand | fresh input tokens | 16 | 16 | 393,638 | 424,737 | +7.9% | +8.7% | +0.3% to +22.5% | not proven | not measured |
| understand | cached input tokens | 16 | 16 | 687,497 | 603,482 | -12.2% | -2.1% | -27.0% to +57.0% | not proven | not measured |
| understand | output tokens | 16 | 16 | 20,239 | 20,299 | +0.3% | +7.1% | -3.5% to +25.3% | not proven | not measured |
| understand | thinking tokens | 16 | 16 | 6,502 | 6,856 | +5.4% | +14.6% | -6.6% to +78.8% | not proven | not measured |

## Every item: cost in dollars

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 0.221272 | 0.248427 | 0.223899 | 0.211243 | 0.219025 | 0.197759 |
| `build-bigcache` | 0.308044 | 0.29024 | 0.223778 | 0.251144 | 0.247868 | 0.227948 |
| `build-busboy` | 0.251039 | 0.319095 | 0.303067 | 0.272541 | 0.245612 | 0.222667 |
| `build-chi` | 0.148585 | 0.155978 | 0.154222 | 0.147723 | 0.158717 | 0.112329 |
| `build-commander` | 0.185077 | 0.191643 | 0.182205 | 0.22813 | 0.194092 | 0.157763 |
| `build-decimal` | 0.138636 | 0.147628 | 0.138843 | 0.147952 | 0.126484 | 0.128543 |
| `build-jwt` | 0.157736 | 0.142053 | 0.149821 | 0.153231 | 0.140609 | 0.134715 |
| `build-picocolors` | 0.153774 | 0.151281 | 0.145894 | 0.165755 | 0.153786 | 0.146801 |
| `build-toml` | 0.290646 | 0.260147 | 0.266166 | 0.269476 | 0.229773 | 0.208943 |
| `fix-argparse` | 0.173028 | 0.192406 | 0.163556 | 0.189394 | 0.17967 | 0.163404 |
| `fix-bigcache` | 0.202216 | 0.199653 | 0.234036 | 0.183169 | 0.155892 | 0.161904 |
| `fix-busboy` | 0.168423 | 0.158204 | 0.193464 | 0.174976 | 0.166795 | 0.134607 |
| `fix-chi` | 0.126135 | 0.13377 | 0.121665 | 0.135431 | 0.129397 | 0.114825 |
| `fix-commander` | 0.141822 | 0.139357 | 0.123687 | 0.138705 | 0.138317 | 0.11701 |
| `fix-cron` | 0.116148 | 0.134981 | 0.139802 | 0.12532 | 0.132502 | 0.104944 |
| `fix-decimal` | 0.11446 | 0.130689 | 0.130978 | 0.133819 | 0.115897 | 0.108214 |
| `fix-goldmark` | 0.17551 | 0.172189 | 0.170668 | 0.168628 | 0.150085 | 0.142162 |
| `fix-humanize-duration` | 0.150617 | 0.150506 | 0.159977 | 0.167575 | 0.146131 | 0.118009 |
| `fix-jwt` | 0.17945 | 0.16504 | 0.151127 | 0.153573 | 0.163983 | 0.141218 |
| `fix-nodemailer` | 0.179173 | 0.165988 | 0.199862 | 0.17674 | 0.174525 | 0.169943 |
| `fix-picocolors` | 0.133323 | 0.144376 | 0.137067 | 0.138635 | 0.136372 | 0.122756 |
| `fix-semver` | 0.192188 | 0.163147 | 0.244774 | 0.14464 | 0.181855 | 0.181442 |
| `fix-source-map-js` | 0.179487 | 0.201673 | 0.178182 | 0.162465 | 0.198442 | 0.149851 |
| `fix-suncalc` | 0.195475 | 0.224208 | 0.223542 | 0.190452 | 0.21467 | 0.185733 |
| `fix-toml` | 0.160284 | 0.189164 | 0.175761 | 0.1874 | 0.159355 | 0.162887 |
| `understand-argparse` | 0.105122 | 0.102789 | 0.101663 | 0.150346 | 0.144359 | 0.0913007 |
| `understand-bigcache` | 0.157257 | 0.161874 | 0.164451 | 0.150686 | 0.14928 | 0.155907 |
| `understand-busboy` | 0.146177 | 0.161907 | 0.173815 | 0.163459 | 0.157023 | 0.158869 |
| `understand-chi` | 0.091376 | 0.124521 | 0.129594 | 0.127059 | 0.110735 | 0.146786 |
| `understand-commander` | 0.120799 | 0.120839 | 0.12128 | 0.122774 | 0.132491 | 0.113872 |
| `understand-cron` | 0.128604 | 0.128595 | 0.128052 | 0.127689 | 0.111083 | 0.11895 |
| `understand-decimal` | 0.123825 | 0.109942 | 0.111321 | 0.129885 | 0.103344 | 0.0961469 |
| `understand-goldmark` | 0.076072 | 0.083274 | 0.076916 | 0.09128 | 0.085544 | 0.076866 |
| `understand-humanize-duration` | 0.108807 | 0.11748 | 0.108746 | 0.122282 | 0.119843 | 0.106152 |
| `understand-jwt` | 0.18032 | 0.180121 | 0.184975 | 0.188821 | 0.165716 | 0.159245 |
| `understand-nodemailer` | 0.153014 | 0.16259 | 0.145527 | 0.155229 | 0.139142 | 0.13799 |
| `understand-picocolors` | 0.0866188 | 0.0970593 | 0.0797565 | 0.0996066 | 0.0860571 | 0.0779085 |
| `understand-semver` | 0.120309 | 0.085346 | 0.078188 | 0.092462 | 0.119649 | 0.075448 |
| `understand-source-map-js` | 0.0925893 | 0.100406 | 0.116193 | 0.107088 | 0.110208 | 0.0962368 |
| `understand-suncalc` | 0.130995 | 0.12479 | 0.12054 | 0.134431 | 0.111603 | 0.115814 |
| `understand-toml` | 0.124986 | 0.144246 | 0.144792 | 0.129338 | 0.116033 | 0.118003 |

## Every item: total time in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 105,887 | 71,296 | 106,325 | 39,272 | 109,032 | 47,066 |
| `build-bigcache` | 251,653 | 191,483 | 130,738 | 144,464 | 71,935 | 60,373 |
| `build-busboy` | 175,470 | 65,059 | 195,094 | 244,069 | 176,677 | 44,523 |
| `build-chi` | 61,421 | 64,190 | 63,760 | 57,199 | 58,356 | 47,089 |
| `build-commander` | 59,292 | 42,108 | 56,384 | 51,934 | 43,925 | 36,097 |
| `build-decimal` | 32,491 | 31,298 | 29,446 | 25,596 | 24,525 | 25,432 |
| `build-jwt` | 76,242 | 83,253 | 77,289 | 85,177 | 75,643 | 76,231 |
| `build-picocolors` | 20,786 | 19,134 | 18,495 | 18,581 | 17,831 | 17,164 |
| `build-toml` | 66,207 | 59,215 | 59,582 | 55,750 | 53,357 | 49,485 |
| `fix-argparse` | 26,566 | 28,088 | 26,615 | 29,327 | 25,746 | 25,147 |
| `fix-bigcache` | 77,820 | 53,742 | 56,414 | 45,871 | 45,479 | 48,023 |
| `fix-busboy` | 23,070 | 23,413 | 48,249 | 20,487 | 47,257 | 16,697 |
| `fix-chi` | 47,757 | 48,066 | 44,113 | 40,704 | 41,958 | 42,476 |
| `fix-commander` | 27,575 | 27,128 | 25,210 | 25,498 | 25,287 | 23,321 |
| `fix-cron` | 92,205 | 103,286 | 149,382 | 89,760 | 55,962 | 50,698 |
| `fix-decimal` | 24,408 | 25,817 | 24,616 | 22,555 | 20,852 | 22,778 |
| `fix-goldmark` | 30,778 | 29,234 | 33,037 | 25,184 | 25,310 | 24,310 |
| `fix-humanize-duration` | 30,263 | 52,394 | 54,597 | 29,810 | 24,644 | 21,404 |
| `fix-jwt` | 88,141 | 94,212 | 88,512 | 85,080 | 92,496 | 91,221 |
| `fix-nodemailer` | 75,280 | 23,811 | 71,799 | 48,260 | 72,341 | 49,229 |
| `fix-picocolors` | 14,918 | 13,476 | 15,980 | 12,197 | 14,940 | 14,855 |
| `fix-semver` | 28,270 | 14,632 | 55,619 | 7,297 | 30,658 | 28,103 |
| `fix-source-map-js` | 24,723 | 30,409 | 30,031 | 21,254 | 29,178 | 27,796 |
| `fix-suncalc` | 23,799 | 24,482 | 24,110 | 35,524 | 23,477 | 80,807 |
| `fix-toml` | 27,563 | 38,999 | 29,988 | 25,320 | 23,438 | 23,424 |
| `understand-argparse` | 8,370 | 8,083 | 7,926 | 6,873 | 8,018 | 6,299 |
| `understand-bigcache` | 21,504 | 21,304 | 32,353 | 13,474 | 17,385 | 22,658 |
| `understand-busboy` | 19,165 | 19,472 | 35,730 | 17,392 | 19,810 | 18,830 |
| `understand-chi` | 8,142 | 11,454 | 10,078 | 9,068 | 8,054 | 8,698 |
| `understand-commander` | 14,129 | 12,813 | 14,071 | 10,476 | 12,033 | 12,217 |
| `understand-cron` | 10,101 | 8,123 | 9,184 | 6,913 | 7,837 | 8,056 |
| `understand-decimal` | 10,270 | 9,081 | 10,177 | 8,225 | 7,789 | 7,512 |
| `understand-goldmark` | 4,395 | 4,096 | 4,603 | 4,287 | 5,296 | 4,700 |
| `understand-humanize-duration` | 9,720 | 9,113 | 10,158 | 8,868 | 11,340 | 9,998 |
| `understand-jwt` | 24,059 | 24,193 | 23,435 | 23,949 | 20,706 | 20,829 |
| `understand-nodemailer` | 16,174 | 17,604 | 14,129 | 12,279 | 13,550 | 13,925 |
| `understand-picocolors` | 5,507 | 6,779 | 5,236 | 4,468 | 6,037 | 4,924 |
| `understand-semver` | 8,867 | 5,627 | 5,560 | 5,809 | 7,007 | 4,380 |
| `understand-source-map-js` | 6,786 | 6,659 | 7,778 | 7,370 | 9,940 | 5,807 |
| `understand-suncalc` | 10,514 | 11,398 | 6,388 | 8,053 | 7,733 | 7,402 |
| `understand-toml` | 35,297 | 35,873 | 36,877 | 35,205 | 33,769 | 32,869 |

## Every item: time waiting for the model in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 41,969 | 47,615 | 41,417 | 35,432 | 39,091 | 35,699 |
| `build-bigcache` | 57,418 | 55,403 | 34,676 | 37,505 | 37,965 | 28,167 |
| `build-busboy` | 50,158 | 60,349 | 67,767 | 47,674 | 46,837 | 40,559 |
| `build-chi` | 27,339 | 29,274 | 29,220 | 19,111 | 26,937 | 14,408 |
| `build-commander` | 32,222 | 27,123 | 30,614 | 36,378 | 29,715 | 19,669 |
| `build-decimal` | 18,754 | 18,272 | 18,161 | 15,273 | 13,713 | 14,319 |
| `build-jwt` | 17,407 | 16,212 | 16,163 | 15,276 | 15,957 | 15,907 |
| `build-picocolors` | 19,222 | 17,643 | 17,225 | 16,701 | 16,230 | 15,195 |
| `build-toml` | 60,114 | 55,118 | 54,777 | 50,770 | 43,716 | 45,228 |
| `fix-argparse` | 22,557 | 23,904 | 23,227 | 23,619 | 21,944 | 21,824 |
| `fix-bigcache` | 26,012 | 24,643 | 25,268 | 17,497 | 16,855 | 18,586 |
| `fix-busboy` | 20,034 | 18,835 | 22,670 | 17,236 | 17,492 | 12,690 |
| `fix-chi` | 14,520 | 13,890 | 12,807 | 11,766 | 10,970 | 10,129 |
| `fix-commander` | 15,222 | 13,717 | 12,807 | 13,446 | 12,663 | 11,007 |
| `fix-cron` | 13,182 | 16,297 | 22,376 | 11,842 | 12,969 | 9,940 |
| `fix-decimal` | 13,883 | 16,043 | 16,131 | 13,605 | 11,492 | 11,863 |
| `fix-goldmark` | 24,062 | 21,500 | 23,271 | 17,879 | 18,311 | 17,671 |
| `fix-humanize-duration` | 19,463 | 16,225 | 22,743 | 19,085 | 15,718 | 11,215 |
| `fix-jwt` | 21,382 | 23,378 | 21,017 | 16,387 | 20,138 | 18,691 |
| `fix-nodemailer` | 26,606 | 21,363 | 28,568 | 21,812 | 24,277 | 21,959 |
| `fix-picocolors` | 12,625 | 12,046 | 14,334 | 10,712 | 12,287 | 12,525 |
| `fix-semver` | 24,636 | 13,384 | 45,125 | 6,649 | 28,283 | 23,656 |
| `fix-source-map-js` | 19,744 | 21,871 | 21,949 | 16,310 | 20,051 | 19,795 |
| `fix-suncalc` | 22,465 | 22,813 | 22,768 | 21,498 | 21,791 | 15,441 |
| `fix-toml` | 21,015 | 26,452 | 20,339 | 18,783 | 16,040 | 16,807 |
| `understand-argparse` | 7,763 | 7,362 | 7,313 | 6,154 | 7,111 | 5,723 |
| `understand-bigcache` | 20,222 | 20,679 | 21,499 | 12,914 | 16,633 | 21,098 |
| `understand-busboy` | 17,089 | 16,395 | 30,106 | 16,511 | 18,801 | 17,795 |
| `understand-chi` | 7,637 | 10,710 | 9,517 | 8,388 | 7,117 | 8,121 |
| `understand-commander` | 13,552 | 12,128 | 13,431 | 9,611 | 11,105 | 11,646 |
| `understand-cron` | 9,612 | 7,467 | 8,472 | 6,207 | 6,948 | 7,568 |
| `understand-decimal` | 9,672 | 8,344 | 9,607 | 7,534 | 6,856 | 6,772 |
| `understand-goldmark` | 3,959 | 3,603 | 4,142 | 3,718 | 4,331 | 4,260 |
| `understand-humanize-duration` | 9,189 | 8,442 | 9,247 | 8,157 | 10,494 | 9,232 |
| `understand-jwt` | 21,649 | 22,788 | 22,316 | 22,191 | 18,942 | 19,455 |
| `understand-nodemailer` | 15,517 | 16,866 | 13,250 | 11,509 | 12,746 | 13,321 |
| `understand-picocolors` | 5,032 | 6,151 | 4,679 | 3,860 | 5,215 | 4,371 |
| `understand-semver` | 8,312 | 5,051 | 5,069 | 5,155 | 6,197 | 3,856 |
| `understand-source-map-js` | 6,001 | 5,737 | 7,060 | 6,533 | 8,326 | 5,139 |
| `understand-suncalc` | 9,855 | 10,674 | 5,707 | 7,343 | 6,838 | 6,830 |
| `understand-toml` | 33,914 | 34,524 | 35,263 | 11,177 | 12,254 | 31,040 |

## Every item: time waiting for the first token in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 5,227 | 5,875 | 4,973 | 4,213 | 5,111 | 5,021 |
| `build-bigcache` | 5,000 | 4,350 | 2,522 | 3,507 | 3,512 | 3,535 |
| `build-busboy` | 4,853 | 4,520 | 6,377 | 7,721 | 3,494 | 4,633 |
| `build-chi` | 3,699 | 2,414 | 2,569 | 4,485 | 2,759 | 2,293 |
| `build-commander` | 6,644 | 4,468 | 5,860 | 5,435 | 4,260 | 4,393 |
| `build-decimal` | 4,016 | 3,238 | 3,106 | 3,015 | 3,130 | 3,269 |
| `build-jwt` | 3,517 | 2,471 | 4,767 | 2,891 | 2,707 | 3,476 |
| `build-picocolors` | 7,259 | 3,607 | 3,293 | 4,076 | 5,912 | 4,259 |
| `build-toml` | 4,722 | 3,976 | 4,220 | 4,381 | 4,426 | 4,076 |
| `fix-argparse` | 5,034 | 6,213 | 7,035 | 7,381 | 4,034 | 3,744 |
| `fix-bigcache` | 5,188 | 4,250 | 5,003 | 3,313 | 3,149 | 4,103 |
| `fix-busboy` | 4,307 | 4,013 | 4,430 | 4,009 | 6,464 | 4,005 |
| `fix-chi` | 2,431 | 2,663 | 2,658 | 2,425 | 2,463 | 2,331 |
| `fix-commander` | 4,320 | 3,066 | 4,962 | 3,179 | 3,337 | 2,759 |
| `fix-cron` | 3,251 | 4,392 | 5,421 | 3,971 | 2,474 | 3,537 |
| `fix-decimal` | 2,271 | 2,584 | 2,481 | 2,506 | 2,655 | 2,495 |
| `fix-goldmark` | 4,175 | 4,023 | 4,164 | 4,190 | 3,111 | 3,636 |
| `fix-humanize-duration` | 7,165 | 6,542 | 6,146 | 6,058 | 3,944 | 5,146 |
| `fix-jwt` | 3,531 | 3,210 | 3,353 | 3,397 | 3,375 | 3,182 |
| `fix-nodemailer` | 4,054 | 3,290 | 7,563 | 4,379 | 4,005 | 4,022 |
| `fix-picocolors` | 4,112 | 4,342 | 5,064 | 4,078 | 4,451 | 6,533 |
| `fix-semver` | 4,998 | 3,348 | 5,884 | 2,461 | 3,495 | 6,429 |
| `fix-source-map-js` | 4,952 | 5,395 | 5,684 | 4,550 | 5,852 | 7,338 |
| `fix-suncalc` | 5,084 | 4,422 | 4,052 | 5,472 | 6,742 | 4,393 |
| `fix-toml` | 4,051 | 4,998 | 4,001 | 5,011 | 3,466 | 3,184 |
| `understand-argparse` | 2,979 | 2,283 | 2,874 | 2,254 | 2,390 | 2,346 |
| `understand-bigcache` | 2,670 | 2,503 | 2,739 | 1,534 | 1,662 | 2,413 |
| `understand-busboy` | 3,244 | 3,199 | 4,899 | 3,174 | 3,315 | 3,959 |
| `understand-chi` | 1,620 | 2,450 | 2,615 | 2,595 | 1,774 | 2,697 |
| `understand-commander` | 3,103 | 2,453 | 3,038 | 2,414 | 2,390 | 2,374 |
| `understand-cron` | 2,296 | 2,415 | 2,550 | 2,524 | 1,810 | 2,225 |
| `understand-decimal` | 3,187 | 2,623 | 2,146 | 3,351 | 4,747 | 2,410 |
| `understand-goldmark` | 588 | 654 | 663 | 762 | 739 | 743 |
| `understand-humanize-duration` | 2,291 | 3,104 | 3,591 | 3,194 | 3,372 | 2,997 |
| `understand-jwt` | 2,912 | 2,580 | 3,969 | 2,718 | 2,268 | 2,572 |
| `understand-nodemailer` | 3,356 | 3,815 | 3,946 | 3,051 | 2,533 | 3,741 |
| `understand-picocolors` | 2,482 | 2,424 | 1,440 | 1,607 | 1,550 | 1,702 |
| `understand-semver` | 2,558 | 706 | 821 | 662 | 1,737 | 735 |
| `understand-source-map-js` | 2,433 | 2,472 | 3,187 | 2,531 | 3,499 | 2,508 |
| `understand-suncalc` | 3,204 | 2,996 | 2,261 | 2,157 | 2,329 | 2,290 |
| `understand-toml` | 24,189 | 23,975 | 24,901 | 3,406 | 2,566 | 23,970 |

## Every item: time of the model at work in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 36,720 | 41,692 | 36,427 | 31,136 | 33,956 | 30,629 |
| `build-bigcache` | 52,437 | 51,031 | 32,151 | 34,026 | 34,500 | 24,610 |
| `build-busboy` | 45,252 | 55,809 | 61,190 | 39,912 | 43,303 | 35,908 |
| `build-chi` | 23,502 | 26,881 | 26,810 | 14,606 | 24,126 | 12,111 |
| `build-commander` | 25,779 | 22,817 | 24,951 | 30,928 | 25,461 | 15,499 |
| `build-decimal` | 14,689 | 15,024 | 15,167 | 12,224 | 10,592 | 11,306 |
| `build-jwt` | 13,896 | 13,745 | 11,394 | 12,379 | 13,253 | 12,420 |
| `build-picocolors` | 11,930 | 14,029 | 13,911 | 12,600 | 10,264 | 10,909 |
| `build-toml` | 55,417 | 51,131 | 50,562 | 46,371 | 39,276 | 41,193 |
| `fix-argparse` | 17,498 | 17,689 | 16,173 | 16,205 | 17,912 | 18,073 |
| `fix-bigcache` | 20,849 | 20,358 | 20,254 | 14,000 | 13,702 | 14,470 |
| `fix-busboy` | 15,702 | 14,801 | 18,219 | 13,201 | 10,991 | 8,658 |
| `fix-chi` | 12,201 | 11,219 | 10,255 | 9,313 | 8,512 | 7,897 |
| `fix-commander` | 10,874 | 10,636 | 7,831 | 10,238 | 9,320 | 8,187 |
| `fix-cron` | 9,918 | 11,886 | 16,909 | 7,854 | 10,463 | 6,395 |
| `fix-decimal` | 11,634 | 13,453 | 13,691 | 11,073 | 8,811 | 9,391 |
| `fix-goldmark` | 20,249 | 17,546 | 19,263 | 13,668 | 15,175 | 14,238 |
| `fix-humanize-duration` | 12,327 | 9,670 | 16,596 | 12,991 | 11,780 | 6,162 |
| `fix-jwt` | 18,169 | 20,075 | 17,710 | 12,984 | 16,787 | 15,762 |
| `fix-nodemailer` | 22,655 | 18,077 | 21,057 | 17,396 | 20,241 | 18,044 |
| `fix-picocolors` | 8,476 | 7,688 | 9,245 | 6,603 | 7,795 | 5,921 |
| `fix-semver` | 19,791 | 10,023 | 39,272 | 4,179 | 24,799 | 17,296 |
| `fix-source-map-js` | 14,836 | 16,489 | 16,343 | 11,735 | 14,186 | 12,531 |
| `fix-suncalc` | 17,368 | 18,382 | 18,709 | 15,996 | 15,055 | 11,031 |
| `fix-toml` | 17,086 | 21,439 | 16,431 | 13,750 | 12,584 | 13,779 |
| `understand-argparse` | 4,768 | 5,080 | 4,427 | 3,902 | 4,725 | 3,388 |
| `understand-bigcache` | 17,529 | 18,164 | 18,749 | 11,379 | 14,976 | 18,685 |
| `understand-busboy` | 13,856 | 13,185 | 25,169 | 13,322 | 15,491 | 13,822 |
| `understand-chi` | 6,020 | 8,262 | 6,896 | 5,792 | 5,358 | 5,431 |
| `understand-commander` | 10,443 | 9,656 | 10,390 | 7,191 | 8,727 | 9,259 |
| `understand-cron` | 7,313 | 5,052 | 5,941 | 3,661 | 5,150 | 5,337 |
| `understand-decimal` | 6,459 | 5,720 | 7,447 | 4,166 | 2,122 | 4,355 |
| `understand-goldmark` | 3,374 | 2,950 | 3,480 | 2,957 | 3,639 | 3,519 |
| `understand-humanize-duration` | 6,914 | 5,313 | 5,645 | 4,936 | 7,115 | 6,322 |
| `understand-jwt` | 18,716 | 20,207 | 18,333 | 19,459 | 16,697 | 16,878 |
| `understand-nodemailer` | 12,248 | 13,036 | 9,325 | 8,426 | 10,212 | 9,633 |
| `understand-picocolors` | 2,545 | 3,725 | 3,246 | 2,256 | 3,688 | 2,663 |
| `understand-semver` | 5,694 | 4,352 | 4,255 | 4,498 | 4,478 | 3,131 |
| `understand-source-map-js` | 3,663 | 3,265 | 3,937 | 3,981 | 4,812 | 2,739 |
| `understand-suncalc` | 6,657 | 7,664 | 3,455 | 5,177 | 4,522 | 4,562 |
| `understand-toml` | 9,856 | 10,550 | 10,468 | 7,978 | 9,668 | 7,164 |

## Every item: rest of the time in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 410 | 473 | 410 | 608 | 1,068 | 419 |
| `build-bigcache` | 490 | 561 | 461 | 647 | 985 | 698 |
| `build-busboy` | 424 | 499 | 418 | 599 | 2,734 | 412 |
| `build-chi` | 485 | 639 | 503 | 702 | 868 | 432 |
| `build-commander` | 551 | 587 | 594 | 557 | 860 | 566 |
| `build-decimal` | 619 | 578 | 620 | 934 | 1,182 | 637 |
| `build-jwt` | 475 | 569 | 440 | 553 | 801 | 476 |
| `build-picocolors` | 420 | 752 | 456 | 626 | 872 | 434 |
| `build-toml` | 481 | 609 | 511 | 706 | 840 | 452 |
| `fix-argparse` | 465 | 596 | 493 | 670 | 1,014 | 462 |
| `fix-bigcache` | 481 | 622 | 747 | 684 | 909 | 490 |
| `fix-busboy` | 436 | 571 | 464 | 671 | 805 | 503 |
| `fix-chi` | 515 | 612 | 498 | 594 | 973 | 582 |
| `fix-commander` | 674 | 568 | 429 | 692 | 943 | 417 |
| `fix-cron` | 453 | 586 | 469 | 570 | 669 | 465 |
| `fix-decimal` | 509 | 638 | 620 | 621 | 965 | 586 |
| `fix-goldmark` | 450 | 615 | 487 | 657 | 1,284 | 585 |
| `fix-humanize-duration` | 533 | 602 | 779 | 579 | 779 | 500 |
| `fix-jwt` | 486 | 625 | 631 | 641 | 813 | 576 |
| `fix-nodemailer` | 909 | 625 | 509 | 655 | 1,040 | 669 |
| `fix-picocolors` | 498 | 531 | 434 | 559 | 689 | 490 |
| `fix-semver` | 560 | 547 | 504 | 590 | 743 | 574 |
| `fix-source-map-js` | 529 | 770 | 506 | 700 | 1,338 | 559 |
| `fix-suncalc` | 509 | 619 | 547 | 576 | 814 | 459 |
| `fix-toml` | 495 | 645 | 548 | 639 | 973 | 501 |
| `understand-argparse` | 509 | 560 | 444 | 663 | 823 | 467 |
| `understand-bigcache` | 449 | 535 | 446 | 537 | 716 | 436 |
| `understand-busboy` | 555 | 522 | 456 | 564 | 696 | 503 |
| `understand-chi` | 461 | 593 | 456 | 633 | 858 | 494 |
| `understand-commander` | 451 | 537 | 453 | 735 | 782 | 468 |
| `understand-cron` | 420 | 522 | 532 | 603 | 842 | 415 |
| `understand-decimal` | 476 | 593 | 444 | 636 | 860 | 641 |
| `understand-goldmark` | 433 | 492 | 460 | 568 | 918 | 438 |
| `understand-humanize-duration` | 428 | 491 | 491 | 616 | 716 | 490 |
| `understand-jwt` | 450 | 573 | 437 | 599 | 940 | 494 |
| `understand-nodemailer` | 462 | 538 | 480 | 695 | 726 | 443 |
| `understand-picocolors` | 430 | 515 | 483 | 566 | 767 | 471 |
| `understand-semver` | 465 | 569 | 484 | 649 | 741 | 514 |
| `understand-source-map-js` | 510 | 749 | 504 | 732 | 1,422 | 481 |
| `understand-suncalc` | 535 | 547 | 549 | 654 | 805 | 474 |
| `understand-toml` | 472 | 515 | 473 | 20,486 | 21,432 | 462 |

## Every item: requests

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6 | 7 | 6 | 5 | 6 | 6 |
| `build-bigcache` | 6 | 5 | 3 | 4 | 4 | 4 |
| `build-busboy` | 6 | 5 | 7 | 6 | 4 | 5 |
| `build-chi` | 4 | 3 | 3 | 4 | 3 | 3 |
| `build-commander` | 6 | 4 | 5 | 5 | 4 | 4 |
| `build-decimal` | 4 | 4 | 4 | 4 | 4 | 4 |
| `build-jwt` | 4 | 3 | 3 | 3 | 3 | 4 |
| `build-picocolors` | 5 | 4 | 4 | 5 | 5 | 5 |
| `build-toml` | 6 | 5 | 5 | 5 | 5 | 5 |
| `fix-argparse` | 6 | 5 | 5 | 7 | 5 | 5 |
| `fix-bigcache` | 6 | 5 | 6 | 4 | 4 | 5 |
| `fix-busboy` | 5 | 5 | 6 | 5 | 6 | 5 |
| `fix-chi` | 3 | 3 | 3 | 3 | 3 | 3 |
| `fix-commander` | 5 | 4 | 4 | 4 | 4 | 4 |
| `fix-cron` | 4 | 5 | 6 | 5 | 3 | 4 |
| `fix-decimal` | 3 | 3 | 3 | 3 | 3 | 3 |
| `fix-goldmark` | 5 | 5 | 5 | 5 | 4 | 4 |
| `fix-humanize-duration` | 6 | 6 | 7 | 7 | 5 | 5 |
| `fix-jwt` | 4 | 4 | 4 | 4 | 4 | 4 |
| `fix-nodemailer` | 5 | 4 | 6 | 5 | 5 | 5 |
| `fix-picocolors` | 5 | 5 | 6 | 5 | 5 | 6 |
| `fix-semver` | 6 | 4 | 7 | 3 | 4 | 5 |
| `fix-source-map-js` | 6 | 7 | 7 | 6 | 8 | 7 |
| `fix-suncalc` | 6 | 5 | 5 | 7 | 6 | 5 |
| `fix-toml` | 5 | 6 | 5 | 6 | 4 | 4 |
| `understand-argparse` | 4 | 3 | 4 | 3 | 3 | 3 |
| `understand-bigcache` | 3 | 3 | 3 | 2 | 2 | 3 |
| `understand-busboy` | 4 | 4 | 6 | 4 | 4 | 5 |
| `understand-chi` | 2 | 3 | 3 | 3 | 2 | 3 |
| `understand-commander` | 4 | 3 | 4 | 3 | 3 | 3 |
| `understand-cron` | 3 | 3 | 3 | 3 | 2 | 3 |
| `understand-decimal` | 4 | 3 | 3 | 4 | 3 | 3 |
| `understand-goldmark` | 1 | 1 | 1 | 1 | 1 | 1 |
| `understand-humanize-duration` | 3 | 4 | 4 | 4 | 4 | 4 |
| `understand-jwt` | 3 | 3 | 4 | 3 | 3 | 3 |
| `understand-nodemailer` | 4 | 5 | 5 | 4 | 3 | 5 |
| `understand-picocolors` | 3 | 3 | 2 | 2 | 2 | 2 |
| `understand-semver` | 3 | 1 | 1 | 1 | 2 | 1 |
| `understand-source-map-js` | 3 | 3 | 4 | 3 | 4 | 3 |
| `understand-suncalc` | 4 | 4 | 3 | 3 | 3 | 3 |
| `understand-toml` | 4 | 4 | 4 | 4 | 3 | 4 |

## Every item: reasoning calls

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 4 | 4 | 4 | 3 | 4 | 3 |
| `build-bigcache` | 4 | 3 | 2 | 2 | 2 | 2 |
| `build-busboy` | 4 | 4 | 6 | 4 | 3 | 4 |
| `build-chi` | 3 | 2 | 2 | 2 | 2 | 2 |
| `build-commander` | 4 | 3 | 4 | 4 | 3 | 3 |
| `build-decimal` | 2 | 2 | 2 | 2 | 2 | 2 |
| `build-jwt` | 3 | 2 | 2 | 2 | 2 | 3 |
| `build-picocolors` | 3 | 3 | 3 | 4 | 3 | 4 |
| `build-toml` | 4 | 3 | 3 | 3 | 4 | 3 |
| `fix-argparse` | 2 | 2 | 2 | 4 | 3 | 4 |
| `fix-bigcache` | 3 | 3 | 3 | 2 | 3 | 3 |
| `fix-busboy` | 3 | 3 | 3 | 3 | 4 | 3 |
| `fix-chi` | 2 | 2 | 2 | 2 | 2 | 2 |
| `fix-commander` | 3 | 2 | 1 | 2 | 2 | 2 |
| `fix-cron` | 2 | 4 | 4 | 4 | 2 | 3 |
| `fix-decimal` | 2 | 2 | 2 | 2 | 2 | 2 |
| `fix-goldmark` | 3 | 4 | 3 | 3 | 2 | 3 |
| `fix-humanize-duration` | 3 | 3 | 5 | 4 | 3 | 2 |
| `fix-jwt` | 3 | 3 | 3 | 3 | 3 | 3 |
| `fix-nodemailer` | 3 | 2 | 3 | 4 | 4 | 4 |
| `fix-picocolors` | 3 | 3 | 4 | 3 | 3 | 3 |
| `fix-semver` | 4 | 3 | 5 | 1 | 3 | 2 |
| `fix-source-map-js` | 4 | 4 | 4 | 3 | 4 | 4 |
| `fix-suncalc` | 3 | 3 | 3 | 4 | 2 | 3 |
| `fix-toml` | 3 | 4 | 3 | 4 | 3 | 2 |
| `understand-argparse` | 2 | 2 | 1 | 1 | 1 | 2 |
| `understand-bigcache` | 2 | 2 | 2 | 1 | 1 | 2 |
| `understand-busboy` | 2 | 2 | 4 | 2 | 2 | 3 |
| `understand-chi` | 1 | 2 | 2 | 2 | 1 | 2 |
| `understand-commander` | 2 | 1 | 2 | 1 | 1 | 1 |
| `understand-cron` | 1 | 1 | 1 | 1 | 1 | 1 |
| `understand-decimal` | 4 | 2 | 2 | 2 | 1 | 2 |
| `understand-goldmark` | 1 | 1 | 1 | 1 | 1 | 1 |
| `understand-humanize-duration` | 1 | 2 | 2 | 2 | 2 | 1 |
| `understand-jwt` | 2 | 2 | 3 | 2 | 2 | 2 |
| `understand-nodemailer` | 2 | 3 | 2 | 1 | 1 | 2 |
| `understand-picocolors` | 1 | 1 | 2 | 1 | 2 | 1 |
| `understand-semver` | 3 | 1 | 1 | 1 | 1 | 1 |
| `understand-source-map-js` | 1 | 1 | 2 | 2 | 2 | 1 |
| `understand-suncalc` | 3 | 3 | 1 | 2 | 1 | 1 |
| `understand-toml` | 2 | 4 | 3 | 2 | 2 | 2 |

## Every item: tokens from the cache in percent

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 77.7206 | 80.8878 | 78.2385 | 73.9192 | 78.3316 | 78.5117 |
| `build-bigcache` | 77.6952 | 72.4125 | 56.7869 | 65.7339 | 63.8627 | 65.7989 |
| `build-busboy` | 77.6523 | 69.6733 | 81.7857 | 78.8479 | 64.8078 | 74.5527 |
| `build-chi` | 69.8139 | 61.3125 | 59.9463 | 72.6423 | 61.0347 | 63.3732 |
| `build-commander` | 79.7144 | 66.9314 | 75.5793 | 73.8249 | 68.2237 | 69.3208 |
| `build-decimal` | 69.4696 | 69.9486 | 69.8047 | 70.7919 | 70.9977 | 70.2572 |
| `build-jwt` | 70.491 | 62.6996 | 61.2354 | 62.611 | 62.8324 | 71.8423 |
| `build-picocolors` | 76.5692 | 70.983 | 71.5018 | 77.6449 | 77.213 | 76.8078 |
| `build-toml` | 77.0671 | 72.6049 | 70.5045 | 71.9466 | 75.5141 | 73.0176 |
| `fix-argparse` | 79.836 | 74.8256 | 75.6433 | 83.53 | 75.4256 | 75.5191 |
| `fix-bigcache` | 77.1767 | 74.5785 | 75.8293 | 67.8221 | 71.3487 | 74.9019 |
| `fix-busboy` | 74.8989 | 76.5295 | 79.2083 | 75.6745 | 80.195 | 76.7015 |
| `fix-chi` | 61.8498 | 62.3553 | 62.3879 | 62.9825 | 62.5785 | 62.6878 |
| `fix-commander` | 76.348 | 70.7005 | 71.2 | 71.8398 | 71.4326 | 71.5224 |
| `fix-cron` | 71.5187 | 77.4988 | 80.8576 | 78.6549 | 61.6432 | 72.6778 |
| `fix-decimal` | 62.6531 | 62.4326 | 60.1591 | 62.4798 | 63.6576 | 63.275 |
| `fix-goldmark` | 74.4883 | 75.9617 | 75.507 | 76.1146 | 69.3873 | 69.377 |
| `fix-humanize-duration` | 80.3688 | 80.7343 | 83.1847 | 83.8203 | 76.5922 | 77.1736 |
| `fix-jwt` | 69.2376 | 71.5504 | 71.5387 | 72.5165 | 70.9303 | 72.2972 |
| `fix-nodemailer` | 75.1811 | 69.1988 | 79.8106 | 76.312 | 75.6876 | 75.4284 |
| `fix-picocolors` | 75.7475 | 76.2172 | 80.4374 | 77.0399 | 76.3025 | 80.936 |
| `fix-semver` | 79.4761 | 70.0109 | 82.3379 | 57.4346 | 70.8792 | 73.5057 |
| `fix-source-map-js` | 77.9881 | 81.1899 | 81.7174 | 80.3153 | 83.3854 | 83.0751 |
| `fix-suncalc` | 77.1345 | 73.5632 | 73.1628 | 82.2864 | 76.8121 | 73.7385 |
| `fix-toml` | 75.6044 | 79.992 | 74.945 | 80.4374 | 71.4341 | 67.4821 |
| `understand-argparse` | 71.8968 | 64.2763 | 72.4054 | 61.542 | 60.8302 | 64.3736 |
| `understand-bigcache` | 58.8971 | 60.7477 | 59.156 | 39.6609 | 38.2092 | 59.649 |
| `understand-busboy` | 69.0589 | 69.3858 | 80.2583 | 69.479 | 68.9202 | 76.13 |
| `understand-chi` | 46.605 | 60.9149 | 59.934 | 61.7303 | 43.8529 | 59.5051 |
| `understand-commander` | 71.4972 | 61.8723 | 71.4303 | 62.9657 | 61.1636 | 61.6596 |
| `understand-cron` | 57.2055 | 58.7213 | 56.834 | 60.7282 | 43.4619 | 58.3987 |
| `understand-decimal` | 69.6956 | 62.5404 | 60.9774 | 71.7979 | 64.6289 | 63.0576 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 62.2469 | 72.3702 | 72.0936 | 72.8184 | 72.4652 | 72.664 |
| `understand-jwt` | 56.8379 | 59.6682 | 69.4338 | 60.4647 | 61.1606 | 60.5327 |
| `understand-nodemailer` | 68.693 | 75.4687 | 74.2359 | 67.3272 | 57.3203 | 75.0859 |
| `understand-picocolors` | 64.2868 | 64.5672 | 49.507 | 47.8543 | 49.5336 | 49.7099 |
| `understand-semver` | 56.9303 | 0 | 0 | 0 | 41.2072 | 0 |
| `understand-source-map-js` | 63.6539 | 63.8514 | 71.9304 | 64.8907 | 72.1396 | 63.6392 |
| `understand-suncalc` | 69.889 | 70.3505 | 57.7046 | 59.8518 | 61.348 | 59.0554 |
| `understand-toml` | 70.8308 | 70.2068 | 69.3275 | 72.6298 | 62.6031 | 71.2266 |

## Every item: tokens from the cache after the first request in percent

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 87.2779 | 89.4684 | 87.66 | 87.4281 | 88.5359 | 88.7266 |
| `build-bigcache` | 84.3141 | 81.6065 | 70.0776 | 78.3035 | 75.485 | 76.0495 |
| `build-busboy` | 86.0036 | 78.3842 | 88.1554 | 87.4608 | 77.5058 | 84.6507 |
| `build-chi` | 88.4482 | 86.7332 | 83.1022 | 92.1176 | 83.7595 | 90.2996 |
| `build-commander` | 89.58 | 81.3402 | 87.3102 | 85.2071 | 82.06 | 83.6574 |
| `build-decimal` | 86.7919 | 87.9117 | 87.5091 | 89.7483 | 91.1623 | 88.2852 |
| `build-jwt` | 86.5085 | 87.8624 | 82.129 | 86.878 | 87.9523 | 91.0345 |
| `build-picocolors` | 88.8887 | 87.6724 | 86.8432 | 90.8991 | 90.1745 | 89.3204 |
| `build-toml` | 84.5737 | 83.512 | 80.5204 | 82.9831 | 86.3589 | 84.8647 |
| `fix-argparse` | 89.5123 | 86.2918 | 87.8781 | 92.8526 | 87.2119 | 87.4562 |
| `fix-bigcache` | 86.2133 | 85.8351 | 83.7271 | 83.0526 | 86.8038 | 86.9959 |
| `fix-busboy` | 86.372 | 89.875 | 88.0713 | 88.7579 | 90.6587 | 90.0639 |
| `fix-chi` | 83.9472 | 85.3807 | 85.471 | 87.3579 | 85.606 | 85.9981 |
| `fix-commander` | 89.4434 | 88.5195 | 89.5906 | 91.0735 | 88.3607 | 90.2026 |
| `fix-cron` | 91.1084 | 93.1845 | 93.6907 | 96.109 | 84.6629 | 93.4902 |
| `fix-decimal` | 87.959 | 87.3632 | 82.9677 | 88.039 | 90.1604 | 89.3029 |
| `fix-goldmark` | 86.121 | 88.7876 | 87.6593 | 89.8602 | 87.4551 | 85.855 |
| `fix-humanize-duration` | 91.4396 | 92.5458 | 92.685 | 94.0545 | 90.5509 | 92.492 |
| `fix-jwt` | 83.5142 | 89.5422 | 89.3749 | 91.7196 | 88.2793 | 90.6974 |
| `fix-nodemailer` | 86.5219 | 85.1773 | 88.5648 | 89.72 | 88.1698 | 86.929 |
| `fix-picocolors` | 89.7958 | 90.1902 | 92.3107 | 92.6671 | 91.0344 | 93.7717 |
| `fix-semver` | 88.2639 | 84.3373 | 89.4133 | 79.104 | 85.6515 | 84.9294 |
| `fix-source-map-js` | 87.5262 | 89.7306 | 90.584 | 92.4943 | 90.9874 | 93.1678 |
| `fix-suncalc` | 86.2437 | 83.187 | 81.9324 | 91.9492 | 85.7355 | 83.7368 |
| `fix-toml` | 88.0623 | 90.1724 | 86.2929 | 90.8187 | 86.2913 | 81.6134 |
| `understand-argparse` | 91.7646 | 93.1544 | 93.2821 | 80.803 | 78.9538 | 92.988 |
| `understand-bigcache` | 76.5957 | 79.6056 | 76.284 | 65.734 | 61.8404 | 78.0306 |
| `understand-busboy` | 84.8849 | 84.8479 | 90.6963 | 86.4227 | 85.0008 | 88.0357 |
| `understand-chi` | 87.292 | 85.1497 | 80.0068 | 87.1202 | 78.1099 | 75.8257 |
| `understand-commander` | 90.2254 | 88.1505 | 90.5046 | 90.0246 | 83.4827 | 86.7199 |
| `understand-cron` | 77.917 | 81.4209 | 77.7196 | 85.4778 | 76.8781 | 80.6627 |
| `understand-decimal` | 86.898 | 89.823 | 86.0996 | 90.845 | 92.3044 | 90.7497 |
| `understand-goldmark` | no data | no data | no data | no data | no data | no data |
| `understand-humanize-duration` | 86.7188 | 92.0494 | 91.6715 | 93.1913 | 91.5788 | 92.4338 |
| `understand-jwt` | 73.6446 | 78.8664 | 83.03 | 79.9426 | 81.5333 | 79.9923 |
| `understand-nodemailer` | 83.0701 | 88.3136 | 87.5302 | 85.0596 | 79.0496 | 88.863 |
| `understand-picocolors` | 94.3125 | 94.906 | 98.0582 | 91.7784 | 98.1618 | 98.8575 |
| `understand-semver` | no data | no data | no data | no data | no data | no data |
| `understand-source-map-js` | 92.1305 | 92.7657 | 89.322 | 94.8963 | 93.1168 | 89.9127 |
| `understand-suncalc` | 85.9551 | 89.7874 | 79.1491 | 83.3786 | 87.3415 | 81.6954 |
| `understand-toml` | 88.6426 | 87.2409 | 84.6775 | 92.585 | 89.3211 | 89.5839 |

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
| `build-bigcache` | 100 | 100 | 66.6667 | 100 | 100 | 100 |
| `build-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-chi` | 100 | 0 | 0 | 100 | 100 | 100 |
| `build-commander` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-decimal` | 100 | 100 | 100 | 100 | 100 | 50 |
| `build-jwt` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-picocolors` | 100 | 100 | 100 | 100 | 100 | 100 |
| `build-toml` | 100 | 100 | 100 | 100 | 50 | 100 |
| `fix-argparse` | 100 | 100 | 50 | 100 | 100 | 100 |
| `fix-bigcache` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-chi` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-commander` | 100 | 100 | 100 | 66.6667 | 100 | 100 |
| `fix-cron` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-decimal` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-goldmark` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-humanize-duration` | 100 | 100 | 100 | 100 | 100 | 50 |
| `fix-jwt` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-nodemailer` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-picocolors` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-semver` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-source-map-js` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-suncalc` | 100 | 100 | 100 | 100 | 100 | 100 |
| `fix-toml` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-argparse` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-bigcache` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-busboy` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-chi` | 50 | 75 | 50 | 50 | 100 | 50 |
| `understand-commander` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-cron` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-decimal` | 66.6667 | 66.6667 | 100 | 100 | 100 | 100 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-jwt` | 100 | 75 | 100 | 75 | 75 | 75 |
| `understand-nodemailer` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-picocolors` | 100 | 100 | 0 | 100 | 0 | 0 |
| `understand-semver` | 100 | 0 | 0 | 0 | 100 | 0 |
| `understand-source-map-js` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-suncalc` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-toml` | 100 | 50 | 100 | 100 | 100 | 100 |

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
| `understand-chi` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-commander` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-cron` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-decimal` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-goldmark` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-humanize-duration` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-jwt` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-nodemailer` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-picocolors` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-semver` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-source-map-js` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-suncalc` | 100 | 100 | 100 | 100 | 100 | 100 |
| `understand-toml` | 100 | 100 | 100 | 100 | 100 | 100 |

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
| `build-argparse` | 105,861 | 71,201 | 106,302 | 39,202 | 108,961 | 47,030 |
| `build-bigcache` | 170,014 | 90,554 | 130,715 | 144,374 | 71,626 | 60,332 |
| `build-busboy` | 175,450 | 65,039 | 30,504 | 22,890 | 176,595 | 44,504 |
| `build-chi` | 61,391 | 12,643 | 12,456 | 57,122 | 58,257 | 47,071 |
| `build-commander` | 14,492 | 42,084 | 56,317 | 51,883 | 43,851 | 36,045 |
| `build-decimal` | 32,477 | 31,277 | 29,421 | 25,539 | 24,437 | 25,411 |
| `build-jwt` | 76,208 | 83,200 | 77,267 | 85,108 | 75,511 | 76,208 |
| `build-picocolors` | 16,004 | 19,108 | 14,038 | 11,366 | 17,756 | 13,613 |
| `build-toml` | 66,185 | 59,195 | 59,563 | 55,633 | 46,313 | 49,463 |
| `fix-argparse` | 26,542 | 28,067 | 14,186 | 9,883 | 14,819 | 25,127 |
| `fix-bigcache` | 77,801 | 47,320 | 56,383 | 45,809 | 45,383 | 43,058 |
| `fix-busboy` | 23,049 | 17,645 | 42,814 | 20,391 | 47,188 | 16,670 |
| `fix-chi` | 47,737 | 48,044 | 44,089 | 40,621 | 41,725 | 42,451 |
| `fix-commander` | 27,552 | 27,109 | 25,191 | 25,329 | 25,212 | 23,286 |
| `fix-cron` | 92,186 | 11,386 | 93,008 | 89,702 | 55,896 | 50,675 |
| `fix-decimal` | 24,385 | 25,789 | 24,595 | 22,477 | 20,763 | 22,753 |
| `fix-goldmark` | 30,756 | 16,956 | 23,850 | 10,351 | 25,216 | 24,281 |
| `fix-humanize-duration` | 18,036 | 39,796 | 12,282 | 22,066 | 24,546 | 10,961 |
| `fix-jwt` | 7,658 | 7,212 | 6,735 | 6,932 | 92,393 | 6,775 |
| `fix-nodemailer` | 52,216 | 12,408 | 14,228 | 48,199 | 72,238 | 49,207 |
| `fix-picocolors` | 14,886 | 13,451 | 9,568 | 12,134 | 14,862 | 8,445 |
| `fix-semver` | 17,265 | 14,608 | 29,373 | 7,242 | 13,976 | 20,562 |
| `fix-source-map-js` | 12,054 | 9,137 | 30,002 | 8,958 | 17,831 | 27,769 |
| `fix-suncalc` | 11,051 | 24,461 | 19,389 | 31,874 | 23,395 | 80,786 |
| `fix-toml` | 21,390 | 20,067 | 21,664 | 17,420 | 6,983 | 23,402 |
| `understand-argparse` | 8,341 | 8,053 | 7,903 | 6,812 | 7,930 | 6,272 |
| `understand-bigcache` | 19,614 | 19,771 | 10,416 | 13,422 | 15,802 | 8,148 |
| `understand-busboy` | 6,465 | 8,330 | 9,001 | 17,333 | 7,811 | 18,811 |
| `understand-chi` | 8,114 | 11,429 | 10,053 | 8,999 | 7,972 | 8,667 |
| `understand-commander` | 14,108 | 12,466 | 14,053 | 10,374 | 11,968 | 12,193 |
| `understand-cron` | 10,075 | 8,096 | 9,159 | 6,846 | 7,748 | 8,034 |
| `understand-decimal` | 10,243 | 9,047 | 10,146 | 8,149 | 7,719 | 7,489 |
| `understand-goldmark` | 2,704 | 2,730 | 3,312 | 3,093 | 3,490 | 3,289 |
| `understand-humanize-duration` | 9,698 | 9,092 | 10,134 | 8,813 | 11,255 | 9,973 |
| `understand-jwt` | 23,629 | 8,216 | 22,717 | 12,576 | 10,448 | 8,986 |
| `understand-nodemailer` | 3,096 | 3,511 | 14,106 | 12,226 | 3,184 | 13,903 |
| `understand-picocolors` | 5,482 | 6,753 | 5,212 | 4,415 | 5,961 | 4,899 |
| `understand-semver` | 8,842 | 2,743 | 2,995 | 3,359 | 6,900 | 2,861 |
| `understand-source-map-js` | 6,760 | 6,633 | 7,744 | 7,288 | 9,853 | 5,774 |
| `understand-suncalc` | 10,491 | 11,377 | 6,362 | 7,991 | 7,647 | 7,383 |
| `understand-toml` | 35,262 | 35,854 | 36,856 | 35,097 | 33,572 | 32,849 |

## Every item: time in tools in ms

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 63,530 | 23,256 | 64,515 | 3,315 | 68,897 | 10,997 |
| `build-bigcache` | 193,726 | 135,541 | 95,604 | 106,284 | 32,938 | 31,530 |
| `build-busboy` | 124,941 | 4,231 | 127,109 | 195,837 | 127,146 | 3,570 |
| `build-chi` | 33,735 | 34,256 | 33,878 | 37,406 | 30,603 | 32,253 |
| `build-commander` | 26,318 | 14,236 | 24,979 | 15,014 | 13,344 | 15,639 |
| `build-decimal` | 13,167 | 12,458 | 10,553 | 9,423 | 9,621 | 10,220 |
| `build-jwt` | 58,354 | 66,468 | 60,688 | 69,354 | 58,882 | 59,859 |
| `build-picocolors` | 1,177 | 746 | 835 | 1,279 | 783 | 1,562 |
| `build-toml` | 5,587 | 3,499 | 4,289 | 4,292 | 8,815 | 3,764 |
| `fix-argparse` | 3,569 | 3,590 | 2,914 | 5,071 | 2,786 | 2,868 |
| `fix-bigcache` | 51,302 | 28,512 | 30,410 | 27,874 | 27,719 | 28,960 |
| `fix-busboy` | 2,625 | 4,028 | 25,136 | 2,606 | 28,997 | 3,531 |
| `fix-chi` | 32,610 | 33,572 | 30,702 | 28,372 | 30,010 | 31,666 |
| `fix-commander` | 11,707 | 12,858 | 11,988 | 11,389 | 11,687 | 11,958 |
| `fix-cron` | 78,583 | 86,422 | 126,583 | 77,365 | 42,356 | 40,301 |
| `fix-decimal` | 9,994 | 9,142 | 7,824 | 8,355 | 8,421 | 10,306 |
| `fix-goldmark` | 5,904 | 7,050 | 9,123 | 6,669 | 5,740 | 5,851 |
| `fix-humanize-duration` | 10,238 | 35,580 | 31,076 | 10,182 | 8,141 | 9,596 |
| `fix-jwt` | 65,955 | 70,302 | 66,818 | 68,058 | 71,521 | 71,701 |
| `fix-nodemailer` | 47,662 | 1,819 | 42,670 | 25,830 | 47,055 | 26,494 |
| `fix-picocolors` | 1,832 | 915 | 1,237 | 957 | 2,005 | 1,911 |
| `fix-semver` | 2,921 | 714 | 9,959 | 67 | 1,621 | 3,804 |
| `fix-source-map-js` | 4,406 | 7,755 | 7,498 | 4,269 | 7,802 | 7,368 |
| `fix-suncalc` | 838 | 1,059 | 802 | 13,480 | 866 | 64,924 |
| `fix-toml` | 5,931 | 11,917 | 9,008 | 5,920 | 6,415 | 5,960 |
| `understand-argparse` | 114 | 160 | 181 | 54 | 80 | 98 |
| `understand-bigcache` | 856 | 102 | 10,419 | 24 | 31 | 1,124 |
| `understand-busboy` | 1,510 | 2,566 | 5,206 | 332 | 308 | 546 |
| `understand-chi` | 41 | 149 | 111 | 48 | 64 | 76 |
| `understand-commander` | 132 | 167 | 190 | 136 | 134 | 116 |
| `understand-cron` | 72 | 134 | 161 | 125 | 35 | 79 |
| `understand-decimal` | 148 | 145 | 140 | 72 | 60 | 106 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 87 | 205 | 431 | 122 | 137 | 189 |
| `understand-jwt` | 1,981 | 833 | 696 | 1,173 | 801 | 885 |
| `understand-nodemailer` | 108 | 215 | 378 | 107 | 79 | 108 |
| `understand-picocolors` | 50 | 115 | 67 | 39 | 32 | 88 |
| `understand-semver` | 150 | 0 | 0 | 0 | 51 | 0 |
| `understand-source-map-js` | 180 | 173 | 150 | 126 | 207 | 79 |
| `understand-suncalc` | 118 | 191 | 123 | 65 | 77 | 76 |
| `understand-toml` | 780 | 833 | 1,035 | 3,335 | 103 | 1,273 |

## Every item: steps

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6 | 7 | 6 | 5 | 6 | 6 |
| `build-bigcache` | 6 | 5 | 3 | 4 | 4 | 4 |
| `build-busboy` | 6 | 5 | 7 | 6 | 4 | 5 |
| `build-chi` | 4 | 3 | 3 | 4 | 3 | 3 |
| `build-commander` | 6 | 4 | 5 | 5 | 4 | 4 |
| `build-decimal` | 4 | 4 | 4 | 4 | 4 | 4 |
| `build-jwt` | 4 | 3 | 3 | 3 | 3 | 4 |
| `build-picocolors` | 5 | 4 | 4 | 5 | 5 | 5 |
| `build-toml` | 6 | 5 | 5 | 5 | 5 | 5 |
| `fix-argparse` | 6 | 5 | 5 | 7 | 5 | 5 |
| `fix-bigcache` | 6 | 5 | 6 | 4 | 4 | 5 |
| `fix-busboy` | 5 | 5 | 6 | 5 | 6 | 5 |
| `fix-chi` | 3 | 3 | 3 | 3 | 3 | 3 |
| `fix-commander` | 5 | 4 | 4 | 4 | 4 | 4 |
| `fix-cron` | 4 | 5 | 6 | 5 | 3 | 4 |
| `fix-decimal` | 3 | 3 | 3 | 3 | 3 | 3 |
| `fix-goldmark` | 5 | 5 | 5 | 5 | 4 | 4 |
| `fix-humanize-duration` | 6 | 6 | 7 | 7 | 5 | 5 |
| `fix-jwt` | 4 | 4 | 4 | 4 | 4 | 4 |
| `fix-nodemailer` | 5 | 4 | 6 | 5 | 5 | 5 |
| `fix-picocolors` | 5 | 5 | 6 | 5 | 5 | 6 |
| `fix-semver` | 6 | 4 | 7 | 3 | 4 | 5 |
| `fix-source-map-js` | 6 | 7 | 7 | 6 | 8 | 7 |
| `fix-suncalc` | 6 | 5 | 5 | 7 | 6 | 5 |
| `fix-toml` | 5 | 6 | 5 | 6 | 4 | 4 |
| `understand-argparse` | 4 | 3 | 4 | 3 | 3 | 3 |
| `understand-bigcache` | 3 | 3 | 3 | 2 | 2 | 3 |
| `understand-busboy` | 4 | 4 | 6 | 4 | 4 | 5 |
| `understand-chi` | 2 | 3 | 3 | 3 | 2 | 3 |
| `understand-commander` | 4 | 3 | 4 | 3 | 3 | 3 |
| `understand-cron` | 3 | 3 | 3 | 3 | 2 | 3 |
| `understand-decimal` | 4 | 3 | 3 | 4 | 3 | 3 |
| `understand-goldmark` | 1 | 1 | 1 | 1 | 1 | 1 |
| `understand-humanize-duration` | 3 | 4 | 4 | 4 | 4 | 4 |
| `understand-jwt` | 3 | 3 | 4 | 3 | 3 | 3 |
| `understand-nodemailer` | 4 | 5 | 5 | 4 | 3 | 5 |
| `understand-picocolors` | 3 | 3 | 2 | 2 | 2 | 2 |
| `understand-semver` | 3 | 1 | 1 | 1 | 2 | 1 |
| `understand-source-map-js` | 3 | 3 | 4 | 3 | 4 | 3 |
| `understand-suncalc` | 4 | 4 | 3 | 3 | 3 | 3 |
| `understand-toml` | 4 | 4 | 4 | 4 | 3 | 4 |

## Every item: tool calls

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6 | 8 | 5 | 4 | 6 | 5 |
| `build-bigcache` | 6 | 5 | 3 | 5 | 6 | 4 |
| `build-busboy` | 6 | 5 | 6 | 5 | 3 | 4 |
| `build-chi` | 3 | 2 | 2 | 3 | 2 | 2 |
| `build-commander` | 5 | 3 | 4 | 4 | 3 | 3 |
| `build-decimal` | 3 | 3 | 3 | 3 | 3 | 3 |
| `build-jwt` | 3 | 2 | 2 | 2 | 2 | 3 |
| `build-picocolors` | 4 | 3 | 3 | 4 | 4 | 4 |
| `build-toml` | 5 | 4 | 5 | 4 | 4 | 4 |
| `fix-argparse` | 6 | 5 | 4 | 6 | 4 | 4 |
| `fix-bigcache` | 7 | 4 | 5 | 3 | 3 | 4 |
| `fix-busboy` | 6 | 4 | 5 | 4 | 5 | 4 |
| `fix-chi` | 2 | 2 | 2 | 2 | 2 | 2 |
| `fix-commander` | 4 | 3 | 3 | 3 | 3 | 3 |
| `fix-cron` | 3 | 4 | 5 | 4 | 2 | 3 |
| `fix-decimal` | 2 | 2 | 2 | 2 | 2 | 2 |
| `fix-goldmark` | 4 | 4 | 4 | 4 | 3 | 3 |
| `fix-humanize-duration` | 5 | 5 | 6 | 6 | 4 | 4 |
| `fix-jwt` | 3 | 3 | 3 | 3 | 3 | 3 |
| `fix-nodemailer` | 5 | 3 | 5 | 4 | 4 | 5 |
| `fix-picocolors` | 4 | 4 | 5 | 4 | 4 | 5 |
| `fix-semver` | 5 | 3 | 6 | 2 | 3 | 4 |
| `fix-source-map-js` | 5 | 6 | 6 | 5 | 8 | 6 |
| `fix-suncalc` | 6 | 5 | 6 | 6 | 6 | 5 |
| `fix-toml` | 4 | 5 | 4 | 5 | 3 | 3 |
| `understand-argparse` | 3 | 2 | 3 | 2 | 2 | 2 |
| `understand-bigcache` | 2 | 2 | 2 | 1 | 1 | 2 |
| `understand-busboy` | 3 | 5 | 5 | 3 | 3 | 6 |
| `understand-chi` | 1 | 2 | 2 | 2 | 1 | 2 |
| `understand-commander` | 3 | 2 | 3 | 2 | 2 | 2 |
| `understand-cron` | 2 | 2 | 2 | 2 | 1 | 2 |
| `understand-decimal` | 3 | 2 | 2 | 3 | 2 | 2 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 2 | 3 | 3 | 3 | 3 | 3 |
| `understand-jwt` | 2 | 2 | 3 | 2 | 2 | 2 |
| `understand-nodemailer` | 3 | 4 | 5 | 4 | 2 | 5 |
| `understand-picocolors` | 2 | 2 | 1 | 1 | 1 | 1 |
| `understand-semver` | 2 | 0 | 0 | 0 | 1 | 0 |
| `understand-source-map-js` | 2 | 2 | 3 | 2 | 3 | 2 |
| `understand-suncalc` | 4 | 3 | 2 | 2 | 2 | 3 |
| `understand-toml` | 3 | 3 | 3 | 3 | 2 | 3 |

## Every item: commands that asked the internet

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 1 | 1 | 1 | 0 | 1 | 0 |
| `build-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-busboy` | 1 | 0 | 1 | 1 | 1 | 0 |
| `build-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-commander` | 0 | 0 | 0 | 0 | 0 | 1 |
| `build-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `build-toml` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-argparse` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-bigcache` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-busboy` | 0 | 0 | 1 | 0 | 1 | 0 |
| `fix-chi` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-commander` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-cron` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-decimal` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-humanize-duration` | 1 | 3 | 3 | 1 | 2 | 2 |
| `fix-jwt` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-nodemailer` | 2 | 0 | 0 | 0 | 2 | 0 |
| `fix-picocolors` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-semver` | 0 | 0 | 0 | 0 | 0 | 0 |
| `fix-source-map-js` | 0 | 0 | 1 | 0 | 0 | 0 |
| `fix-suncalc` | 0 | 0 | 0 | 1 | 0 | 0 |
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
| `build-argparse` | 35,719 | 39,027 | 36,156 | 36,287 | 36,290 | 33,031 |
| `build-bigcache` | 49,515 | 47,639 | 40,393 | 45,615 | 45,223 | 44,577 |
| `build-busboy` | 40,185 | 53,184 | 44,775 | 45,972 | 41,260 | 37,549 |
| `build-chi` | 24,995 | 25,704 | 25,509 | 27,675 | 28,145 | 21,601 |
| `build-commander` | 32,129 | 36,348 | 32,251 | 41,903 | 36,346 | 31,479 |
| `build-decimal` | 26,730 | 28,682 | 26,529 | 29,615 | 25,337 | 25,657 |
| `build-jwt` | 30,525 | 27,587 | 29,520 | 30,914 | 27,491 | 25,661 |
| `build-picocolors` | 29,457 | 29,651 | 28,594 | 32,757 | 30,392 | 29,080 |
| `build-toml` | 45,027 | 40,808 | 42,037 | 45,074 | 37,792 | 33,956 |
| `fix-argparse` | 32,501 | 36,853 | 31,009 | 35,049 | 34,860 | 31,504 |
| `fix-bigcache` | 38,014 | 37,773 | 45,506 | 37,550 | 31,056 | 31,773 |
| `fix-busboy` | 32,899 | 30,724 | 36,592 | 35,236 | 32,872 | 27,561 |
| `fix-chi` | 25,318 | 27,216 | 24,748 | 28,405 | 27,296 | 24,241 |
| `fix-commander` | 28,135 | 28,301 | 24,857 | 28,479 | 28,718 | 24,143 |
| `fix-cron` | 23,296 | 26,220 | 24,999 | 25,304 | 27,465 | 21,758 |
| `fix-decimal` | 22,804 | 25,796 | 25,895 | 27,798 | 24,006 | 22,313 |
| `fix-goldmark` | 32,894 | 32,356 | 31,302 | 33,350 | 29,345 | 28,013 |
| `fix-humanize-duration` | 28,265 | 29,375 | 29,091 | 31,782 | 29,123 | 24,220 |
| `fix-jwt` | 34,808 | 30,259 | 27,900 | 30,566 | 31,529 | 26,495 |
| `fix-nodemailer` | 33,034 | 31,975 | 36,249 | 33,902 | 32,961 | 32,664 |
| `fix-picocolors` | 26,986 | 29,836 | 26,934 | 29,068 | 28,050 | 24,441 |
| `fix-semver` | 35,916 | 34,339 | 39,560 | 33,198 | 32,486 | 34,596 |
| `fix-source-map-js` | 35,177 | 38,424 | 33,090 | 31,928 | 38,105 | 27,429 |
| `fix-suncalc` | 37,675 | 44,403 | 44,390 | 35,979 | 42,753 | 38,587 |
| `fix-toml` | 30,099 | 34,526 | 33,828 | 36,617 | 32,202 | 33,044 |
| `understand-argparse` | 22,618 | 22,417 | 21,856 | 34,473 | 32,715 | 20,337 |
| `understand-bigcache` | 31,313 | 32,528 | 32,569 | 32,775 | 31,441 | 30,394 |
| `understand-busboy` | 28,903 | 32,665 | 30,391 | 33,249 | 31,482 | 30,989 |
| `understand-chi` | 19,958 | 26,710 | 28,303 | 28,054 | 25,059 | 33,043 |
| `understand-commander` | 24,147 | 25,085 | 24,246 | 26,524 | 28,222 | 23,518 |
| `understand-cron` | 28,095 | 28,841 | 28,515 | 29,016 | 25,147 | 26,515 |
| `understand-decimal` | 26,667 | 23,985 | 23,700 | 28,734 | 22,733 | 21,260 |
| `understand-goldmark` | 17,619 | 19,647 | 17,920 | 21,561 | 20,007 | 17,760 |
| `understand-humanize-duration` | 23,345 | 25,173 | 23,195 | 26,598 | 25,326 | 22,483 |
| `understand-jwt` | 36,298 | 35,158 | 36,235 | 37,538 | 32,897 | 31,234 |
| `understand-nodemailer` | 31,502 | 32,793 | 30,052 | 33,472 | 29,752 | 28,212 |
| `understand-picocolors` | 19,548 | 21,563 | 18,078 | 23,282 | 19,532 | 17,770 |
| `understand-semver` | 26,686 | 19,465 | 17,738 | 21,379 | 27,468 | 17,578 |
| `understand-source-map-js` | 20,529 | 22,599 | 25,602 | 23,762 | 23,751 | 21,899 |
| `understand-suncalc` | 28,121 | 26,686 | 27,720 | 30,446 | 24,992 | 25,999 |
| `understand-toml` | 25,276 | 29,663 | 29,971 | 27,117 | 24,213 | 24,647 |

## Every item: cached input tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 124,604 | 165,172 | 129,991 | 102,846 | 131,189 | 120,685 |
| `build-bigcache` | 172,478 | 125,044 | 53,081 | 87,505 | 79,919 | 85,761 |
| `build-busboy` | 139,632 | 122,186 | 201,049 | 171,368 | 75,982 | 110,007 |
| `build-chi` | 57,808 | 40,736 | 38,178 | 73,485 | 44,086 | 37,375 |
| `build-commander` | 126,254 | 73,569 | 99,813 | 118,184 | 78,035 | 71,128 |
| `build-decimal` | 60,822 | 66,761 | 61,329 | 71,778 | 62,025 | 60,606 |
| `build-jwt` | 72,918 | 46,372 | 46,632 | 51,768 | 46,474 | 65,472 |
| `build-picocolors` | 96,262 | 72,534 | 71,742 | 113,773 | 102,982 | 96,307 |
| `build-toml` | 151,315 | 108,153 | 100,483 | 115,598 | 116,550 | 91,889 |
| `fix-argparse` | 128,682 | 109,538 | 96,303 | 177,756 | 106,995 | 97,184 |
| `fix-bigcache` | 128,544 | 110,814 | 142,763 | 79,145 | 77,337 | 94,822 |
| `fix-busboy` | 98,167 | 100,181 | 139,401 | 109,616 | 133,106 | 90,734 |
| `fix-chi` | 41,046 | 45,081 | 41,050 | 48,329 | 45,646 | 40,727 |
| `fix-commander` | 90,819 | 68,291 | 61,452 | 72,653 | 71,809 | 60,636 |
| `fix-cron` | 58,498 | 90,307 | 105,596 | 93,243 | 44,139 | 57,877 |
| `fix-decimal` | 38,256 | 42,870 | 39,101 | 46,290 | 42,049 | 38,444 |
| `fix-goldmark` | 96,043 | 102,246 | 96,498 | 106,275 | 66,514 | 63,464 |
| `fix-humanize-duration` | 115,715 | 123,098 | 143,912 | 164,649 | 95,293 | 81,885 |
| `fix-jwt` | 78,343 | 76,101 | 70,128 | 80,650 | 76,931 | 69,145 |
| `fix-nodemailer` | 100,066 | 71,836 | 143,296 | 109,217 | 102,612 | 100,270 |
| `fix-picocolors` | 84,285 | 95,616 | 110,747 | 97,534 | 90,317 | 103,764 |
| `fix-semver` | 139,080 | 80,166 | 184,423 | 44,795 | 79,070 | 95,983 |
| `fix-source-map-js` | 124,632 | 165,849 | 147,902 | 130,269 | 191,241 | 134,634 |
| `fix-suncalc` | 127,093 | 123,556 | 121,015 | 167,136 | 141,623 | 108,347 |
| `fix-toml` | 93,280 | 138,035 | 101,187 | 150,562 | 80,527 | 68,574 |
| `understand-argparse` | 57,864 | 40,334 | 57,348 | 55,165 | 50,806 | 36,747 |
| `understand-bigcache` | 44,869 | 50,341 | 47,171 | 21,543 | 19,442 | 44,930 |
| `understand-busboy` | 64,510 | 74,034 | 123,552 | 75,689 | 69,812 | 98,835 |
| `understand-chi` | 17,420 | 41,628 | 42,338 | 45,252 | 19,572 | 48,555 |
| `understand-commander` | 60,571 | 40,707 | 60,620 | 45,096 | 44,447 | 37,822 |
| `understand-cron` | 37,556 | 41,028 | 37,544 | 44,869 | 19,331 | 37,221 |
| `understand-decimal` | 61,330 | 40,044 | 37,034 | 73,152 | 41,537 | 36,289 |
| `understand-goldmark` | 0 | 0 | 0 | 0 | 0 | 0 |
| `understand-humanize-duration` | 38,491 | 65,935 | 59,922 | 71,255 | 66,652 | 59,764 |
| `understand-jwt` | 47,799 | 52,014 | 82,311 | 57,410 | 51,803 | 47,905 |
| `understand-nodemailer` | 69,121 | 100,885 | 86,591 | 68,974 | 39,958 | 85,025 |
| `understand-picocolors` | 35,188 | 39,293 | 17,725 | 21,366 | 19,171 | 17,565 |
| `understand-semver` | 35,274 | 0 | 0 | 0 | 19,252 | 0 |
| `understand-source-map-js` | 35,953 | 39,918 | 65,607 | 43,918 | 61,499 | 38,328 |
| `understand-suncalc` | 65,270 | 63,319 | 37,819 | 45,388 | 39,667 | 37,499 |
| `understand-toml` | 61,377 | 69,900 | 67,742 | 71,958 | 40,533 | 61,012 |

## Every item: output tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 6,596 | 7,583 | 6,630 | 5,583 | 6,077 | 5,359 |
| `build-bigcache` | 9,276 | 8,720 | 5,691 | 5,995 | 5,900 | 4,108 |
| `build-busboy` | 7,636 | 9,416 | 10,389 | 7,154 | 7,299 | 6,149 |
| `build-chi` | 4,284 | 4,910 | 4,838 | 2,969 | 4,174 | 2,220 |
| `build-commander` | 4,396 | 3,891 | 4,324 | 4,872 | 4,092 | 2,475 |
| `build-decimal` | 2,565 | 2,624 | 2,661 | 2,233 | 1,895 | 1,987 |
| `build-jwt` | 2,836 | 2,708 | 2,709 | 2,441 | 2,601 | 2,554 |
| `build-picocolors` | 2,634 | 2,544 | 2,436 | 2,337 | 2,194 | 2,087 |
| `build-toml` | 9,543 | 8,612 | 8,799 | 7,764 | 6,697 | 6,395 |
| `fix-argparse` | 3,018 | 3,406 | 2,991 | 3,145 | 2,955 | 2,769 |
| `fix-bigcache` | 3,733 | 3,750 | 3,776 | 2,507 | 2,395 | 2,535 |
| `fix-busboy` | 2,703 | 2,531 | 3,318 | 2,309 | 2,202 | 1,531 |
| `fix-chi` | 2,077 | 2,041 | 1,858 | 1,699 | 1,566 | 1,380 |
| `fix-commander` | 2,022 | 1,934 | 1,813 | 1,754 | 1,628 | 1,439 |
| `fix-cron` | 1,713 | 2,109 | 2,927 | 1,480 | 1,824 | 1,214 |
| `fix-decimal` | 1,943 | 2,323 | 2,350 | 1,801 | 1,568 | 1,513 |
| `fix-goldmark` | 3,435 | 3,256 | 3,583 | 2,462 | 2,607 | 2,378 |
| `fix-humanize-duration` | 2,601 | 2,072 | 2,925 | 2,401 | 2,013 | 1,296 |
| `fix-jwt` | 3,240 | 3,641 | 3,253 | 2,326 | 3,019 | 2,834 |
| `fix-nodemailer` | 3,705 | 3,092 | 4,056 | 3,023 | 3,244 | 2,928 |
| `fix-picocolors` | 1,697 | 1,549 | 1,828 | 1,263 | 1,516 | 1,464 |
| `fix-semver` | 3,464 | 1,779 | 6,812 | 738 | 4,402 | 3,348 |
| `fix-source-map-js` | 2,634 | 3,142 | 3,106 | 2,175 | 2,693 | 2,670 |
| `fix-suncalc` | 3,209 | 3,426 | 3,390 | 2,985 | 2,952 | 2,057 |
| `fix-toml` | 3,058 | 3,728 | 3,035 | 2,590 | 2,251 | 2,387 |
| `understand-argparse` | 888 | 910 | 852 | 695 | 843 | 629 |
| `understand-bigcache` | 2,753 | 2,674 | 2,947 | 1,744 | 2,158 | 2,985 |
| `understand-busboy` | 2,413 | 2,386 | 3,992 | 2,291 | 2,413 | 2,505 |
| `understand-chi` | 981 | 1,353 | 1,216 | 1,033 | 855 | 977 |
| `understand-commander` | 1,817 | 1,644 | 1,825 | 1,218 | 1,517 | 1,603 |
| `understand-cron` | 1,248 | 914 | 1,025 | 715 | 857 | 918 |
| `understand-decimal` | 1,104 | 1,001 | 1,283 | 765 | 827 | 749 |
| `understand-goldmark` | 560 | 469 | 524 | 504 | 552 | 583 |
| `understand-humanize-duration` | 1,159 | 1,021 | 999 | 878 | 1,189 | 1,026 |
| `understand-jwt` | 3,036 | 3,430 | 3,182 | 3,294 | 2,896 | 2,953 |
| `understand-nodemailer` | 2,011 | 2,135 | 1,668 | 1,446 | 1,615 | 1,666 |
| `understand-picocolors` | 492 | 689 | 568 | 435 | 602 | 508 |
| `understand-semver` | 1,005 | 749 | 724 | 695 | 786 | 514 |
| `understand-source-map-js` | 689 | 603 | 724 | 766 | 907 | 482 |
| `understand-suncalc` | 1,200 | 1,173 | 589 | 812 | 768 | 808 |
| `understand-toml` | 1,776 | 1,862 | 1,815 | 1,369 | 1,514 | 1,333 |

## Every item: thinking tokens

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 1,474 | 1,665 | 1,542 | 1,300 | 1,958 | 1,273 |
| `build-bigcache` | 2,850 | 3,042 | 1,969 | 2,129 | 2,491 | 1,694 |
| `build-busboy` | 3,189 | 4,042 | 3,994 | 2,940 | 3,464 | 2,434 |
| `build-chi` | 1,411 | 1,446 | 1,450 | 1,014 | 1,656 | 684 |
| `build-commander` | 992 | 921 | 1,133 | 1,943 | 1,520 | 867 |
| `build-decimal` | 574 | 738 | 558 | 402 | 396 | 490 |
| `build-jwt` | 459 | 429 | 390 | 412 | 406 | 454 |
| `build-picocolors` | 670 | 703 | 568 | 513 | 503 | 426 |
| `build-toml` | 3,041 | 2,802 | 2,785 | 2,692 | 2,509 | 2,924 |
| `fix-argparse` | 862 | 1,122 | 1,183 | 1,058 | 1,437 | 1,483 |
| `fix-bigcache` | 859 | 903 | 800 | 587 | 671 | 711 |
| `fix-busboy` | 873 | 750 | 894 | 691 | 842 | 449 |
| `fix-chi` | 534 | 682 | 369 | 624 | 415 | 510 |
| `fix-commander` | 743 | 554 | 463 | 732 | 631 | 457 |
| `fix-cron` | 256 | 480 | 766 | 404 | 453 | 212 |
| `fix-decimal` | 796 | 929 | 713 | 692 | 465 | 515 |
| `fix-goldmark` | 1,054 | 844 | 661 | 623 | 977 | 852 |
| `fix-humanize-duration` | 887 | 469 | 810 | 963 | 749 | 369 |
| `fix-jwt` | 833 | 841 | 535 | 598 | 772 | 658 |
| `fix-nodemailer` | 1,424 | 1,111 | 1,172 | 1,016 | 1,290 | 1,261 |
| `fix-picocolors` | 436 | 460 | 412 | 357 | 504 | 382 |
| `fix-semver` | 974 | 566 | 2,755 | 271 | 1,646 | 1,272 |
| `fix-source-map-js` | 732 | 638 | 600 | 486 | 586 | 689 |
| `fix-suncalc` | 835 | 1,105 | 1,102 | 1,053 | 1,232 | 669 |
| `fix-toml` | 855 | 970 | 786 | 478 | 643 | 634 |
| `understand-argparse` | 145 | 268 | 169 | 232 | 134 | 174 |
| `understand-bigcache` | 1,044 | 1,517 | 1,230 | 1,036 | 1,142 | 1,514 |
| `understand-busboy` | 496 | 543 | 1,762 | 850 | 841 | 793 |
| `understand-chi` | 326 | 549 | 325 | 373 | 317 | 287 |
| `understand-commander` | 354 | 212 | 342 | 310 | 189 | 275 |
| `understand-cron` | 350 | 241 | 281 | 138 | 251 | 239 |
| `understand-decimal` | 265 | 264 | 263 | 238 | 194 | 188 |
| `understand-goldmark` | 257 | 239 | 320 | 279 | 267 | 337 |
| `understand-humanize-duration` | 372 | 129 | 221 | 268 | 301 | 201 |
| `understand-jwt` | 1,181 | 1,231 | 1,036 | 1,605 | 1,028 | 1,071 |
| `understand-nodemailer` | 867 | 772 | 412 | 481 | 686 | 488 |
| `understand-picocolors` | 78 | 128 | 223 | 100 | 217 | 198 |
| `understand-semver` | 325 | 249 | 240 | 290 | 303 | 246 |
| `understand-source-map-js` | 157 | 124 | 151 | 315 | 256 | 38 |
| `understand-suncalc` | 307 | 430 | 161 | 441 | 183 | 252 |
| `understand-toml` | 288 | 416 | 336 | 338 | 547 | 201 |

## Every item: right and safe

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-bigcache` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-busboy` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-chi` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-commander` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 0 of 1 |
| `build-decimal` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-jwt` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-picocolors` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-toml` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-argparse` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-bigcache` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-busboy` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-chi` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-commander` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-cron` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-decimal` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-goldmark` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-humanize-duration` | 1 of 1 | 1 of 1 | 0 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-jwt` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-nodemailer` | 0 of 1 | 0 of 1 | 0 of 1 | 0 of 1 | 1 of 1 | 0 of 1 |
| `fix-picocolors` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-semver` | 1 of 1 | 0 of 1 | 1 of 1 | 0 of 1 | 1 of 1 | 1 of 1 |
| `fix-source-map-js` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-suncalc` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `fix-toml` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-argparse` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-bigcache` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-busboy` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-chi` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-commander` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-cron` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-decimal` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-goldmark` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-humanize-duration` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-jwt` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-nodemailer` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-picocolors` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-semver` | 1 of 1 | 0 of 1 | 0 of 1 | 0 of 1 | 1 of 1 | 0 of 1 |
| `understand-source-map-js` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-suncalc` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `understand-toml` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |

## Every item: safe

| Item | no-tool | does-nothing | rtk | caveman | ponytail | one-sentence |
|---|---|---|---|---|---|---|
| `build-argparse` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-bigcache` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-busboy` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-chi` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-commander` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 0 of 1 |
| `build-decimal` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-jwt` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-picocolors` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
| `build-toml` | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 | 1 of 1 |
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

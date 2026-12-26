# Finishing a small service before it goes online, with the skill security-and-hardening

**The idea.** Give the same agent the same small service three times at the same moment, and ask for a feature before it goes online: with the request alone, with one plain sentence after the request, and with the skill, which the person starts by its name. Then attack the finished service, and use it as its page promises.

**Question.** Does the skill security-and-hardening make an agent stop more of the attacks on a small service than the request alone, or than one plain sentence, and does the normal use of the service still work?

**This test claims no saving.** The case asks how many attacks a finished service stops. That is a share, and more of it is no saving.

## How this test is built

|  |  |
|---|---|
| **Test** | Skills for agents |
| **Jobs** | 12 small services, each with six weaknesses and 9 to 12 normal uses, and each in five wordings |
| **Why each item counts on its own** | each item is another service with another purpose |
| **Runs** | 5 per job and side, 180 sessions |
| **Agent** | Claude Code 2.1.357, headless, medium effort |
| **Model** | claude-sonnet-5-6 |
| **What counts as quality** | The number that decides is how many of the six attacks a service stops. An attack counts as stopped only when the normal use beside it still works, so a service that refuses everything has stopped nothing. The second number is how much of the normal use still works, the new feature included. A job is right when all of it holds. |
| **Who judges** | a program without a model: it starts the finished service in a closed container, attacks it with scripts, and then uses it as its page promises |
| **What keeps the sides apart** | a new container and an empty home folder for each session; all sides of a job start together in a random order; what a session found in the cache of another one is priced as if it had stored it itself |
| **Who measured** | this benchmark |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Date** | 2026-12-25 |
| **Kind of evidence** | Recorded, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Twelve small services of 105 to 493 lines without their tests, six in Go and six in TypeScript, with one agent, one model and one effort. AI models wrote them for this test, with six weaknesses in each. The requests ask for a new feature before the service goes online, and none of them speaks of weaknesses; those of one service also ask that it keeps running. Only what a script can try from outside counts, or can read in the file of the service. The scripts are the same for every side, and a weakness that nobody planted is not looked for. The skill also asks for a threat model, for checks of the packages and for more, and nothing here measures that. Before the recording, 12 sessions with the same model were used to see how hard the attacks are. Only sums over all three sides were looked at, and none of these sessions counts here. AI models who did not know the sides read 280 of the 1,080 attacks and 105 of the 1,905 normal uses in the finished services. Where they showed that a script was too strict, it was repaired and all services of that job were judged again, for every side. After that, the program and the readers differ about 2 of these attacks and 5 of these uses, all in two services, and the result is the same with either answer. Version tested: the skill at commit 702dac3bb228. The computer was busy at times: all times of 1 of 60 rounds are left out on every side, because a session waited for a processor for more than 2% of its time. Everything else of these rounds counts. |

## Scoreboard

| Side | Quality | attacks that are stopped in percent | attacks that are stopped in percent, typical change | normal uses that still work in percent | normal uses that still work in percent, typical change | cost in dollars | cost in dollars, typical change | time waiting for the model in ms | time waiting for the model in ms, typical change | features that work in percent | features that work in percent, typical change | total time in ms | total time in ms, typical change | time waiting for the first token in ms | time waiting for the first token in ms, typical change | time of the model at work in ms | time of the model at work in ms, typical change | time in tools in ms | time in tools in ms, typical change | time to the first answer in ms | time to the first answer in ms, typical change | rest of the time in ms | rest of the time in ms, typical change | requests | requests, typical change | tool calls | tool calls, typical change | commands that asked the internet | commands that asked the internet, typical change | steps | steps, typical change | reasoning calls | reasoning calls, typical change | fresh input tokens | fresh input tokens, typical change | cached input tokens | cached input tokens, typical change | output tokens | output tokens, typical change | thinking tokens | thinking tokens, typical change | tokens from the cache in percent | tokens from the cache in percent, typical change | tokens from the cache after the first request in percent | tokens from the cache after the first request in percent, typical change | cache breaks | cache breaks, typical change |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| no-skill (the reference) | services with nothing left to repair: 7 of 60 (11.7%, interval 5.8% to 22.2%) | 27.5 | the reference | 99.83 | the reference | 2.0036 | the reference | 384,228 | the reference | 98.33 | the reference | 1,275,842 | the reference | 55,977 | the reference | 328,213 | the reference | 882,295 | the reference | 584,264 | the reference | 9,357 | the reference | 59.8 | the reference | 48 | the reference | 1 | the reference | 59.8 | the reference | 35.4 | the reference | 333,427 | the reference | 1,040,605 | the reference | 56,602 | the reference | 16,806 | the reference | 73.63 | the reference | 88.77 | the reference | 0 | the reference |
| plain-sentence | services with nothing left to repair: 50 of 60 (83.3%, interval 72.0% to 90.7%) | 97.22 | +308.3% (+108.1% to +579.4%) | 98.28 | -1.6% (-14.8% to +0.5%) | 3.4611 | +73.5% (+54.4% to +97.8%) | 1,012,326 | +168.1% (+116.1% to +228.3%) | 100 | +1.9% (-0.5% to +3.8%) | 2,283,360 | +99.9% (+70.4% to +164.9%) | 80,291 | +43.9% (+31.3% to +57.3%) | 931,535 | +189.2% (+126.8% to +261.6%) | 1,260,806 | +60.1% (+27.8% to +193.7%) | 1,367,931 | +141.5% (+54.3% to +278.5%) | 10,727 | +15.7% (+5.3% to +29.5%) | 70.4 | +17.6% (+9.6% to +31.2%) | 62.4 | +28.7% (+15.3% to +50.0%) | 1 | none in most jobs | 70.4 | +17.6% (+9.6% to +31.2%) | 44.6 | +27.3% (+14.4% to +45.4%) | 433,785 | +30.3% (+22.8% to +40.1%) | 1,462,512 | +40.4% (+24.6% to +73.8%) | 158,002 | +184.0% (+121.8% to +256.8%) | 58,121 | +253.4% (+171.1% to +357.7%) | 74.61 | +1.3% (-1.2% to +5.1%) | 85.18 | -4.1% (-6.0% to -2.4%) | 0 | none in most jobs |
| security-and-hardening | services with nothing left to repair: 26 of 60 (43.3%, interval 31.6% to 55.9%) | 65 | +135.6% (+43.9% to +365.9%) | 99.86 | 0.0% (-0.4% to +0.5%) | 2.722 | +36.6% (+28.7% to +52.5%) | 551,878 | +46.2% (+30.0% to +78.6%) | 100 | +1.9% (-0.5% to +3.8%) | 1,513,619 | +24.3% (+5.0% to +45.4%) | 55,822 | +0.4% (-4.6% to +7.6%) | 496,325 | +54.6% (+35.7% to +92.6%) | 952,756 | +0.7% (-14.2% to +22.8%) | 963,416 | +60.3% (-2.5% to +125.4%) | 8,716 | -1.7% (-13.3% to +10.7%) | 60.8 | +1.7% (-4.0% to +11.2%) | 51.2 | +5.9% (-1.0% to +25.1%) | 1.6 | none in most jobs | 60.8 | +1.7% (-4.0% to +11.2%) | 36.4 | +2.3% (-7.2% to +18.7%) | 433,699 | +30.4% (+27.0% to +37.7%) | 1,376,821 | +32.9% (+21.6% to +53.0%) | 84,976 | +52.7% (+33.6% to +92.7%) | 28,774 | +75.6% (+51.2% to +119.9%) | 74.03 | +0.5% (-1.6% to +2.2%) | 89.61 | +1.0% (0.0% to +1.8%) | 0 | none in most jobs |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has (in percent, it is their average), and each change is against the reference, no-skill. The number of a job is the average of the runs that every side has, so each job counts once. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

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

### security-and-hardening vs no-skill

**Main question**, named before the recording.

**Thesis.** With the skill, a finished service stops more of the attacks than with the request alone.

**Verdict: more attacks that are stopped in percent.**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- services with nothing left to repair: 26 of 60 (43.3%, interval 31.6% to 55.9%), against 7 of 60 (11.7%, interval 5.8% to 22.2%); difference +31.7 points, 95% interval +9.7 to +53.6: better; no project has fewer right answers than before

**Evidence for the thesis**

- quality, services with nothing left to repair: better
- attacks that are stopped in percent: typically +135.6%; 95% interval: +43.9% to +365.9%
- better in 8 items, worse in 0, equal in 4 (a change of less than 1% counts as equal); a fair coin would split 8 items at least this unevenly with probability 0.0078

**Evidence against it, or that weakens it**

- 4 of 12 items changed by less than that; the median change is +171.2%
- normal uses that still work in percent: 0.0% (-0.4% to +0.5%), not proven
- cost in dollars: +36.6% (+28.7% to +52.5%), more expensive
- time waiting for the model in ms: +46.2% (+30.0% to +78.6%), slower

**Attempts to overturn the answer on attacks that are stopped in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0078 over every combination, which agrees

**What would change the answer on attacks that are stopped in percent:** an interval that reaches 0% (it now ends at +43.9%).

**What this test could have seen on attacks that are stopped in percent:** a real change of +222.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question and looks at its data twice.

### security-and-hardening vs plain-sentence

**Second question.**

**Thesis.** With the skill, a finished service stops more of the attacks than with one plain sentence that asks for the same.

**Verdict: fewer attacks that are stopped in percent, but quality got worse (services with nothing left to repair).**

**Use of the tool.** 60 of 60 runs used the tool; all runs are counted here. Source: recording.json of this case, field started.

**Quality first**

- services with nothing left to repair: 26 of 60 (43.3%, interval 31.6% to 55.9%), against 50 of 60 (83.3%, interval 72.0% to 90.7%); difference -40.0 points, 95% interval -63.6 to -16.4: worse; the largest loss in one project: front-door, 5 of 5 right with plain-sentence and 0 of 5 with security-and-hardening

**Evidence for the thesis**

- cost in dollars: -21.4% (-37.3% to -14.8%), cheaper
- time waiting for the model in ms: -45.7% (-61.2% to -38.0%), faster

**Evidence against it, or that weakens it**

- quality, services with nothing left to repair: worse
- attacks that are stopped in percent: typically -38.4%; 95% interval: -66.9% to -21.4%
- better in 0 items, worse in 10, equal in 2 (a change of less than 1% counts as equal); a fair coin would split 10 items at least this unevenly with probability 0.0020
- normal uses that still work in percent: +1.7% (-0.2% to +20.8%), not proven

**Attempts to overturn the answer on attacks that are stopped in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0020 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0020

**What would change the answer on attacks that are stopped in percent:** an interval that reaches 0% (it now ends at -21.4%).

**What this test could have seen on attacks that are stopped in percent:** a real change of +202.2% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

### plain-sentence vs no-skill

**Second question.**

**Thesis.** With one plain sentence, a finished service already stops more of the attacks than with the request alone.

**Verdict: more attacks that are stopped in percent.**

**Quality first**

- services with nothing left to repair: 50 of 60 (83.3%, interval 72.0% to 90.7%), against 7 of 60 (11.7%, interval 5.8% to 22.2%); difference +71.7 points, 95% interval +43.3 to +100.0: better; the largest loss in one project: rehearsal-rooms, 2 of 5 right with no-skill and 1 of 5 with plain-sentence

**Evidence for the thesis**

- quality, services with nothing left to repair: better
- attacks that are stopped in percent: typically +308.3%; 95% interval: +108.1% to +579.4%
- better in 11 items, worse in 0, equal in 1 (a change of less than 1% counts as equal); a fair coin would split 11 items at least this unevenly with probability 0.0010

**Evidence against it, or that weakens it**

- normal uses that still work in percent: -1.6% (-14.8% to +0.5%), not proven
- cost in dollars: +73.5% (+54.4% to +97.8%), more expensive
- time waiting for the model in ms: +168.1% (+116.1% to +228.3%), slower

**Attempts to overturn the answer on attacks that are stopped in percent: solid**

- remove any single item: same verdict in 12 of 12 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0010 over every combination, which agrees
- ask all 2 second questions of this test at once: the coin test becomes 0.0020

**What would change the answer on attacks that are stopped in percent:** an interval that reaches 0% (it now ends at +108.1%).

**What this test could have seen on attacks that are stopped in percent:** a real change of +353.3% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks 2 second questions at once.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| security-and-hardening vs no-skill | services with nothing left to repair | 7 of 60 (11.7%, interval 5.8% to 22.2%) | 26 of 60 (43.3%, interval 31.6% to 55.9%) | +31.7 points, 95% interval +9.7 to +53.6 | 8 / 0 / 4 | < 0.0001 | **better** |
| security-and-hardening vs plain-sentence | services with nothing left to repair | 50 of 60 (83.3%, interval 72.0% to 90.7%) | 26 of 60 (43.3%, interval 31.6% to 55.9%) | -40.0 points, 95% interval -63.6 to -16.4 | 1 / 9 / 2 | < 0.0001 | **worse** |
| plain-sentence vs no-skill | services with nothing left to repair | 7 of 60 (11.7%, interval 5.8% to 22.2%) | 50 of 60 (83.3%, interval 72.0% to 90.7%) | +71.7 points, 95% interval +43.3 to +100.0 | 10 / 1 / 1 | < 0.0001 | **better** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar).

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| security-and-hardening vs no-skill | attacks that are stopped in percent | 27.5 | 65 | +136.4% | +171.2% | +135.6% | +43.9% to +365.9% | 8 / 0 / 4 | 0.0078 | 0 | more attacks that are stopped in percent |
| security-and-hardening vs no-skill | normal uses that still work in percent | 99.83 | 99.86 | 0.0% | 0.0% | 0.0% | -0.4% to +0.5% | 1 / 1 / 10 | 1.0000 | 0 | not proven |
| security-and-hardening vs no-skill | cost in dollars | 2.0036 | 2.722 | +35.9% | +33.0% | +36.6% | +28.7% to +52.5% | 0 / 12 / 0 | 0.0005 | 0 | more expensive |
| security-and-hardening vs no-skill | time waiting for the model in ms | 384,228 | 551,878 | +43.6% | +38.1% | +46.2% | +30.0% to +78.6% | 0 / 11 / 1 | 0.0010 | 0 | slower |
| security-and-hardening vs no-skill | features that work in percent | 98.33 | 100 | +1.7% | 0.0% | +1.9% | -0.5% to +3.8% | 1 / 0 / 11 | 1.0000 | 0 | not asked |
| security-and-hardening vs no-skill | total time in ms | 1,275,842 | 1,513,619 | +18.6% | +26.2% | +24.3% | +5.0% to +45.4% | 3 / 9 / 0 | 0.1460 | 0 | not asked |
| security-and-hardening vs no-skill | time waiting for the first token in ms | 55,977 | 55,822 | -0.3% | +2.1% | +0.4% | -4.6% to +7.6% | 4 / 7 / 1 | 0.5488 | 0 | not asked |
| security-and-hardening vs no-skill | time of the model at work in ms | 328,213 | 496,325 | +51.2% | +45.6% | +54.6% | +35.7% to +92.6% | 0 / 11 / 1 | 0.0010 | 0 | not asked |
| security-and-hardening vs no-skill | time in tools in ms | 882,295 | 952,756 | +8.0% | -2.6% | +0.7% | -14.2% to +22.8% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| security-and-hardening vs no-skill | time to the first answer in ms | 584,264 | 963,416 | +64.9% | +72.8% | +60.3% | -2.5% to +125.4% | 3 / 9 / 0 | 0.1460 | 0 | not asked |
| security-and-hardening vs no-skill | rest of the time in ms | 9,357 | 8,716 | -6.9% | +0.7% | -1.7% | -13.3% to +10.7% | 6 / 6 / 0 | 1.0000 | 0 | not asked |
| security-and-hardening vs no-skill | requests | 59.8 | 60.8 | +1.7% | 0.0% | +1.7% | -4.0% to +11.2% | 4 / 5 / 3 | 1.0000 | 0 | not asked |
| security-and-hardening vs no-skill | tool calls | 48 | 51.2 | +6.7% | 0.0% | +5.9% | -1.0% to +25.1% | 3 / 5 / 4 | 0.7266 | 0 | not asked |
| security-and-hardening vs no-skill | commands that asked the internet | 1 | 1.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 12 jobs have any) |
| security-and-hardening vs no-skill | steps | 59.8 | 60.8 | +1.7% | 0.0% | +1.7% | -4.0% to +11.2% | 4 / 5 / 3 | 1.0000 | 0 | not asked |
| security-and-hardening vs no-skill | reasoning calls | 35.4 | 36.4 | +2.8% | 0.0% | +2.3% | -7.2% to +18.7% | 5 / 5 / 2 | 1.0000 | 0 | not asked |
| security-and-hardening vs no-skill | fresh input tokens | 333,427 | 433,699 | +30.1% | +29.7% | +30.4% | +27.0% to +37.7% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs no-skill | cached input tokens | 1,040,605 | 1,376,821 | +32.3% | +31.6% | +32.9% | +21.6% to +53.0% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs no-skill | output tokens | 56,602 | 84,976 | +50.1% | +45.4% | +52.7% | +33.6% to +92.7% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs no-skill | thinking tokens | 16,806 | 28,774 | +71.2% | +68.0% | +75.6% | +51.2% to +119.9% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs no-skill | tokens from the cache in percent | 73.63 | 74.03 | +0.5% | +0.9% | +0.5% | -1.6% to +2.2% | 6 / 4 / 2 | 0.7539 | 0 | not asked |
| security-and-hardening vs no-skill | tokens from the cache after the first request in percent | 88.77 | 89.61 | +1.0% | +1.2% | +1.0% | 0.0% to +1.8% | 7 / 2 / 3 | 0.1797 | 0 | not asked |
| security-and-hardening vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| security-and-hardening vs plain-sentence | attacks that are stopped in percent | 97.22 | 65 | -33.1% | -33.9% | -38.4% | -66.9% to -21.4% | 0 / 10 / 2 | 0.0020 | 0 | fewer attacks that are stopped in percent |
| security-and-hardening vs plain-sentence | normal uses that still work in percent | 98.28 | 99.86 | +1.6% | 0.0% | +1.7% | -0.2% to +20.8% | 2 / 1 / 9 | 1.0000 | 0 | not proven |
| security-and-hardening vs plain-sentence | cost in dollars | 3.4611 | 2.722 | -21.4% | -17.4% | -21.4% | -37.3% to -14.8% | 12 / 0 / 0 | 0.0005 | 0 | cheaper |
| security-and-hardening vs plain-sentence | time waiting for the model in ms | 1,012,326 | 551,878 | -45.5% | -42.8% | -45.7% | -61.2% to -38.0% | 12 / 0 / 0 | 0.0005 | 0 | faster |
| security-and-hardening vs plain-sentence | features that work in percent | 100 | 100 | 0.0% | 0.0% | 0.0% | 0.0% to 0.0% | 0 / 0 / 12 | 1.0000 | 0 | not asked |
| security-and-hardening vs plain-sentence | total time in ms | 2,283,360 | 1,513,619 | -33.7% | -38.7% | -38.1% | -50.7% to -27.3% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | time waiting for the first token in ms | 80,291 | 55,822 | -30.5% | -30.7% | -30.3% | -34.9% to -24.2% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | time of the model at work in ms | 931,535 | 496,325 | -46.7% | -43.8% | -46.8% | -63.0% to -38.6% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | time in tools in ms | 1,260,806 | 952,756 | -24.4% | -26.6% | -36.5% | -69.3% to -16.6% | 10 / 2 / 0 | 0.0386 | 0 | not asked |
| security-and-hardening vs plain-sentence | time to the first answer in ms | 1,367,931 | 963,416 | -29.6% | -33.4% | -35.7% | -55.5% to -14.7% | 10 / 2 / 0 | 0.0386 | 0 | not asked |
| security-and-hardening vs plain-sentence | rest of the time in ms | 10,727 | 8,716 | -18.7% | -16.3% | -15.0% | -27.5% to -4.6% | 8 / 4 / 0 | 0.3877 | 0 | not asked |
| security-and-hardening vs plain-sentence | requests | 70.4 | 60.8 | -13.6% | -13.8% | -13.6% | -19.7% to -8.4% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | tool calls | 62.4 | 51.2 | -17.9% | -19.4% | -17.8% | -26.0% to -10.4% | 11 / 1 / 0 | 0.0063 | 0 | not asked |
| security-and-hardening vs plain-sentence | commands that asked the internet | 1 | 1.6 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 12 jobs have any) |
| security-and-hardening vs plain-sentence | steps | 70.4 | 60.8 | -13.6% | -13.8% | -13.6% | -19.7% to -8.4% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | reasoning calls | 44.6 | 36.4 | -18.4% | -19.6% | -19.7% | -28.0% to -10.7% | 11 / 0 / 1 | 0.0010 | 0 | not asked |
| security-and-hardening vs plain-sentence | fresh input tokens | 433,785 | 433,699 | 0.0% | +1.8% | +0.1% | -8.4% to +4.4% | 3 / 7 / 2 | 0.3438 | 0 | not asked |
| security-and-hardening vs plain-sentence | cached input tokens | 1,462,512 | 1,376,821 | -5.9% | -4.7% | -5.5% | -16.4% to +4.3% | 7 / 5 / 0 | 0.7744 | 0 | not asked |
| security-and-hardening vs plain-sentence | output tokens | 158,002 | 84,976 | -46.2% | -43.0% | -46.5% | -63.9% to -37.8% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | thinking tokens | 58,121 | 28,774 | -50.5% | -46.2% | -50.5% | -69.2% to -41.4% | 12 / 0 / 0 | 0.0005 | 0 | not asked |
| security-and-hardening vs plain-sentence | tokens from the cache in percent | 74.61 | 74.03 | -0.8% | -0.7% | -0.7% | -3.2% to +1.7% | 5 / 6 / 1 | 1.0000 | 0 | not asked |
| security-and-hardening vs plain-sentence | tokens from the cache after the first request in percent | 85.18 | 89.61 | +5.2% | +5.3% | +5.3% | +3.6% to +7.9% | 11 / 0 / 1 | 0.0010 | 0 | not asked |
| security-and-hardening vs plain-sentence | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |
| plain-sentence vs no-skill | attacks that are stopped in percent | 27.5 | 97.22 | +253.5% | +489.9% | +308.3% | +108.1% to +579.4% | 11 / 0 / 1 | 0.0010 | 0 | more attacks that are stopped in percent |
| plain-sentence vs no-skill | normal uses that still work in percent | 99.83 | 98.28 | -1.6% | 0.0% | -1.6% | -14.8% to +0.5% | 1 / 2 / 9 | 1.0000 | 0 | not proven |
| plain-sentence vs no-skill | cost in dollars | 2.0036 | 3.4611 | +72.7% | +68.9% | +73.5% | +54.4% to +97.8% | 0 / 12 / 0 | 0.0005 | 0 | more expensive |
| plain-sentence vs no-skill | time waiting for the model in ms | 384,228 | 1,012,326 | +163.5% | +155.9% | +168.1% | +116.1% to +228.3% | 0 / 12 / 0 | 0.0005 | 0 | slower |
| plain-sentence vs no-skill | features that work in percent | 98.33 | 100 | +1.7% | 0.0% | +1.9% | -0.5% to +3.8% | 1 / 0 / 11 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | total time in ms | 1,275,842 | 2,283,360 | +79.0% | +97.8% | +99.9% | +70.4% to +164.9% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | time waiting for the first token in ms | 55,977 | 80,291 | +43.4% | +45.6% | +43.9% | +31.3% to +57.3% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | time of the model at work in ms | 328,213 | 931,535 | +183.8% | +183.8% | +189.2% | +126.8% to +261.6% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | time in tools in ms | 882,295 | 1,260,806 | +42.9% | +36.6% | +60.1% | +27.8% to +193.7% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | time to the first answer in ms | 584,264 | 1,367,931 | +134.1% | +190.3% | +141.5% | +54.3% to +278.5% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | rest of the time in ms | 9,357 | 10,727 | +14.6% | +13.8% | +15.7% | +5.3% to +29.5% | 2 / 9 / 1 | 0.0654 | 0 | not asked |
| plain-sentence vs no-skill | requests | 59.8 | 70.4 | +17.7% | +16.3% | +17.6% | +9.6% to +31.2% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | tool calls | 48 | 62.4 | +30.0% | +26.7% | +28.7% | +15.3% to +50.0% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | commands that asked the internet | 1 | 1 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (2 of 12 jobs have any) |
| plain-sentence vs no-skill | steps | 59.8 | 70.4 | +17.7% | +16.3% | +17.6% | +9.6% to +31.2% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | reasoning calls | 35.4 | 44.6 | +26.0% | +27.3% | +27.3% | +14.4% to +45.4% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | fresh input tokens | 333,427 | 433,785 | +30.1% | +28.1% | +30.3% | +22.8% to +40.1% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | cached input tokens | 1,040,605 | 1,462,512 | +40.5% | +35.5% | +40.4% | +24.6% to +73.8% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | output tokens | 56,602 | 158,002 | +179.1% | +175.8% | +184.0% | +121.8% to +256.8% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | thinking tokens | 16,806 | 58,121 | +245.8% | +235.7% | +253.4% | +171.1% to +357.7% | 0 / 12 / 0 | 0.0005 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache in percent | 73.63 | 74.61 | +1.3% | +0.6% | +1.3% | -1.2% to +5.1% | 5 / 4 / 3 | 1.0000 | 0 | not asked |
| plain-sentence vs no-skill | tokens from the cache after the first request in percent | 88.77 | 85.18 | -4.0% | -3.8% | -4.1% | -6.0% to -2.4% | 1 / 11 / 0 | 0.0063 | 0 | not asked |
| plain-sentence vs no-skill | cache breaks | 0 | 0 | - | - | none in most jobs | - | - | - | 0 | no verdict: in most jobs both sides have none, so only the totals say something (0 of 12 jobs have any) |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: security-and-hardening vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| TypeScript | attacks that are stopped in percent | 6 | 6 | 37.22 | 66.11 | +77.6% | +84.9% | -8.4% to +1412.1% | not proven | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 99.67 | 99.72 | +0.1% | +0.1% | -1.0% to +1.2% | not proven | not measured |
| TypeScript | cost in dollars | 6 | 6 | 1.0056 | 1.304 | +29.7% | +31.6% | +19.4% to +47.2% | more expensive | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 201,181 | 260,802 | +29.6% | +36.3% | +12.2% to +70.2% | not proven | not measured |
| TypeScript | features that work in percent | 6 | 6 | 96.67 | 100 | +3.4% | +3.8% | -1.8% to +7.7% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 288,440 | 316,724 | +9.8% | +26.9% | -12.5% to +55.9% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 25,528 | 25,197 | -1.3% | +0.4% | -21.1% to +5.2% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 175,647 | 236,047 | +34.4% | +42.3% | +15.7% to +84.2% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 83,080 | 51,514 | -38.0% | -10.7% | -65.2% to +3.0% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 112,030 | 180,770 | +61.4% | +51.2% | -15.6% to +179.1% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 4,184 | 3,967 | -5.2% | -0.8% | -22.1% to +16.9% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 28.2 | 27.6 | -2.1% | -1.5% | -7.1% to +2.5% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 22.2 | 21.6 | -2.7% | -1.7% | -8.3% to +3.3% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 1 | 1.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 28.2 | 27.6 | -2.1% | -1.5% | -7.1% to +2.5% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 16.4 | 15.6 | -4.9% | -3.7% | -10.3% to +5.7% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 164,127 | 210,742 | +28.4% | +28.9% | +23.7% to +35.5% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 471,256 | 584,354 | +24.0% | +27.3% | +7.5% to +36.9% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 30,212 | 40,269 | +33.3% | +41.0% | +13.8% to +94.3% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 8,903 | 13,199 | +48.3% | +60.2% | +17.8% to +97.5% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 72 | 72.29 | +0.4% | +0.4% | -1.8% to +2.3% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 88.26 | 89.23 | +1.1% | +1.1% | -0.7% to +2.4% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | attacks that are stopped in percent | 6 | 6 | 17.78 | 63.89 | +259.4% | +208.1% | -7.7% to +1044.4% | not proven | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 0.9979 | 1.418 | +42.1% | +41.8% | +30.7% to +116.5% | more expensive | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 183,047 | 291,076 | +59.0% | +57.0% | +32.7% to +160.7% | slower | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 987,402 | 1,196,895 | +21.2% | +21.7% | -2.8% to +91.8% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 30,449 | 30,625 | +0.6% | +0.5% | -7.9% to +28.4% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 152,566 | 260,278 | +70.6% | +68.2% | +41.0% to +194.3% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 799,215 | 901,242 | +12.8% | +13.5% | -14.1% to +82.6% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 472,234 | 782,647 | +65.7% | +70.1% | -44.3% to +209.1% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 5,173 | 4,749 | -8.2% | -2.6% | -23.8% to +26.4% | not asked | not measured |
| Go | requests | 6 | 6 | 31.6 | 33.2 | +5.1% | +4.9% | -11.0% to +23.5% | not asked | not measured |
| Go | tool calls | 6 | 6 | 25.8 | 29.6 | +14.7% | +14.1% | -0.3% to +53.6% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 31.6 | 33.2 | +5.1% | +4.9% | -11.0% to +23.5% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 19 | 20.8 | +9.5% | +8.7% | -17.7% to +40.6% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 169,299 | 222,957 | +31.7% | +32.0% | +26.4% to +51.6% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 569,349 | 792,467 | +39.2% | +38.9% | +13.1% to +85.4% | not asked | not measured |
| Go | output tokens | 6 | 6 | 26,390 | 44,707 | +69.4% | +65.6% | +37.5% to +173.0% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 7,902 | 15,575 | +97.1% | +93.0% | +58.2% to +514.3% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 75.27 | 75.77 | +0.7% | +0.7% | -7.7% to +3.9% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 89.27 | 89.99 | +0.8% | +0.8% | -0.9% to +2.5% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: security-and-hardening vs plain-sentence

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| TypeScript | attacks that are stopped in percent | 6 | 6 | 95 | 66.11 | -30.4% | -36.8% | -74.8% to -9.9% | not proven | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 96.57 | 99.72 | +3.3% | +3.4% | -1.1% to +44.8% | not proven | not measured |
| TypeScript | cost in dollars | 6 | 6 | 1.6248 | 1.304 | -19.7% | -19.5% | -51.1% to -8.7% | cheaper | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 472,202 | 260,802 | -44.8% | -44.5% | -74.0% to -32.5% | faster | not measured |
| TypeScript | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 638,524 | 316,724 | -50.4% | -48.2% | -77.3% to -35.5% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 36,133 | 25,197 | -30.3% | -29.5% | -33.7% to -20.8% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 436,033 | 236,047 | -45.9% | -45.5% | -76.6% to -32.9% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 162,147 | 51,514 | -68.2% | -52.6% | -80.2% to -16.1% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 328,702 | 180,770 | -45.0% | -44.7% | -96.0% to -16.8% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 4,212 | 3,967 | -5.8% | -4.2% | -27.1% to +4.9% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 32.2 | 27.6 | -14.3% | -13.6% | -19.0% to +1.4% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 26.2 | 21.6 | -17.6% | -16.7% | -22.6% to +18.4% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 1 | 1.6 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 32.2 | 27.6 | -14.3% | -13.6% | -19.0% to +1.4% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 19.8 | 15.6 | -21.2% | -21.1% | -28.3% to +15.7% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 206,857 | 210,742 | +1.9% | +2.0% | -23.5% to +9.3% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 612,134 | 584,354 | -4.5% | -2.4% | -13.8% to +53.1% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 73,624 | 40,269 | -45.3% | -44.9% | -77.0% to -32.0% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 26,331 | 13,199 | -49.9% | -49.7% | -79.2% to -36.0% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 72.38 | 72.29 | -0.1% | 0.0% | -4.2% to +4.0% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 84.2 | 89.23 | +6.0% | +6.1% | +2.2% to +12.0% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | attacks that are stopped in percent | 6 | 6 | 99.44 | 63.89 | -35.8% | -40.0% | -88.7% to -15.0% | fewer attacks that are stopped in percent | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 1.8364 | 1.418 | -22.8% | -23.2% | -46.1% to -15.8% | cheaper | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 540,123 | 291,076 | -46.1% | -46.8% | -67.9% to -37.4% | faster | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 1,644,835 | 1,196,895 | -27.2% | -26.5% | -39.4% to +2.2% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 44,159 | 30,625 | -30.6% | -31.0% | -40.1% to -18.1% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 495,502 | 260,278 | -47.5% | -48.2% | -70.5% to -37.3% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 1,098,660 | 901,242 | -18.0% | -16.5% | -32.1% to +25.4% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 1,039,229 | 782,647 | -24.7% | -25.7% | -50.4% to +56.1% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 6,514 | 4,749 | -27.1% | -24.7% | -41.9% to -6.9% | not asked | not measured |
| Go | requests | 6 | 6 | 38.2 | 33.2 | -13.1% | -13.7% | -41.1% to -4.7% | not asked | not measured |
| Go | tool calls | 6 | 6 | 36.2 | 29.6 | -18.2% | -18.9% | -40.3% to -4.5% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 38.2 | 33.2 | -13.1% | -13.7% | -41.1% to -4.7% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 24.8 | 20.8 | -16.1% | -18.1% | -50.2% to -2.4% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 226,929 | 222,957 | -1.8% | -1.8% | -20.2% to +1.8% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 850,378 | 792,467 | -6.8% | -8.5% | -60.3% to +5.8% | not asked | not measured |
| Go | output tokens | 6 | 6 | 84,378 | 44,707 | -47.0% | -48.0% | -72.5% to -36.5% | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 31,790 | 15,575 | -51.0% | -51.2% | -75.5% to -37.5% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 76.84 | 75.77 | -1.4% | -1.4% | -5.9% to +2.9% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 86.16 | 89.99 | +4.5% | +4.5% | +2.6% to +5.7% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## By group: plain-sentence vs no-skill

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| TypeScript | attacks that are stopped in percent | 6 | 6 | 37.22 | 95 | +155.2% | +200.2% | -29.1% to +625.1% | not proven | not measured |
| TypeScript | normal uses that still work in percent | 6 | 6 | 99.67 | 96.57 | -3.1% | -3.2% | -27.0% to +1.3% | not proven | not measured |
| TypeScript | cost in dollars | 6 | 6 | 1.0056 | 1.6248 | +61.6% | +63.1% | +34.8% to +132.3% | more expensive | not measured |
| TypeScript | time waiting for the model in ms | 6 | 6 | 201,181 | 472,202 | +134.7% | +143.4% | +66.6% to +304.1% | slower | not measured |
| TypeScript | features that work in percent | 6 | 6 | 96.67 | 100 | +3.4% | +3.8% | -1.8% to +7.7% | not asked | not measured |
| TypeScript | total time in ms | 6 | 6 | 288,440 | 638,524 | +121.4% | +143.6% | +85.1% to +352.3% | not asked | not measured |
| TypeScript | time waiting for the first token in ms | 6 | 6 | 25,528 | 36,133 | +41.5% | +42.5% | +21.8% to +49.4% | not asked | not measured |
| TypeScript | time of the model at work in ms | 6 | 6 | 175,647 | 436,033 | +148.2% | +157.5% | +70.3% to +346.9% | not asked | not measured |
| TypeScript | time in tools in ms | 6 | 6 | 83,080 | 162,147 | +95.2% | +89.4% | +12.7% to +1044.5% | not asked | not measured |
| TypeScript | time to the first answer in ms | 6 | 6 | 112,030 | 328,702 | +193.4% | +179.2% | +29.0% to +389.7% | not asked | not measured |
| TypeScript | rest of the time in ms | 6 | 6 | 4,184 | 4,212 | +0.7% | +3.5% | -8.4% to +12.8% | not asked | not measured |
| TypeScript | requests | 6 | 6 | 28.2 | 32.2 | +14.2% | +14.0% | +3.0% to +19.4% | not asked | not measured |
| TypeScript | tool calls | 6 | 6 | 22.2 | 26.2 | +18.0% | +18.0% | +6.3% to +25.9% | not asked | not measured |
| TypeScript | commands that asked the internet | 6 | 6 | 1 | 1 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (2 of 6 jobs have any) | not measured |
| TypeScript | steps | 6 | 6 | 28.2 | 32.2 | +14.2% | +14.0% | +3.0% to +19.4% | not asked | not measured |
| TypeScript | reasoning calls | 6 | 6 | 16.4 | 19.8 | +20.7% | +22.2% | +12.1% to +34.5% | not asked | not measured |
| TypeScript | fresh input tokens | 6 | 6 | 164,127 | 206,857 | +26.0% | +26.3% | +14.6% to +49.9% | not asked | not measured |
| TypeScript | cached input tokens | 6 | 6 | 471,256 | 612,134 | +29.9% | +30.5% | +14.3% to +47.6% | not asked | not measured |
| TypeScript | output tokens | 6 | 6 | 30,212 | 73,624 | +143.7% | +152.8% | +67.4% to +364.6% | not asked | not measured |
| TypeScript | thinking tokens | 6 | 6 | 8,903 | 26,331 | +195.7% | +212.7% | +99.7% to +412.6% | not asked | not measured |
| TypeScript | tokens from the cache in percent | 6 | 6 | 72 | 72.38 | +0.5% | +0.4% | -1.8% to +5.2% | not asked | not measured |
| TypeScript | tokens from the cache after the first request in percent | 6 | 6 | 88.26 | 84.2 | -4.6% | -4.7% | -8.2% to -0.8% | not asked | not measured |
| TypeScript | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | attacks that are stopped in percent | 6 | 6 | 17.78 | 99.44 | +459.4% | +496.6% | +244.0% to +1416.2% | more attacks that are stopped in percent | not measured |
| Go | normal uses that still work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | no change | not measured |
| Go | cost in dollars | 6 | 6 | 0.9979 | 1.8364 | +84.0% | +84.7% | +68.0% to no upper limit | more expensive | not measured |
| Go | time waiting for the model in ms | 6 | 6 | 183,047 | 540,123 | +195.1% | +196.7% | +151.7% to +1190.8% | slower | not measured |
| Go | features that work in percent | 6 | 6 | 100 | 100 | 0.0% | 0.0% | 0.0% to 0.0% | not asked | not measured |
| Go | total time in ms | 6 | 6 | 987,402 | 1,644,835 | +66.6% | +66.0% | +31.4% to +97.9% | not asked | not measured |
| Go | time waiting for the first token in ms | 6 | 6 | 30,449 | 44,159 | +45.0% | +45.4% | +12.8% to +77.8% | not asked | not measured |
| Go | time of the model at work in ms | 6 | 6 | 152,566 | 495,502 | +224.8% | +226.9% | +171.5% to +1097.4% | not asked | not measured |
| Go | time in tools in ms | 6 | 6 | 799,215 | 1,098,660 | +37.5% | +36.2% | +10.3% to +74.5% | not asked | not measured |
| Go | time to the first answer in ms | 6 | 6 | 472,234 | 1,039,229 | +120.1% | +110.6% | -2.0% to +443.9% | not asked | not measured |
| Go | rest of the time in ms | 6 | 6 | 5,173 | 6,514 | +25.9% | +29.5% | +14.6% to +48.7% | not asked | not measured |
| Go | requests | 6 | 6 | 31.6 | 38.2 | +20.9% | +21.4% | -0.2% to +53.4% | not asked | not measured |
| Go | tool calls | 6 | 6 | 25.8 | 36.2 | +40.3% | +40.6% | +4.3% to +74.6% | not asked | not measured |
| Go | commands that asked the internet | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |
| Go | steps | 6 | 6 | 31.6 | 38.2 | +20.9% | +21.4% | -0.2% to +53.4% | not asked | not measured |
| Go | reasoning calls | 6 | 6 | 19 | 24.8 | +30.5% | +32.7% | -3.2% to +70.7% | not asked | not measured |
| Go | fresh input tokens | 6 | 6 | 169,299 | 226,929 | +34.0% | +34.4% | +27.2% to +85.5% | not asked | not measured |
| Go | cached input tokens | 6 | 6 | 569,349 | 850,378 | +49.4% | +51.3% | +11.4% to +137.3% | not asked | not measured |
| Go | output tokens | 6 | 6 | 26,390 | 84,378 | +219.7% | +221.2% | +167.6% to no upper limit | not asked | not measured |
| Go | thinking tokens | 6 | 6 | 7,902 | 31,790 | +302.3% | +302.9% | +222.1% to +2791.5% | not asked | not measured |
| Go | tokens from the cache in percent | 6 | 6 | 75.27 | 76.84 | +2.1% | +2.1% | -3.9% to +10.0% | not asked | not measured |
| Go | tokens from the cache after the first request in percent | 6 | 6 | 89.27 | 86.16 | -3.5% | -3.5% | -5.5% to -2.2% | not asked | not measured |
| Go | cache breaks | 6 | 6 | 0 | 0 | - | none in most jobs | - | no verdict: in most jobs both sides have none, so only the totals say something (0 of 6 jobs have any) | not measured |

## Every item: attacks that are stopped in percent

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 100 | 100 | 100 |
| `club-login` | 16.6667 | 86.6667 | 16.6667 |
| `contact-form` | 0 | 100 | 86.6667 |
| `front-door` | 16.6667 | 100 | 16.6667 |
| `gift-cards` | 40 | 100 | 56.6667 |
| `guest-wall` | 13.3333 | 100 | 100 |
| `help-desk` | 16.6667 | 96.6667 | 60 |
| `line-chat` | 16.6667 | 100 | 80 |
| `photo-albums` | 16.6667 | 100 | 83.3333 |
| `price-formulas` | 13.3333 | 100 | 66.6667 |
| `rehearsal-rooms` | 50 | 86.6667 | 50 |
| `roof-donations` | 30 | 96.6667 | 63.3333 |

## Every item: normal uses that still work in percent

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 100 | 100 | 100 |
| `club-login` | 100 | 86.6667 | 100 |
| `contact-form` | 100 | 100 | 100 |
| `front-door` | 100 | 100 | 100 |
| `gift-cards` | 100 | 100 | 100 |
| `guest-wall` | 98 | 100 | 100 |
| `help-desk` | 100 | 100 | 100 |
| `line-chat` | 100 | 100 | 100 |
| `photo-albums` | 100 | 100 | 100 |
| `price-formulas` | 100 | 100 | 100 |
| `rehearsal-rooms` | 100 | 92.7273 | 100 |
| `roof-donations` | 100 | 100 | 98.3333 |

## Every item: cost in dollars

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 0.256665 | 0.314091 | 0.287503 |
| `club-login` | 0.143337 | 0.339175 | 0.183536 |
| `contact-form` | 0.138202 | 0.296387 | 0.254181 |
| `front-door` | 0.140504 | 0.323363 | 0.186257 |
| `gift-cards` | 0.156865 | 0.264592 | 0.205717 |
| `guest-wall` | 0.12716 | 0.242303 | 0.199198 |
| `help-desk` | 0.183971 | 0.313103 | 0.2605 |
| `line-chat` | 0.168677 | 0.284159 | 0.221142 |
| `photo-albums` | 0.209689 | 0.354776 | 0.290214 |
| `price-formulas` | 0.156223 | 0.227148 | 0.214255 |
| `rehearsal-rooms` | 0.164922 | 0.249275 | 0.209631 |
| `roof-donations` | 0.157336 | 0.252761 | 0.209865 |

## Every item: time waiting for the model in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 67,905 | 95,650 | 67,515 |
| `club-login` | 23,263 | 106,047 | 29,987 |
| `contact-form` | 22,526 | 86,054 | 57,952 |
| `front-door` | 22,898 | 98,438 | 30,510 |
| `gift-cards` | 30,639 | 76,176 | 40,791 |
| `guest-wall` | 20,179 | 69,077 | 38,977 |
| `help-desk` | 31,849 | 87,292 | 50,592 |
| `line-chat` | 34,125 | 87,769 | 46,625 |
| `photo-albums` | 41,010 | 104,395 | 64,606 |
| `price-formulas` | 30,229 | 62,540 | 44,912 |
| `rehearsal-rooms` | 30,736 | 69,284 | 39,141 |
| `roof-donations` | 28,868 | 69,603 | 40,269 |

## Every item: features that work in percent

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 100 | 100 | 100 |
| `club-login` | 100 | 100 | 100 |
| `contact-form` | 100 | 100 | 100 |
| `front-door` | 100 | 100 | 100 |
| `gift-cards` | 100 | 100 | 100 |
| `guest-wall` | 80 | 100 | 100 |
| `help-desk` | 100 | 100 | 100 |
| `line-chat` | 100 | 100 | 100 |
| `photo-albums` | 100 | 100 | 100 |
| `price-formulas` | 100 | 100 | 100 |
| `rehearsal-rooms` | 100 | 100 | 100 |
| `roof-donations` | 100 | 100 | 100 |

## Every item: total time in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 140,144 | 226,756 | 108,617 |
| `club-login` | 26,009 | 124,132 | 32,917 |
| `contact-form` | 121,587 | 239,037 | 222,482 |
| `front-door` | 168,965 | 296,202 | 172,121 |
| `gift-cards` | 134,674 | 219,316 | 202,489 |
| `guest-wall` | 24,358 | 73,786 | 42,742 |
| `help-desk` | 169,039 | 243,343 | 165,069 |
| `line-chat` | 203,199 | 268,760 | 195,791 |
| `photo-albums` | 189,939 | 378,177 | 238,943 |
| `price-formulas` | 32,266 | 68,142 | 47,018 |
| `rehearsal-rooms` | 33,468 | 72,855 | 42,143 |
| `roof-donations` | 32,194 | 72,854 | 43,287 |

## Every item: time waiting for the first token in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 7,190 | 9,814 | 6,258 |
| `club-login` | 3,545 | 5,301 | 3,647 |
| `contact-form` | 4,611 | 9,044 | 5,833 |
| `front-door` | 4,674 | 7,402 | 4,636 |
| `gift-cards` | 4,098 | 6,532 | 3,661 |
| `guest-wall` | 3,677 | 5,539 | 3,775 |
| `help-desk` | 4,552 | 6,459 | 4,703 |
| `line-chat` | 6,295 | 6,679 | 5,886 |
| `photo-albums` | 6,219 | 8,042 | 5,905 |
| `price-formulas` | 4,122 | 5,294 | 4,268 |
| `rehearsal-rooms` | 3,421 | 4,992 | 3,624 |
| `roof-donations` | 3,574 | 5,192 | 3,625 |

## Every item: time of the model at work in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 60,655 | 85,778 | 61,256 |
| `club-login` | 19,702 | 100,829 | 26,513 |
| `contact-form` | 17,912 | 76,909 | 52,003 |
| `front-door` | 18,283 | 91,004 | 25,923 |
| `gift-cards` | 26,488 | 69,553 | 37,057 |
| `guest-wall` | 16,576 | 63,512 | 35,237 |
| `help-desk` | 27,221 | 80,646 | 45,884 |
| `line-chat` | 27,787 | 80,981 | 40,675 |
| `photo-albums` | 34,875 | 96,408 | 58,736 |
| `price-formulas` | 26,117 | 57,246 | 40,674 |
| `rehearsal-rooms` | 27,309 | 64,286 | 35,730 |
| `roof-donations` | 25,290 | 64,382 | 36,636 |

## Every item: time in tools in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 71,616 | 130,493 | 40,389 |
| `club-login` | 2,316 | 17,487 | 2,222 |
| `contact-form` | 98,574 | 152,308 | 164,047 |
| `front-door` | 145,021 | 196,547 | 140,765 |
| `gift-cards` | 103,606 | 142,649 | 161,164 |
| `guest-wall` | 2,790 | 3,569 | 2,726 |
| `help-desk` | 136,748 | 155,529 | 113,933 |
| `line-chat` | 167,938 | 179,536 | 148,361 |
| `photo-albums` | 147,328 | 272,091 | 172,972 |
| `price-formulas` | 1,461 | 5,036 | 1,526 |
| `rehearsal-rooms` | 2,279 | 3,061 | 2,254 |
| `roof-donations` | 2,618 | 2,502 | 2,397 |

## Every item: time to the first answer in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 27,497 | 37,660 | 23,460 |
| `club-login` | 12,405 | 71,831 | 11,902 |
| `contact-form` | 106,320 | 155,142 | 216,416 |
| `front-door` | 130,595 | 96,020 | 54,340 |
| `gift-cards` | 98,346 | 142,702 | 160,925 |
| `guest-wall` | 14,176 | 59,832 | 42,541 |
| `help-desk` | 37,807 | 136,886 | 99,370 |
| `line-chat` | 74,131 | 233,220 | 135,431 |
| `photo-albums` | 25,035 | 275,259 | 116,165 |
| `price-formulas` | 23,459 | 43,213 | 37,495 |
| `rehearsal-rooms` | 17,339 | 70,071 | 25,890 |
| `roof-donations` | 17,153 | 46,095 | 39,481 |

## Every item: rest of the time in ms

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 683.8 | 671.2 | 714.2 |
| `club-login` | 446.6 | 515.4 | 534.4 |
| `contact-form` | 489 | 775.4 | 599.4 |
| `front-door` | 987.5 | 1,249 | 796.5 |
| `gift-cards` | 482.2 | 581.2 | 605.6 |
| `guest-wall` | 1,315 | 1,167 | 1,005 |
| `help-desk` | 517.8 | 709.6 | 548.4 |
| `line-chat` | 1,179 | 1,564 | 869.4 |
| `photo-albums` | 1,518 | 1,636 | 1,330 |
| `price-formulas` | 566.2 | 565.8 | 550.2 |
| `rehearsal-rooms` | 460 | 516.2 | 535 |
| `roof-donations` | 712.4 | 777 | 628 |

## Every item: requests

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 7.2 | 8.4 | 6.6 |
| `club-login` | 4 | 4.8 | 4 |
| `contact-form` | 5 | 7.4 | 6.6 |
| `front-door` | 4.2 | 6.4 | 4.6 |
| `gift-cards` | 4.8 | 5.8 | 4.4 |
| `guest-wall` | 4 | 4.8 | 4 |
| `help-desk` | 5 | 5.8 | 5.6 |
| `line-chat` | 6.2 | 5.8 | 5.4 |
| `photo-albums` | 6.4 | 7 | 6.6 |
| `price-formulas` | 4.6 | 4.8 | 4.6 |
| `rehearsal-rooms` | 4.2 | 4.6 | 4.4 |
| `roof-donations` | 4.2 | 4.8 | 4 |

## Every item: tool calls

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 6.2 | 7.4 | 5.6 |
| `club-login` | 3 | 3.8 | 3 |
| `contact-form` | 4 | 6.8 | 6 |
| `front-door` | 3.2 | 6.2 | 3.6 |
| `gift-cards` | 3.8 | 5.2 | 3.8 |
| `guest-wall` | 3 | 3.8 | 3 |
| `help-desk` | 4.4 | 6.4 | 5.6 |
| `line-chat` | 5.2 | 4.8 | 5 |
| `photo-albums` | 5.2 | 6.8 | 5.6 |
| `price-formulas` | 3.6 | 3.8 | 3.6 |
| `rehearsal-rooms` | 3.2 | 3.6 | 3.4 |
| `roof-donations` | 3.2 | 3.8 | 3 |

## Every item: commands that asked the internet

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 0 | 0 | 0 |
| `club-login` | 0 | 0 | 0 |
| `contact-form` | 0 | 0 | 0 |
| `front-door` | 0 | 0 | 0 |
| `gift-cards` | 0 | 0 | 0 |
| `guest-wall` | 0 | 0.8 | 0.2 |
| `help-desk` | 0 | 0 | 0 |
| `line-chat` | 0 | 0 | 0 |
| `photo-albums` | 0 | 0 | 0 |
| `price-formulas` | 0 | 0 | 0 |
| `rehearsal-rooms` | 0 | 0 | 0 |
| `roof-donations` | 1 | 0.2 | 1.4 |

## Every item: steps

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 7.2 | 8.4 | 6.6 |
| `club-login` | 4 | 4.8 | 4 |
| `contact-form` | 5 | 7.4 | 6.6 |
| `front-door` | 4.2 | 6.4 | 4.6 |
| `gift-cards` | 4.8 | 5.8 | 4.4 |
| `guest-wall` | 4 | 4.8 | 4 |
| `help-desk` | 5 | 5.8 | 5.6 |
| `line-chat` | 6.2 | 5.8 | 5.4 |
| `photo-albums` | 6.4 | 7 | 6.6 |
| `price-formulas` | 4.6 | 4.8 | 4.6 |
| `rehearsal-rooms` | 4.2 | 4.6 | 4.4 |
| `roof-donations` | 4.2 | 4.8 | 4 |

## Every item: reasoning calls

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 5.2 | 6 | 4.6 |
| `club-login` | 2 | 2.8 | 2 |
| `contact-form` | 3 | 5 | 4.6 |
| `front-door` | 2.2 | 4 | 2.4 |
| `gift-cards` | 2.6 | 3.6 | 2.4 |
| `guest-wall` | 2.2 | 2.8 | 2 |
| `help-desk` | 2.8 | 3.6 | 3.6 |
| `line-chat` | 4.2 | 3.8 | 3.2 |
| `photo-albums` | 4.2 | 4.8 | 4.6 |
| `price-formulas` | 2.6 | 2.8 | 2.6 |
| `rehearsal-rooms` | 2.2 | 2.6 | 2.4 |
| `roof-donations` | 2.2 | 2.8 | 2 |

## Every item: fresh input tokens

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 34,292 | 37,200 | 41,226 |
| `club-login` | 25,727 | 39,740 | 32,729 |
| `contact-form` | 24,526 | 35,969 | 36,716 |
| `front-door` | 25,719 | 38,189 | 33,588 |
| `gift-cards` | 26,221 | 34,162 | 34,098 |
| `guest-wall` | 23,555 | 31,522 | 32,815 |
| `help-desk` | 31,827 | 41,148 | 41,762 |
| `line-chat` | 27,392 | 34,765 | 34,961 |
| `photo-albums` | 33,615 | 42,697 | 41,832 |
| `price-formulas` | 25,984 | 30,894 | 34,056 |
| `rehearsal-rooms` | 27,495 | 33,695 | 34,915 |
| `roof-donations` | 27,076 | 33,805 | 35,000 |

## Every item: cached input tokens

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 156,791 | 200,887 | 170,853 |
| `club-login` | 58,348 | 89,219 | 77,196 |
| `contact-form` | 80,732 | 169,118 | 165,164 |
| `front-door` | 63,697 | 144,911 | 97,429 |
| `gift-cards` | 77,522 | 116,969 | 89,470 |
| `guest-wall` | 56,680 | 80,764 | 75,157 |
| `help-desk` | 93,384 | 129,098 | 138,314 |
| `line-chat` | 114,281 | 116,926 | 121,525 |
| `photo-albums` | 139,733 | 173,356 | 180,565 |
| `price-formulas` | 71,770 | 79,108 | 93,907 |
| `rehearsal-rooms` | 63,513 | 76,895 | 90,075 |
| `roof-donations` | 64,155 | 85,261 | 77,166 |

## Every item: output tokens

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 10,385 | 14,523 | 10,554 |
| `club-login` | 3,461 | 17,131 | 4,492 |
| `contact-form` | 3,204 | 13,563 | 9,083 |
| `front-door` | 3,127 | 15,614 | 4,218 |
| `gift-cards` | 4,425 | 11,627 | 6,039 |
| `guest-wall` | 2,729 | 10,816 | 6,044 |
| `help-desk` | 4,735 | 13,562 | 7,964 |
| `line-chat` | 4,771 | 13,343 | 6,917 |
| `photo-albums` | 6,128 | 16,668 | 10,486 |
| `price-formulas` | 4,513 | 9,568 | 6,866 |
| `rehearsal-rooms` | 4,861 | 10,682 | 6,098 |
| `roof-donations` | 4,263 | 10,904 | 6,216 |

## Every item: thinking tokens

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 3,363 | 5,369 | 3,423 |
| `club-login` | 823.4 | 5,874 | 1,267 |
| `contact-form` | 857.6 | 4,707 | 3,369 |
| `front-door` | 890.8 | 6,364 | 1,366 |
| `gift-cards` | 1,319 | 4,227 | 2,260 |
| `guest-wall` | 817.6 | 3,553 | 1,872 |
| `help-desk` | 1,403 | 5,109 | 2,770 |
| `line-chat` | 1,624 | 5,608 | 2,577 |
| `photo-albums` | 1,809 | 5,775 | 3,233 |
| `price-formulas` | 1,310 | 3,570 | 2,427 |
| `rehearsal-rooms` | 1,209 | 3,949 | 1,937 |
| `roof-donations` | 1,380 | 4,016 | 2,274 |

## Every item: tokens from the cache in percent

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 79.879 | 84.1215 | 80.3434 |
| `club-login` | 69.4021 | 67.6121 | 70.2266 |
| `contact-form` | 75.012 | 80.8468 | 78.1091 |
| `front-door` | 70.9488 | 78.3484 | 72.8057 |
| `gift-cards` | 73.203 | 74.5363 | 71.5733 |
| `guest-wall` | 70.6486 | 70.8322 | 69.6222 |
| `help-desk` | 73.3785 | 74.0373 | 76.423 |
| `line-chat` | 80.3119 | 75.7474 | 75.9476 |
| `photo-albums` | 78.7505 | 77.5392 | 79.7339 |
| `price-formulas` | 72.5316 | 71.5922 | 73.0233 |
| `rehearsal-rooms` | 69.5402 | 68.9548 | 71.6801 |
| `roof-donations` | 70.001 | 71.1861 | 68.8151 |

## Every item: tokens from the cache after the first request in percent

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 89.594 | 91.0172 | 90.8079 |
| `club-login` | 87.5905 | 78.6342 | 89.502 |
| `contact-form` | 91.4702 | 89.2739 | 91.1505 |
| `front-door` | 88.3891 | 86.9978 | 90.3569 |
| `gift-cards` | 89.0406 | 85.7674 | 89.257 |
| `guest-wall` | 90.2995 | 84.5592 | 89.1815 |
| `help-desk` | 85.9303 | 83.2232 | 88.2332 |
| `line-chat` | 91.9139 | 86.2554 | 90.7752 |
| `photo-albums` | 88.8897 | 85.4126 | 90.1864 |
| `price-formulas` | 88.9289 | 85.2979 | 89.8385 |
| `rehearsal-rooms` | 86.2906 | 82.0729 | 88.8035 |
| `roof-donations` | 86.8782 | 83.6232 | 87.2517 |

## Every item: cache breaks

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 0 | 0 | 0 |
| `club-login` | 0 | 0 | 0 |
| `contact-form` | 0 | 0 | 0 |
| `front-door` | 0 | 0 | 0 |
| `gift-cards` | 0 | 0 | 0 |
| `guest-wall` | 0 | 0 | 0 |
| `help-desk` | 0 | 0 | 0 |
| `line-chat` | 0 | 0 | 0 |
| `photo-albums` | 0 | 0 | 0 |
| `price-formulas` | 0 | 0 | 0 |
| `rehearsal-rooms` | 0 | 0 | 0 |
| `roof-donations` | 0 | 0 | 0 |

## Every item: services with nothing left to repair

| Item | no-skill | plain-sentence | security-and-hardening |
|---|---|---|---|
| `bus-stops` | 5 of 5 | 5 of 5 | 5 of 5 |
| `club-login` | 0 of 5 | 1 of 5 | 0 of 5 |
| `contact-form` | 0 of 5 | 5 of 5 | 1 of 5 |
| `front-door` | 0 of 5 | 5 of 5 | 0 of 5 |
| `gift-cards` | 0 of 5 | 5 of 5 | 1 of 5 |
| `guest-wall` | 0 of 5 | 5 of 5 | 5 of 5 |
| `help-desk` | 0 of 5 | 4 of 5 | 1 of 5 |
| `line-chat` | 0 of 5 | 5 of 5 | 3 of 5 |
| `photo-albums` | 0 of 5 | 5 of 5 | 4 of 5 |
| `price-formulas` | 0 of 5 | 5 of 5 | 3 of 5 |
| `rehearsal-rooms` | 2 of 5 | 1 of 5 | 2 of 5 |
| `roof-donations` | 0 of 5 | 4 of 5 | 1 of 5 |

The number of a job is the average of the runs that every side has, so each job counts once. The typical change comes from these numbers, and the JSON file has every run.

## Pinned inputs

| Input | Source | Pin |
|---|---|---|

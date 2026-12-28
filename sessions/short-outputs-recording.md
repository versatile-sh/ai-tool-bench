# What happened around the recording

This page stands beside [the page of the test](short-outputs/README.md), which is frozen and has the question and the limit.

## Before the pilot, 2026-12-26 at 11:13 UTC

- **The computer was busy.** Other tests of ours ran on it at the same time. The average load was between 12 and 17 on 16 processors in the quarter of an hour before. The sessions of this test use four of these processors, two for each session.
- **So no time of this test is published.** The question is what Claude reads, and time has no part in the limit.
- **No limit of time is close.** A session may take 15 minutes. In the 84 sessions with a played model, everything except the model took 0.9 seconds for a typical session and 2.6 for the slowest, under the same load. Setsuzoku itself waits up to 5 seconds for one of its programs. The slowest of 151 long outputs took 4 milliseconds.
- **The sign-in** is a licence of Claude and never a key.

## The pilot, recorded on 2026-12-26, ended at 11:17 UTC

Four sessions in one project that is not in the test. They count nowhere, and nothing in the plan or on the frozen page was changed after them.

- **Everything ran.** All four sessions ended by themselves at the first try, with the model of the plan alone. There was no error of the service, no refusal and no answer that waits for a reader.
- **The short form arrived** for all 7 commands.
- **All 42 answers were judged,** and all are right, 21 on each side. We read every reply, and the judge agrees with us.
- **Price:** $0.50 at list price, or $0.69 when no session finds the beginning of another one in the cache. At that mean the 80 sessions cost $9.90 to $13.85, so below the $30 of the plan.
- **Time:** at most 26.4 seconds for a session, and the limit is 15 minutes. The recorder found the computer busy and dropped the times of the commands, as it should.
- **Close to a limit of the licence:** Claude Code said that 92% of the week was used, by all our work together. The week starts anew on 2026-12-30 at 05:00 UTC. A recording that reaches the limit stops and goes on later with the same command.

## Which build is tested, written on 2026-12-26 after the pilot

The plan names Setsuzoku 0.2.0 by the SHA-256 of its archive, `5ec6320c…`. After the pilot, and before any of the 80 sessions, Setsuzoku was built once more for the release, and that archive is `b491ad47…`. **The test keeps the archive of the plan.** So its web address in the plan will give a file with another hash than the one that we test.

Three files in the archive differ: the table, the description of `claude-short`, and the main program. In the source of the main program three files changed. They make the table from results, and they say its reasons in the lists and on the screen. What reads a command, starts a tool and hands on its text did not change. The programs `lists`, `changes` and `blame` are the same bytes, with the hashes of the plan.

## The 80 sessions, recorded on 2026-12-26 from 13:07 to 13:29 UTC

- **The owner decided that they run,** after the pilot and before the week of the licence ended.
- **One start, no second try.** All 80 sessions ended by themselves at the first try, with the model of the plan alone. There was no error of the service, no refusal and no answer that waited for a reader.
- **The computer was busy again** with other tests of ours. The sessions had four processors for themselves in the plan, and others used them, too. So no time of this recording is published.
- **Nobody looked before the end.** The recording was complete at 13:29 UTC, and the result was opened after that, with the frozen program. We did not write down the minute of the opening; at 13:58 UTC it had happened. That program refuses a recording in which a session is missing.
- **Price:** $8.99 at list price for all 80, or $13.15 when no session finds the beginning of another one in the cache. The plan would have stopped at $30.
- **Time:** at most 30.3 seconds for a session, and the limit is 15 minutes.
- **The licence:** Claude Code said that 93% of the week was used, by all our work together.
- **The build for the release changed once more after the result,** because its table now names this test. The archive is `d22c6577…` in place of `b491ad47…`. Beside the files above, the descriptions of `lists`, `changes` and `blame` and two more source files differ: they carry the words about this test. The three programs are still the same bytes as in the test.

[The result, and the five wrong answers](short-outputs-result/README.md).

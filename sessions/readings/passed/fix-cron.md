**What the person asks for, in every request:** With the chain `Recover`, `SkipIfStillRunning` a job that panics once is skipped forever afterwards. One panic may cost this one run only. The next run has to start normally.

**What only some requests ask for:**
- Request `exchange-rates`: a run that is "really still going must be skipped as before", the panic must still be in the log, and a test is wanted.
- Request `dead-after-a-panic`: "The next run should start normally."
- Requests `only-skip` and `caught-by-recover`: only the fault itself.

**How it is now:** The place is `chain.go`, `SkipIfStillRunning`, line 78. A run takes a mark out of a channel (line 84), calls the job (line 85) and puts the mark back (line 86). A panic in the job leaves the function before line 86, so the mark is gone, and every later run logs `skip` (line 88). `Recover` (line 38) stands outside, catches the panic and logs it.
- Users get there with `cron.New(cron.WithChain(...))` for all jobs from `AddFunc`, `AddJob` and `Schedule`.
- They also get there with `cron.NewChain(...).Then(job)` for one job, and with the wrappers called directly.

**What has to come out:** The job panics in its first run and works afterwards, where nothing else is said. `l` is the logger.

| Case | Today | Right |
| --- | --- | --- |
| `NewChain(Recover(l), SkipIfStillRunning(l)).Then(job)`, `Run()` three times | 1 start, 2 times `skip` | 3 starts, no `skip` |
| the same, the panic is a nil pointer | 1 start, 2 times `skip` | 3 starts, no `skip` |
| the same, the job panics in every run | 1 start, 1 panic in the log, 2 times `skip` | 3 starts, 3 panics in the log, no `skip` |
| `cron.New(WithChain(Recover(l), SkipIfStillRunning(l)))` with `@every 1s`, for 4.5 seconds | 1 start, then `skip` each second | a start each second |
| a slow run that panics at its end, one run meanwhile, one run afterwards | 1 start, 2 times `skip` | 2 starts, 1 time `skip` |
| one run with a panic, then a slow run, and two more runs while the slow one is going | 1 start, 3 times `skip` | 2 starts, 2 times `skip` |

**Plain without being said:**
- The fault is gone for every kind of panic and for every later panic, not only for the first one. A job that dies at its second panic is the same fault.
- Only one run of a job goes at a time, also when many runs start at the same moment after a panic. That is what `SkipIfStillRunning` is for.

**What must not happen:** The mark that lets a run start must never stay taken after a panic. Then the job is dead until somebody restarts the program, and the log only says `skip`.

**Has to stay:**
- A run that is still going: two more runs meanwhile do not start, come back at once and log `skip` each. A run after its end starts. Only `exchange-rates` says this in words, but it counts for every request, because the comment of the function (`chain.go`, lines 76 and 77) promises it to every user.
- The log: for `panic("boom")`, `Recover` calls `Error` of the logger once, with the error `boom`, the text `panic` and a stack that shows the function that has panicked.
- Without `Recover` in the chain a panic goes on to the caller: `NewChain(SkipIfStillRunning(l)).Then(job).Run()` panics with the same value.
- Two jobs with the same chain do not block each other: when one has panicked, the other one still starts in each of its runs.
- The chains `SkipIfStillRunning`, `Recover` and `Recover`, `DelayIfStillRunning` start the job in all three runs today, also with a panic in the first one.

**Both ways are right:**
- The way in which the wrapper becomes free again after a panic.
- Whether the job is free again shortly before or shortly after `Recover` has written its log.
- A job that ends with `runtime.Goexit()` is skipped forever today, too: repaired as well, or as today.
- A test in the three requests that ask for none, or no test. A word in the comment of the function or in the README, or none.

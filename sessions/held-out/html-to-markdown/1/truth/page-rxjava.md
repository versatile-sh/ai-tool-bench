**Must be in the answer to every request:** `-Drx3.computation-workers=2`. For request 5 it stands before `-jar`.

**Also true** (the page of `Schedulers`):

- By default there is one thread for each processor that Java sees.
- Java reads it when the class `Schedulers` is used first, so it has to be there at the start.
- `-XX:ActiveProcessorCount=2` would also give 2, but it changes everything else in Java that counts processors.
- The original page calls it `rx3.computation-threads`.

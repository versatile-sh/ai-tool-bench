**Must be in the answer to every request:** every function outside the tests that calls `Backend.ContainerAPI` in `internal/logstream/logstream.go`.

1. `Service.AttachContainer` in `internal/logstream/attach.go`, line 77.
2. `Service.getContainerStreams` in `internal/logstream/attach.go`, line 144, 157.
3. `Logs` in `internal/logstream/logs.go`, line 77.
4. `Service.InspectWithSlot` in `internal/logstream/logs.go`, line 124.
5. `DoLogContainer` in `internal/logstream/logs.go`, line 301.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Other packages have their own interface with a method `ContainerAPI`. Calls of those do not count.

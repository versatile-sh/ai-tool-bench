**Must be in the answer to every request:** the two functions between them, in this order.

1. `NewServer` in `server/etcdserver/server.go`
2. `New` in `server/etcdserver/api/v3compactor/compactor.go`

The whole way is `embed.StartEtcd`, `etcdserver.NewServer`, `v3compactor.New`, `newPeriodic`. The first and the last one may be left out. It must be clear which `New` is meant, by its package or its file. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `server/embed/etcd.go`, line 262, `server.go`, line 384, and `compactor.go`, line 67. `newPeriodic` is in `periodic.go`, line 51.
- `NewServer` only makes a compactor when a time to keep the data is set (`AutoCompactionRetention`), and `New` only calls `newPeriodic` in the mode `periodic`. In the mode `revision` it calls `newRevision`. Every other mode is an error.
- `NewServer` also starts it, with `srv.compactor.Run()`. The work itself is in `Periodic.Run`. This is no part of the way to `newPeriodic`.
- Before `StartEtcd` comes `startEtcd` in `server/etcdmain/etcd.go` when etcd runs as a program.

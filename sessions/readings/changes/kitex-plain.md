The questions are about two constants in `pkg/rpcinfo/rpcstats.go`. The answers to both are shown.

**Must be in the answer:** the value of each constant that the shown question names. The file has them like this:

```
const ( // for event.state
	eventUnset    uint32 = 0b0000 // unset
	eventUpdating uint32 = 0b0001 // updating, it's considered to be unset
	eventRecorded uint32 = 0b0010 // updated, GetEvent will return the event
```

**Also true:**

- `0b` begins a number in base two in Go. `0b0000` is the number 0, and `0b0010` is the number 2.

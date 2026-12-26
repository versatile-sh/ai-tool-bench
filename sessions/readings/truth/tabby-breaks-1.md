**Must be in the answer to every request:** `generateWinSCPXTunnelURI`, `getWinSCPURI`, `launchWinSCP` and `provide`.

1. `generateWinSCPXTunnelURI` (line 48) and `launchWinSCP` (line 134) call `convertPrivateKeyFileToPuTTYFormat` in `tabby-ssh/src/services/ssh.service.ts`.
2. `getWinSCPURI` calls `generateWinSCPXTunnelURI` (line 70).
3. `provide` in `tabby-ssh/src/commands.ts` offers the command that calls `launchWinSCP` (line 49).

An answer that leaves out one of the two direct callers is wrong: private keys through a jump host or for the session itself would break.

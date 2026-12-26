**Must be in the answer to every request:** every function outside the tests that calls `Logger.warn` in `tabby-core/src/services/log.service.ts`.

1. `TabRecoveryService.recoverTab` in `tabby-core/src/services/tabRecovery.service.ts`, line 68.
2. `LinuxDefaultShellProvider.provide` in `tabby-electron/src/shells/linuxDefault.ts`, line 28.
3. `Session.start` in `tabby-local/src/session.ts`, line 131.
4. `SFTPSession.uploadNow` in `tabby-ssh/src/session/sftp.ts`, line 159.
5. `SSHSession.start` in `tabby-ssh/src/session/ssh.ts`, line 541, 588.
6. `SSHSession.addPortForward` in `tabby-ssh/src/session/ssh.ts`, line 834.
7. `BaseTerminalTabComponent.ngOnInit` in `tabby-terminal/src/api/baseTerminalTab.component.ts`, line 335.
8. `BaseTerminalTabComponent.destroy` in `tabby-terminal/src/api/baseTerminalTab.component.ts`, line 589.
9. `ZModemMiddleware.sendFile` in `tabby-terminal/src/features/zmodem.ts`, line 315.
10. `BaseSession.releaseInitialDataBuffer` in `tabby-terminal/src/session.ts`, line 75.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

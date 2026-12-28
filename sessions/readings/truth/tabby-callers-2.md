**Must be in the answer to every request:** every function outside the tests that calls `resolveInsideBase` in `tabby-electron/src/services/platform.service.ts`.

1. `ElectronPlatformService.startDownloadDirectory` in `tabby-electron/src/services/platform.service.ts`, line 330, 333.
2. `ElectronDirectoryDownload.createDirectory` in `tabby-electron/src/services/platform.service.ts`, line 498.
3. `ElectronDirectoryDownload.createFile` in `tabby-electron/src/services/platform.service.ts`, line 503.
4. `EditSFTPContextMenu.edit` in `tabby-electron/src/sftpContextMenu.ts`, line 51.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

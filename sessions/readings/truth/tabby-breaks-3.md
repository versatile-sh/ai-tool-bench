**Must be in the answer to every request:** `findExecutable` and the two shell providers that use it.

1. `findExecutable` calls `fileExists` (`tabby-electron/src/shells/windowsBase.ts`, line 32).
2. `provide` of `PowerShellCoreShellProvider` and of `WindowsStockShellsProvider` call `findExecutable`.

An answer that names only one provider is wrong: the other shell would disappear from the list without anyone seeing why.

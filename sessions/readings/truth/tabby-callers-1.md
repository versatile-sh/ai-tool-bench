**Must be in the answer to every request:** every function outside the tests that calls `AppService.renameTab` in `tabby-core/src/services/app.service.ts`.

1. `CoreCommandProvider.provide` in `tabby-core/src/commands.ts`, line 182, 257.
2. `TabHeaderComponent.onDoubleClick` in `tabby-core/src/components/tabHeader.component.ts`, line 89.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Must be in the answer to every request:** three methods of `SideListPanel`, all in `pkg/gui/panels/side_list_panel.go`.

1. `FilterAndSort` calls `Sort` on the list. It is the only direct caller outside the tests.
2. `SetItems` calls `FilterAndSort`.
3. `RerenderList` calls `FilterAndSort`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 228 (`self.List.Sort(self.Sort)`), line 200 (`SetItems`) and line 234 (`RerenderList`).
- `self.Sort` in line 228 is not this method. It is a field with the function that compares two items, and each panel sets its own. For the containers it is in `pkg/gui/containers_panel.go`, line 82.
- One level more: `refreshContainersAndServices` calls `SetItems`, and `renderContainersAndServices` and `handleHideStoppedContainers` call `RerenderList`. Other panels do the same.
- The test `TestFilteredListSort` calls `Sort` directly. It may be named or left out.

**Looks like it, but is not:** the functions that only set the field `Sort`, such as `getContainersPanel`, and every `sort.Sort` in `vendor/`.

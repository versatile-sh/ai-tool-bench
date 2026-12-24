**Must be in the answer to every request:** the two functions between them, in this order.

1. `assertProp`
2. `getInvalidTypeMessage`

Both are in `src/core/util/props.ts`. The whole way is `validateProp`, `assertProp`, `getInvalidTypeMessage`, `toRawType`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in line 56 (`assertProp`), line 135 (`getInvalidTypeMessage`) and line 219 (`toRawType`). `toRawType` is in `src/shared/util.ts`, line 54.
- `validateProp` calls `assertProp` only in the development build. `getInvalidTypeMessage` is only called when the type is wrong.
- `assertProp` calls `assertType` first. That decides whether the type is right, but it does not call `toRawType`.
- `validateProp` is called by `initProps`, `updateChildComponent` and `createFunctionalComponent`.

**Another way that is not it:** `validateProp` also calls `getPropDefaultValue` and `observe`. The other callers of `toRawType` are `normalizeProps`, `normalizeInject` and `assertObjectType` in `options.ts` and `isCollectionType`. None of them is behind a prop with the wrong type.

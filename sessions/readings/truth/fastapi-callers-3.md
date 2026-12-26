**Must be in the answer to every request:** every function outside the tests that calls `get_body_size_limit` in `fastapi/_body_limit.py`.

1. `_RouterIncludeContext.for_include` in `fastapi/routing.py`, line 1451.
2. `_RouterIncludeContext.combine` in `fastapi/routing.py`, line 1485.
3. `_EffectiveRouteContext.from_api_route` in `fastapi/routing.py`, line 1600.
4. `APIRouter.add_api_route` in `fastapi/routing.py`, line 3382.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

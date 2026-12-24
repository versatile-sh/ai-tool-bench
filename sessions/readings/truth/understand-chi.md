**Must be in the answer to every request, both parts:**

1. Why: a middleware that is added with `r.Use` on the main router runs for every request, before the router looks for a route. So the login check answers 401 before anybody knows that the path does not exist.
2. How to get the 404: the login check has to go off the main router and onto the real routes, with `r.Group` and `Use` inside it, or with `r.With(auth)`. One way that works is enough. The next list has two more.

**Also true** (`mux.go`, `Use`, `updateRouteHandler`, `routeHTTP`, `handle`, `Group`, `With`):

- The middlewares of a group or of `With` are put around the handler of the route. So they only run when a route matches.
- `middleware.SupressNotFound(r)` as the first `Use` works too, with the login check still on the main router. It looks for the route on its own and answers 404 when there is none. It has to stand before the login check, behind it the 401 stays. A real path with another method then gives 404 too, not 405.
- A login check that asks the router itself, with `Routes.Match` of the `RouteContext`, works too, and so does a login check around each handler by hand.
- `Use` after the first route makes the program panic. The order of `Use` and the routes cannot solve this.
- An own `r.NotFound` handler or a route such as `/*` does not help: both stand behind the same middlewares, so the 401 stays.
- A sub-router from `Route` or `Mount` takes every path below its own prefix, and its `Use` runs before its own search. With the prefix `/` the 401 stays. With `/orders` it is gone for `/ordres`, but an unknown path below `/orders` still gets it.
- `middleware.Logger` can stay on the main router.
- A path that exists with another method gives 405 in the same way.

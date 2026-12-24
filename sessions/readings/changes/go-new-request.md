**Has to change, for every request:** the test helper `newRequest` in `mux_test.go` takes `(url, method)`. All 180 calls of it in `mux_test.go`, `middleware_test.go` and `route_test.go` follow, with the address first. This includes the calls with a constant such as `http.MethodPut`, with a variable or with a sum of strings, and the call inside `newRequestWithHeaders`, which becomes `newRequest(url, method)`.

**Has to stay:**

- `newRequestHost`, `newRequestHeaders` and `newRequestWithHeaders` keep their order, the method first. `newRequestHeaders` is a function inside `TestHeaders`.
- The line inside `newRequest` that calls `http.NewRequest(method, url, nil)`. That function belongs to Go and has the method first.
- What each test asks for and expects.

**Both ways are right:** the parameters can be written as `url, method string` or as `url string, method string`.

**Good to know:** both values are strings, so a call in the old order compiles.

**What was tested:** `go vet` and all tests of the project pass.

**Must be in the answer to every request:** the constructor `with_internal_capacity`.

Request 4 wants its line changed. Right is `let mut b = FlatBufferBuilder::with_internal_capacity(1024, 16, 16, 0);`. The four numbers are the size of the buffer, the field locations, the vtables and the shared strings, in this order. Larger numbers are right as well.

**Wrong, although it looks right:** `with_capacity`, which reserves only the buffer. `from_vec_with_internal_capacity` takes a `Vec<u8>` of your own, and `new_in_with_internal_capacity` an allocator of your own. Request 5 says that they use neither.

**Also true** (the part about pre-allocation):

- The inner vectors are `field_locs`, `written_vtable_revpos` and `strings_pool`.
- The example of the page is `FlatBufferBuilder::with_internal_capacity(1024, 8, 16, 32)`.
- Nothing is allocated later only if the capacities are large enough.
- `reset()` clears the builder and keeps its capacity, so one builder can serve many messages.

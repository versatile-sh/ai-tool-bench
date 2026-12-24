**Must be in the answer to every request:** the two functions between them, in this order.

1. `WindowContext::submit_display_update` in `alacritty/src/window_context.rs`
2. `Display::handle_update` in `alacritty/src/display/mod.rs`

The whole way is `handle_event`, `submit_display_update`, `handle_update`, `reserve_lines`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `window_context.rs`, lines 463 and 548, and in `display/mod.rs`, line 706. `reserve_lines` belongs to `SizeInfo` and is in line 264.
- `handle_event` calls `submit_display_update` only when an update waits (`pending_update.dirty`). This is set while the events are worked on, in `Processor::handle_event`, just before. An answer may say so, but this function does not call `submit_display_update`.
- `handle_update` reserves one line for the search and as many as the message bar needs.

**Looks like it, but is not:** there are two functions `handle_event`. The one of `input::Processor` handles a single event and does not lead to `reserve_lines` by itself.

**Must be in the answer to every request:** `full_local`, `full_zoned`, `format_local` and `format_zoned`, all in `src/output/time.rs`.

1. `full_local` (line 121) and `full_zoned` (line 133) call `systemtime_nanos`.
2. `TimeFormat.format_local` calls `full_local`; `TimeFormat.format_zoned` calls `full_zoned`.

An answer that says every time format is affected is wrong: only the full ISO style calls these.

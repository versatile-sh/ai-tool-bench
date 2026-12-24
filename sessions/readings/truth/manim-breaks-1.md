**Must be in the answer to every request:** four methods, all in `manimlib`.

1. `Mobject.set_texture_filter` in `mobject/mobject.py` calls `check_texture_filter`. Its caller is `Mobject.__init__` in the same file.
2. `Gpu.sampler` in `renderer/gpu.py` calls `check_texture_filter`. Its caller is `Drawing.realize_textures` in `renderer/drawing.py`.

An answer that leaves one of the four out is wrong. "The constructor of `Mobject`" is right for `__init__`. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `mobject.py`, line 1404, and `gpu.py`, line 227. The second level: `mobject.py`, line 115, and `drawing.py`, line 255.
- For the second name in request 2: the names are in the table `FILTER_MODES` in `renderer/texture.py`, line 14, and `Gpu.sampler` reads this table with the name that the check gives back. An answer may say so.
- `Mobject.__init__` calls `set_texture_filter` only when somebody gives a filter.
- One level more: `Renderer.draw` calls `realize_textures` (`renderer/renderer.py`, line 106).

**Looks like it, but is not:** the class `Sprite` in `mobject/types/video_mobject.py` sets `texture_filter` as a value (line 403), without a call of the check. The attribute `sampler` of `Drawing` is no call of `Gpu.sampler`.

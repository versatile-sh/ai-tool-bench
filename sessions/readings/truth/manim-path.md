**Must be in the answer to every request:** the two methods between them, in this order.

1. `Camera.capture`
2. `Camera.refresh_uniforms`

Both are in `manimlib/camera/camera.py`. The whole way is `Scene.get_image`, `Camera.capture`, `Camera.refresh_uniforms`, `Camera.get_pixel_size`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Two readings:** `Scene.get_image` goes this way only when there is a window. Without a window it returns the last picture with `Camera.get_image` and draws nothing. Then `get_pixel_size` was called earlier, when that picture was drawn: `Scene.draw_frame`, `capture`, `refresh_uniforms`. In both cases the two methods are the same. An answer may explain this or leave it out.

**Also true:**

- The calls are in `manimlib/scene/scene.py`, line 229, and in `camera.py`, lines 329 and 349. `get_pixel_size` is in line 278.
- `Scene.get_image` first opens `Camera.at_output_resolution` around the call of `capture`. It sets the resolution, so it matters for the thin lines of request 1. An answer may name it as that, although it does not call `capture`.
- `get_pixel_size` divides the width of the frame by the number of pixels.

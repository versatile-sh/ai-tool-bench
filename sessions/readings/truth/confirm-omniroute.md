**Must be in the answer to every request:** `frame_duration_ms`. "Frame duration" is the same.

**Wrong, although it looks right:** `frame_count`, whose minimum is 2. `num_images` or `output_compression`. A width or height, whose lower bound is 0.

**Also true** (the input schema):

- `frame_duration_ms` has minimum 20, maximum 2000 and default 200. It is for GIF only and is rounded to 10 ms.
- `frame_count` has minimum 2, maximum 16 and default 9.
- `num_images` has minimum 1 and maximum 10. `output_compression` has minimum 0 and maximum 100.
- `width` and `height` of a custom image size must be above 0.
- The required fields are `prompt` and `image_urls`.

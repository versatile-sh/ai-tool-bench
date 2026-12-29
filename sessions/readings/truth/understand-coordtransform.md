**Must be in the answer to every request, both parts:**

1. `wgs84togcj02` moves the point in Seoul, although `isInChina` says false. (126.98, 37.57) becomes about (126.98509, 37.57091).
2. The reason: the conversions do not ask `isInChina`. They ask `out_of_china`, which knows only a rough rectangle (longitude 73.66 to 135.05, latitude 3.86 to 53.55), and Seoul lies inside of it. `isInChina` uses a finer grid.

For the request `guard`: Tokyo stays as it is, because its longitude is outside of the rectangle. Seoul does not. So the check of their own is needed.

**Also true** (`index.js`; run with the pinned version):

- The rectangle was kept on purpose, so that old results stay the same.
- Hanoi lies inside of the rectangle and is moved, too.
- The way out is to ask `isInChina` first and to leave the point alone when it says false.

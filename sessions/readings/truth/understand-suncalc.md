**Must be in the answer to every request, both parts:**

1. The azimuth: 0 is north, and the unit is degrees. An answer that only names the unit or only the direction is not complete.
2. `sunset` on a day without a sunset: `null`.

**Also true** (`index.js`, `getPosition` and `getTimes`; `README.md`):

- The azimuth grows clockwise: 90 is east, 180 is south, 270 is west. It goes from 0 to below 360.
- In version 1 of the library it was in radians and began at south. So the old steps `times 180 / Math.PI` and `plus 180` both have to go.
- When the sun is up for the whole day, `sunrise` is `null`, too, and `alwaysUp` is `true`. When it is down for the whole day, both are `null` and `alwaysDown` is `true`.
- On the one day on which the sun comes up and then stays, only `sunset` is `null`: in Tromsø on 18 May 2026. That day has a `sunrise` and no `alwaysUp`. So "`sunrise` is `null` as well" is true for a summer day in Tromsø, and not for every day without a sunset.
- `isNaN(null)` is `false`, so the old test `isNaN(times.sunset)` no longer finds such a day. `times.sunset === null` finds all of them, and `times.alwaysUp` all but that one.
- `solarNoon` and `nadir` are always there.
- The altitude is in degrees, too.

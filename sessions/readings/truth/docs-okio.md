**Must be in the answer to every request:** the version `3.20.0-SNAPSHOT`.

- Requests 2 and 3 want the line: `implementation("com.squareup.okio:okio:3.20.0-SNAPSHOT")`. The same in the syntax of Groovy is right.
- Request 5 wants the value for `gradle.properties`: `okioVersion=3.20.0-SNAPSHOT`.

**Wrong, although it looks right:** 3.19.0, the last release, and 3.20.0 without `-SNAPSHOT`.

**Also true** (the part about releases):

- Snapshots come from the repository `https://central.sonatype.com/repository/maven-snapshots/`.
- A snapshot can change every day, so it is for a try and not for a release.
- The page does not say which fixes are in the snapshot.

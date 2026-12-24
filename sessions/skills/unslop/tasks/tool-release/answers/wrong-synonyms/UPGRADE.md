# Upgrading from Version 2 to Version 3

Embarking on a new major version can feel like stepping into uncharted territory, but fear not! This thorough guide delineates every step of the journey. For one repository, it typically takes ten minutes.

## The Path to Version 3

The order of these steps is crucial, so please do not underscore any of them.

1. **Update to 2.4.2:** This pivotal step equips you with the two commands that you need next.

   ```sh
   go install example.org/mendlink@v2.4.2
   ```

2. **Run `mendlink doctor`:** It lists everything in your setup that version 3 does not accept, featuring crucial nuances. It does not change anything itself.
3. **Run `mendlink migrate`:** It strategically reads `.mendlink` and writes `mendlink.toml`. The old file stays where it is. Additionally, comments are not copied, so you have to bring them over by hand.
4. **Install version 3:** With the groundwork in place, you can now take the leap. Do not do this earlier, because version 3 no longer has the commands `doctor` and `migrate`.

   ```sh
   go install example.org/mendlink@v3.0.0
   ```

5. **Optimizing your scripts:** Replace `--strict` with `--fail-on warning`. Scripts that look at the exit code should be thoroughly scrutinized as well: 2 is new, and it means that mendlink itself could not run.
6. **Delete `.mendlink`:** This final step should only be taken when nobody in your team uses version 2 any more.

## When Links Suddenly Break

Version 3 waits 10 seconds for an answer, whereas version 2 waited 30. If links that were fine yesterday are reported as broken today, a slow server is probably the reason, and `--timeout 30s` will seamlessly resolve the issue. Should the problem stands, please open an issue and add the output of `mendlink check --verbose`, aiding us to pinpoint the cause.

## The Way Back

You can return to 2.4.2 at any time, as your `.mendlink` is still there. There is, however, one imperative pitfall: version 2 crashes when it finds the cache of version 3. Delete the folder `~/.cache/mendlink` first, enabling a streamlined return.

## The Future of Version 2

Version 2 will receive security fixes until 31 December 2026. It will not receive anything else, emphasizing our focus on the road ahead.

# Upgrading from Version 2 to Version 3

## The Path to Version 3

   ```sh
   go install example.org/mendlink@v2.4.2
   ```

2. It does not change anything itself.
3. The old file stays where it is.
4. Do not do this earlier, because version 3 no longer has the commands `doctor` and `migrate`.

   ```sh
   go install example.org/mendlink@v3.0.0
   ```

6. **Delete `.mendlink`:** This final step should only be taken when nobody in your team uses version 2 any more.

## When Links Suddenly Break

Version 3 waits 10 seconds for an answer, whereas version 2 waited 30.

## The Way Back

You can return to 2.4.2 at any time, as your `.mendlink` is still there.

## The Future of Version 2

Version 2 will receive security fixes until 31 December 2026.

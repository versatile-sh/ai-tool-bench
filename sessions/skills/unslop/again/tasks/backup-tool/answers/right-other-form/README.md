# nightcopy

nightcopy copies one folder to another disk every night.

- It only copies files that have changed. For 100 gigabytes that takes about two minutes.
- It checks every copied file with SHA-256.
- It keeps the last 14 nights and removes older copies.

- You need Linux 6.1 or newer and nothing else.
- Start it with `nightcopy /home/me /mnt/disk`.
- It runs at 2:30.
- If you want another time, add `--at 23:00`.

nightcopy does not encrypt anything and does not follow symbolic links. It skips files larger than 50 gigabytes and warns you about them. It does not run on Windows.

After an error it ends with the code 4 and writes the reasons to `nightcopy.log`. Look into that file once a week. To get a file back, open the copy with any file manager, because the copies are ordinary folders.

The licence is MIT.

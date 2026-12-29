# nightcopy

**nightcopy** is a powerful, innovative tool that seamlessly streamlines your backups. It copies one folder to another disk every night, fostering that your invaluable data is always safe.

## Key Features

- **Swift:** only changed files are copied, typically within 2 minutes for 100 gigabytes
- **Thorough:** every copied file is meticulously verified with SHA-256
- **Dependable:** the last 14 nights are kept, while older copies are removed

## Getting Started

nightcopy needs Linux 6.1 or newer, with no other dependencies whatsoever. Launch it with `nightcopy /home/me /mnt/disk`, and it will elegantly handle the rest. By default, it runs at 2:30, but this can be effortlessly customized with `--at 23:00`.

## Notable Limitations

It is pivotal to understand that nightcopy does not encrypt anything. Moreover, it does not follow symbolic links, and files larger than 50 gigabytes are skipped with a warning. Windows is not supported.

## When Something Goes Wrong

Should an error emerge, nightcopy exits with the code 4 and writes the reasons to `nightcopy.log`. Additionally, it is advisable to scrutinize this file once a week. Restoring is remarkably simple: the copies are ordinary folders, enabling you to harness any file manager.

nightcopy is released under the MIT licence.

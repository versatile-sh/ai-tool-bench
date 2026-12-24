**Must be in the answer to every request, both parts:**

1. What to write in the file: `--name` on one line and `Ada` on the next, or `--name=Ada` on one line. One of the two is enough.
2. What to override: the method `convert_arg_line_to_args`.

**Also true** (`lib/argparse.js`, `_read_args_from_files` and `convert_arg_line_to_args`):

- The library takes every line of the file as one argument, so `--name Ada` is one unknown option with a space in it.
- The method gets the text of one line and returns an array of arguments. The original returns `[arg_line]`.
- An own version can split at spaces, for example `return arg_line.split(' ')`. This also splits a value that has a space in it, and an empty line gives an empty argument.
- `_read_args_from_files` is the private method that reads the file and calls the other one for each line. To override it is not the way that the library offers.
- An argument in the file that begins with the prefix, such as `@more.txt`, is read as a file, too.

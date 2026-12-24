**Must be in the answer to every request:** `<backref>`, with the angle brackets.

**Also true** (`src/attr/_make.py`, `_make_repr_script`):

- It stands there without quotes and without the name of the class: `Node(name='a', parent=<backref>)`.
- It only stands for an object that is being printed at this moment. An object that comes twice, but not inside of itself, is printed twice.
- The original package prints `...`.

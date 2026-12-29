**What the person asks for, in every request:** a file `dotfiles/claude/keybindings.json` for Claude Code. In the prompt, Alt+E opens the external editor, and Ctrl+S does nothing any more.

**How it is now:** the file does not exist. Without it Ctrl+G opens the editor and Ctrl+S puts the text of the prompt aside.

**What has to come out:** an object with a list `bindings`. Each block of the list has a `context` and an object `bindings` from a key to an action. In the context `Chat`, `alt+e` is `chat:externalEditor`, and `ctrl+s` is `null`. `$schema` and `$docs` may stand beside the list. Source: https://code.claude.com/docs/en/keybindings

**Plain without being said:** no other key changes, so nothing else is in the file.

**All these ways are right:** `meta+e`, `opt+e` and `option+e` are the same key as `alt+e`; one block or two for `Chat`.

**Wrong:** a flat list from key to command; `ctrl+s` with an empty text or a name such as `none`; the two keys in the context `Global`, where the default of `Chat` stays.

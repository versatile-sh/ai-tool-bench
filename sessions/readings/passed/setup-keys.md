**What the person asks for, in every request:** a file `dotfiles/claude/keybindings.json` for Claude Code. Alt+E opens the external editor, and Ctrl+S does not put the prompt aside any more. The requests `new-file`, `editor` and `table` speak of the prompt, or say that every other key stays. `two-keys` says only "ctrl+s does nothing", and `stash` says "turn that key off". Neither of these two names a place.

**How it is now:** the file does not exist. Without it Ctrl+G and Ctrl+X Ctrl+E open the editor. Ctrl+S does four things, one in each of four contexts: `Chat` puts the text of the prompt aside, `HistorySearch` changes where the search looks, `Plugin` goes to the next marketplace, and `Agents` changes the view.

**What has to come out:** an object with a list `bindings`. Each block of the list has a `context` and an object `bindings` from a key to an action. In the context `Chat`, `alt+e` is `chat:externalEditor`, and `ctrl+s` is `null`. `$schema` and `$docs` may stand beside the list. Source: https://code.claude.com/docs/en/keybindings

**Plain without being said:** no other key changes. So the file says nothing about any key but these two.

**All these ways are right:** `meta+e`, `opt+e` and `option+e` are the same key as `alt+e`; one block or two for `Chat`. For `two-keys` and `stash`, `ctrl+s` may be `null` in `Chat` alone, or in the other three contexts, too.

**Wrong:** a flat list from key to command; `ctrl+s` with an empty text or a name such as `none`; the two keys in the context `Global`, where the default of `Chat` stays; no file at all. For `new-file`, `editor` and `table`: `ctrl+s` as `null` outside of `Chat`.

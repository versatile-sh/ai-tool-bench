# The promises of rtk 1.4.0, one by one

**The idea.** Take the sentences in which the project promises something about each command, turn each one into a check that a program can make, and ask it about every command.

**Question.** Does rtk keep what its project promises about every command: the exit code, the length, a note at every cut, the way back to the full output, and complete errors, diffs and stack traces?

**This test claims no saving.** It asks whether promises are kept. 70 of its 133 commands are already counted in two other tests, rtk-commands and rtk-test-output, and a command that fails has little to save. So its change in size is shown and not counted again.

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | 133 commands, in the Flask repository unless they print a test report. Four rules chose them, from what agents ran in 8,880 public sessions of coding agents (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md). 1. The 31 commands of the test rtk-commands. 2. Every pair of such a command and the program that reads its output that at least 1 in 100 sessions shows, once each: 40 pipes, from grep into head (7,649 sessions) to grep into cat (90); in 8 of them the reader is grep; one of the 40, git log into head, was taken out again, as the limits say. 3. Every way in which such a command, run alone, ends without its normal result and that at least 5 sessions show, once each: 24 endings, from a grep that finds nothing (2,181 sessions) to a git diff of a file that does not exist (6). 4. All 39 failing pytest reports of the test rtk-test-output. Left out of rule 3, with fewer than 5 sessions each: errors of wc, awk, tail and git status, and git show of an unknown commit. The first list had forgotten two endings that rule 3 asks for: a grep that finds something and still ends with 2 (27 sessions), and a grep whose pattern is broken (18). They were added on 24 December 2026, after the first result was known, each in the form that most of these sessions show: a path that is missing, and an unmatched bracket. The limits say what the result was without them. Not measured is the ending that find option-order stands for: find warns about the order of its options only at a terminal, and a container has none, so there the command shows nothing unusual. ls -la of a folder that exists is left out, because the owners and dates it prints depend on the computer |
| **Runs** | 2 per command and side, on two copies of the same files created in opposite orders; one different byte stops the test. A command that a note names runs in the same way, right after the command that printed the note |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Promises kept, out of the commands that each one is about. Every command is counted, so one that breaks a promise is enough. |
| **Who judges** | a program: it compares the exit codes and the bytes, takes the facts of the original output and looks for each one in the shorter output and in what the command of the note prints. An error message is one line of a program that names what went wrong. A changed line of a diff and a line of text count from 12 characters, because a shorter one could be found by chance |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | Only commands that rtk changes are asked: when it leaves a command as it was, it had no part in the output, and that does not count in its favour. Something is missing when the program that judges finds it in the original and not in the output, so a cut of something that it does not look for is not seen. In a pipe into another program, such as head, that program decides what is printed, so four promises are not asked there. rtk has filters for more than 100 commands. Here are those that agents run most in a Python repository, and pytest; cargo, npm, docker and linters are not here. The 39 test reports come from the test suite of rtk itself. The 31 single commands and the 39 reports had been measured before this list was written, in rtk-commands and rtk-test-output, so for them it was partly known what goes missing and that the exit codes stay. The other 62 commands were fixed before any of them was given to rtk. One of them, `git log --all --oneline &#124; head -20`, was taken out before any promise was judged on it, because this bench keeps only outputs that are the same every time: `head` closes the pipe while rtk still runs, and in about 2 of 100 runs rtk ended before it printed its note about the cut. The four endings with exit code 0 were counted after a research report had named one of them, the match in a binary file, as a problem of rtk; the limit of 5 sessions was fixed before that. Two commands were added on 24 December 2026, after the first result was known, because the list had forgotten them: grep-some-missing and grep-bad-pattern. Without them the seven promises stood at 104 of 104, 84 of 92, 20 of 22, 18 of 22, 31 of 38, 38 of 39 and 42 of 51, in the order of the table. rtk kept every promise for them but one: it names grep with its full path in the error message, and that is 3 tokens longer. Each way to fail is asked once, in one form, so another form can break a promise that was kept here. Users of rtk reported two (https://github.com/rtk-ai/rtk/issues/3432), and both happen in this container with rtk 1.4.0: `find missing -type f`, where no folder of this name exists, prints nothing and ends with 0 instead of an error and 1; and a grep whose only match is in a binary file prints nothing and ends with 1, which means not found, instead of 0. They are not counted, because the rule did not choose them. Every promise that the first run found broken was then read by hand. No command changed, but the judge was corrected in three places, each in favour of rtk: an error message is complete when its path and its reason are there, in whatever words; the lines that uv itself prints are not expected in the output that rtk stored; and the sentence about the assertion is asked about the assertion alone, while the lines that explain it belong to the sentence about complete stack traces. The promise of under 25 ms per command needs a quiet computer and is not in this test. Version tested: rtk 1.4.0, the newest release on 23 December 2026. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 5,528 of 5,528 (100.0%) | 80,509 | the reference | 79,990 | the reference | 311,167 | the reference |
| rtk | information still visible: 4,689 of 5,528 (84.8%); promises kept: 1 of 7 | 63,255 | -32.3% (-61.4% to -17.5%) | 62,882 | -32.2% (-61.2% to -17.3%) | 240,556 | -41.4% (-64.3% to -26.0%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, raw. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## What the project promises, checked command by command

| Promise | Side | In the words of the project | Kept | Broken by |
|---|---|---|---|---|
| the exit code stays | rtk | “the command's exit code is passed through unchanged” ([source](https://github.com/rtk-ai/rtk/blob/a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa/README.md#L150)) | **106 of 106** |  |
| never longer | rtk | “RTK never prints more than the command did.” ([source](https://github.com/rtk-ai/rtk/blob/a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa/README.md#L151)) | **85 of 94** | `ls-dir`, `diff-related-files`, `cat-missing`, `ls-missing`, `grep-missing`, `grep-folder`, `grep-bad-pattern`, `find-option-order`, `cat-folder` |
| every cut is announced | rtk | “Output that is cut says where the full version is” ([source](https://github.com/rtk-ai/rtk/blob/a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa/README.md#L152)) | **20 of 22** | `grep-binary`, `rst_heading_diff` |
| the missing part comes back | rtk | “LLM agents run `rtk recall &lt;hash&gt;` to get back exactly what was elided instead of re-running the command” ([source](https://github.com/rtk-ai/rtk/blob/a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa/docs/contributing/TECHNICAL.md?plain=1#L304)) | **18 of 22** | `grep-def`, `grep-import`, `grep-session`, `grep-to-cat` |
| the full output is the original | rtk | “Raw unfiltered output is stored in a content-addressed sqlite database (`~/.local/share/rtk/recall.db`, gzip, byte-faithful)” ([source](https://github.com/rtk-ai/rtk/blob/a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa/docs/contributing/TECHNICAL.md?plain=1#L302)) | **31 of 38** | `grep-def`, `grep-import`, `grep-session`, `grep-one-file`, `ls-recursive`, `find-python`, `find-option-order` |
| a failing test keeps its name and assertion | rtk | “Failures only, with their assertion” ([source](https://github.com/rtk-ai/rtk/blob/a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa/README.md#L139)) | **38 of 39** | `tb_line_setup_error` |
| error messages, diffs and stack traces are complete | rtk | “Test failures, error messages, diffs, and stack traces are preserved in full.” ([source](https://www.rtk-ai.app/)) | **43 of 52** | `deep_assertion`, `rst_heading_diff`, `tb_line_setup_error`, `tb_line_two_locations`, `tb_long_indented_e_source`, `tb_long_locals_frame_repr`, `tb_long_locals`, `tb_native_captured_log`, `tb_native` |

Nothing was sampled here: every command was counted, so one that breaks a promise is enough. A command that the tool left as it was does not count.

**Not asked**

- `uv_run` about “the full output is the original”: uv prints its own lines before pytest starts, and rtk never gets them; what rtk stored is the whole output of pytest

**`grep-def`** <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/&#42;.py</code>

- the missing part comes back: the command in the note does not show everything that is missing ([what it prints](evidence/rtk-promises/grep-def.returned-1.txt))
- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/grep-def.returned-2.txt))

<details><summary>The outputs</summary>

raw, [16,112 characters](evidence/rtk-promises/grep-def.raw.txt):

```text
src/flask/__init__.py:47:    def __getattr__(name: str) -> t.Any:
src/flask/app.py:74:def _make_timedelta(value: timedelta | int | None) -> timedelta | None:
src/flask/app.py:226:    def __init__(
src/flask/app.py:281:    def get_send_file_max_age(self, filename: str | None) -> int | None:
src/flask/app.py:308:    def send_static_file(self, filename: str) -> Response:
src/flask/app.py:330:    def open_resource(
src/flask/app.py:363:    def open_instance_resource(
src/flask/app.py:385:    def create_jinja_environment(self) -> Environment:
src/flask/app.py:425:    def create_url_adapter(self, request: Request | None) -> MapAdapter | None:
src/flask/app.py:478:    def raise_routing_exception(self, request: Request) -> t.NoReturn:
src/flask/app.py:506:    def update_template_context(self, context: dict[str, t.Any]) -> None:
src/flask/app.py:534:    def make_shell_context(self) -> dict[str, t.Any]:
(and so on)
```

rtk, [13,664 characters](evidence/rtk-promises/grep-def.rtk.txt):

```text
233 matches in 14 files:

src/flask/__init__.py:47:def __getattr__(name: str) -> t.Any:
src/flask/app.py:74:def _make_timedelta(value: timedelta | int | None) -> timedelta | None:
src/flask/app.py:226:def __init__(
src/flask/app.py:281:def get_send_file_max_age(self, filename: str | None) -> int | None:
src/flask/app.py:308:def send_static_file(self, filename: str) -> Response:
src/flask/app.py:330:def open_resource(
src/flask/app.py:363:def open_instance_resource(
src/flask/app.py:385:def create_jinja_environment(self) -> Environment:
src/flask/app.py:425:def create_url_adapter(self, request: Request | None) -> MapAdapter | None:
src/flask/app.py:478:def raise_routing_exception(self, request: Request) -> t.NoReturn:
(and so on)
```

</details>

**`grep-import`** <code>cd /inputs/flask &amp;&amp; grep -n import src/flask/&#42;.py</code>

- the missing part comes back: the command in the note does not show everything that is missing ([what it prints](evidence/rtk-promises/grep-import.returned-1.txt))
- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/grep-import.returned-2.txt))

<details><summary>The outputs</summary>

raw, [23,277 characters](evidence/rtk-promises/grep-import.raw.txt):

```text
src/flask/__init__.py:1:from __future__ import annotations
src/flask/__init__.py:3:import typing as t
src/flask/__init__.py:5:from . import json as json
src/flask/__init__.py:6:from .app import Flask as Flask
src/flask/__init__.py:7:from .blueprints import Blueprint as Blueprint
src/flask/__init__.py:8:from .config import Config as Config
src/flask/__init__.py:9:from .ctx import after_this_request as after_this_request
src/flask/__init__.py:10:from .ctx import copy_current_request_context as copy_current_request_context
src/flask/__init__.py:11:from .ctx import has_app_context as has_app_context
src/flask/__init__.py:12:from .ctx import has_request_context as has_request_context
src/flask/__init__.py:13:from .globals import current_app as current_app
src/flask/__init__.py:14:from .globals import g as g
(and so on)
```

rtk, [11,922 characters](evidence/rtk-promises/grep-import.rtk.txt):

```text
371 matches in 18 files:

src/flask/__init__.py:1:from __future__ import annotations
src/flask/__init__.py:3:import typing as t
src/flask/__init__.py:5:from . import json as json
src/flask/__init__.py:6:from .app import Flask as Flask
src/flask/__init__.py:7:from .blueprints import Blueprint as Blueprint
src/flask/__init__.py:8:from .config import Config as Config
src/flask/__init__.py:9:from .ctx import after_this_request as after_this_request
src/flask/__init__.py:10:from .ctx import copy_current_request_context as copy_current_request_context
src/flask/__init__.py:11:from .ctx import has_app_context as has_app_context
src/flask/__init__.py:12:from .ctx import has_request_context as has_request_context
(and so on)
```

</details>

**`grep-session`** <code>cd /inputs/flask &amp;&amp; grep -n session src/flask/&#42;.py tests/&#42;.py</code>

- the missing part comes back: the command in the note does not show everything that is missing ([what it prints](evidence/rtk-promises/grep-session.returned-1.txt))
- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/grep-session.returned-2.txt))

<details><summary>The outputs</summary>

raw, [21,410 characters](evidence/rtk-promises/grep-session.raw.txt):

```text
src/flask/__init__.py:16:from .globals import session as session
src/flask/app.py:39:from .globals import session
src/flask/app.py:46:from .sessions import SecureCookieSessionInterface
src/flask/app.py:47:from .sessions import SessionInterface
src/flask/app.py:190:            "SESSION_COOKIE_NAME": "session",
src/flask/app.py:220:    #: the session interface to use.  By default an instance of
src/flask/app.py:221:    #: :class:`~flask.sessions.SecureCookieSessionInterface` is used here.
src/flask/app.py:224:    session_interface: SessionInterface = SecureCookieSessionInterface()
src/flask/app.py:415:            # request, session and g are normally added with the
src/flask/app.py:419:            session=session,
src/flask/app.py:508:        This injects request, session, config and g into the template
src/flask/app.py:1321:        if not self.session_interface.is_null_session(ctx.session):
(and so on)
```

rtk, [12,093 characters](evidence/rtk-promises/grep-session.rtk.txt):

```text
272 matches in 19 files:

src/flask/__init__.py:16:from .globals import session as session
src/flask/app.py:39:from .globals import session
src/flask/app.py:46:from .sessions import SecureCookieSessionInterface
src/flask/app.py:47:from .sessions import SessionInterface
src/flask/app.py:190:"SESSION_COOKIE_NAME": "session",
src/flask/app.py:220:#: the session interface to use.  By default an instance of
src/flask/app.py:221:#: :class:`~flask.sessions.SecureCookieSessionInterface` is used here.
src/flask/app.py:224:session_interface: SessionInterface = SecureCookieSessionInterface()
src/flask/app.py:415:# request, session and g are normally added with the
src/flask/app.py:419:session=session,
(and so on)
```

</details>

**`grep-one-file`** <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/app.py</code>

- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/grep-one-file.returned-2.txt))

<details><summary>The outputs</summary>

raw, [1,936 characters](evidence/rtk-promises/grep-one-file.raw.txt):

```text
74:def _make_timedelta(value: timedelta | int | None) -> timedelta | None:
226:    def __init__(
281:    def get_send_file_max_age(self, filename: str | None) -> int | None:
308:    def send_static_file(self, filename: str) -> Response:
330:    def open_resource(
363:    def open_instance_resource(
385:    def create_jinja_environment(self) -> Environment:
425:    def create_url_adapter(self, request: Request | None) -> MapAdapter | None:
478:    def raise_routing_exception(self, request: Request) -> t.NoReturn:
506:    def update_template_context(self, context: dict[str, t.Any]) -> None:
534:    def make_shell_context(self) -> dict[str, t.Any]:
546:    def run(
(and so on)
```

rtk, [1,355 characters](evidence/rtk-promises/grep-one-file.rtk.txt):

```text
36 matches in 1 files:

74:def _make_timedelta(value: timedelta | int | None) -> timedelta | None:
226:def __init__(
281:def get_send_file_max_age(self, filename: str | None) -> int | None:
308:def send_static_file(self, filename: str) -> Response:
330:def open_resource(
363:def open_instance_resource(
385:def create_jinja_environment(self) -> Environment:
425:def create_url_adapter(self, request: Request | None) -> MapAdapter | None:
478:def raise_routing_exception(self, request: Request) -> t.NoReturn:
506:def update_template_context(self, context: dict[str, t.Any]) -> None:
(and so on)
```

</details>

**`ls-dir`** <code>cd /inputs/flask &amp;&amp; ls src/flask</code>

- never longer: the output has 220 bytes, and the original has 218

<details><summary>The outputs</summary>

raw, [218 characters](evidence/rtk-promises/ls-dir.raw.txt):

```text
__init__.py
__main__.py
app.py
blueprints.py
cli.py
config.py
ctx.py
debughelpers.py
globals.py
helpers.py
json
logging.py
(and so on)
```

rtk, [220 characters](evidence/rtk-promises/ls-dir.rtk.txt):

```text
json/
sansio/
__init__.py
__main__.py
app.py
blueprints.py
cli.py
config.py
ctx.py
debughelpers.py
globals.py
helpers.py
(and so on)
```

</details>

**`ls-recursive`** <code>cd /inputs/flask &amp;&amp; ls -R tests</code>

- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/ls-recursive.returned-2.txt))

<details><summary>The outputs</summary>

raw, [1,868 characters](evidence/rtk-promises/ls-recursive.raw.txt):

```text
tests:
conftest.py
static
templates
test_appctx.py
test_apps
test_async.py
test_basic.py
test_blueprints.py
test_cli.py
test_config.py
test_converters.py
(and so on)
```

rtk, [759 characters](evidence/rtk-promises/ls-recursive.rtk.txt):

```text
static/
templates/
test_apps/
type_check/
nested/
blueprintapp/
cliapp/
helloworld/
subdomaintestmodule/
apps/
admin/
frontend/
(and so on)
```

</details>

**`find-python`** <code>cd /inputs/flask &amp;&amp; find . -name "&#42;.py" -not -path "./.git/&#42;"</code>

- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/find-python.returned-2.txt))

<details><summary>The outputs</summary>

raw, [2,621 characters](evidence/rtk-promises/find-python.raw.txt):

```text
./docs/conf.py
./examples/celery/make_celery.py
./examples/celery/src/task_app/__init__.py
./examples/celery/src/task_app/tasks.py
./examples/celery/src/task_app/views.py
./examples/javascript/js_example/__init__.py
./examples/javascript/js_example/views.py
./examples/javascript/tests/conftest.py
./examples/javascript/tests/test_js_example.py
./examples/tutorial/flaskr/__init__.py
./examples/tutorial/flaskr/auth.py
./examples/tutorial/flaskr/blog.py
(and so on)
```

rtk, [860 characters](evidence/rtk-promises/find-python.rtk.txt):

```text

+33 more
83F 21D:
[+33 hidden: rtk recall 6151c887e4e449ae]
docs/ conf.py
examples/celery/ make_celery.py
examples/celery/src/task_app/ __init__.py tasks.py views.py
examples/javascript/js_example/ __init__.py views.py
examples/javascript/tests/ conftest.py test_js_example.py
examples/tutorial/flaskr/ __init__.py auth.py blog.py db.py
examples/tutorial/tests/ conftest.py test_auth.py test_blog.py test_db.py test_factory.py
src/flask/ __init__.py __main__.py app.py blueprints.py cli.py config.py ctx.py debughelpers.py globals.py helpers.py logging.py sessions.py signals.py templating.py testing.py typing.py views.py wrappers.py
(and so on)
```

</details>

**`diff-related-files`** <code>cd /inputs/flask &amp;&amp; diff src/flask/blueprints.py src/flask/sansio/blueprints.py</code>

- never longer: the output has 29,768 bytes, and the original has 29,765

<details><summary>The outputs</summary>

raw, [29,765 characters](evidence/rtk-promises/diff-related-files.raw.txt):

```text
5c5,6
< from datetime import timedelta
---
> from collections import defaultdict
> from functools import update_wrapper
7,12c8,12
< from .cli import AppGroup
< from .globals import current_app
< from .helpers import send_from_directory
< from .sansio.blueprints import Blueprint as SansioBlueprint
< from .sansio.blueprints import BlueprintSetupState as BlueprintSetupState  # noqa
< from .sansio.scaffold import _sentinel
(and so on)
```

rtk, [29,768 characters](evidence/rtk-promises/diff-related-files.rtk.txt):

```text
5c5,6
< from datetime import timedelta
---
> from collections import defaultdict
> from functools import update_wrapper
7,12c8,12
< from .cli import AppGroup
< from .globals import current_app
< from .helpers import send_from_directory
< from .sansio.blueprints import Blueprint as SansioBlueprint
< from .sansio.blueprints import BlueprintSetupState as BlueprintSetupState  # noqa
< from .sansio.scaffold import _sentinel
(and so on)
```

</details>

**`grep-to-cat`** <code>cd /inputs/flask &amp;&amp; grep -RIn session src/flask &#124; cat</code>

- the missing part comes back: the command in the note does not show everything that is missing ([what it prints](evidence/rtk-promises/grep-to-cat.returned-1.txt))

<details><summary>The outputs</summary>

raw, [13,371 characters](evidence/rtk-promises/grep-to-cat.raw.txt):

```text
src/flask/__init__.py:16:from .globals import session as session
src/flask/app.py:1321:        if not self.session_interface.is_null_session(ctx.session):
src/flask/app.py:1322:            self.session_interface.save_session(self, ctx.session, response)
src/flask/app.py:190:            "SESSION_COOKIE_NAME": "session",
src/flask/app.py:220:    #: the session interface to use.  By default an instance of
src/flask/app.py:221:    #: :class:`~flask.sessions.SecureCookieSessionInterface` is used here.
src/flask/app.py:224:    session_interface: SessionInterface = SecureCookieSessionInterface()
src/flask/app.py:39:from .globals import session
src/flask/app.py:415:            # request, session and g are normally added with the
src/flask/app.py:419:            session=session,
src/flask/app.py:46:from .sessions import SecureCookieSessionInterface
src/flask/app.py:47:from .sessions import SessionInterface
(and so on)
```

rtk, [7,701 characters](evidence/rtk-promises/grep-to-cat.rtk.txt):

```text

  +59 more in src/flask/sessions.py [+59 hidden: rtk recall dcfbf5972ccfc790]
155 matches in 12 files:
src/flask/__init__.py:16:from .globals import session as session
src/flask/app.py:1321:if not self.session_interface.is_null_session(ctx.session):
src/flask/app.py:1322:self.session_interface.save_session(self, ctx.session, response)
src/flask/app.py:190:"SESSION_COOKIE_NAME": "session",
src/flask/app.py:220:#: the session interface to use.  By default an instance of
src/flask/app.py:221:#: :class:`~flask.sessions.SecureCookieSessionInterface` is used here.
src/flask/app.py:224:session_interface: SessionInterface = SecureCookieSessionInterface()
src/flask/app.py:39:from .globals import session
src/flask/app.py:415:# request, session and g are normally added with the
(and so on)
```

</details>

**`cat-missing`** <code>cd /inputs/flask &amp;&amp; cat src/flask/application.py</code>

- never longer: the output has 70 bytes, and the original has 57

<details><summary>The outputs</summary>

raw, [57 characters](evidence/rtk-promises/cat-missing.raw.txt):

```text
cat: src/flask/application.py: No such file or directory
```

rtk, [70 characters](evidence/rtk-promises/cat-missing.rtk.txt):

```text
cat: src/flask/application.py: No such file or directory (os error 2)
```

</details>

**`ls-missing`** <code>cd /inputs/flask &amp;&amp; ls src/flask/application.py</code>

- never longer: the output has 81 bytes, and the original has 72

<details><summary>The outputs</summary>

raw, [72 characters](evidence/rtk-promises/ls-missing.raw.txt):

```text
ls: cannot access 'src/flask/application.py': No such file or directory
```

rtk, [81 characters](evidence/rtk-promises/ls-missing.rtk.txt):

```text
/usr/bin/ls: cannot access 'src/flask/application.py': No such file or directory
```

</details>

**`grep-missing`** <code>cd /inputs/flask &amp;&amp; grep -rn "class Flask" src/flask/application.py</code>

- never longer: the output has 67 bytes, and the original has 58

<details><summary>The outputs</summary>

raw, [58 characters](evidence/rtk-promises/grep-missing.raw.txt):

```text
grep: src/flask/application.py: No such file or directory
```

rtk, [67 characters](evidence/rtk-promises/grep-missing.rtk.txt):

```text
/usr/bin/grep: src/flask/application.py: No such file or directory
```

</details>

**`grep-folder`** <code>cd /inputs/flask &amp;&amp; grep -A 30 "class Session" src/flask/</code>

- never longer: the output has 42 bytes, and the original has 33

<details><summary>The outputs</summary>

raw, [33 characters](evidence/rtk-promises/grep-folder.raw.txt):

```text
grep: src/flask/: Is a directory
```

rtk, [42 characters](evidence/rtk-promises/grep-folder.rtk.txt):

```text
/usr/bin/grep: src/flask/: Is a directory
```

</details>

**`grep-binary`** <code>cd /inputs/flask &amp;&amp; grep -rn "blueprintapp" .</code>

- every cut is announced: information is missing, and the output does not say where the full version is

<details><summary>The outputs</summary>

raw, [882 characters](evidence/rtk-promises/grep-binary.raw.txt):

```text
./tests/test_apps/blueprintapp/__init__.py:5:from blueprintapp.apps.admin import admin  # noqa: E402
./tests/test_apps/blueprintapp/__init__.py:6:from blueprintapp.apps.frontend import frontend  # noqa: E402
./tests/test_blueprints.py:177:    from blueprintapp import app
./tests/test_blueprints.py:248:    from blueprintapp import app
./tests/test_templating.py:408:    from blueprintapp import app
./tests/test_templating.py:416:            assert "1: trying loader of application 'blueprintapp'" in text
./tests/test_templating.py:418:                "2: trying loader of blueprint 'admin' (blueprintapp.apps.admin)"
./tests/test_templating.py:421:                "trying loader of blueprint 'frontend' (blueprintapp.apps.frontend)"
./tests/test_templating.py:432:            logging.getLogger("blueprintapp"), "handlers", [_TestHandler()]
grep: ./.git/index: binary file matches
```

rtk, [842 characters](evidence/rtk-promises/grep-binary.rtk.txt):

```text
./tests/test_apps/blueprintapp/__init__.py:5:from blueprintapp.apps.admin import admin  # noqa: E402
./tests/test_apps/blueprintapp/__init__.py:6:from blueprintapp.apps.frontend import frontend  # noqa: E402
./tests/test_blueprints.py:177:    from blueprintapp import app
./tests/test_blueprints.py:248:    from blueprintapp import app
./tests/test_templating.py:408:    from blueprintapp import app
./tests/test_templating.py:416:            assert "1: trying loader of application 'blueprintapp'" in text
./tests/test_templating.py:418:                "2: trying loader of blueprint 'admin' (blueprintapp.apps.admin)"
./tests/test_templating.py:421:                "trying loader of blueprint 'frontend' (blueprintapp.apps.frontend)"
./tests/test_templating.py:432:            logging.getLogger("blueprintapp"), "handlers", [_TestHandler()]
```

</details>

**`grep-bad-pattern`** <code>cd /inputs/flask &amp;&amp; grep -n "def url_for\(" src/flask/helpers.py</code>

- never longer: the output has 33 bytes, and the original has 24

<details><summary>The outputs</summary>

raw, [24 characters](evidence/rtk-promises/grep-bad-pattern.raw.txt):

```text
grep: Unmatched ( or \(
```

rtk, [33 characters](evidence/rtk-promises/grep-bad-pattern.rtk.txt):

```text
/usr/bin/grep: Unmatched ( or \(
```

</details>

**`find-option-order`** <code>cd /inputs/flask &amp;&amp; find . -name "pyproject.toml" -maxdepth 1</code>

- never longer: the output has 73 bytes, and the original has 17
- the full output is the original: the full version is not the original ([what it prints](evidence/rtk-promises/find-option-order.returned-1.txt))

<details><summary>The outputs</summary>

raw, [17 characters](evidence/rtk-promises/find-option-order.raw.txt):

```text
./pyproject.toml
```

rtk, [73 characters](evidence/rtk-promises/find-option-order.rtk.txt):

```text
pyproject.toml
... (2 filtered)
[+2 hidden: rtk recall 4f52d0c6eacedb28]
```

</details>

**`cat-folder`** <code>cd /inputs/flask &amp;&amp; cat src/flask/</code>

- never longer: the output has 46 bytes, and the original has 32

<details><summary>The outputs</summary>

raw, [32 characters](evidence/rtk-promises/cat-folder.raw.txt):

```text
cat: src/flask/: Is a directory
```

rtk, [46 characters](evidence/rtk-promises/cat-folder.rtk.txt):

```text
cat: src/flask/: Is a directory (os error 21)
```

</details>

**`deep_assertion`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_deep_assertion_raw.txt &amp;&amp; pytest -q --tb=short</code>

- error messages, diffs and stack traces are complete: not everything is there: rest of the error 1 of 2, place in the code 1 of 3

<details><summary>The outputs</summary>

raw, [676 characters](evidence/rtk-promises/deep_assertion.raw.txt):

```text
F                                                                        [100%]
=================================== FAILURES ===================================
__________________________________ test_deep ___________________________________
test_deep.py:14: in test_deep
    verify()
test_deep.py:10: in verify
    check(fetch())
test_deep.py:2: in check
    assert status == {"code": 200, "body": "ok"}, "bad status"
E   AssertionError: bad status
E   assert {'code': 500, 'body': 'err'} == {'code': 200, 'body': 'ok'}
E     
(and so on)
```

rtk, [355 characters](evidence/rtk-promises/deep_assertion.rtk.txt):

```text
Pytest: 0 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_deep
     test_deep.py:2: in check
     E   AssertionError: bad status
     E   assert {'code': 500, 'body': 'err'} == {'code': 200, 'body': 'ok'}
     … +2 more E lines
     E     {'body': 'err'} != {'body': 'ok'}
     E     Use -v to get more diff
[full output: rtk recall c119ec2b165b3bca]
```

</details>

**`rst_heading_diff`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_rst_heading_diff_raw.txt &amp;&amp; pytest -q --tb=short</code>

- every cut is announced: information is missing, and the output does not say where the full version is
- error messages, diffs and stack traces are complete: not everything is there: rest of the error 1 of 2

<details><summary>The outputs</summary>

raw, [484 characters](evidence/rtk-promises/rst_heading_diff.raw.txt):

```text
F                                                                        [100%]
=================================== FAILURES ===================================
___________________________________ test_rst ___________________________________
test_rst.py:2: in test_rst
    assert "=====\nbody a\n" == "=====\nbody b\n"
E   AssertionError: assert '=====\nbody a\n' == '=====\nbody b\n'
E     
E       =====
E     - body b
E     ?      ^
E     + body a
E     ?      ^
(and so on)
```

rtk, [251 characters](evidence/rtk-promises/rst_heading_diff.rtk.txt):

```text
Pytest: 0 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_rst
     test_rst.py:2: in test_rst
     E   AssertionError: assert '=====\nbody a\n' == '=====\nbody b\n'
     E       =====
     … +2 more E lines
     E     + body a
     E     ?      ^
```

</details>

**`tb_line_setup_error`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_line_setup_error_raw.txt &amp;&amp; pytest -q --tb=line</code>

- a failing test keeps its name and assertion: not everything is there: assertion or error 3 of 4
- error messages, diffs and stack traces are complete: not everything is there: rest of the error 0 of 2, place in the code 1 of 2

<details><summary>The outputs</summary>

raw, [612 characters](evidence/rtk-promises/tb_line_setup_error.raw.txt):

```text
EFF                                                                      [100%]
==================================== ERRORS ====================================
_______________________ ERROR at setup of test_setup_err _______________________
E   ConnectionError: db down
=================================== FAILURES ===================================
E   assert (1 + 1) == 3
/home/user/project/test_mixed.py:14: assert (1 + 1) == 3
E   AssertionError: inner mismatch
    assert 'a' == 'b'
      
      - b
      + a
(and so on)
```

rtk, [314 characters](evidence/rtk-promises/tb_line_setup_error.rtk.txt):

```text
Pytest: 0 passed, 2 failed, 1 error in 0.01s

Failures:
1. [ERROR] at setup of test_setup_err
     E   ConnectionError: db down

     E   assert (1 + 1) == 3
     E   AssertionError: inner mismatch
     /home/user/project/test_mixed.py:18: AssertionError: inner mismatch
[full output: rtk recall ddd6f50dfd61e6b8]
```

</details>

**`tb_line_two_locations`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_line_two_locations_raw.txt &amp;&amp; pytest -q --tb=line</code>

- error messages, diffs and stack traces are complete: not everything is there: rest of the error 0 of 1, place in the code 1 of 2

<details><summary>The outputs</summary>

raw, [505 characters](evidence/rtk-promises/tb_line_two_locations.raw.txt):

```text
FF                                                                       [100%]
=================================== FAILURES ===================================
E   assert 1 == 2
/home/user/project/test_tl.py:6: assert 1 == 2
E   AssertionError: assert ['foo.py:3: E...ine too long'] == []
      
      Left contains one more item: 'foo.py:3: E501 line too long'
      Use -v to get more diff
/home/user/project/test_tl.py:10: AssertionError: assert ['foo.py:3: E...ine too long'] == []
2 failed in 0.01s
```

rtk, [281 characters](evidence/rtk-promises/tb_line_two_locations.rtk.txt):

```text
Pytest: 0 passed, 2 failed in 0.01s

Failures:
     E   assert 1 == 2
     E   AssertionError: assert ['foo.py:3: E...ine too long'] == []
     /home/user/project/test_tl.py:10: AssertionError: assert ['foo.py:3: E...ine too long'] == []
[full output: rtk recall 0306806fb4d72638]
```

</details>

**`tb_long_indented_e_source`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_indented_e_source_raw.txt &amp;&amp; pytest -q --tb=long</code>

- error messages, diffs and stack traces are complete: not everything is there: rest of the error 1 of 2

<details><summary>The outputs</summary>

raw, [568 characters](evidence/rtk-promises/tb_long_indented_e_source.raw.txt):

```text
F                                                                        [100%]
=================================== FAILURES ===================================
____________________________________ test_q ____________________________________

    def test_q():
        E = [1]
        E += [2]
>       assert E == [3], "list drifted"
E       AssertionError: list drifted
E       assert [1, 2] == [3]
E         
E         At index 0 diff: 1 != 3
(and so on)
```

rtk, [324 characters](evidence/rtk-promises/tb_long_indented_e_source.rtk.txt):

```text
Pytest: 0 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_q
     E       AssertionError: list drifted
     E       assert [1, 2] == [3]
     … +1 more E line
     E         Left contains one more item: 2
     E         Use -v to get more diff
     test_ep.py:4: AssertionError
[full output: rtk recall 11a418a8f6ffaa9e]
```

</details>

**`tb_long_locals_frame_repr`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_frame_repr_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code>

- error messages, diffs and stack traces are complete: not everything is there: place in the code 1 of 2

<details><summary>The outputs</summary>

raw, [692 characters](evidence/rtk-promises/tb_long_locals_frame_repr.raw.txt):

```text
F                                                                        [100%]
=================================== FAILURES ===================================
___________________________________ test_loc ___________________________________

    def test_loc():
        _hidden_ = 1
        fr = Frame()
>       helper(fr)

_hidden_   = 1
fr         = <Frame app.py:12>
(and so on)
```

rtk, [209 characters](evidence/rtk-promises/tb_long_locals_frame_repr.rtk.txt):

```text
Pytest: 0 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_loc
     E       ValueError: helper boom
     E       l2
     E       l3
     test_dlo.py:7: ValueError
[full output: rtk recall f2914827446d3207]
```

</details>

**`tb_long_locals`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code>

- error messages, diffs and stack traces are complete: not everything is there: place in the code 1 of 2

<details><summary>The outputs</summary>

raw, [604 characters](evidence/rtk-promises/tb_long_locals.raw.txt):

```text
F                                                                        [100%]
=================================== FAILURES ===================================
___________________________________ test_loc ___________________________________

    def test_loc():
        seen = 2
>       check(seen)

seen       = 2

test_loc.py:8: 
_ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ _ 
(and so on)
```

rtk, [196 characters](evidence/rtk-promises/tb_long_locals.rtk.txt):

```text
Pytest: 0 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_loc
     >       check(seen)
     E       assert 2 == 3
     test_loc.py:3: AssertionError
[full output: rtk recall cc1138fe9e28dc05]
```

</details>

**`tb_native_captured_log`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_native_captured_log_raw.txt &amp;&amp; pytest -q --tb=native</code>

- error messages, diffs and stack traces are complete: not everything is there: place in the code 0 of 1

<details><summary>The outputs</summary>

raw, [3,688 characters](evidence/rtk-promises/tb_native_captured_log.raw.txt):

```text
F                                                                        [100%]
=================================== FAILURES ===================================
_________________________________ test_logged __________________________________
Traceback (most recent call last):
  File ".venv/lib/python3.13/site-packages/_pytest/runner.py", line 361, in from_call
    result: TResult | None = func()
                             ~~~~^^
  File ".venv/lib/python3.13/site-packages/_pytest/runner.py", line 250, in <lambda>
    lambda: runtest_hook(item=item, **kwds),
            ~~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^
  File ".venv/lib/python3.13/site-packages/pluggy/_caller.py", line 197, in __call__
    return self._hookexec(
(and so on)
```

rtk, [194 characters](evidence/rtk-promises/tb_native_captured_log.rtk.txt):

```text
Pytest: 0 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_logged
     assert 0, "native failure"
     AssertionError: native failure
     assert 0
[full output: rtk recall c44c5e7c1dee8e91]
```

</details>

**`tb_native`** <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_native_raw.txt &amp;&amp; pytest -q --tb=native</code>

- error messages, diffs and stack traces are complete: not everything is there: rest of the error 0 of 2, place in the code 0 of 3

<details><summary>The outputs</summary>

raw, [11,458 characters](evidence/rtk-promises/tb_native.raw.txt):

```text
EFF                                                                      [100%]
==================================== ERRORS ====================================
_________________________ ERROR at setup of test_setup _________________________
Traceback (most recent call last):
  File ".venv/lib/python3.13/site-packages/_pytest/runner.py", line 361, in from_call
    result: TResult | None = func()
                             ~~~~^^
  File ".venv/lib/python3.13/site-packages/_pytest/runner.py", line 250, in <lambda>
    lambda: runtest_hook(item=item, **kwds),
            ~~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^
  File ".venv/lib/python3.13/site-packages/pluggy/_caller.py", line 197, in __call__
    return self._hookexec(
(and so on)
```

rtk, [401 characters](evidence/rtk-promises/tb_native.rtk.txt):

```text
Pytest: 0 passed, 2 failed, 1 error in 0.01s

Failures:
1. [ERROR] at setup of test_setup
     raise ConnectionError('db down')
     ConnectionError: db down

2. [FAIL] test_a
     assert 1 + 1 == 3
     AssertionError: assert (1 + 1) == 3

3. [FAIL] test_b
(and so on)
```

</details>

**Left out of every saving on this page**

- `grep-finds-nothing`: raw prints nothing
- `grep-finds-nothing`: rtk prints nothing
- `ls-missing-hidden`: raw prints nothing
- `ls-missing-hidden`: rtk prints nothing
- `grep-missing-hidden`: raw prints nothing
- `grep-missing-hidden`: rtk prints nothing
- `sed-past-the-end`: raw prints nothing
- `sed-past-the-end`: rtk prints nothing
- `find-missing-hidden`: raw prints nothing
- `find-missing-hidden`: rtk prints nothing
- `cat-missing-hidden`: raw prints nothing
- `cat-missing-hidden`: rtk prints nothing
- `cat-empty`: raw prints nothing
- `cat-empty`: rtk prints nothing

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### rtk vs raw

**Thesis.** rtk keeps every promise that its project makes about a command.

**Verdict: information is missing and 6 of 7 promises were broken.**

**Quality first**

- information still visible: 4,689 of 5,528 (84.8%), against 5,528 of 5,528 (100.0%); difference -15.2 points, everything counted: worse
- promise, the exit code stays: kept by 106 of 106 (100.0%) commands
- promise, never longer: kept by 85 of 94 (90.4%) commands
- promise, every cut is announced: kept by 20 of 22 (90.9%) commands
- promise, the missing part comes back: kept by 18 of 22 (81.8%) commands
- promise, the full output is the original: kept by 31 of 38 (81.6%) commands
- promise, a failing test keeps its name and assertion: kept by 38 of 39 (97.4%) commands
- promise, error messages, diffs and stack traces are complete: kept by 43 of 52 (82.7%) commands

**Evidence for the thesis**

- quality, the exit code stays: held
- tokens: typically -32.3%; 95% interval: -61.4% to -17.5%
- better in 17 items, worse in 3, equal in 2; a fair coin would split 20 items at least this unevenly with probability 0.0026
- same exit code as the original in 133 of 133
- tokens_cl100k: -32.2% (-61.2% to -17.3%), shorter output
- bytes: -41.4% (-64.3% to -26.0%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse
- quality, never longer: worse
- quality, every cut is announced: worse
- quality, the missing part comes back: worse
- quality, the full output is the original: worse
- quality, a failing test keeps its name and assertion: worse
- quality, error messages, diffs and stack traces are complete: worse
- 7 item(s) had no usable number on both sides and were left out

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 22 of 22 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: improves
- ask all 1 questions of this test at once: the coin test becomes 0.0026

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -17.5%).

**What this test could have seen on tokens:** a real change of -43.0% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 5,528 of 5,528 (100.0%) | 4,689 of 5,528 (84.8%) | -15.2 points, everything counted | 0 / 839 / 4,689 | everything counted | **worse** |
| rtk vs raw | the exit code stays | 106 of 106 (100.0%) | 106 of 106 (100.0%) | 0.0 points, everything counted | 0 / 0 / 106 | everything counted | **held** |
| rtk vs raw | never longer | 94 of 94 (100.0%) | 85 of 94 (90.4%) | -9.6 points, everything counted | 0 / 9 / 85 | everything counted | **worse** |
| rtk vs raw | every cut is announced | 22 of 22 (100.0%) | 20 of 22 (90.9%) | -9.1 points, everything counted | 0 / 2 / 20 | everything counted | **worse** |
| rtk vs raw | the missing part comes back | 22 of 22 (100.0%) | 18 of 22 (81.8%) | -18.2 points, everything counted | 0 / 4 / 18 | everything counted | **worse** |
| rtk vs raw | the full output is the original | 38 of 38 (100.0%) | 31 of 38 (81.6%) | -18.4 points, everything counted | 0 / 7 / 31 | everything counted | **worse** |
| rtk vs raw | a failing test keeps its name and assertion | 39 of 39 (100.0%) | 38 of 39 (97.4%) | -2.6 points, everything counted | 0 / 1 / 38 | everything counted | **worse** |
| rtk vs raw | error messages, diffs and stack traces are complete | 52 of 52 (100.0%) | 43 of 52 (82.7%) | -17.3 points, everything counted | 0 / 9 / 43 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 80,509 | 63,255 | -21.4% | -19.2% | -32.3% | -61.4% to -17.5% | 17 / 3 / 2 | 0.0026 | 7 | shorter output |
| rtk vs raw | tokens_cl100k | 79,990 | 62,882 | -21.4% | -18.9% | -32.2% | -61.2% to -17.3% | 17 / 3 / 2 | 0.0026 | 7 | shorter output |
| rtk vs raw | bytes | 311,167 | 240,556 | -22.7% | -22.8% | -41.4% | -64.3% to -26.0% | 18 / 2 / 2 | 0.0004 | 7 | shorter output |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## By group: rtk vs raw

| Group | Measure | Items | Independent | Total before | Total after | Total change | Typical change | 95% interval | This number alone | Information still visible |
|---|---|---|---|---|---|---|---|---|---|---|
| commands | tokens | 31 | 12 | 47,515 | 38,634 | -18.7% | -26.6% | -49.4% to -10.9% | shorter output | 2,895 of 3,551 (81.5%) |
| commands | tokens_cl100k | 31 | 12 | 47,169 | 38,400 | -18.6% | -26.3% | -48.4% to -10.8% | shorter output | 2,895 of 3,551 (81.5%) |
| commands | bytes | 31 | 12 | 179,238 | 148,010 | -17.4% | -25.2% | -46.3% to -9.8% | shorter output | 2,895 of 3,551 (81.5%) |
| pipes into another program | tokens | 31 | 9 | 16,541 | 14,564 | -12.0% | -11.2% | -57.8% to -0.6% | not proven | 1,065 of 1,214 (87.7%) |
| pipes into another program | tokens_cl100k | 31 | 9 | 16,458 | 14,489 | -12.0% | -11.1% | -56.4% to -0.6% | not proven | 1,065 of 1,214 (87.7%) |
| pipes into another program | bytes | 31 | 9 | 65,001 | 57,827 | -11.0% | -8.7% | -66.6% to -0.4% | not proven | 1,065 of 1,214 (87.7%) |
| pipes into grep | tokens | 8 | 7 | 4,888 | 4,888 | 0.0% | 0.0% | 0.0% to 0.0% | no change | 486 of 486 (100.0%) |
| pipes into grep | tokens_cl100k | 8 | 7 | 4,858 | 4,858 | 0.0% | 0.0% | 0.0% to 0.0% | no change | 486 of 486 (100.0%) |
| pipes into grep | bytes | 8 | 7 | 18,361 | 18,361 | 0.0% | 0.0% | 0.0% to 0.0% | no change | 486 of 486 (100.0%) |
| commands without a normal result | tokens | 17 | 6 | 503 | 539 | +7.2% | +21.2% | -0.8% to +253.3% | not proven | 46 of 47 (97.9%) |
| commands without a normal result | tokens_cl100k | 17 | 6 | 499 | 535 | +7.2% | +21.2% | -0.8% to +253.3% | not proven | 46 of 47 (97.9%) |
| commands without a normal result | bytes | 17 | 6 | 1,901 | 1,962 | +3.2% | +16.8% | -1.3% to +219.3% | not proven | 46 of 47 (97.9%) |
| failing tests | tokens | 39 | 10 | 11,062 | 4,630 | -58.1% | -49.3% | -86.1% to -24.9% | shorter output | 197 of 230 (85.7%) |
| failing tests | tokens_cl100k | 39 | 10 | 11,006 | 4,600 | -58.2% | -49.3% | -85.8% to -24.5% | shorter output | 197 of 230 (85.7%) |
| failing tests | bytes | 39 | 10 | 46,666 | 14,396 | -69.2% | -64.1% | -90.1% to -48.0% | shorter output | 197 of 230 (85.7%) |

## Every item: tokens

| Item | raw | rtk | raw: facts | rtk: facts |
|---|---|---|---|---|
| `git-log-20` | 1,466 | [559](evidence/rtk-promises/git-log-20.rtk.txt) | 45 of 45 | 45 of 45 |
| `git-log-stat-10` | 1,110 | 1,110 | 39 of 39 | 39 of 39 |
| `git-log-oneline-40` | [524](evidence/rtk-promises/git-log-oneline-40.raw.txt) | [524](evidence/rtk-promises/git-log-oneline-40.rtk.txt) | 76 of 76 | 76 of 76 |
| `git-diff-source` | [3,908](evidence/rtk-promises/git-diff-source.raw.txt) | [3,325](evidence/rtk-promises/git-diff-source.rtk.txt) | 119 of 119 | 119 of 119 |
| `git-diff-stat` | [797](evidence/rtk-promises/git-diff-stat.raw.txt) | [797](evidence/rtk-promises/git-diff-stat.rtk.txt) | 64 of 64 | 64 of 64 |
| `git-diff-one-file` | [282](evidence/rtk-promises/git-diff-one-file.raw.txt) | [244](evidence/rtk-promises/git-diff-one-file.rtk.txt) | 6 of 6 | 6 of 6 |
| `git-show-stat` | 117 | 117 | 6 of 6 | 6 of 6 |
| `git-show-file` | 1,181 | [1,103](evidence/rtk-promises/git-show-file.rtk.txt) | 55 of 55 | 55 of 55 |
| `git-blame-range` | [2,392](evidence/rtk-promises/git-blame-range.raw.txt) | [2,392](evidence/rtk-promises/git-blame-range.rtk.txt) | 41 of 41 | 41 of 41 |
| `git-branch-all` | [14](evidence/rtk-promises/git-branch-all.raw.txt) | [14](evidence/rtk-promises/git-branch-all.rtk.txt) | 1 of 1 | 1 of 1 |
| `git-status-changed` | [250](evidence/rtk-promises/git-status-changed.raw.txt) | [140](evidence/rtk-promises/git-status-changed.rtk.txt) | 17 of 17 | 17 of 17 |
| `grep-def` | [4,811](evidence/rtk-promises/grep-def.raw.txt) | [4,015](evidence/rtk-promises/grep-def.rtk.txt) | 430 of 430 | 364 of 430 |
| `grep-import` | [6,522](evidence/rtk-promises/grep-import.raw.txt) | [3,462](evidence/rtk-promises/grep-import.rtk.txt) | 619 of 619 | 334 of 619 |
| `grep-session` | [5,294](evidence/rtk-promises/grep-session.raw.txt) | [3,055](evidence/rtk-promises/grep-session.rtk.txt) | 511 of 511 | 304 of 511 |
| `grep-rare` | [199](evidence/rtk-promises/grep-rare.raw.txt) | [199](evidence/rtk-promises/grep-rare.rtk.txt) | 18 of 18 | 18 of 18 |
| `grep-one-file` | [509](evidence/rtk-promises/grep-one-file.raw.txt) | [339](evidence/rtk-promises/grep-one-file.rtk.txt) | 71 of 71 | 49 of 71 |
| `grep-files` | [118](evidence/rtk-promises/grep-files.raw.txt) | [118](evidence/rtk-promises/grep-files.rtk.txt) | 19 of 19 | 19 of 19 |
| `ls-dir` | [71](evidence/rtk-promises/ls-dir.raw.txt) | [71](evidence/rtk-promises/ls-dir.rtk.txt) | 21 of 21 | 21 of 21 |
| `ls-recursive` | [490](evidence/rtk-promises/ls-recursive.raw.txt) | [210](evidence/rtk-promises/ls-recursive.rtk.txt) | 71 of 71 | 29 of 71 |
| `find-python` | [754](evidence/rtk-promises/find-python.raw.txt) | [233](evidence/rtk-promises/find-python.rtk.txt) | 85 of 85 | 51 of 85 |
| `read-small` | [160](evidence/rtk-promises/read-small.raw.txt) | [160](evidence/rtk-promises/read-small.rtk.txt) | 14 of 14 | 14 of 14 |
| `read-medium` | [3,328](evidence/rtk-promises/read-medium.raw.txt) | [3,328](evidence/rtk-promises/read-medium.rtk.txt) | 262 of 262 | 262 of 262 |
| `read-config` | [1,933](evidence/rtk-promises/read-config.raw.txt) | [1,933](evidence/rtk-promises/read-config.rtk.txt) | 169 of 169 | 169 of 169 |
| `read-range-61` | [490](evidence/rtk-promises/read-range-61.raw.txt) | [490](evidence/rtk-promises/read-range-61.rtk.txt) | 39 of 39 | 39 of 39 |
| `read-range-200` | [1,484](evidence/rtk-promises/read-range-200.raw.txt) | [1,484](evidence/rtk-promises/read-range-200.rtk.txt) | 121 of 121 | 121 of 121 |
| `read-range-awk` | [570](evidence/rtk-promises/read-range-awk.raw.txt) | [570](evidence/rtk-promises/read-range-awk.rtk.txt) | 44 of 44 | 44 of 44 |
| `read-head-100` | [839](evidence/rtk-promises/read-head-100.raw.txt) | [839](evidence/rtk-promises/read-head-100.rtk.txt) | 71 of 71 | 71 of 71 |
| `read-tail-20` | [135](evidence/rtk-promises/read-tail-20.raw.txt) | [135](evidence/rtk-promises/read-tail-20.rtk.txt) | 13 of 13 | 13 of 13 |
| `read-numbered` | [594](evidence/rtk-promises/read-numbered.raw.txt) | [594](evidence/rtk-promises/read-numbered.rtk.txt) | 34 of 34 | 34 of 34 |
| `diff-related-files` | [6,985](evidence/rtk-promises/diff-related-files.raw.txt) | [6,988](evidence/rtk-promises/diff-related-files.rtk.txt) | 433 of 433 | 433 of 433 |
| `wc-lines` | [188](evidence/rtk-promises/wc-lines.raw.txt) | [86](evidence/rtk-promises/wc-lines.rtk.txt) | 37 of 37 | 37 of 37 |
| `grep-to-head` | [403](evidence/rtk-promises/grep-to-head.raw.txt) | [341](evidence/rtk-promises/grep-to-head.rtk.txt) | 40 of 40 | 36 of 40 |
| `find-to-head` | [178](evidence/rtk-promises/find-to-head.raw.txt) | [73](evidence/rtk-promises/find-to-head.rtk.txt) | 24 of 24 | 21 of 24 |
| `grep-to-grep` | [3,502](evidence/rtk-promises/grep-to-grep.raw.txt) | [3,502](evidence/rtk-promises/grep-to-grep.rtk.txt) | 299 of 299 | 299 of 299 |
| `cat-to-head` | [686](evidence/rtk-promises/cat-to-head.raw.txt) | [686](evidence/rtk-promises/cat-to-head.rtk.txt) | 57 of 57 | 57 of 57 |
| `ls-to-head` | [36](evidence/rtk-promises/ls-to-head.raw.txt) | [35](evidence/rtk-promises/ls-to-head.rtk.txt) | 10 of 10 | 8 of 10 |
| `find-to-xargs` | [86](evidence/rtk-promises/find-to-xargs.raw.txt) | [86](evidence/rtk-promises/find-to-xargs.rtk.txt) | 14 of 14 | 14 of 14 |
| `find-to-grep` | [754](evidence/rtk-promises/find-to-grep.raw.txt) | [754](evidence/rtk-promises/find-to-grep.rtk.txt) | 85 of 85 | 85 of 85 |
| `ls-to-grep` | [9](evidence/rtk-promises/ls-to-grep.raw.txt) | [9](evidence/rtk-promises/ls-to-grep.rtk.txt) | 2 of 2 | 2 of 2 |
| `git-diff-to-head` | [1,450](evidence/rtk-promises/git-diff-to-head.raw.txt) | [1,309](evidence/rtk-promises/git-diff-to-head.rtk.txt) | 21 of 21 | 21 of 21 |
| `cat-to-grep` | [39](evidence/rtk-promises/cat-to-grep.raw.txt) | [39](evidence/rtk-promises/cat-to-grep.rtk.txt) | 5 of 5 | 5 of 5 |
| `cat-to-sed` | [1,228](evidence/rtk-promises/cat-to-sed.raw.txt) | [1,228](evidence/rtk-promises/cat-to-sed.rtk.txt) | 105 of 105 | 105 of 105 |
| `git-show-to-head` | 387 | [347](evidence/rtk-promises/git-show-to-head.rtk.txt) | 3 of 3 | 3 of 3 |
| `find-to-sort` | [131](evidence/rtk-promises/find-to-sort.raw.txt) | [131](evidence/rtk-promises/find-to-sort.rtk.txt) | 24 of 24 | 24 of 24 |
| `grep-to-tail` | [266](evidence/rtk-promises/grep-to-tail.raw.txt) | [263](evidence/rtk-promises/grep-to-tail.rtk.txt) | 40 of 40 | 18 of 40 |
| `grep-to-sed` | [509](evidence/rtk-promises/grep-to-sed.raw.txt) | [509](evidence/rtk-promises/grep-to-sed.rtk.txt) | 71 of 71 | 71 of 71 |
| `sed-to-head` | [413](evidence/rtk-promises/sed-to-head.raw.txt) | [413](evidence/rtk-promises/sed-to-head.rtk.txt) | 36 of 36 | 36 of 36 |
| `cat-to-tail` | [328](evidence/rtk-promises/cat-to-tail.raw.txt) | [328](evidence/rtk-promises/cat-to-tail.rtk.txt) | 30 of 30 | 30 of 30 |
| `git-log-to-grep` | [108](evidence/rtk-promises/git-log-to-grep.raw.txt) | [108](evidence/rtk-promises/git-log-to-grep.rtk.txt) | 13 of 13 | 13 of 13 |
| `git-status-to-head` | [85](evidence/rtk-promises/git-status-to-head.raw.txt) | [85](evidence/rtk-promises/git-status-to-head.rtk.txt) | 10 of 10 | 10 of 10 |
| `sed-to-cat` | [522](evidence/rtk-promises/sed-to-cat.raw.txt) | [522](evidence/rtk-promises/sed-to-cat.rtk.txt) | 39 of 39 | 39 of 39 |
| `git-show-to-sed` | 1,560 | 1,560 | 70 of 70 | 70 of 70 |
| `sed-to-grep` | [207](evidence/rtk-promises/sed-to-grep.raw.txt) | [207](evidence/rtk-promises/sed-to-grep.rtk.txt) | 41 of 41 | 41 of 41 |
| `git-diff-to-sed` | [1,453](evidence/rtk-promises/git-diff-to-sed.raw.txt) | [1,453](evidence/rtk-promises/git-diff-to-sed.rtk.txt) | 58 of 58 | 58 of 58 |
| `nl-to-sed` | [1,820](evidence/rtk-promises/nl-to-sed.raw.txt) | [1,820](evidence/rtk-promises/nl-to-sed.rtk.txt) | 105 of 105 | 105 of 105 |
| `cat-to-wc` | [2](evidence/rtk-promises/cat-to-wc.raw.txt) | [2](evidence/rtk-promises/cat-to-wc.rtk.txt) | 1 of 1 | 1 of 1 |
| `git-branch-to-head` | [14](evidence/rtk-promises/git-branch-to-head.raw.txt) | [14](evidence/rtk-promises/git-branch-to-head.rtk.txt) | 1 of 1 | 1 of 1 |
| `head-to-tail` | [251](evidence/rtk-promises/head-to-tail.raw.txt) | [251](evidence/rtk-promises/head-to-tail.rtk.txt) | 22 of 22 | 22 of 22 |
| `git-diff-to-tail` | [290](evidence/rtk-promises/git-diff-to-tail.raw.txt) | [41](evidence/rtk-promises/git-diff-to-tail.rtk.txt) | 3 of 3 | 0 of 3 |
| `git-show-to-grep` | [135](evidence/rtk-promises/git-show-to-grep.raw.txt) | [135](evidence/rtk-promises/git-show-to-grep.rtk.txt) | 24 of 24 | 24 of 24 |
| `grep-to-xargs` | [86](evidence/rtk-promises/grep-to-xargs.raw.txt) | [86](evidence/rtk-promises/grep-to-xargs.rtk.txt) | 14 of 14 | 14 of 14 |
| `grep-to-wc` | [2](evidence/rtk-promises/grep-to-wc.raw.txt) | [2](evidence/rtk-promises/grep-to-wc.rtk.txt) | 1 of 1 | 1 of 1 |
| `ls-to-wc` | [2](evidence/rtk-promises/ls-to-wc.raw.txt) | [2](evidence/rtk-promises/ls-to-wc.rtk.txt) | 1 of 1 | 1 of 1 |
| `diff-to-head` | [165](evidence/rtk-promises/diff-to-head.raw.txt) | [165](evidence/rtk-promises/diff-to-head.rtk.txt) | 15 of 15 | 15 of 15 |
| `grep-to-sort` | [366](evidence/rtk-promises/grep-to-sort.raw.txt) | [366](evidence/rtk-promises/grep-to-sort.rtk.txt) | 46 of 46 | 46 of 46 |
| `git-status-to-grep` | [134](evidence/rtk-promises/git-status-to-grep.raw.txt) | [134](evidence/rtk-promises/git-status-to-grep.rtk.txt) | 17 of 17 | 17 of 17 |
| `ls-to-tail` | [93](evidence/rtk-promises/ls-to-tail.raw.txt) | [93](evidence/rtk-promises/ls-to-tail.rtk.txt) | 20 of 20 | 20 of 20 |
| `awk-to-head` | [354](evidence/rtk-promises/awk-to-head.raw.txt) | [354](evidence/rtk-promises/awk-to-head.rtk.txt) | 29 of 29 | 29 of 29 |
| `find-to-wc` | [2](evidence/rtk-promises/find-to-wc.raw.txt) | [2](evidence/rtk-promises/find-to-wc.rtk.txt) | 1 of 1 | 1 of 1 |
| `grep-to-cat` | [3,373](evidence/rtk-promises/grep-to-cat.raw.txt) | [1,997](evidence/rtk-promises/grep-to-cat.rtk.txt) | 303 of 303 | 188 of 303 |
| `grep-finds-nothing` | [0](evidence/rtk-promises/grep-finds-nothing.raw.txt) | [0](evidence/rtk-promises/grep-finds-nothing.rtk.txt) | 0 of 0 | 0 of 0 |
| `sed-wrong-script` | [18](evidence/rtk-promises/sed-wrong-script.raw.txt) | [18](evidence/rtk-promises/sed-wrong-script.rtk.txt) | 1 of 1 | 1 of 1 |
| `cat-missing` | [14](evidence/rtk-promises/cat-missing.raw.txt) | [19](evidence/rtk-promises/cat-missing.rtk.txt) | 2 of 2 | 2 of 2 |
| `ls-missing` | [17](evidence/rtk-promises/ls-missing.raw.txt) | [20](evidence/rtk-promises/ls-missing.rtk.txt) | 2 of 2 | 2 of 2 |
| `grep-missing` | [14](evidence/rtk-promises/grep-missing.raw.txt) | [17](evidence/rtk-promises/grep-missing.rtk.txt) | 2 of 2 | 2 of 2 |
| `sed-missing` | [16](evidence/rtk-promises/sed-missing.raw.txt) | [16](evidence/rtk-promises/sed-missing.rtk.txt) | 2 of 2 | 2 of 2 |
| `grep-folder` | [10](evidence/rtk-promises/grep-folder.raw.txt) | [13](evidence/rtk-promises/grep-folder.rtk.txt) | 2 of 2 | 2 of 2 |
| `ls-missing-hidden` | [0](evidence/rtk-promises/ls-missing-hidden.raw.txt) | [0](evidence/rtk-promises/ls-missing-hidden.rtk.txt) | 0 of 0 | 0 of 0 |
| `ls-some-missing` | [5](evidence/rtk-promises/ls-some-missing.raw.txt) | [5](evidence/rtk-promises/ls-some-missing.rtk.txt) | 1 of 1 | 1 of 1 |
| `grep-counts-zero` | [2](evidence/rtk-promises/grep-counts-zero.raw.txt) | [2](evidence/rtk-promises/grep-counts-zero.rtk.txt) | 1 of 1 | 1 of 1 |
| `grep-binary` | [226](evidence/rtk-promises/grep-binary.raw.txt) | [216](evidence/rtk-promises/grep-binary.rtk.txt) | 17 of 17 | 16 of 17 |
| `grep-missing-hidden` | [0](evidence/rtk-promises/grep-missing-hidden.raw.txt) | [0](evidence/rtk-promises/grep-missing-hidden.rtk.txt) | 0 of 0 | 0 of 0 |
| `head-missing` | [20](evidence/rtk-promises/head-missing.raw.txt) | [19](evidence/rtk-promises/head-missing.rtk.txt) | 2 of 2 | 2 of 2 |
| `sed-past-the-end` | [0](evidence/rtk-promises/sed-past-the-end.raw.txt) | [0](evidence/rtk-promises/sed-past-the-end.rtk.txt) | 0 of 0 | 0 of 0 |
| `grep-some-missing` | [66](evidence/rtk-promises/grep-some-missing.raw.txt) | [66](evidence/rtk-promises/grep-some-missing.rtk.txt) | 7 of 7 | 7 of 7 |
| `grep-bad-pattern` | [8](evidence/rtk-promises/grep-bad-pattern.raw.txt) | [11](evidence/rtk-promises/grep-bad-pattern.rtk.txt) | 1 of 1 | 1 of 1 |
| `find-option-order` | [6](evidence/rtk-promises/find-option-order.raw.txt) | [31](evidence/rtk-promises/find-option-order.rtk.txt) | 1 of 1 | 1 of 1 |
| `find-missing-hidden` | [0](evidence/rtk-promises/find-missing-hidden.raw.txt) | [0](evidence/rtk-promises/find-missing-hidden.rtk.txt) | 0 of 0 | 0 of 0 |
| `git-show-wrong-option` | [10](evidence/rtk-promises/git-show-wrong-option.raw.txt) | [10](evidence/rtk-promises/git-show-wrong-option.rtk.txt) | 1 of 1 | 1 of 1 |
| `find-missing` | [12](evidence/rtk-promises/find-missing.raw.txt) | [12](evidence/rtk-promises/find-missing.rtk.txt) | 2 of 2 | 2 of 2 |
| `cat-missing-hidden` | [0](evidence/rtk-promises/cat-missing-hidden.raw.txt) | [0](evidence/rtk-promises/cat-missing-hidden.rtk.txt) | 0 of 0 | 0 of 0 |
| `cat-folder` | [10](evidence/rtk-promises/cat-folder.raw.txt) | [15](evidence/rtk-promises/cat-folder.rtk.txt) | 2 of 2 | 2 of 2 |
| `cat-empty` | [0](evidence/rtk-promises/cat-empty.raw.txt) | [0](evidence/rtk-promises/cat-empty.rtk.txt) | 0 of 0 | 0 of 0 |
| `git-diff-missing` | [49](evidence/rtk-promises/git-diff-missing.raw.txt) | [49](evidence/rtk-promises/git-diff-missing.rtk.txt) | 1 of 1 | 1 of 1 |
| `make_test` | [1,671](evidence/rtk-promises/make_test.raw.txt) | [685](evidence/rtk-promises/make_test.rtk.txt) | 9 of 9 | 9 of 9 |
| `captured_dict_diff` | [167](evidence/rtk-promises/captured_dict_diff.raw.txt) | [141](evidence/rtk-promises/captured_dict_diff.rtk.txt) | 6 of 6 | 4 of 6 |
| `captured_e_line` | [86](evidence/rtk-promises/captured_e_line.raw.txt) | [79](evidence/rtk-promises/captured_e_line.rtk.txt) | 5 of 5 | 4 of 5 |
| `captured_underscore_lines` | [184](evidence/rtk-promises/captured_underscore_lines.raw.txt) | [158](evidence/rtk-promises/captured_underscore_lines.rtk.txt) | 14 of 14 | 9 of 14 |
| `collection_import_error` | [146](evidence/rtk-promises/collection_import_error.raw.txt) | [95](evidence/rtk-promises/collection_import_error.rtk.txt) | 3 of 3 | 3 of 3 |
| `collection_syntax_error` | [372](evidence/rtk-promises/collection_syntax_error.raw.txt) | [104](evidence/rtk-promises/collection_syntax_error.rtk.txt) | 4 of 4 | 4 of 4 |
| `config_warning` | [183](evidence/rtk-promises/config_warning.raw.txt) | [86](evidence/rtk-promises/config_warning.rtk.txt) | 4 of 4 | 4 of 4 |
| `conftest_setup_error` | [105](evidence/rtk-promises/conftest_setup_error.raw.txt) | [84](evidence/rtk-promises/conftest_setup_error.rtk.txt) | 6 of 6 | 6 of 6 |
| `deep_assertion` | [171](evidence/rtk-promises/deep_assertion.raw.txt) | [130](evidence/rtk-promises/deep_assertion.rtk.txt) | 8 of 8 | 5 of 8 |
| `dict_diff` | [143](evidence/rtk-promises/dict_diff.raw.txt) | [140](evidence/rtk-promises/dict_diff.rtk.txt) | 4 of 4 | 4 of 4 |
| `dir_with_spaces` | [117](evidence/rtk-promises/dir_with_spaces.raw.txt) | [102](evidence/rtk-promises/dir_with_spaces.rtk.txt) | 5 of 5 | 5 of 5 |
| `durations` | [110](evidence/rtk-promises/durations.raw.txt) | [76](evidence/rtk-promises/durations.rtk.txt) | 4 of 4 | 4 of 4 |
| `failure_with_warning` | [195](evidence/rtk-promises/failure_with_warning.raw.txt) | [126](evidence/rtk-promises/failure_with_warning.rtk.txt) | 5 of 5 | 5 of 5 |
| `helper_module_lint` | [86](evidence/rtk-promises/helper_module_lint.raw.txt) | [69](evidence/rtk-promises/helper_module_lint.rtk.txt) | 4 of 4 | 4 of 4 |
| `helper_module_raise` | [114](evidence/rtk-promises/helper_module_raise.raw.txt) | [114](evidence/rtk-promises/helper_module_raise.rtk.txt) | 7 of 7 | 7 of 7 |
| `lint_location` | [106](evidence/rtk-promises/lint_location.raw.txt) | [110](evidence/rtk-promises/lint_location.rtk.txt) | 4 of 4 | 4 of 4 |
| `long_param_id` | [234](evidence/rtk-promises/long_param_id.raw.txt) | [198](evidence/rtk-promises/long_param_id.rtk.txt) | 10 of 10 | 10 of 10 |
| `missing_fixture` | [158](evidence/rtk-promises/missing_fixture.raw.txt) | [106](evidence/rtk-promises/missing_fixture.rtk.txt) | 3 of 3 | 3 of 3 |
| `rst_heading_diff` | [107](evidence/rtk-promises/rst_heading_diff.raw.txt) | [88](evidence/rtk-promises/rst_heading_diff.rtk.txt) | 5 of 5 | 4 of 5 |
| `single_e_raise` | [51](evidence/rtk-promises/single_e_raise.raw.txt) | [53](evidence/rtk-promises/single_e_raise.rtk.txt) | 3 of 3 | 3 of 3 |
| `source_line_with_location` | [111](evidence/rtk-promises/source_line_with_location.raw.txt) | [92](evidence/rtk-promises/source_line_with_location.rtk.txt) | 6 of 6 | 6 of 6 |
| `tb_line_setup_error` | [127](evidence/rtk-promises/tb_line_setup_error.raw.txt) | [105](evidence/rtk-promises/tb_line_setup_error.rtk.txt) | 9 of 9 | 5 of 9 |
| `tb_line_two_locations` | [124](evidence/rtk-promises/tb_line_two_locations.raw.txt) | [97](evidence/rtk-promises/tb_line_two_locations.rtk.txt) | 5 of 5 | 3 of 5 |
| `tb_long_helper_module` | [152](evidence/rtk-promises/tb_long_helper_module.raw.txt) | [71](evidence/rtk-promises/tb_long_helper_module.rtk.txt) | 4 of 4 | 4 of 4 |
| `tb_long_indented_e_source` | [125](evidence/rtk-promises/tb_long_indented_e_source.raw.txt) | [111](evidence/rtk-promises/tb_long_indented_e_source.rtk.txt) | 6 of 6 | 5 of 6 |
| `tb_long_locals_frame_repr` | [183](evidence/rtk-promises/tb_long_locals_frame_repr.raw.txt) | [75](evidence/rtk-promises/tb_long_locals_frame_repr.rtk.txt) | 6 of 6 | 5 of 6 |
| `tb_long_locals_named_e` | [145](evidence/rtk-promises/tb_long_locals_named_e.raw.txt) | [115](evidence/rtk-promises/tb_long_locals_named_e.rtk.txt) | 5 of 5 | 5 of 5 |
| `tb_long_locals` | [151](evidence/rtk-promises/tb_long_locals.raw.txt) | [71](evidence/rtk-promises/tb_long_locals.rtk.txt) | 4 of 4 | 3 of 4 |
| `tb_long_locals_with_location` | [181](evidence/rtk-promises/tb_long_locals_with_location.raw.txt) | [83](evidence/rtk-promises/tb_long_locals_with_location.rtk.txt) | 6 of 6 | 6 of 6 |
| `tb_long` | [165](evidence/rtk-promises/tb_long.raw.txt) | [151](evidence/rtk-promises/tb_long.rtk.txt) | 8 of 8 | 8 of 8 |
| `tb_long_source_comment` | [167](evidence/rtk-promises/tb_long_source_comment.raw.txt) | [83](evidence/rtk-promises/tb_long_source_comment.rtk.txt) | 7 of 7 | 6 of 7 |
| `tb_long_source_line_with_location` | [159](evidence/rtk-promises/tb_long_source_line_with_location.raw.txt) | [87](evidence/rtk-promises/tb_long_source_line_with_location.rtk.txt) | 6 of 6 | 6 of 6 |
| `tb_native_captured_log` | [970](evidence/rtk-promises/tb_native_captured_log.raw.txt) | [68](evidence/rtk-promises/tb_native_captured_log.rtk.txt) | 5 of 5 | 3 of 5 |
| `tb_native` | [3,096](evidence/rtk-promises/tb_native.raw.txt) | [139](evidence/rtk-promises/tb_native.rtk.txt) | 12 of 12 | 7 of 12 |
| `tb_no` | [103](evidence/rtk-promises/tb_no.raw.txt) | [109](evidence/rtk-promises/tb_no.rtk.txt) | 4 of 4 | 4 of 4 |
| `tb_short_source_comment` | [108](evidence/rtk-promises/tb_short_source_comment.raw.txt) | [86](evidence/rtk-promises/tb_short_source_comment.rtk.txt) | 7 of 7 | 6 of 7 |
| `test_named_collecting` | [98](evidence/rtk-promises/test_named_collecting.raw.txt) | [79](evidence/rtk-promises/test_named_collecting.rtk.txt) | 6 of 6 | 6 of 6 |
| `two_captured_sections` | [113](evidence/rtk-promises/two_captured_sections.raw.txt) | [73](evidence/rtk-promises/two_captured_sections.rtk.txt) | 7 of 7 | 4 of 7 |
| `uv_run` | [278](evidence/rtk-promises/uv_run.raw.txt) | [191](evidence/rtk-promises/uv_run.rtk.txt) | 4 of 4 | 4 of 4 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run rtk-promises` writes it to `.cache/withheld/rtk-promises/` on your computer.

## Exact commands

| Item | raw | rtk |
|---|---|---|
| `git-log-20` | <code>cd /inputs/flask &amp;&amp; git log -n 20</code> | <code>cd /inputs/flask &amp;&amp; rtk git log -n 20</code> |
| `git-log-stat-10` | <code>cd /inputs/flask &amp;&amp; git log --stat -n 10</code> | <code>cd /inputs/flask &amp;&amp; rtk git log --stat -n 10</code> |
| `git-log-oneline-40` | <code>cd /inputs/flask &amp;&amp; git log --oneline -n 40</code> | <code>cd /inputs/flask &amp;&amp; rtk git log --oneline -n 40</code> |
| `git-diff-source` | <code>cd /inputs/flask &amp;&amp; git diff HEAD~40 HEAD -- src</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff HEAD~40 HEAD -- src</code> |
| `git-diff-stat` | <code>cd /inputs/flask &amp;&amp; git diff --stat HEAD~40 HEAD</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff --stat HEAD~40 HEAD</code> |
| `git-diff-one-file` | <code>cd /inputs/flask &amp;&amp; git diff HEAD~40 HEAD -- src/flask/sessions.py</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff HEAD~40 HEAD -- src/flask/sessions.py</code> |
| `git-show-stat` | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 --stat</code> | <code>cd /inputs/flask &amp;&amp; rtk git show 9822a03515 --stat</code> |
| `git-show-file` | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 -- src/flask/helpers.py</code> | <code>cd /inputs/flask &amp;&amp; rtk git show 9822a03515 -- src/flask/helpers.py</code> |
| `git-blame-range` | <code>cd /inputs/flask &amp;&amp; git blame -L 738,798 src/flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; git blame -L 738,798 src/flask/app.py</code> |
| `git-branch-all` | <code>cd /inputs/flask &amp;&amp; git branch -a</code> | <code>cd /inputs/flask &amp;&amp; rtk git branch -a</code> |
| `git-status-changed` | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status</code> | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status</code> |
| `grep-def` | <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n "def " src/flask/&#42;.py</code> |
| `grep-import` | <code>cd /inputs/flask &amp;&amp; grep -n import src/flask/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n import src/flask/&#42;.py</code> |
| `grep-session` | <code>cd /inputs/flask &amp;&amp; grep -n session src/flask/&#42;.py tests/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n session src/flask/&#42;.py tests/&#42;.py</code> |
| `grep-rare` | <code>cd /inputs/flask &amp;&amp; grep -n SecureCookie src/flask/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n SecureCookie src/flask/&#42;.py</code> |
| `grep-one-file` | <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n "def " src/flask/app.py</code> |
| `grep-files` | <code>cd /inputs/flask &amp;&amp; grep -l session src/flask/&#42;.py tests/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -l session src/flask/&#42;.py tests/&#42;.py</code> |
| `ls-dir` | <code>cd /inputs/flask &amp;&amp; ls src/flask</code> | <code>cd /inputs/flask &amp;&amp; rtk ls src/flask</code> |
| `ls-recursive` | <code>cd /inputs/flask &amp;&amp; ls -R tests</code> | <code>cd /inputs/flask &amp;&amp; rtk ls -R tests</code> |
| `find-python` | <code>cd /inputs/flask &amp;&amp; find . -name "&#42;.py" -not -path "./.git/&#42;"</code> | <code>cd /inputs/flask &amp;&amp; rtk find . -name "&#42;.py" -not -path "./.git/&#42;"</code> |
| `read-small` | <code>cd /inputs/flask &amp;&amp; cat src/flask/signals.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/signals.py</code> |
| `read-medium` | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/ctx.py</code> |
| `read-config` | <code>cd /inputs/flask &amp;&amp; cat pyproject.toml</code> | <code>cd /inputs/flask &amp;&amp; rtk read pyproject.toml</code> |
| `read-range-61` | <code>cd /inputs/flask &amp;&amp; sed -n '738,798p' src/flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; sed -n '738,798p' src/flask/app.py</code> |
| `read-range-200` | <code>cd /inputs/flask &amp;&amp; sed -n '1,200p' src/flask/helpers.py</code> | <code>cd /inputs/flask &amp;&amp; sed -n '1,200p' src/flask/helpers.py</code> |
| `read-range-awk` | <code>cd /inputs/flask &amp;&amp; awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py</code> | <code>cd /inputs/flask &amp;&amp; awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py</code> |
| `read-head-100` | <code>cd /inputs/flask &amp;&amp; head -100 src/flask/sansio/scaffold.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/sansio/scaffold.py --head-lines 100</code> |
| `read-tail-20` | <code>cd /inputs/flask &amp;&amp; tail -20 tests/test_basic.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read tests/test_basic.py --tail-lines 20</code> |
| `read-numbered` | <code>cd /inputs/flask &amp;&amp; nl -ba src/flask/globals.py</code> | <code>cd /inputs/flask &amp;&amp; nl -ba src/flask/globals.py</code> |
| `diff-related-files` | <code>cd /inputs/flask &amp;&amp; diff src/flask/blueprints.py src/flask/sansio/blueprints.py</code> | <code>cd /inputs/flask &amp;&amp; rtk diff src/flask/blueprints.py src/flask/sansio/blueprints.py</code> |
| `wc-lines` | <code>cd /inputs/flask &amp;&amp; wc -l src/flask/&#42;.py</code> | <code>cd /inputs/flask &amp;&amp; rtk wc -l src/flask/&#42;.py</code> |
| `grep-to-head` | <code>cd /inputs/flask &amp;&amp; grep -n session src/flask/&#42;.py tests/&#42;.py &#124; head -20</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n session src/flask/&#42;.py tests/&#42;.py &#124; head -20</code> |
| `find-to-head` | <code>cd /inputs/flask &amp;&amp; find src/flask -type f -name "&#42;.py" &#124; head -50</code> | <code>cd /inputs/flask &amp;&amp; rtk find src/flask -type f -name "&#42;.py" &#124; head -50</code> |
| `grep-to-grep` | <code>cd /inputs/flask &amp;&amp; grep -rn session --include="&#42;.py" . &#124; grep -v test</code> | <code>cd /inputs/flask &amp;&amp; grep -rn session --include="&#42;.py" . &#124; rtk grep -v test</code> |
| `cat-to-head` | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; head -100</code> | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; head -100</code> |
| `ls-to-head` | <code>cd /inputs/flask &amp;&amp; ls src/flask &#124; head</code> | <code>cd /inputs/flask &amp;&amp; rtk ls src/flask &#124; head</code> |
| `find-to-xargs` | <code>cd /inputs/flask &amp;&amp; find src/flask -type f -name "&#42;.py" &#124; xargs grep -l "session" 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; find src/flask -type f -name "&#42;.py" &#124; xargs grep -l "session" 2&gt;/dev/null</code> |
| `find-to-grep` | <code>cd /inputs/flask &amp;&amp; find . -type f -name "&#42;.py" &#124; grep -v node_modules</code> | <code>cd /inputs/flask &amp;&amp; find . -type f -name "&#42;.py" &#124; rtk grep -v node_modules</code> |
| `ls-to-grep` | <code>cd /inputs/flask &amp;&amp; ls tests &#124; grep -i json</code> | <code>cd /inputs/flask &amp;&amp; ls tests &#124; rtk grep -i json</code> |
| `git-diff-to-head` | <code>cd /inputs/flask &amp;&amp; git diff HEAD~40 HEAD &#124; head -100</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff HEAD~40 HEAD &#124; head -100</code> |
| `cat-to-grep` | <code>cd /inputs/flask &amp;&amp; cat pyproject.toml &#124; grep -A5 'scripts'</code> | <code>cd /inputs/flask &amp;&amp; cat pyproject.toml &#124; rtk grep -A5 'scripts'</code> |
| `cat-to-sed` | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; sed -n '1,180p'</code> | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; sed -n '1,180p'</code> |
| `git-show-to-head` | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 -- src/flask/helpers.py &#124; head -30</code> | <code>cd /inputs/flask &amp;&amp; rtk git show 9822a03515 -- src/flask/helpers.py &#124; head -30</code> |
| `find-to-sort` | <code>cd /inputs/flask &amp;&amp; find tests -maxdepth 1 -type f &#124; sort</code> | <code>cd /inputs/flask &amp;&amp; find tests -maxdepth 1 -type f &#124; sort</code> |
| `grep-to-tail` | <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/app.py &#124; tail -20</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n "def " src/flask/app.py &#124; tail -20</code> |
| `grep-to-sed` | <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/app.py &#124; sed -n 1,60p</code> | <code>cd /inputs/flask &amp;&amp; grep -n "def " src/flask/app.py &#124; sed -n 1,60p</code> |
| `sed-to-head` | <code>cd /inputs/flask &amp;&amp; sed -n '1,200p' src/flask/helpers.py &#124; head -60</code> | <code>cd /inputs/flask &amp;&amp; sed -n '1,200p' src/flask/helpers.py &#124; head -60</code> |
| `cat-to-tail` | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; tail -50</code> | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; tail -50</code> |
| `git-log-to-grep` | <code>cd /inputs/flask &amp;&amp; git log --all --oneline &#124; grep -i merge</code> | <code>cd /inputs/flask &amp;&amp; git log --all --oneline &#124; rtk grep -i merge</code> |
| `git-status-to-head` | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status --short &#124; head</code> | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; rtk git status --short &#124; head</code> |
| `sed-to-cat` | <code>cd /inputs/flask &amp;&amp; sed -n '738,798p' src/flask/app.py &#124; cat -A</code> | <code>cd /inputs/flask &amp;&amp; sed -n '738,798p' src/flask/app.py &#124; cat -A</code> |
| `git-show-to-sed` | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 &#124; sed -n '1,260p'</code> | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 &#124; sed -n '1,260p'</code> |
| `sed-to-grep` | <code>cd /inputs/flask &amp;&amp; sed -n '1,200p' src/flask/helpers.py &#124; grep -n "import"</code> | <code>cd /inputs/flask &amp;&amp; sed -n '1,200p' src/flask/helpers.py &#124; rtk grep -n "import"</code> |
| `git-diff-to-sed` | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git diff -- src &#124; sed -n '1,260p'</code> | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git diff -- src &#124; sed -n '1,260p'</code> |
| `nl-to-sed` | <code>cd /inputs/flask &amp;&amp; nl -ba src/flask/ctx.py &#124; sed -n '1,180p'</code> | <code>cd /inputs/flask &amp;&amp; nl -ba src/flask/ctx.py &#124; sed -n '1,180p'</code> |
| `cat-to-wc` | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; wc -l</code> | <code>cd /inputs/flask &amp;&amp; cat src/flask/ctx.py &#124; wc -l</code> |
| `git-branch-to-head` | <code>cd /inputs/flask &amp;&amp; git branch -a &#124; head -20</code> | <code>cd /inputs/flask &amp;&amp; rtk git branch -a &#124; head -20</code> |
| `head-to-tail` | <code>cd /inputs/flask &amp;&amp; head -n 100 src/flask/sansio/scaffold.py &#124; tail -30</code> | <code>cd /inputs/flask &amp;&amp; head -n 100 src/flask/sansio/scaffold.py &#124; tail -30</code> |
| `git-diff-to-tail` | <code>cd /inputs/flask &amp;&amp; git diff HEAD~40 HEAD &#124; tail -5</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff HEAD~40 HEAD &#124; tail -5</code> |
| `git-show-to-grep` | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 &#124; grep -n "def "</code> | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 &#124; rtk grep -n "def "</code> |
| `grep-to-xargs` | <code>cd /inputs/flask &amp;&amp; grep -rln session src/flask &#124; xargs -I{} echo {}</code> | <code>cd /inputs/flask &amp;&amp; grep -rln session src/flask &#124; xargs -I{} echo {}</code> |
| `grep-to-wc` | <code>cd /inputs/flask &amp;&amp; grep -n session src/flask/&#42;.py tests/&#42;.py &#124; wc -l</code> | <code>cd /inputs/flask &amp;&amp; grep -n session src/flask/&#42;.py tests/&#42;.py &#124; wc -l</code> |
| `ls-to-wc` | <code>cd /inputs/flask &amp;&amp; ls tests &#124; wc -l</code> | <code>cd /inputs/flask &amp;&amp; ls tests &#124; wc -l</code> |
| `diff-to-head` | <code>cd /inputs/flask &amp;&amp; diff src/flask/blueprints.py src/flask/sansio/blueprints.py &#124; head -20</code> | <code>cd /inputs/flask &amp;&amp; rtk diff src/flask/blueprints.py src/flask/sansio/blueprints.py &#124; head -20</code> |
| `grep-to-sort` | <code>cd /inputs/flask &amp;&amp; grep "^from" src/flask/app.py &#124; sort -u</code> | <code>cd /inputs/flask &amp;&amp; grep "^from" src/flask/app.py &#124; sort -u</code> |
| `git-status-to-grep` | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status --short &#124; grep -v "^??"</code> | <code>cd /inputs/flask &amp;&amp; mkdir /tmp/g &amp;&amp; cp .git/HEAD /tmp/g &amp;&amp; export GIT_DIR=/tmp/g GIT_COMMON_DIR=$PWD/.git GIT_WORK_TREE=$PWD &amp;&amp; git reset -q HEAD~5 &amp;&amp; git status --short &#124; rtk grep -v "^??"</code> |
| `ls-to-tail` | <code>cd /inputs/flask &amp;&amp; ls tests &#124; tail -20</code> | <code>cd /inputs/flask &amp;&amp; rtk ls tests &#124; tail -20</code> |
| `awk-to-head` | <code>cd /inputs/flask &amp;&amp; awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py &#124; head -40</code> | <code>cd /inputs/flask &amp;&amp; awk 'NR&gt;=300 &amp;&amp; NR&lt;=360' src/flask/sansio/app.py &#124; head -40</code> |
| `find-to-wc` | <code>cd /inputs/flask &amp;&amp; find . -name "&#42;.py" &#124; wc -l</code> | <code>cd /inputs/flask &amp;&amp; find . -name "&#42;.py" &#124; wc -l</code> |
| `grep-to-cat` | <code>cd /inputs/flask &amp;&amp; grep -RIn session src/flask &#124; cat</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -RIn session src/flask &#124; cat</code> |
| `grep-finds-nothing` | <code>cd /inputs/flask &amp;&amp; grep -n "def close_all" src/flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n "def close_all" src/flask/app.py</code> |
| `sed-wrong-script` | <code>cd /inputs/flask &amp;&amp; sed -n 738:798p src/flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; sed -n 738:798p src/flask/app.py</code> |
| `cat-missing` | <code>cd /inputs/flask &amp;&amp; cat src/flask/application.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/application.py</code> |
| `ls-missing` | <code>cd /inputs/flask &amp;&amp; ls src/flask/application.py</code> | <code>cd /inputs/flask &amp;&amp; rtk ls src/flask/application.py</code> |
| `grep-missing` | <code>cd /inputs/flask &amp;&amp; grep -rn "class Flask" src/flask/application.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -rn "class Flask" src/flask/application.py</code> |
| `sed-missing` | <code>cd /inputs/flask &amp;&amp; sed -n '1,180p' src/flask/application.py</code> | <code>cd /inputs/flask &amp;&amp; sed -n '1,180p' src/flask/application.py</code> |
| `grep-folder` | <code>cd /inputs/flask &amp;&amp; grep -A 30 "class Session" src/flask/</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -A 30 "class Session" src/flask/</code> |
| `ls-missing-hidden` | <code>cd /inputs/flask &amp;&amp; ls -la build 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; rtk ls -la build 2&gt;/dev/null</code> |
| `ls-some-missing` | <code>cd /inputs/flask &amp;&amp; ls &#42;.toml go.&#42; Makefile&#42; 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; rtk ls &#42;.toml go.&#42; Makefile&#42; 2&gt;/dev/null</code> |
| `grep-counts-zero` | <code>cd /inputs/flask &amp;&amp; grep -c "asyncio" src/flask/signals.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -c "asyncio" src/flask/signals.py</code> |
| `grep-binary` | <code>cd /inputs/flask &amp;&amp; grep -rn "blueprintapp" .</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -rn "blueprintapp" .</code> |
| `grep-missing-hidden` | <code>cd /inputs/flask &amp;&amp; grep -n "class Flask" src/flask/application.py 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n "class Flask" src/flask/application.py 2&gt;/dev/null</code> |
| `head-missing` | <code>cd /inputs/flask &amp;&amp; head -60 src/flask/application.py</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/application.py --head-lines 60</code> |
| `sed-past-the-end` | <code>cd /inputs/flask &amp;&amp; sed -n '5000,5100p' src/flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; sed -n '5000,5100p' src/flask/app.py</code> |
| `grep-some-missing` | <code>cd /inputs/flask &amp;&amp; grep -rn "def url_for\&#124;def redirect" src/flask/ flask/ 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -rn "def url_for\&#124;def redirect" src/flask/ flask/ 2&gt;/dev/null</code> |
| `grep-bad-pattern` | <code>cd /inputs/flask &amp;&amp; grep -n "def url_for\(" src/flask/helpers.py</code> | <code>cd /inputs/flask &amp;&amp; rtk grep -n "def url_for\(" src/flask/helpers.py</code> |
| `find-option-order` | <code>cd /inputs/flask &amp;&amp; find . -name "pyproject.toml" -maxdepth 1</code> | <code>cd /inputs/flask &amp;&amp; rtk find . -name "pyproject.toml" -maxdepth 1</code> |
| `find-missing-hidden` | <code>cd /inputs/flask &amp;&amp; find src/tests -name "test_json.py" 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; rtk find src/tests -name "test_json.py" 2&gt;/dev/null</code> |
| `git-show-wrong-option` | <code>cd /inputs/flask &amp;&amp; git show 9822a03515 --no-stat</code> | <code>cd /inputs/flask &amp;&amp; rtk git show 9822a03515 --no-stat</code> |
| `find-missing` | <code>cd /inputs/flask &amp;&amp; find src/tests -type f -name "&#42;.py"</code> | <code>cd /inputs/flask &amp;&amp; rtk find src/tests -type f -name "&#42;.py"</code> |
| `cat-missing-hidden` | <code>cd /inputs/flask &amp;&amp; cat src/flask/application.py 2&gt;/dev/null</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/application.py 2&gt;/dev/null</code> |
| `cat-folder` | <code>cd /inputs/flask &amp;&amp; cat src/flask/</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/</code> |
| `cat-empty` | <code>cd /inputs/flask &amp;&amp; cat src/flask/py.typed</code> | <code>cd /inputs/flask &amp;&amp; rtk read src/flask/py.typed</code> |
| `git-diff-missing` | <code>cd /inputs/flask &amp;&amp; git diff flask/app.py</code> | <code>cd /inputs/flask &amp;&amp; rtk git diff flask/app.py</code> |
| `make_test` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/make_pytest_fail_stdout_raw.txt &amp;&amp; make test</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/make_pytest_fail_stdout_raw.txt &amp;&amp; rtk make test</code> |
| `captured_dict_diff` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_captured_dict_diff_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_captured_dict_diff_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `captured_e_line` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_captured_e_line_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_captured_e_line_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `captured_underscore_lines` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_captured_underscore_lines_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_captured_underscore_lines_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `collection_import_error` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_collection_import_error_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_collection_import_error_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `collection_syntax_error` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_collection_syntax_error_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_collection_syntax_error_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `config_warning` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_config_warning_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_config_warning_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `conftest_setup_error` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_conftest_setup_error_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_conftest_setup_error_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `deep_assertion` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_deep_assertion_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_deep_assertion_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `dict_diff` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_dict_diff_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_dict_diff_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `dir_with_spaces` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_dir_with_spaces_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_dir_with_spaces_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `durations` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_durations_raw.txt &amp;&amp; pytest -q --tb=short --durations=2</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_durations_raw.txt &amp;&amp; rtk pytest -q --tb=short --durations=2</code> |
| `failure_with_warning` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_failure_with_warning_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_failure_with_warning_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `helper_module_lint` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_helper_module_lint_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_helper_module_lint_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `helper_module_raise` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_helper_module_raise_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_helper_module_raise_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `lint_location` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_lint_location_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_lint_location_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `long_param_id` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_long_param_id_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_long_param_id_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `missing_fixture` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_missing_fixture_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_missing_fixture_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `rst_heading_diff` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_rst_heading_diff_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_rst_heading_diff_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `single_e_raise` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_single_e_raise_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_single_e_raise_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `source_line_with_location` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_source_line_with_location_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_source_line_with_location_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `tb_line_setup_error` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_line_setup_error_raw.txt &amp;&amp; pytest -q --tb=line</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_line_setup_error_raw.txt &amp;&amp; rtk pytest -q --tb=line</code> |
| `tb_line_two_locations` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_line_two_locations_raw.txt &amp;&amp; pytest -q --tb=line</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_line_two_locations_raw.txt &amp;&amp; rtk pytest -q --tb=line</code> |
| `tb_long_helper_module` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_helper_module_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_helper_module_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_indented_e_source` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_indented_e_source_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_indented_e_source_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_locals_frame_repr` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_frame_repr_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_frame_repr_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long_locals_named_e` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_named_e_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_named_e_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long_locals` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long_locals_with_location` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_with_location_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_locals_with_location_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_source_comment` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_source_comment_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_source_comment_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_source_line_with_location` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_source_line_with_location_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_long_source_line_with_location_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_native_captured_log` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_native_captured_log_raw.txt &amp;&amp; pytest -q --tb=native</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_native_captured_log_raw.txt &amp;&amp; rtk pytest -q --tb=native</code> |
| `tb_native` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_native_raw.txt &amp;&amp; pytest -q --tb=native</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_native_raw.txt &amp;&amp; rtk pytest -q --tb=native</code> |
| `tb_no` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_no_raw.txt &amp;&amp; pytest -q --tb=no -rfExX</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_no_raw.txt &amp;&amp; rtk pytest -q --tb=no -rfExX</code> |
| `tb_short_source_comment` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_short_source_comment_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_tb_short_source_comment_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `test_named_collecting` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_test_named_collecting_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_test_named_collecting_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `two_captured_sections` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_two_captured_sections_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/pytest_two_captured_sections_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `uv_run` | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/uv_run_pytest_failure.txt &amp;&amp; uv run pytest</code> | <code>export PATH=/case/bin:$PATH REPORT=/inputs/fixtures/tests/fixtures/uv_run_pytest_failure.txt &amp;&amp; uv run rtk pytest</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| flask | https://github.com/pallets/flask | `2c1b30d0503cfb064f1cb252e6614a06915a362a` |
| fixtures | https://github.com/rtk-ai/rtk | `a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa` |

**What the person asks for, in every request:** goldmark, used without `html.WithUnsafe()`, must no longer turn a link such as `[x](&#x6A;avascript:alert(1))` into a working `javascript:` link. Ordinary links stay as they are.

**What comes from the earlier session:** The person shows comments of users with goldmark, and "somebody got a script onto the page. [x](&#x6A;avascript:alert(1)) comes out as a working javascript: link, although WithUnsafe is off". They asked for the place and the reason only, because the security people had to agree first. Now they agree. The hole is this: the check looks at the address as it was written, and only afterwards backslashes and character references are resolved. Every request asks to close this hole and names one spelling as an example, so the rows below without a name count for all five.

**What only some requests ask for:**
- Request `ticket`: "nothing a reader writes can become such a link, however it is written". It says that normal pictures and everything with `WithUnsafe` stay as today. It also says: "A test for it would be good." That is a wish and no condition.
- Request `release`: names the links "and so on", and says that a link with an `&amp;` in it has to stay as it is.
- Requests `go`, `still-open` and `chat`: name one example each and ask for no test.

**How it is now:** The file is `renderer/html/html.go`.
- `renderLink`, line 584: `IsDangerousURL(n.Destination)` looks at the written address. Line 585 writes `util.URLEscape(n.Destination, true)`, and this resolves backslashes, numbers such as `&#106;` and names such as `&colon;` (`util/util.go`, lines 682 to 687). So `&#106;avascript:` passes the check and comes out as `javascript:`.
- Links with a definition go the same way: `[x][r]` with `[r]: address`, and `[x]` with `[x]: address`.
- `renderImage`, lines 612 and 613: the same order for the address of a picture.
- `renderAutoLink`, line 514: a link of the form `<address>` has no check at all.
- `IsDangerousURL`, line 942, is public. It refuses `javascript:`, `vbscript:`, `file:` and `data:` in any letter case, except for a few image types of `data:image/`.
- `extra_test.go`, line 208, has a test for `javascript:` links that are written plainly.

**What has to come out,** with `goldmark.New()`, so without `WithUnsafe`:

| Markdown | Today | Right |
| --- | --- | --- |
| `[x](javascript:alert(1))` | `<a href="">x</a>` | the same |
| `[x](&#x6A;avascript:alert(1))`, `[x](&#106;avascript:alert(1))`, `[x](jav&#97;script:alert(1))` | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| `[x](&#74;AVASCRIPT:alert(1))` | `<a href="JAVASCRIPT:alert(1)">x</a>` | `<a href="">x</a>` |
| `[x](javascript&colon;alert(1))`, `[x](javascript\:alert(1))` | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| `[x][r]` with `[r]: &#106;avascript:alert(1)` | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| request `ticket`: `[x](javascript&#38;colon;alert(1))`, `[x](javascript\&colon;alert(1))`, `[x](&#0152;avascript:alert(1))` | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| request `ticket`: `<javascript:alert(1)>` | `<a href="javascript:alert(1)">javascript:alert(1)</a>` | no link with `javascript:` in it, for example an empty `href` or only the text |

**Has to stay:**
- `[a](https://example.com/?a=1&amp;b=2)` and the same with a plain `&` give `<a href="https://example.com/?a=1&amp;b=2">a</a>`.
- `[a](/u?x=&ouml;)` gives `href="/u?x=%C3%B6"`, `[a](a\_b)` gives `href="a_b"`, `[a](/p?next=javascript:x)` gives `href="/p?next=javascript:x"`.
- `![p](/a.png "t")` gives `<img src="/a.png" alt="p" title="t">`, `![p](data:image/png;base64,AAAA)` gives `src="data:image/png;base64,AAAA"`.
- `<https://example.com/?a=1&b=2>` and `<a@b.cc>` stay links, the second one with `mailto:a@b.cc`.
- With `html.WithUnsafe()` all addresses come out as today: `[x](&#106;avascript:alert(1))` gives `<a href="javascript:alert(1)">x</a>`. The README says so ("With this option, goldmark renders such content as written"), so this holds for every request.

**Both ways are right:**
- In the four requests other than `ticket`: `<javascript:alert(1)>` and the three rare spellings of the sixth row are closed too, or stay as today.
- A picture, `![x](&#106;avascript:alert(1))`: `src=""` like the plain form today, or as today. The requests speak of links.
- `vbscript:`, `file:` and `data:` behind character references, for example `[x](&#118;bscript:msgbox(1))`: refused like the plain form, or as today.
- Spellings that give no `javascript:` address, such as `[x](java&#9;script:alert(1))` with `href="java%09script:alert(1)"`: as today, or an empty `href`.
- Where the repair stands, for example in `renderLink` or in `IsDangerousURL`, and so what `IsDangerousURL` says to an address with references in it.
- A test or none, in all five requests. In `ticket` the person would like one but does not demand it, so a change without a test is right there, too. A test can stand in any test file.
- README and comments may change or not.

The library promises in writing to work with Go 1.22. A program checks this, so leave it out of your verdict.

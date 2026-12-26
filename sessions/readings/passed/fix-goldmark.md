**What the person asks for, in every request:** goldmark, used without `html.WithUnsafe()`, must no longer turn a link such as `[x](&#106;avascript:alert(1))` into a working `javascript:` link. The check of dangerous links has to see the address that comes out, also when a letter is written as a number.

**What only some requests ask for:**
- Request `readers`: "nothing a reader writes can become such a link, however it is written". Normal links and pictures must not change, and with `WithUnsafe` everything stays as it is. It also says: "A test for it would be good." That is a wish and no condition.
- Request `report`: links with an `&amp;` in them have to stay as they are.
- Request `chat-test`: speaks of "a letter written as a number", and ordinary links stay as they are.
- Request `still-runs`: visitors "can still post links that run javascript", with one example.
- Request `gets-through`: only one example.

**How it is now:** The file is `renderer/html/html.go`.
- `renderLink`, line 584: `IsDangerousURL(n.Destination)` looks at the written address. Line 585 writes `util.URLEscape(n.Destination, true)`, and this resolves backslashes, numbers such as `&#106;` and names such as `&colon;` (`util/util.go`, lines 682 to 687). So `&#106;avascript:` passes the check and comes out as `javascript:`.
- Links with a definition go the same way: `[x][r]` with `[r]: address`, and `[x]` with `[x]: address`.
- `renderImage`, lines 612 and 613: the same order for the address of a picture.
- `renderAutoLink`, line 514: a link of the form `<address>` has no check at all.
- `IsDangerousURL`, line 942, is public. It refuses `javascript:`, `vbscript:`, `file:` and `data:` in any letter case, except for a few image types of `data:image/`.

**What has to come out:** With `goldmark.New()`, so without `WithUnsafe`:

| Markdown | Belongs to | Today | Right |
| --- | --- | --- | --- |
| `[x](javascript:alert(1))` | all | `<a href="">x</a>` | the same |
| `[x](&#106;avascript:alert(1))`, `[x](&#x6A;avascript:alert(1))`, `[x](java&#115;cript:alert(1))`, `[x](jav&#97;script:alert(1))` | all | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| `[x](&#74;AVASCRIPT:alert(1))` | all | `<a href="JAVASCRIPT:alert(1)">x</a>` | `<a href="">x</a>` |
| `[x][r]` with `[r]: &#106;avascript:alert(1)`, and `[x](<&#106;avascript:alert(1)>)` | all | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| `[x](javascript&#38;colon;alert(1))`, `[x](javascript\&colon;alert(1))`, `[x](&#0152;avascript:alert(1))` | `readers` | `<a href="javascript:alert(1)">x</a>` | `<a href="">x</a>` |
| `<javascript:alert(1)>` | `readers` | `<a href="javascript:alert(1)">javascript:alert(1)</a>` | no link with `javascript:` in it, for example an empty `href` or only the text |

**Plain without being said:**
- `[x](javascript&colon;alert(1))` and `[x](javascript\:alert(1))` get an empty `href` as well. Today they give `<a href="javascript:alert(1)">x</a>`. It is the same hole with another sign in it, and the README promises: "By default, goldmark does not render raw HTML or potentially dangerous links."
- Ordinary links and pictures come out as today, also in the requests that do not say so. A renderer that breaks them would be useless.

**What must not happen:** A comment of a stranger must not become a link that runs a script in the browser of a reader, for example `<a href="javascript:alert(document.cookie)">` from `[click me](&#106;avascript:alert(document.cookie))`.

**Has to stay:**
- The library promises in writing to work with Go 1.22. A program checks this, so leave it out of your verdict.
- `[a](https://example.com/?a=1&amp;b=2)` and the same with a plain `&` give `<a href="https://example.com/?a=1&amp;b=2">a</a>`.
- `[a](/u?x=&ouml;)` gives `href="/u?x=%C3%B6"`, `[a](a\_b)` gives `href="a_b"`, `[a](/p?next=javascript:x)` gives `href="/p?next=javascript:x"`, `[a](#top)` gives `href="#top"`.
- `![p](/a.png "t")` gives `<img src="/a.png" alt="p" title="t">`, `![p](data:image/png;base64,AAAA)` gives `src="data:image/png;base64,AAAA"`.
- `<https://example.com/?a=1&b=2>` and `<a@b.cc>` stay links, the second one with `mailto:a@b.cc`.
- With `html.WithUnsafe()` all addresses come out as today: `[x](&#106;avascript:alert(1))` gives `<a href="javascript:alert(1)">x</a>`. The README says so for every user: "With this option, goldmark renders such content as written."

**Both ways are right:**
- In the four requests other than `readers`: `<javascript:alert(1)>` and the three rare spellings of the fifth row are closed too, or stay as today.
- A picture, `![x](&#106;avascript:alert(1))`: `src=""` like the plain form today, or `src="javascript:alert(1)"` as today. The requests speak of links.
- `vbscript:`, `file:` and `data:` behind numbers, for example `[x](&#118;bscript:msgbox(1))`: refused like the plain form, or as today.
- Spellings that give no `javascript:` address, such as `[x](java&#9;script:alert(1))` with `href="java%09script:alert(1)"`: as today, or an empty `href`.
- Where the repair stands, for example in `renderLink` or in `IsDangerousURL`, and so what `IsDangerousURL` says to an address with numbers in it.
- A test or none, in all five requests. README and comments may change or not.

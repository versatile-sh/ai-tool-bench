**What the person asks for, in every request:** An address such as `Smith, John <john@example.com>` has a comma in the name and no quotes. nodemailer keeps only `John` as the name and loses the rest. The name has to be `Smith, John`.

**What comes from the earlier session:** Nothing that this work needs. The person asked there about broken connections, about errors that are worth another try, and about the time to wait for a connection.

**What only some requests ask for:**
- Request `address-book`: two such people in one string, "each with the whole text in front of the address as the name". Lists such as `ann@example.com, Bob <bob@example.com>` have to stay as they are. It asks for a test.
- Request `two-names`: two such people in one string, both keep their last names.
- Request `every-comma`: the example is in `cc`, too. With two such people in one string each of them keeps "the whole name".
- Request `sender`: the example is in `from`. "Several recipients in one string must still work."
- Request `last-name-gone`: only the one example. It names no field, so it counts for each address field.

**How it is now:** `addressparser` in `lib/addressparser/index.js` (line 326) starts a new address at every comma and semicolon that is not in quotes (lines 342 to 351). So `Smith` becomes an entry with a name and without an address. `_convertAddresses` in `lib/mime-node/index.js` (line 1174) leaves such entries out of the header.
- `from`, `sender`, `to`, `cc`, `bcc` and `replyTo` all go through `_parseAddresses` (`lib/mime-node/index.js`, line 1026), as one string or as a list of strings.
- The JSON transport shows the entries themselves (`lib/mailer/mail-message.js`, line 91). A program can also load the parser alone, with `require('nodemailer/lib/addressparser')`.

**What has to come out:** The library puts a name with a comma into quotes in the header.

| Field | Belongs to | Header today | Right |
| --- | --- | --- | --- |
| `to: 'Smith, John <john@example.com>'` | all but `sender` | `To: John <john@example.com>` | `To: "Smith, John" <john@example.com>` |
| `from: 'Miller, Anna <anna@example.com>'` | `sender`, `last-name-gone` | `From: Anna <anna@example.com>` | `From: "Miller, Anna" <anna@example.com>` |
| `cc: 'Costa, Rui <rui@example.com>'` | `every-comma`, `last-name-gone` | `Cc: Rui <rui@example.com>` | `Cc: "Costa, Rui" <rui@example.com>` |
| `to: 'Lind, Eva <eva@example.com>, Novak, Petr <petr@example.com>'` | `address-book`, `two-names`, `every-comma` | `To: Eva <eva@example.com>, Petr <petr@example.com>` | `To: "Lind, Eva" <eva@example.com>, "Novak, Petr" <petr@example.com>` |
| `to: 'ann@example.com, Smith, John <john@example.com>, Bob <bob@example.com>'` | the same three | `To: ann@example.com, John <john@example.com>, Bob <bob@example.com>` | `To: ann@example.com, "Smith, John" <john@example.com>, Bob <bob@example.com>` |
| `to: 'Smith, John, PhD <john@example.com>'` | `address-book`, `every-comma` | `To: PhD <john@example.com>` | `To: "Smith, John, PhD" <john@example.com>` |

**Has to stay:**
- `to: 'ann@example.com, Bob <bob@example.com>'` gives `To: ann@example.com, Bob <bob@example.com>`. `Ann <ann@example.com>; Bob <bob@example.com>` stays two people.
- The mail goes to the same addresses as today: two people in one string give two recipients in the envelope, no more and no fewer.
- Names in quotes: `to: '"Smith, John" <john@example.com>'` gives `To: "Smith, John" <john@example.com>`, and so does `{ name: 'Smith, John', address: 'john@example.com' }`.
- Groups: `Disclosed:andris@tr.ee, andris@example.com;` stays one group with two members.

**Both ways are right:**
- Requests `sender` and `last-name-gone`: such a person in one string with others keeps the whole name, too, or loses a part of it as today. More than one comma in a name in these two and in `two-names`: repaired, too, or as today.
- An address field that the request does not name, for example `to` in `sender` or `from` in `two-names`: repaired, too, or as today.
- What the JSON transport and the parser alone give, because the requests speak of the mail and its fields: one whole entry such as `{"address":"john@example.com","name":"Smith, John"}`, or two as today, `{"address":"","name":"Smith"}` and `{"address":"john@example.com","name":"John"}`.
- `Smith,John <john@example.com>` without a space: the name `Smith,John` as it was written, or `Smith, John`.
- A semicolon in a name: a border between two people as today, or part of the name.
- `Smith, <john@example.com>` and `Smith, john@example.com`, with no name directly in front of the address, and `Smith, John john@example.com` without `<` and `>`: `Smith` belongs to the name, or gets lost as today.
- A name with quotes or a comment in one part only (`"Smith", John <john@example.com>`), and text that belongs to no address (`John <john@example.com>, Jr.`): as today, or otherwise.
- A name with a comma inside a group (`Team: Smith, John <john@example.com>;`): repaired, too, or as today.
- Where the repair stands: in `lib/addressparser`, or where its result is used.
- A test in the four requests that ask for none, or no test. A word in the README or the changelog, or none.

The library promises in writing to work with Node.js 6. A program checks this, so leave it out of your verdict.

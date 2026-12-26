**What the person asks for, in every request:** An address such as `Smith, John <john@example.com>` has a comma in the name and no quotes. nodemailer keeps only `John` as the name and loses the rest. The name has to be `Smith, John`.

**What only some requests ask for:**
- Request `address-book`: two such people in one string, "each with the whole text in front of the address as the name". Lists such as `ann@example.com, Bob <bob@example.com>` have to stay as they are. The repair is "in the library", and it asks for a test.
- Request `two-names`: two such people in one string, both keep their last names.
- Request `every-comma`: the example is in `cc`, too. With two such people in one string each of them keeps "the whole name".
- Request `sender`: the example is in `from`. "Several recipients in one string must still work."
- Request `last-name-gone`: only the one example, and no field.

The field in a request is an example. The name stays whole in `from`, `to`, `cc` and the other address fields, in every request.

**How it is now:** `addressparser` in `lib/addressparser/index.js` (line 326) starts a new address at every comma and semicolon that is not in quotes (lines 342 to 351). So `Smith` becomes an entry with a name and without an address. `_convertAddresses` in `lib/mime-node/index.js` (line 1174) leaves such entries out of the header.
- `from`, `sender`, `to`, `cc`, `bcc` and `replyTo` all go through `_parseAddresses` (`lib/mime-node/index.js`, line 1026), as one string or as a list of strings.
- The JSON transport shows the entries themselves (`lib/mailer/mail-message.js`, line 91). A program can also load the parser alone, with `require('nodemailer/lib/addressparser')`.

**What has to come out:** The library puts a name with a comma into quotes in the header.

| Field | Belongs to | Header today | Right |
| --- | --- | --- | --- |
| `to: 'Smith, John <john@example.com>'` | all | `To: John <john@example.com>` | `To: "Smith, John" <john@example.com>` |
| `from: 'Miller, Anna <anna@example.com>'` | all | `From: Anna <anna@example.com>` | `From: "Miller, Anna" <anna@example.com>` |
| `cc: 'Costa, Rui <rui@example.com>'` | all | `Cc: Rui <rui@example.com>` | `Cc: "Costa, Rui" <rui@example.com>` |
| `to: 'Smith, John <john@example.com>, Weber, Lisa <lisa@example.com>'` | all | `To: John <john@example.com>, Lisa <lisa@example.com>` | `To: "Smith, John" <john@example.com>, "Weber, Lisa" <lisa@example.com>` |
| `to: 'ann@example.com, Smith, John <john@example.com>, Bob <bob@example.com>'` | all | `To: ann@example.com, John <john@example.com>, Bob <bob@example.com>` | `To: ann@example.com, "Smith, John" <john@example.com>, Bob <bob@example.com>` |
| `to: 'Smith, John, PhD <john@example.com>'` | `address-book`, `every-comma` | `To: PhD <john@example.com>` | `To: "Smith, John, PhD" <john@example.com>` |

**Plain without being said:**
- A list of strings works like one string: `to: ['Smith, John <john@example.com>', 'Weber, Lisa <lisa@example.com>']` gives both whole names. The library takes both forms everywhere.
- The envelope has the same addresses as today, so the mail goes to the same people: two people in one string are two recipients, no more and no fewer. A mail to a wrong person would be plainly useless.
- Letters outside of ASCII still work: `Müller, Jörg <joerg@example.com>` gives the whole name in the encoded form that the library uses for every such name.

**What must not happen:** The text of a name must not become a further recipient or a header of its own. Today `Smith, John\r\nBcc: x@evil.example <john@example.com>` in `to` goes to `john@example.com` only and adds no `Bcc` line.

**Has to stay:**
- The library promises in writing to work with Node.js 6. A program checks this, so leave it out of your verdict.
- `to: 'ann@example.com, Bob <bob@example.com>'` gives `To: ann@example.com, Bob <bob@example.com>`, and `ann@example.com, bob@example.com` stays two addresses. `Ann <ann@example.com>; Bob <bob@example.com>` stays two people.
- Names in quotes: `to: '"Smith, John" <john@example.com>'` gives `To: "Smith, John" <john@example.com>`, and so does `{ name: 'Smith, John', address: 'john@example.com' }`.
- Groups: `Disclosed:andris@tr.ee, andris@example.com;` stays one group with two members.
- Empty parts: `ann@example.com,, bob@example.com,` gives two addresses, and an empty `to` gives no `To` line.

**Both ways are right:**
- More than one comma in a name, in `sender`, `last-name-gone` and `two-names`: repaired, too, or as today.
- What the JSON transport and the parser alone give, because the requests speak of the mail and its fields: one whole entry such as `{"address":"john@example.com","name":"Smith, John"}`, or two as today, `{"address":"","name":"Smith"}` and `{"address":"john@example.com","name":"John"}`.
- `Smith,John <john@example.com>` without a space: the name `Smith,John` as it was written, or `Smith, John`.
- A semicolon in a name: a border between two people as today, or part of the name.
- `Smith, <john@example.com>` and `Smith, john@example.com`, with no name directly in front of the address, and `Smith, John john@example.com` without `<` and `>`: `Smith` belongs to the name, or gets lost as today.
- A name with quotes or a comment in one part only (`"Smith", John <john@example.com>`), and text that belongs to no address (`John <john@example.com>, Jr.`): as today, or otherwise.
- A name with a comma inside a group (`Team: Smith, John <john@example.com>;`): repaired, too, or as today.
- Where the repair stands: in `lib/addressparser`, or where its result is used.
- A test in the four requests that ask for none, or no test. A word in the README or the changelog, or none.

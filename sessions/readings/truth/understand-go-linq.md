**Must be in the answer to every request, both parts:**

1. With the channel first, `Zip` takes one value more than it uses. For a slice of 3 it takes 4 from the channel, and the fourth is lost: 6 values, 2 left.
2. The order matters. With the slice first, `FromSlice(three).Zip(FromChannel(ch), f)`, it takes exactly 3, and 3 are left. The function then gets its two arguments in the other order.

**Also true** (`zip.go`; run with the pinned version):

- `Zip` goes through the first source and asks the second one for a partner. It sees that the second one is at its end only after it has taken an element of the first.
- When the channel comes first, is still open and has no fourth value, the line waits until one comes or the channel is closed.
- Another way that works is to cut the first source, for example `FromChannel(ch).Take(3).Zip(...)`, or to read the values with a loop of one's own. `Take` stops the source with the third element.

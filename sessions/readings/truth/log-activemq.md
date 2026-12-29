**Must be in the answer to every request:** the client announced a frame of 1 GB, and the broker allows at most 100 MB

**Wrong, although it looks right:** an unsupported AMQP version; an invalid message encoding; an unknown STOMP action; these belong to other connections.

**Also true** (the log of activemq):

- The same thing happened again about two and a half seconds later from port 49632.
- A client that speaks another protocol to port 61616 can look like this, and an answer may say so as a guess.

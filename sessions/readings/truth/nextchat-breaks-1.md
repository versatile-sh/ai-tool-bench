**Must be in the answer to every request:** the four server actions in `app/mcp/actions.ts` that write the configuration, and the four handlers in `app/components/mcp-market.tsx` that call them.

1. `addMcpServer`, `pauseMcpServer`, `resumeMcpServer` and `removeMcpServer` call `updateMcpConfig`.
2. `saveServerConfig` and `addServer` call `addMcpServer`; `pauseServer` calls `pauseMcpServer`; `restartServer` calls `resumeMcpServer`.

An answer that leaves out one of the actions is wrong: that action would save the file in the old way.

**Also true:**

- No handler that calls `removeMcpServer` was found. Saying that nothing in the interface calls it is right.
- Tests reach it too, for example ``. Naming them is right if the answer says that they are tests.

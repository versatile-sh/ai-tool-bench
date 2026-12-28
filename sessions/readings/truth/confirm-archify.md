**Must be in the answer to every request:** the label `deliver`.

**Wrong, although it looks right:** `response`, which is the label from AI Agent back to n8n Workflow. `request`, `event` or `invoke agent`, which are on other connections.

**Also true** (the diagram):

- The connection goes from `n8n_workflow` to `user`, with the id `workflow-to-user`.
- It is drawn with the variant `emphasis`, from the bottom of one box to the bottom of the other.
- The connection from User goes to Trigger and is labelled `request`.
- Trigger to n8n Workflow is labelled `event`.

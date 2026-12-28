**Must be in the answer to every request:** the Edge model, `nvidia/Cosmos3-Edge-FP8`. It has 40 hidden layers.

Requests 3 and 5 ask for the name and the count. Requests 1, 2 and 4 want the model, and the count is welcome.

**Wrong, although it looks right:** the Nano model. Its name sounds smaller or larger by habit, and it lists more module patterns, but it has 36 layers.

**Also true** (the file):

- The other model is `nvidia/Cosmos3-Nano-FP8`, with `num_hidden_layers` 36.
- The difference is 4 layers.
- In the Edge entry the per-layer patterns (`layers.N...`) have the count 40. In the Nano entry they have 36.
- Each model entry also has a revision hash, a quantization config and a transformer config.

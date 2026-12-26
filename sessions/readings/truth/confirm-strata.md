**Must be in the answer to every request:** 83.0 tokens per second (83 is the same).

**Wrong, although it looks right:** 78.2, which belongs to the request with 4199 prompt tokens. 91.9 or 91.7 is the decode speed of the main run, with 3881 prompt tokens.

**Also true** (the request):

- The request with 4214 prompt tokens produced 256 output tokens.
- Its decode time was 3084.4 ms and its prompt time 2436.3 ms. It took 5.5 s in all.
- It finished because of the length limit, with 0 tokens reused.
- The run used one RTX 3090 and the model `qwen3.8-flash-next-iq3_xxs`, engine version 0.1.26.

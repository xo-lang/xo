# A prefix state snapshot (task #994, 2026-11-26)

Question (owner): a cache of work done, so the engine gets faster over time. One form: the state a prompt's
prefix leaves behind (a system prompt, a document, a conversation so far) is saved once and restored.

`XO_G5_SNAP=FILE` with `XO_G5_SNAP_N=K` (GLM-5.3-Flash, with the batch prompt reader): a run whose first K
prompt tokens are FILE's restores their state and reads the prompt from position K; any other run reads the
prompt as usual and writes FILE when it has read K tokens. The state is what the layers carry: the sparse
attention layers' latents, index keys and gates and pooled keys for K positions, and the linear attention
layers' delta state and convolution histories. The file holds the K token ids, and a file of other tokens, of
another model or cut short is not used.

Check (Maya-XS whole, pool 34,000 MB, the 340 token prompt of the batch tests, K = 300, 30 tokens made; taken
beside other jobs, so the seconds are an order of size, not a timing):

| run | prompt read in | tokens |
|---|---|---|
| no snapshot | 15.8 s | dc6fd049 |
| writes the snapshot at 300 | 16.6 s | dc6fd049 |
| restores it | 2.0 s | dc6fd049 |
| restores it again | 2.0 s | dc6fd049 |

The file is 156 MB for 300 positions (about 0.5 MB a position). The same tokens with and without it. What it
does not hold: the expert pool (a restored run starts with the pool its profile gives it), and the
next-token-prediction block's own state (the snapshot is off with XO_G5_MTP).

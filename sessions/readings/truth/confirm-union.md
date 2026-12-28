**Must be in the answer to every request:** the voting period is `172800s`, which is 2 days or 48 hours.

Request 3 asks for the setting and the time in days or hours. In the others, any one of the three forms is enough.

**Wrong, although it looks right:** 21 days (`1814400s`). That is the unbonding time of staking, not the voting period.

**Also true** (the genesis):

- The value is under `app_state.gov.params.voting_period`.
- `max_deposit_period` is also `172800s`.
- The quorum is 0.334, the threshold 0.5 and the veto threshold 0.334.
- The minimum deposit is 10000000 `stake`.
- The chain id is `union`. The old `voting_params` field is null.

# Understanding Rate Limits: A Comprehensive Guide

Rate limits are pivotal for fostering that our weather service remains dependable for everyone. This page delves into the intricacies of the limits and offers valuable insights into handling them.

## The Limits

A free key permits 60 requests a minute and 1,000 requests a day. A paid key, conversely, permits 600 requests a minute, with no daily limit. Moreover, requests that fail also count, showcasing the necessity of careful programming.

## What Happens When You Exceed Them

If a limit is surpassed, the service responds with the status 429 and the header `Retry-After`, which specifies the seconds to wait. It is imperative to respect this value, as keys that ignore it 20 times within an hour are blocked for 24 hours.

## Best Practices

- **Leveraging the cache:** the data changes only every 15 minutes, so asking more frequently is pointless
- **Combining places:** one request can encompass up to 25 places
- **Monitoring usage:** the address `/v2/usage` showcases how many requests are left

## Seeking a Higher Limit

Schools and clubs can garner a higher limit at no cost — it is not just a gesture, but part of our mission. Write to Sanna Virtanen with a brief outline of your project; the answer typically arrives within 3 days.

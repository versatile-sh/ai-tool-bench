# Limits

The weather service has limits so that it works for everybody.

- With a free key you can send 60 requests a minute and 1,000 a day.
- With a paid key you can send 600 a minute, and there is no limit for the day.
- Requests that fail count too.

If you send too many, you get the status 429 and the header `Retry-After`. It says how many seconds you have to wait. Please do wait. A key that ignores this 20 times in an hour is blocked for 24 hours.

Some ways to need fewer requests:

- Keep the answers for a while. The data only changes every 15 minutes.
- Ask for up to 25 places in one request.
- Look at `/v2/usage` to see how many requests you have left.

Schools and clubs can get a higher limit and pay nothing for it. Write to Sanna Virtanen and tell her in a few lines what you are building. She usually answers in three days.

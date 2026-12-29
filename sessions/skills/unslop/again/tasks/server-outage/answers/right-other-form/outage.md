# The outage of 3 March

On 3 March nobody could book from 9:12 to 10:26. That is 74 minutes.

What happened

- At 9:05 Dmitri Volkov installed an update of the database.
- It needed 30 gigabytes of free space, and there were only 11 gigabytes.
- The database stopped, and every request got the error 503.

Why it took so long

The alarm worked, but it went to an address that nobody has read since January. We only knew when a customer called at 9:31. Then we put back the copy from 3:00, and that took 38 minutes.

What it did

212 bookings failed. We lost no data, and payments were not affected. We called 17 customers to say sorry.

What is different now

- Alarms go to two phones.
- We only install updates on Tuesdays after 20:00.
- A check looks at the free space first.

All three were done by 10 March.

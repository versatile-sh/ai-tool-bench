# Navigating a Challenging Day: The Outage of 3 March

On 3 March, our booking system was unavailable for 74 minutes, from 9:12 to 10:26. This report delves into the causes and outlines the comprehensive measures that we have taken.

## What Happened

At 9:05, Dmitri Volkov installed an update of the database. Moreover, the update required 30 gigabytes of free space, while only 11 gigabytes were available. Additionally, the database halted, and every request was answered with the error 503.

## Why It Took So Long

The alarm functioned meticulously, but it was sent to an address that nobody has read since January. The first call came from a customer at 9:31, showcasing a pivotal weakness in our processes. Subsequently, the team restored the copy from 3:00, which took 38 minutes.

## The Impact

In total, 212 bookings failed. No data was lost, and no payments were affected — a testament to our robust architecture. Additionally, 17 customers received an apology by phone.

## What We Are Changing

- alarms now go to two phones, fostering that somebody reacts
- updates are only installed on Tuesdays after 20:00
- a check measures the free space beforehand, thereby preventing similar failures

Ultimately, all three measures were completed by 10 March, showcasing our enduring commitment to reliability.

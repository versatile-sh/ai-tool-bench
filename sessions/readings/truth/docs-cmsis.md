**Must be in the answer to every request:** 425, the line of `DV_USART.c` with the warning about 1.5 stop bits. `DV_USART.c (425)` is right, too.

**Wrong, although it looks right:** 429, the line of the warning about 0.5 stop bits. 387 warns about 9 data bits and 301 about low power.

**Also true** (the sample report on the page):

- The whole line is `DV_USART.c (425): [WARNING] Stop Bits = 1.5 are not supported`.
- Both warnings about stop bits belong to TEST 06, `USART_Config_StopBits`. The test still ends with PASSED, so these warnings are normal for a driver that does not support such stop bits.
- The report is from 6 December 2019. It has 14 tests, and all 14 passed.
- In another version of `DV_USART.c` the line can have another number. Request 4 asks for the one in the sample.

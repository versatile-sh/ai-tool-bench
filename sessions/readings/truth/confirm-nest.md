**Must be in the answer to every request:** `payment_id` is the only column of `orders` that can be null.

**Wrong, although it looks right:** `payment_id` and `tracking_number`. In this file `tracking_number` is `notNull: true`.

**Also true** (the snapshot):

- The columns that are `notNull` are `id`, `partner_id`, `items`, `total`, `status` and `tracking_number`.
- `payment_id` has the type text.
- `id` is the primary key. `partner_id` is a foreign key to `partners.id`.
- The snapshot lists no default values for the columns of `orders`.
- The other tables, `partners` and `products`, have no nullable column.

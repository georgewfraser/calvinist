-- Tables follow all the normal rules of a single-node SQL database.
-- By default, data will be partitioned across nodes using the primary key,
-- or randomly if there is no primary key.
-- But you can specify how to partition data using `partition by`.
-- Single-partition transactions are more efficient, so it's a good idea to partition related items together.
CREATE TABLE order (
    id INT64, 
    item_id INT64, 
    customer_id INT64, 
    created TIMESTAMP,
    PRIMARY KEY (id)
) PARTITION BY customer_id;

-- Streams are like tables, but they return rows in the order they were added,
-- they automatically divide data between the number of concurrent consumers,
-- and they automatically update an internal per-partition cursor when you commit.
CREATE STREAM s_order_fraud ON order;

-- N consumers run a simple select query to fetch batches of data from the stream.
-- In this example, we'd run multiple instances of a fraud service that examines order for fraud.
BEGIN;
SELECT * FROM s_order_fraud;
COMMIT;
-- Tables follow all the normal rules of a single-node SQL database.
-- By default, data will be partitioned across nodes using the primary key,
-- or randomly if there is no primary key.
-- But you can specify how to partition data using `partition by`.
-- Single-partition transactions are more efficient, so it's a good idea to partition related items together.
create table order (
    id int64, 
    item_id int64, 
    customer_id int64, 
    created timestamp,
    primary key (id)
) partition by customer_id;

-- Streams are like tables, but they return rows in the order they were added,
-- they automatically divide data between the number of concurrent consumers,
-- and they automatically update an internal per-partition cursor when you commit.
create stream s_order_fraud on order;

-- N consumers run a simple select query to fetch batches of data from the stream.
-- In this example, we'd run multiple instances of a fraud service that examines order for fraud.
begin;
select * from s_order_fraud;
commit;
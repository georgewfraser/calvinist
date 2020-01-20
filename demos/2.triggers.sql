CREATE TABLE account (
    id INT64,
    balance DECIMAL,
    PRIMARY KEY (id)
) PARTITION BY id;

CREATE TABLE transaction_line (
    id INT64,
    account_id INT64 REFERENCES account.id,
    change DECIMAL,
    PRIMARY KEY (id)
) PARTITION BY account_id;

-- We can use triggers to compute the balance for every account.
-- These triggers are transactional, so we can rely on account.balance to always be in sync with transaction_line.
CREATE TRIGGER t_update_account_balance 
AFTER INSERT ON transaction_line
AS BEGIN 
    UPDATE account 
    SET balance = balance + transaction_line.change 
    WHERE account.id = transaction_line.account_id;
END;
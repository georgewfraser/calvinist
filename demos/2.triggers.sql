create table account (
    id int64,
    balance decimal,
    primary key (id)
) partition by id;

create table transaction_line (
    id int64,
    account_id int64 references account.id,
    change decimal,
    primary key (id)
) partition by account_id;

-- We can use triggers to compute the balance for every account.
-- These triggers are transactional, so we can rely on account.balance to always be in sync with transaction_line.
create trigger t_update_account_balance 
after insert on transaction_line
as begin 
    update account 
    set balance = balance + transaction_line.change 
    where account.id = transaction_line.account_id;
end;
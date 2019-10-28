-- Record all page views in a table, deleting them after 30 days.
create table page_view (
    created timestamp, 
    anonymous_id int64, 
    url_path string)
cluster by url_path
options (expiration_days = 30);

-- Add up page views on each path.
create table total_page_views (
    created date, 
    url_path string, 
    total int64,
    primary key (created, url_path))
cluster by url_path;

create trigger t_page_view 
after insert on page_view 
as begin
    merge total_page_views 
    using (select created, url_path, 1 as total) as upsert
    on total_page_views.created = upsert.created and total_page_views.url_path = upsert.url_path
    when matched then update set total = total_page_views.count + upsert.total
    when not matched then insert (created, url_path, total) values (created, url_path, total);
end;

-- Record all login events in a table, deleting them after 30 days.
create table identify (
    created timestamp, 
    anonymous_id int64, 
    user_id int64)
cluster by user_id
options (expiration_days = 30);

-- Compute the latest effective identity for each anonymous_id
create table latest_user_id (
    anonymous_id int64, 
    user_id int64,
    primary key (anonymous_id))
cluster by user_id;

create trigger t_identify 
after insert on identify
as begin 
    merge latest_user_id
    using (select anonymous_id, user_id) as upsert 
    on latest_user_id.anonymous_id = upsert.anonymous_id
    when matched then update set user_id = upsert.user_id
    when not matched then insert (anonymous_id, user_id) values (anonymous_id, user_id);
end;
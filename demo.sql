create table page_view (visited timestamp, anonymous_id int64, url_path string);

create table total_page_views (visited date, url_path string, total int64);

create procedure update_total_page_views(visited date, url_path string) as
begin
    merge total_page_views 
    using (select visited, url_path, 1 as total) as upsert
    on total_page_views.visited = upsert.visited and total_page_views.url_path = upsert.url_path
    when matched then update set total = total_page_views.count + upsert.total
    when not matched then insert (visited, url_path, total) values (visited, url_path, total);
end;

create trigger t_page_view after insert on page_view
as update_total_page_views(date(visited), url_path);
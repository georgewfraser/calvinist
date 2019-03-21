Connection = {};
Connection = {}
History = {}
Connection[1] = {Name='salesforce'}
History[1] = {Connection=1, Status='OK', Time=os.time()}
History[2] = {Connection=1, Status='Failed', Time=os.time() + 100}

function matches(row, where) 
    for k, v in pairs(where) do 
        if row[k] ~= v then 
            return false 
        end
    end
    return true
end

function find(t, where)
    local select = {}
    local n = 0
    for k, row in pairs(t) do
        if matches(row, where) then 
            n = n + 1
            select[n] = {k, row}
        end
    end
    local i = 0
    return function() 
        i = i + 1
        if i <= n then 
            return table.unpack(select[i])
        end
    end
end

function range(t, start, stop) 
    local select = {}
    local n = 0
    for k, row in pairs(t) do 
        if start <= k and k < stop then
            n = n + 1
            select[n] = {k, row}
        end 
    end
    local i = 0
    return function() 
        i = i + 1
        if i <= n then 
            return table.unpack(select[i])
        end
    end
end

-- Add values
Connection[1] = {Name = 'salesforce'}
Connection[2] = {Name = 'netsuite'}
Connection[3] = {Name = 'marketo'}

-- Look up a value
one = Connection[1]
print(one.Name)

-- Indexed lookup
for k, v in find(Connection, {Name='netsuite'}) do
    print('find', k, '=', v.Name)
end

-- Scan
for k, v in range(Connection, 1, 3) do 
    print('scan', k, '=', v.Name)
end

-- Join
conn = Connection[1]
for _, hist in find(History, {Connection=1}) do
    print(conn.Name, hist.Status, hist.Time)
end
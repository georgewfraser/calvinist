Connection = {}
Connection = {}
History = {}

function index(t, extract)
    local idx = {}
    for _, v in pairs(t) do 
        local k = extract(v)
        local list = idx[k] or {}
        table.insert(list, v)
        idx[k] = list 
    end 
    return idx 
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
History[1] = {Connection=1, Status='OK', Time=os.time()}
History[2] = {Connection=1, Status='Failed', Time=os.time() + 100}

-- Look up a value
one = Connection[1]
print(one.Name)

-- Scan
for k, v in range(Connection, 1, 3) do 
    print('scan', k, '=', v.Name)
end

-- Create index
HistoryByConnection = index(History, function(row) return row.Connection end)

-- Indexed lookup
for k, v in pairs(HistoryByConnection[1]) do
    print('find', k, '=', v.Status)
end

-- Join
conn = Connection[1]
for _, hist in pairs(HistoryByConnection[1]) do
    print(conn.Name, hist.Status, hist.Time)
end
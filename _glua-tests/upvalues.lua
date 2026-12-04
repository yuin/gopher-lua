-- Upvalues when an error is caught: only the frames the error unwinds close theirs.

-- An error caught by pcall inside a function that keeps running must leave that function's
-- upvalues open: its closures and its locals stay the same variable.
local function keeps_running()
  local count = 0
  local inc = function() count = count + 1 end
  inc()
  assert(not pcall(function() error("caught") end))
  inc()
  assert(not pcall(error, {})) -- a non-string error value
  inc()
  return count
end
assert(keeps_running() == 3)

-- the same with a pcall nested in a pcall that has returned
local function nested()
  local n = 0
  local inc = function() n = n + 1 end
  pcall(function() end)
  pcall(function() pcall(function() error("inner") end) end)
  inc()
  pcall(function() error("again") end)
  inc()
  return n
end
assert(nested() == 2)

-- ... and an error caught by xpcall
local function keeps_running_x()
  local count = 0
  local inc = function() count = count + 1 end
  xpcall(function() error("caught") end, function(e) return e end)
  inc()
  return count
end
assert(keeps_running_x() == 1)

-- A closure a failed call stored keeps the value its local had when the error unwound the
-- call, under pcall and under xpcall, whatever later calls put in those registers.
local finals = {}
local g = "orig"
pcall(function()
  local real = g
  finals[#finals + 1] = function() return real end
  g = "changed"
  error("boom")
end)
xpcall(function()
  local real = "x" .. g
  finals[#finals + 1] = function() return real end
  error("boom")
end, function(e) return e end)
local a, b, c, d, e, f = {}, {}, {}, {}, {}, {}
assert(finals[1]() == "orig")
assert(finals[2]() == "xchanged")

-- An error handler sees the failed frame's upvalues already closed with their values.
local seen
xpcall(function()
  local v = 42
  seen = function() return v end
  error("boom")
end, function(e) assert(seen() == 42) return e end)
local x1, x2, x3 = 1, 2, 3
assert(seen() == 42)

-- A function made by the next call at the same depth gets its own fresh upvalue.
local function failing()
  local x = 0
  local keep = function() x = x + 1 end
  error("boom")
end
pcall(failing)
local function fresh()
  local y = 0
  local inc = function() y = y + 1 end
  inc(); inc()
  return y
end
assert(fresh() == 2)

-- An error in a coroutine still closes the coroutine's upvalues.
local held
local co = coroutine.create(function()
  local v = "in coroutine"
  held = function() return v end
  error("dies")
end)
assert(not coroutine.resume(co))
assert(held() == "in coroutine")

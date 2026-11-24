-- Prompt actions must be loaded from init.lua, not CLI script actions.
local actions = {}
local decoded, decode_error, received, result, reason, detail
rex = {
	bind = function() end,
	action = function(action)
		actions[action.name] = action
	end,
	json = {
		decode = function(value)
			assert(value == "question-json")
			return decoded, decode_error
		end,
	},
	ui = {},
}
package.preload["rex_whichkey"] = function()
	return {}
end
dofile("modules/home/terminals/rex/init.lua")
for _, kind in ipairs({ "input", "pick" }) do
	local action = assert(actions["ui_" .. kind], "missing ui_" .. kind)
	assert(action.args.question == "string")
	rex.ui[kind] = function(question)
		received = question
		return result, reason, detail
	end
	decoded = { title = "Question", placeholder = "Hint", timeout = 12, value = "Default", confirm = "OK" }
	if kind == "pick" then
		decoded.items = { { id = "one", title = "One", icon = "folder" }, "two" }
		decoded.multiple = true
	end
	for _, answer in ipairs({ "text & quotes", "", { "one", "two" }, {}, { text = "custom" } }) do
		result, reason, detail = answer, nil, nil
		local reply = action.run({}, { question = "question-json" })
		assert(received == decoded, "forward every option unchanged")
		assert(reply.value == answer and reply.reason == nil and reply.detail == nil)
	end
	for _, why in ipairs({ "cancelled", "timeout", "no_client", "unsupported", "busy", "failed" }) do
		result, reason, detail = nil, why, why == "failed" and "Failure detail" or nil
		local reply = action.run({}, { question = "question-json" })
		assert(reply.value == nil and reply.reason == reason and reply.detail == detail)
	end
	decode_error, decoded, received = "Invalid JSON", nil, nil
	local ok, err = pcall(action.run, {}, { question = "question-json" })
	assert(not ok and tostring(err):find("Invalid JSON", 1, true))
	assert(received == nil, "invalid JSON must not open a prompt")
	decode_error = nil
end
print("Rex generic UI actions: passed")

obs = obslua
local function launch()
    local path = script_path() .. "Pocket OBS.exe"
    if path:find('[%%"!\r\n]') then
        obs.script_log(obs.LOG_WARNING, "Запусти PocketOBS.exe вручную")
        return false
    end
    os.execute('start "" "' .. path:gsub("/", "\\") .. '"')
    return false
end

function script_description()
    return "Pocket OBS • Управление с телефона. При запуске OBS открывается панель с QR-кодом. Для остановки используй настройки на ПК."
end

function script_load(settings)
    launch()
end

function script_properties()
    local p = obs.obs_properties_create()
    obs.obs_properties_add_button(p, "open", "Открыть панель и QR-код", function() return launch() end)
    obs.obs_properties_add_button(p, "replay", "Запустить буфер повтора", function()
        if not obs.obs_frontend_replay_buffer_active() then obs.obs_frontend_replay_buffer_start() end
        return false
    end)
    return p
end

package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

func (p *Plugin) settings() (Settings, error) {
	out := defaultSettings()
	b, err := p.API.KVGet("calendar_settings")
	if err != nil {
		return out, err
	}
	if len(b) == 0 {
		return out, nil
	}
	if decodeErr := json.Unmarshal(b, &out); decodeErr != nil {
		return out, decodeErr
	}
	if strings.TrimSpace(out.DisplayName) == "" {
		out.DisplayName = "SpaceBook"
	}
	return out, nil
}
func validSettings(s Settings) error {
	if strings.TrimSpace(s.DisplayName) == "" || len([]rune(s.DisplayName)) > 50 {
		return errors.New("نام نمایشی باید بین ۱ تا ۵۰ نویسه باشد")
	}
	if s.OpenHour < 0 || s.CloseHour > 23 || s.CloseHour <= s.OpenHour || s.StepMinutes < 30 || s.StepMinutes > 120 || s.StepMinutes%30 != 0 {
		return errors.New("بازهٔ کاری یا گام زمانی نامعتبر است")
	}
	activeCount := 0
	for _, r := range s.Rooms {
		if r.Active {
			activeCount++
		}
	}
	if activeCount == 0 {
		return errors.New("حداقل یک اتاق باید فعال باشد")
	}
	seen := map[string]bool{}
	for _, r := range s.Rooms {
		if r.ID == "" || len([]rune(strings.TrimSpace(r.Name))) == 0 || len([]rune(r.Name)) > 60 || seen[r.ID] {
			return errors.New("شناسه یا نام اتاق نامعتبر است")
		}
		seen[r.ID] = true
	}
	return nil
}
func (p *Plugin) saveSettings(w http.ResponseWriter, r *http.Request, oldSettings Settings) {
	var next Settings
	if err := decode(r, &next); err != nil {
		writeError(w, 400, "تنظیمات نامعتبر است")
		return
	}
	if err := validSettings(next); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	old, err := p.API.KVGet("calendar_settings")
	if err != nil {
		writeError(w, 500, "خواندن تنظیمات ناموفق بود")
		return
	}
	data, _ := json.Marshal(next)
	ok, err := p.API.KVCompareAndSet("calendar_settings", old, data)
	if err != nil {
		writeError(w, 500, "ذخیرهٔ تنظیمات ناموفق بود")
		return
	}
	if !ok {
		writeError(w, 409, "تنظیمات هم‌زمان تغییر کرد؛ دوباره بارگذاری کنید")
		return
	}
	writeJSON(w, 200, next)
}
func (p *Plugin) isAdmin(uid string) bool {
	user, err := p.API.GetUser(uid)
	return err == nil && strings.Contains(" "+user.Roles+" ", " system_admin ")
}

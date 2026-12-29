package main

import (
	"encoding/json"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

const pluginID = "com.github.mohamadzanganeh.spacebook"

var tehran, _ = time.LoadLocation("Asia/Tehran")
var dayPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
var roomPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

type Plugin struct {
	plugin.MattermostPlugin
	pruneMu   sync.Mutex
	prunedDay string
}

func main()                         { plugin.ClientMain(&Plugin{}) }
func (p *Plugin) OnActivate() error { p.prunePastBookings(); return nil }
func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	uid := r.Header.Get("Mattermost-User-Id")
	if uid == "" {
		writeError(w, 401, "برای استفاده از تقویم وارد Mattermost شوید")
		return
	}
	if r.Method != http.MethodGet && r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
		writeError(w, 403, "درخواست نامعتبر است")
		return
	}
	p.prunePastBookings()
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/"), "/")
	path = strings.TrimPrefix(path, "api/")
	settings, settingsErr := p.settings()
	if settingsErr != nil {
		writeError(w, 500, "خواندن تنظیمات تقویم ناموفق بود")
		return
	}
	admin := p.isManager(uid, settings)
	switch {
	case path == "rooms" && r.Method == http.MethodGet:
		active := []Room{}
		for _, room := range settings.Rooms {
			if room.Active {
				active = append(active, room)
			}
		}
		writeJSON(w, 200, map[string]any{"rooms": active, "openHour": settings.OpenHour, "closeHour": settings.CloseHour, "stepMinutes": settings.StepMinutes, "canManage": admin, "displayName": settings.DisplayName})
	case path == "settings" && r.Method == http.MethodGet:
		if !admin {
			writeError(w, 403, "فقط مدیر تقویم دسترسی دارد")
			return
		}
		writeJSON(w, 200, settings)
	case path == "settings" && r.Method == http.MethodPost:
		if !admin {
			writeError(w, 403, "فقط مدیر تقویم دسترسی دارد")
			return
		}
		p.saveSettings(w, r, settings)
	case path == "users" && r.Method == http.MethodGet:
		if !admin {
			writeError(w, 403, "فقط مدیر تقویم دسترسی دارد")
			return
		}
		p.listUsers(w)
	case path == "me" && r.Method == http.MethodGet:
		writeJSON(w, 200, map[string]any{"id": uid, "isAdmin": admin})
	case path == "bookings" && r.Method == http.MethodGet:
		p.listBookings(w, r, uid, settings)
	case path == "bookings" && r.Method == http.MethodPost:
		p.createBooking(w, r, uid)
	case strings.HasPrefix(path, "bookings/") && r.Method == http.MethodDelete:
		p.cancelBooking(w, r, uid, strings.TrimPrefix(path, "bookings/"))
	default:
		writeError(w, 404, "مسیر پیدا نشد")
	}
}
func key(roomID, day string) string { return "booking_" + roomID + "_" + day }
func findRoom(settings Settings, id string) (Room, bool) {
	for _, room := range settings.Rooms {
		if room.ID == id {
			return room, true
		}
	}
	return Room{}, false
}
func (p *Plugin) isManager(uid string, s Settings) bool {
	if p.isAdmin(uid) {
		return true
	}
	for _, id := range s.Managers {
		if id == uid {
			return true
		}
	}
	return false
}
func (p *Plugin) listUsers(w http.ResponseWriter) {
	users := []map[string]string{}
	for page := 0; ; page++ {
		batch, err := p.API.GetUsers(&model.UserGetOptions{Page: page, PerPage: 200, Active: true})
		if err != nil {
			writeError(w, 500, "دریافت فهرست کاربران ناموفق بود")
			return
		}
		for _, u := range batch {
			if !u.IsBot {
				users = append(users, map[string]string{"id": u.Id, "name": u.GetDisplayName(model.ShowFullName), "username": u.Username})
			}
		}
		if len(batch) < 200 {
			break
		}
	}
	writeJSON(w, 200, users)
}
func (p *Plugin) prunePastBookings() {
	if tehran == nil {
		tehran = time.FixedZone("Asia/Tehran", 3*3600+30*60)
	}
	today := time.Now().In(tehran).Format("2006-01-02")
	p.pruneMu.Lock()
	defer p.pruneMu.Unlock()
	if p.prunedDay == today {
		return
	}
	keys := []string{}
	for page := 0; ; page++ {
		batch, err := p.API.KVList(page, 200)
		if err != nil {
			p.API.LogWarn("Could not list calendar keys for expiry", "error", err.Error())
			return
		}
		keys = append(keys, batch...)
		if len(batch) < 200 {
			break
		}
	}
	for _, k := range keys {
		if strings.HasPrefix(k, "booking_") && !strings.HasPrefix(k, "booking_index_") {
			parts := strings.Split(k, "_")
			if len(parts) >= 3 && dayPattern.MatchString(parts[len(parts)-1]) && parts[len(parts)-1] < today {
				if err := p.API.KVDelete(k); err != nil {
					p.API.LogWarn("Could not expire old calendar day", "key", k, "error", err.Error())
				}
			}
			continue
		}
		if strings.HasPrefix(k, "booking_index_") {
			b, err := p.API.KVGet(k)
			if err != nil || len(b) == 0 {
				continue
			}
			var idx struct {
				Day string `json:"day"`
			}
			if json.Unmarshal(b, &idx) == nil && dayPattern.MatchString(idx.Day) && idx.Day < today {
				_ = p.API.KVDelete(k)
			}
		}
	}
	p.prunedDay = today
}

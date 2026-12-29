package main

import (
	"encoding/json"
	"fmt"
	"github.com/mattermost/mattermost/server/public/model"
	"io"
	"net/http"
	"strings"
	"time"
)

func parseLocal(value string) (time.Time, error) {
	if tehran == nil {
		tehran = time.FixedZone("Asia/Tehran", 3*3600+30*60)
	}
	return time.ParseInLocation("2006-01-02T15:04", value, tehran)
}
func readDay(p *Plugin, roomID, day string) ([]Booking, []byte, error) {
	k := key(roomID, day)
	b, err := p.API.KVGet(k)
	if err != nil {
		return nil, nil, err
	}
	var rows []Booking
	if len(b) != 0 {
		if decodeErr := json.Unmarshal(b, &rows); decodeErr != nil {
			return nil, b, decodeErr
		}
	}
	return rows, b, nil
}
func (p *Plugin) listBookings(w http.ResponseWriter, r *http.Request, uid string, settings Settings) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if !dayPattern.MatchString(from) || !dayPattern.MatchString(to) {
		writeError(w, 400, "بازهٔ تاریخ نامعتبر است")
		return
	}
	a, e1 := time.ParseInLocation("2006-01-02", from, tehran)
	b, e2 := time.ParseInLocation("2006-01-02", to, tehran)
	today := time.Now().In(tehran)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, tehran)
	last := today.AddDate(0, 0, 9)
	if e1 != nil || e2 != nil || b.Before(a) || a.Before(today) || b.After(last) {
		writeError(w, 400, "تقویم فقط از امروز تا ۱۰ روز آینده در دسترس است")
		return
	}
	out := []Booking{}
	for d := a; !d.After(b); d = d.AddDate(0, 0, 1) {
		day := d.Format("2006-01-02")
		for _, room := range settings.Rooms {
			rows, _, err := readDay(p, room.ID, day)
			if err != nil {
				writeError(w, 500, "خواندن رزروها ناموفق بود")
				return
			}
			for _, row := range rows {
				if row.Status != "active" {
					continue
				}
				if row.UserID != uid && !p.isManager(uid, settings) {
					row.Description = ""
				}
				out = append(out, row)
			}
		}
	}
	writeJSON(w, 200, out)
}
func (p *Plugin) createBooking(w http.ResponseWriter, r *http.Request, uid string) {
	settings, err := p.settings()
	if err != nil {
		writeError(w, 500, "خواندن تنظیمات ناموفق بود")
		return
	}
	var in createRequest
	if err := decode(r, &in); err != nil {
		writeError(w, 400, "اطلاعات رزرو نامعتبر است")
		return
	}
	room, ok := findRoom(settings, in.RoomID)
	if !ok || !room.Active {
		writeError(w, 400, "اتاق انتخاب‌شده معتبر نیست")
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if len([]rune(in.Title)) < 1 || len([]rune(in.Title)) > 100 || len([]rune(in.Description)) > 1000 {
		writeError(w, 400, "عنوان لازم است و توضیح باید حداکثر ۱۰۰۰ نویسه باشد")
		return
	}
	start, e1 := parseLocal(in.Start)
	end, e2 := parseLocal(in.End)
	if e1 != nil || e2 != nil || !end.After(start) {
		writeError(w, 400, "زمان شروع و پایان معتبر نیست")
		return
	}
	localStart, localEnd := start.In(tehran), end.In(tehran)
	if localStart.Format("2006-01-02") != localEnd.Format("2006-01-02") || localStart.Hour() < settings.OpenHour || localEnd.Hour() > settings.CloseHour || (localEnd.Hour() == settings.CloseHour && (localEnd.Minute() > 0 || localEnd.Second() > 0)) {
		writeError(w, 400, "زمان رزرو خارج از بازهٔ کاری تقویم است")
		return
	}
	step := time.Duration(settings.StepMinutes) * time.Minute
	startOffset := localStart.Hour()*60 + localStart.Minute() - settings.OpenHour*60
	endOffset := localEnd.Hour()*60 + localEnd.Minute() - settings.OpenHour*60
	if end.Sub(start) < step || end.Sub(start) > 2*time.Hour || startOffset%settings.StepMinutes != 0 || endOffset%settings.StepMinutes != 0 {
		writeError(w, 400, "مدت رزرو یا گام زمانی با تنظیمات تقویم سازگار نیست")
		return
	}
	today := time.Now().In(tehran)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, tehran)
	last := today.AddDate(0, 0, 9)
	if start.Before(time.Now()) || localStart.After(last) {
		writeError(w, 400, "رزرو باید از اکنون تا ۱۰ روز آینده باشد")
		return
	}
	user, err := p.API.GetUser(uid)
	if err != nil {
		writeError(w, 401, "حساب Mattermost پیدا نشد")
		return
	}
	name := user.GetDisplayName(model.ShowFullName)
	if strings.TrimSpace(name) == "" {
		name = user.Username
	}
	teamName := ""
	if teams, teamErr := p.API.GetTeamsForUser(uid); teamErr == nil && len(teams) > 0 {
		teamName = teams[0].Name
	}
	day := localStart.Format("2006-01-02")
	for attempt := 0; attempt < 8; attempt++ {
		rows, old, err := readDay(p, room.ID, day)
		if err != nil {
			writeError(w, 500, "خواندن رزروها ناموفق بود")
			return
		}
		for _, existing := range rows {
			if existing.Status != "active" {
				continue
			}
			a, _ := time.Parse(time.RFC3339Nano, existing.Start)
			b, _ := time.Parse(time.RFC3339Nano, existing.End)
			if start.Before(b) && end.After(a) {
				writeError(w, 409, "این بازه همین حالا رزرو شده؛ تقویم را تازه کنید")
				return
			}
		}
		id := model.NewId()
		now := time.Now().UTC().Format(time.RFC3339Nano)
		booking := Booking{ID: id, RoomID: room.ID, UserID: uid, Username: user.Username, TeamName: teamName, UserName: name, Title: in.Title, Description: strings.TrimSpace(in.Description), Start: start.UTC().Format(time.RFC3339Nano), End: end.UTC().Format(time.RFC3339Nano), CreatedAt: now, UpdatedAt: now, Status: "active"}
		rows = append(rows, booking)
		data, _ := json.Marshal(rows)
		if len(data) > 60000 {
			writeError(w, 413, "ظرفیت رزروهای این روز تکمیل شده است")
			return
		}
		ok, err := p.API.KVCompareAndSet(key(room.ID, day), old, data)
		if err != nil {
			writeError(w, 500, "ذخیرهٔ رزرو ناموفق بود")
			return
		}
		if ok {
			index, _ := json.Marshal(map[string]string{"roomId": room.ID, "day": day})
			if err := p.API.KVSet("booking_index_"+booking.ID, index); err != nil {
				p.API.LogWarn("Could not save booking lookup index", "booking_id", booking.ID, "error", err.Error())
			}
			writeJSON(w, 201, booking)
			return
		}
	}
	writeError(w, 409, "رزرو هم‌زمانی ثبت شد؛ تقویم را تازه کنید و دوباره تلاش کنید")
}
func (p *Plugin) cancelBooking(w http.ResponseWriter, r *http.Request, uid, id string) {
	if len(id) != 26 || !model.IsValidId(id) {
		writeError(w, 400, "شناسهٔ رزرو نامعتبر است")
		return
	}
	var input cancelRequest
	body, bodyErr := io.ReadAll(io.LimitReader(r.Body, 4097))
	if bodyErr != nil || len(body) > 4096 {
		writeError(w, 400, "درخواست لغو نامعتبر است")
		return
	}
	if len(body) > 0 && json.Unmarshal(body, &input) != nil {
		writeError(w, 400, "درخواست لغو نامعتبر است")
		return
	}
	indexBytes, err := p.API.KVGet("booking_index_" + id)
	if err != nil {
		writeError(w, 500, "خواندن رزرو ناموفق بود")
		return
	}
	var index struct {
		RoomID string `json:"roomId"`
		Day    string `json:"day"`
	}
	if len(indexBytes) == 0 || json.Unmarshal(indexBytes, &index) != nil {
		index.RoomID = input.RoomID
		index.Day = input.Day
	}
	settings, settingsErr := p.settings()
	if settingsErr != nil {
		writeError(w, 500, "خواندن تنظیمات ناموفق بود")
		return
	}
	if !roomPattern.MatchString(index.RoomID) || !dayPattern.MatchString(index.Day) {
		writeError(w, 404, "رزرو پیدا نشد")
		return
	}
	rows, old, readErr := readDay(p, index.RoomID, index.Day)
	if readErr != nil {
		writeError(w, 500, "خواندن رزرو ناموفق بود")
		return
	}
	if len([]rune(input.Reason)) > 500 {
		writeError(w, 400, "دلیل لغو باید حداکثر ۵۰۰ نویسه باشد")
		return
	}
	admin := p.isManager(uid, settings)
	for i := range rows {
		if rows[i].ID != id {
			continue
		}
		if rows[i].UserID != uid && !admin {
			writeError(w, 403, "فقط رزروکننده یا مدیر سیستم می‌تواند رزرو را لغو کند")
			return
		}
		if rows[i].UserID != uid && strings.TrimSpace(input.Reason) == "" {
			writeError(w, 400, "برای لغو مدیریتی دلیل لازم است")
			return
		}
		if rows[i].Status != "active" {
			writeError(w, 409, "این رزرو قبلاً لغو شده است")
			return
		}
		rows[i].Status = "cancelled"
		rows[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		rows[i].CancelledBy = uid
		rows[i].CancelReason = strings.TrimSpace(input.Reason)
		data, _ := json.Marshal(rows)
		ok, err := p.API.KVCompareAndSet(key(index.RoomID, index.Day), old, data)
		if err != nil {
			writeError(w, 500, "لغو رزرو ناموفق بود")
			return
		}
		if !ok {
			writeError(w, 409, "رزرو هم‌زمان تغییر کرد؛ دوباره تلاش کنید")
			return
		}
		writeJSON(w, 200, rows[i])
		return
	}
	writeError(w, 404, fmt.Sprintf("رزرو %s پیدا نشد", id))
}

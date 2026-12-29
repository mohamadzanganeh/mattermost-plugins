# SpaceBook

SpaceBook is a Mattermost plugin for booking shared rooms and studios. Admins can set the user-facing display name in the plugin's management panel. Product requirements and current decisions are tracked in [PROJECT.md](PROJECT.md).

## وضعیت

The initial implementation includes a Mattermost manifest, room booking API, daily booking UI, configurable display name, SpaceBook logo, and Persian Vazirmatn typography.

## اصل MVP

رزرو اتاق جلسه و استودیو در بازهٔ زمانی مشخص، جلوگیری از رزرو هم‌زمان، نمایش رزروکننده، و شروع دایرکت با او در Mattermost. اتصال Google Calendar و دعوت ایمیلی بیرونی در فاز بعد بررسی می‌شوند.

## ساخت

نیازمند Go 1.24.6، Node.js و npm است.

```sh
npm ci
go mod download
python3 build.py
```

بسته در `build/spacebook-0.1.0.tar.gz` ساخته می‌شود.

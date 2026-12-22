<p align="center"><img src="assets/banner.jpg" alt="Mogger Music" width="720"></p>

# Mogger Music

Group voice chat mein gaana aur video chalane wala Telegram bot: `/play`, `/vplay`, `/queue` aur baaki commands.
Har gaane ke saath ek **now-playing card** aata hai, jisme cover, title, views, progress bar aur request karne wale ka naam hota hai.
Card ke rang gaane ke cover se bante hain, isliye har gaane ka card alag dikhta hai.

<p align="center"><img src="assets/preview-card.jpg" alt="now playing card" width="640"></p>

## Kya naya hai (original TgMusicBot ke mukable)

- **Now-playing card:** 1280×720 picture. Cover blur hokar background banta hai aur artwork gol kinaron wala tile.
  Hindi titles bhi dikhte hain. Telegram file ya bina cover wale gaane par gradient tile aur pehla akshar aata hai.
- **Naya player panel:** emoji nahi, ek-rang ke media symbols. Upar ek transport bar:
  `↺ replay · ◂◂ -10s · ❚❚ pause · ▸▸ +10s · ▸▸| skip`, phir `↻ loop · mute · ≡ queue · + save`, phir `■ stop · ✕ close`.
  Buttons rangeen hain (Telegram button styles). `≡ queue` dabane par popup mein next gaane dikhte hain.
- **Play it again:** queue khatam ho ya koi stop dabaye, to **↺ play it again** button aata hai — pichla gaana wapas.
  Commands: `/replay` (current gaana shuru se) aur `/again` (pichla gaana dobara).
- **Commands menu:** message box ke paas "/" dabao — saare commands emoji aur description ke saath (bot start hote hi set ho jaate hain).
- **Saaf awaaz:** loud gaane clip hokar phat-te the; ab ffmpeg thoda headroom aur limiter lagata hai. Music container ko CPU
  priority milti hai, taaki VPS par AI/scan chalte waqt bhi awaaz na atke.
- **Naye messages:** chhote, lowercase, saaf — koi emoji nahi, sirf symbols: "♪ now playing", "+ queued", "■ session ended".
- **Naya `/start`, `/help`, `/queue`, `/settings` aur `/ping`.**
- Saare command names wahi hain: `/play /p /vplay /v /fplay /skip /pause /resume /stop /end /queue /loop /seek /remove /mute /settings ...`

## Kya chahiye

1. **Bot token:** @BotFather se Mogger Music ka token.
2. **API_ID / API_HASH:** https://my.telegram.org → API development tools.
3. **Assistant account:** ek *spare* Telegram account. Wahi voice chat join karke gaana bajata hai.
   Login VPS pe hi hota hai (OTP se). Session string kisi third-party bot se mat banwana.
4. **OWNER_ID:** apni numeric Telegram id (@userinfobot se).
5. VPS par Docker.

## Setup

```bash
git clone https://github.com/theshion/mogger-music ~/mogger-music
cd ~/mogger-music && ./music.sh setup
```

Script ek-ek karke sab poochti hai (secret values screen pe nahi dikhti), phir assistant ka login karwati hai, aur build karke start kar deti hai.
Pehla build 5–10 minute leta hai.

Paste kaam na kare to `nano music/.env` mein `API_HASH=...` aur `TOKEN=...` likh do, phir `./music.sh setup` dobara chalao.
Jo values pehle se save hain, wo dobara nahi poochi jaati.

Phir bot ko group mein admin banao ("Invite users" permission ke saath), voice chat start karo, aur `/play song ka naam` bhejo.

## Commands (VPS)

```bash
./music.sh setup     # pehli baar: sab poochna, assistant login, build, start
./music.sh update    # naya code (git pull) + build + restart
./music.sh restart   # bina pull ke build + restart
./music.sh session   # assistant account ka login dobara
./music.sh logs      # live logs
./music.sh status    # chal raha hai ya nahi
./music.sh off       # band karo (settings aur database rehte hain)
```

## Settings (`music/.env`)

| Variable | Default | Matlab |
| --- | --- | --- |
| `NOW_PLAYING_CARD` | `true` | `false` = card ki jagah sirf text (bahut chhote server ke liye) |
| `ENABLE_VPLAY` | `true` | `/vplay` (video) on/off |
| `AUTO_LEAVE` | `true` | khaali VC se assistant nikal jaata hai |
| `SONG_DURATION_LIMIT` | `3600` | ek gaana zyada se zyada kitne second ka ho |
| `START_IMG` | repo ka banner | `/start` wali photo ka link |
| `COOKIES_URL` | — | YouTube block kare tab (sirf throwaway Google account ki cookies) |

Baaki saari settings `sample.env` mein hain.

## Notes

- Saare secrets `music/.env` mein rehte hain. Sirf root unhe padh sakta hai, wo git mein nahi jaate aur Docker image mein bhi nahi.
- Video (`/vplay`) CPU khaata hai, isliye chhote VPS pe audio zyada smooth chalega.
- Card banane mein ~0.3 second lagta hai. Cover YouTube se aata hai, aur na mile to gradient card banta hai.
- Card ka design `internal/thumb/` mein hai, saare messages `internal/ui/texts.go` mein, aur buttons `internal/utils/buttons.go` mein.

## License & credits

Mogger Music, [TgMusicBot](https://github.com/AshokShau/TgMusicBot) (© Ashok Shau) ka modified version hai,
aur **GNU GPL v3** ke under hai (dekho `LICENSE` aur `NOTICE.md`). Fonts: Unbounded, Outfit, Noto Sans Devanagari (SIL OFL 1.1).

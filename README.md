<p align="center"><img src="assets/banner.jpg" alt="Mogger Music" width="720"></p>

# Mogger Music

Group voice chat mein gaana aur video chalane wala Telegram bot: `/play`, `/vplay`, `/queue` aur baaki commands.
Har gaane ke saath ek **card** aata hai jiske rang gaane ke cover se aur waveform asli audio se banti hai.

<p align="center">
  <img src="assets/preview-zine.jpg" alt="zine card" width="98%">
  <img src="assets/preview-vinyl.jpg" alt="vinyl card" width="32%">
  <img src="assets/preview-poster.jpg" alt="poster card" width="32%">
  <img src="assets/preview-cinema.jpg" alt="cinema card" width="32%">
</p>
<p align="center"><img src="assets/preview-ui.jpg" alt="player, sound page, queue and settings" width="100%"></p>
<p align="center"><i>player, sound page, queue aur settings (bot ke asli texts aur buttons se bana mockup)</i></p>

## Kya khaas hai (original TgMusicBot ke mukable)

- **4 card designs:** `zine` (default), `vinyl`, `poster`, `cinema`, ya `mix` (har gaane par alag). `/settings` → *card style*.
- **Live player:** ek group mein ek hi player message. Progress bar khud chalta hai, aur wahin se replay, ±10s, pause, skip,
  loop, queue, sound, lyrics, save aur stop. Naya gaana aate hi purana player hat jaata hai.
- **Sound effects:** bass, slowed, nightcore, 8d, lofi, concert, karaoke, crisp, soft. Saath mein speed (0.5x–2x) aur volume (10–200).
  Gaana jahan hai wahin se chalta rehta hai.
- **Lyrics:** player par *lyrics* dabao to abhi gaayi ja rahi line popup mein; `/lyrics` se poora text. Source: lrclib.net.
- **`/search`:** paanch results, number dabao aur wahi bajega.
- **`/top`:** group ka chart ek poster ki tarah (day / week / month). `/history` se pichle 10 gaane dobara.
- **Queue tools:** `/shuffle`, `/move 5 1`, `/jump 3`, `/remove 2`, `/clear`, page wali `/queue`, aur kitni der mein baari aayegi.
- **Vote skip:** controls sirf admins ke paas hon tab bhi 3 members milkar skip kar sakte hain (default off).
- **Bina gap ke:** agla gaana pehle se download ho jaata hai.
- **Session recap:** end mein kitne gaane, kitni der, aur sabse zyada picks kiske.
- **Saaf awaaz:** ffmpeg headroom + limiter, taaki loud gaane na phaten.
- **Naya private chat:** `/start` par photo, chhota text aur buttons; dark zine-collage look, har help page ki apni picture.
- **Emoji nahi:** sirf ek-rang ke media symbols.

<p align="center"><img src="assets/preview-chart.jpg" alt="group chart" width="300"></p>

## Commands (Telegram)

| Kaam | Commands |
| --- | --- |
| Bajana | `/play` `/search` `/vplay` `/mix` `/again` `/history` · admins: `/fplay` |
| Player | `/np` `/pause` `/resume` `/skip` `/stop` `/seek` `/replay` `/loop` `/mute` `/unmute` |
| Sound | `/fx` `/speed` `/volume` |
| Queue | `/queue` `/shuffle` `/move` `/jump` `/remove` `/clear` `/autoplay` |
| Group | `/top` `/lyrics` `/settings` `/auth` `/unauth` `/authlist` `/reload` |
| Playlists | `/myplaylists` `/createplaylist` `/addtoplaylist` `/removefromplaylist` `/playlistinfo` `/deleteplaylist` |
| Privacy | `/privacy` `/forgetme` |

Original bot ke command names wahi hain. Bina message ke chalana ho to aage `s` lagao: `/splay`, `/sskip`.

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
| `START_IMG` | — | `/start` par apni photo ka link. Khaali = built-in photos (3 hain, har baar alag) |
| `COOKIES_URL` | — | YouTube block kare tab (sirf throwaway Google account ki cookies) |

Baaki saari settings `sample.env` mein hain.

## Notes

- Saare secrets `music/.env` mein rehte hain. Sirf root unhe padh sakta hai, wo git mein nahi jaate aur Docker image mein bhi nahi.
- Video (`/vplay`) CPU khaata hai, isliye chhote VPS pe audio zyada smooth chalega.
- Card banane mein ~0.3 second CPU lagta hai. Cover na mile to card khud ek artwork banata hai.
- `/top` aur `/history` ke liye har gaane ka naam aur maangne wale ka naam/id 60 din tak MongoDB mein rehta hai, phir apne aap hat jaata hai.
  `/forgetme` se koi bhi apna naam turant hata sakta hai.
- Card ka design `internal/thumb/` mein hai, saare messages `internal/ui/` mein, effects `internal/fx/` mein, aur buttons `internal/utils/buttons.go` mein.

## License & credits

Mogger Music, [TgMusicBot](https://github.com/AshokShau/TgMusicBot) (© Ashok Shau) ka modified version hai,
aur **GNU GPL v3** ke under hai (dekho `LICENSE` aur `NOTICE.md`). Fonts: Unbounded, Outfit, Noto Sans Devanagari, Anton (SIL OFL 1.1), Special Elite, Permanent Marker (Apache 2.0).
Statue models: [Three D Scans](https://threedscans.com) (copyright-free), dekho `tools/dm-art`.

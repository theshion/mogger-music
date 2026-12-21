# Mogger Music

Telegram group voice chat mein gaana / video chalane wala bot — `/play`, `/vplay`.

Ye repo sirf ek setup script hai: `music.sh` [TgMusicBot](https://github.com/AshokShau/TgMusicBot)
(GPL-3.0, Ashok Shau) ko ek pinned commit par download karke Docker mein build aur start karta hai,
apne MongoDB ke saath. Moderation bot (edit-guard-bot) se bilkul alag chalta hai.

## Kya chahiye

1. **Bot token** — @BotFather se Mogger Music ka token.
2. **API_ID / API_HASH** — https://my.telegram.org → API development tools.
3. **Assistant account** — ek *spare* Telegram account. Yahi voice chat join karke bajata hai.
   Login VPS par hi hota hai (OTP); session string kisi third-party bot se mat banwao.
4. **OWNER_ID** — apni numeric Telegram id (@userinfobot).
5. VPS par Docker.

## Setup

```bash
git clone https://github.com/theshion/mogger-music ~/mogger-music
cd ~/mogger-music && ./music.sh setup
```

Script sab ek-ek karke poochti hai (secret wali values screen par nahi dikhti), assistant ka
login karwati hai, phir build karke start karti hai. Pehla build 5–10 minute.

Paste kaam na kare to `nano music/.env` mein `API_HASH=...` aur `TOKEN=...` likh do aur
`./music.sh setup` dobara chalao — jo values save hain wo dobara nahi poochi jaati.

Phir bot ko group mein admin banao ("Invite users" ke saath), voice chat start karo,
`/play song ka naam` ya `/vplay ...` bhejo.

## Commands

```bash
./music.sh setup     # pehli baar: sab poochna, assistant login, build, start
./music.sh session   # assistant account ka login dobara
./music.sh update    # dobara build + restart
./music.sh logs      # live logs
./music.sh status    # chal raha hai ya nahi
./music.sh off       # band (settings aur database rehte hain)
```

## Notes

- Sab secrets `music/.env` mein (sirf root padh sakta hai, git mein nahi jaata).
- Video (`/vplay`) CPU khaata hai; chhote VPS par audio zyada smooth.
- YouTube VPS IPs ko kabhi block karta hai — tab `COOKIES_URL` chahiye. Sirf throwaway Google
  account ki cookies, aur kabhi commit mat karna.
- MongoDB container `tgmusic-mongo` (768 MB tak), bot `tgmusic` (1.5 GB tak).

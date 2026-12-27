# Dcore — Hướng dẫn tiếng Việt từ A đến Z

Đây là README chính thức của bản firmware **Dcore v2.0.2** trong repo
`https://github.com/trankhanhduy2929-beep/techo5dot_mod`.

- Branch chính: **`main`**
- Release hiện tại: **`dcore-v2.0.2`**
- Source: `techo5/` (daemon Go) + `techo5-dot/` (installer, rootfs, kernel module, release tools)

> Bản gốc: TECHO5 Dot của HuskerMinion (MIT). Bản này thêm:
> - **API ESPHome mặc định KHÔNG dùng key** (plaintext).
> - Bật/tắt key và đặt key tùy ý trên trang setup.
> - **Wi-Fi motion** (cảm biến chuyển động bằng Wi-Fi/RCPI).
> - **Phím tắt** nhấn 2/3 lần nút Action.
> - **Đèn ring tự giảm khi phòng tối**.
> - **Update online/OTA** từ chính repo này, ký bằng release key riêng.
> - **Loa to hơn mặc định** (Dcore v2.0.2): Speaker gain +6 dB, Louder top volume và Louder speech bật sẵn.
> - **Điền key và chọn giọng ngay trong Home Assistant**: trang con **Voice assistant** của thiết bị ESPHome.
> - **Gemini Live + chọn giọng nói** và **nhiều API key** (tự xoay key) cho cả realtime voice.

---

## 1. Đây là gì?

Biến Echo Dot 2 thành một **voice satellite của Home Assistant** chạy Linux (Alpine), không
còn Fire OS/Android khi hoạt động, không gửi giọng nói lên Amazon. Firmware nằm trong phân vùng
recovery; Fire OS và TWRP gốc vẫn còn trong máy để quay lại khi cần.

Các tính năng chính:

- 7 micro, echo cancellation, wake word trên máy.
- ESPHome native API (Home Assistant nhận như thiết bị ESPHome).
- Media player, Assist, timer/alarm, thông báo, nhạc (Sendspin, AirPlay, Spotify Connect, DLNA).
- Bluetooth speaker/proxy, SIP call, Drop In, SSH, Tailscale/NetBird.
- **API key mặc định tắt**; bật/tắt và đổi key trên trang setup.
- **Wi-Fi motion**: dùng chính chip Wi-Fi làm cảm biến chuyển động.
- **Phím tắt**: 2 lần nhấn = radio (mặc định), 3 lần nhấn = tùy chọn.
- **Ring tự giảm khi tối**.
- **STT/TTS/AI trực tiếp**: Wyoming, OpenAI, Groq, Google Cloud, ElevenLabs hoặc endpoint tùy chỉnh;
  có thể chạy không cần HA Assist. Realtime voice với OpenAI/xAI/Google Gemini Live, chọn được giọng,
  nhập nhiều key tự xoay khi hết quota; cấu hình được ngay trong Home Assistant.
- **Cập nhật online** qua Home Assistant, A/B slot, tự rollback nếu không lên.

---

## 2. Tương thích

| Thiết bị | Codename | Model | Ghi chú |
|---|---|---|---|
| Echo Dot 2 (2016) | `biscuit` | RS03QR | **Bản này được làm cho máy này**; Wi-Fi motion hoạt động |
| Echo 2nd gen (2017) | `radar` | XC56PY | Cùng nền tảng Dot 2; rootfs/echod giống; Wi-Fi motion dùng được |
| Echo Dot 3 (2018) | `donut` | D9N29T | Rootfs/echod KHÁC; bản `arm-dot` này **không** cài cho Donut |
| Echo Input (2018) | `cupcake` | C1125P | Như Dot 3, không dùng bản này |
| Echo Show/Spot | — | — | Dùng repo Dcore gốc, không dùng bản này |

**Fire OS khuyến nghị:** 6.5.7.4.1 (`NS65741`, build 8146). Bản mod này cũng đã cài được trên
một máy Fire OS 6.5.7.5 (`NS6575`, build 8349) và chạy bình thường, nhưng đó không phải bản
được tài liệu gốc bảo đảm. Nếu gặp lỗi Wi-Fi/âm thanh lạ trên 6575, hạ về 6574.1 trước khi cài.

**Điều kiện bắt buộc:** máy đã **unlock bằng amonet** và đang ở một trong hai trạng thái:

- Fire OS có **root adb** (`adb shell id` trả `uid=0`), hoặc
- **TWRP** (`adb devices` thấy `recovery`).

Máy chưa unlock thì **không cài được** bản này. Phần unlock không nằm trong repo; làm theo
hướng dẫn gốc (R0rt1z2/amonet, XDA thread của Echo Dot 2) và tự chịu rủi ro.

---

## 3. Cảnh báo trước khi làm

- Unlock/flash có thể **brick máy**, mất dữ liệu, mất bảo hành. Chỉ làm trên máy bạn sở hữu.
- Luôn cắm điện ổn định, không rút USB khi đang ghi.
- **Giữ thư mục `backups/<serial>/`** mà installer tạo ra. Đó là đường về TWRP/Fire OS.
- Không đưa các file sau lên git/GitHub: `firmware/`, `secrets/`, token, private key, `build/`,
  `backups/`, file `.bin`/`.zip` của Amazon.
- API key tắt (mặc định) nghĩa là **ai trong LAN cũng điều khiển được loa**. Chỉ để tắt trên
  mạng tin cậy; bật key nếu nhà có khách/thiết bị lạ.

---

## 4. Cần chuẩn bị

- 1 Echo Dot 2 đã unlock (TWRP hoặc root adb), Fire OS 6.5.7.4.1 (hoặc 6575 như đã nói).
- Cáp **micro-USB có dữ liệu** (cáp chỉ sạc không được).
- PC Windows/Linux/macOS có:
  - Python 3
  - `adb` và `fastboot` (Android platform-tools)
  - `git`
- Home Assistant đang chạy (cùng LAN với loa).
- Wi-Fi 2.4 GHz hoặc 5 GHz mà Dot 2 bắt được (máy hiện tại dùng được cả hai).

### Windows

- Cài Python 3, nhớ tick **Add python.exe to PATH**.
- Tải platform-tools, giải nén, thêm thư mục vào PATH.
- Cài Git for Windows.
- Mở **PowerShell** hoặc **CMD**. Trong hướng dẫn này, nếu dùng Windows thì gõ `python` thay
  cho `python3`.

Kiểm tra:

```powershell
python --version
adb version
git --version
```

> Nếu đang dùng WSL: USB của Echo không tự vào WSL. Hãy chạy installer bằng **Python trên
> Windows** (như hướng dẫn này), hoặc cấu hình usbipd. Cách đơn giản nhất là dùng PowerShell.

---

## 5. Kiểm tra máy Echo trước khi cài

Cắm Dot 2 vào PC bằng cáp micro-USB (đây cũng là nguồn điện của Dot). Chạy:

```powershell
adb devices -l
```

Kết quả mong đợi: serial của máy, trạng thái **`device`** (Fire OS root) hoặc **`recovery`**
(TWRP). Ví dụ:

```
G090L91181330QUK       device product:biscuit_puffin model:AEOBC device:biscuit_puffin
```

Kiểm tra root nếu đang ở Fire OS:

```powershell
adb shell id
```

Phải thấy `uid=0(root)`.

Nếu chưa thấy máy: đổi cáp, thử cổng USB khác, kiểm tra driver ADB, hoặc đưa máy vào TWRP
(giữ Volume Up khi cắm nguồn — tùy bản unlock).

---

## 6. Tải project

```powershell
cd D:\Projects
git clone https://github.com/trankhanhduy2929-beep/techo5dot_mod
cd techo5dot_mod\techo5-dot
```

Cấu trúc repo:

```
techo5dot_mod/
├── techo5/              # source daemon (Go) — dùng khi build
├── techo5-dot/          # installer, rootfs tools, kernel module, release scripts
│   ├── tools/install-dot.py
│   ├── tools/set-wifi.py
│   ├── tools/techo5lib.py
│   ├── tools/dotimage.py
│   ├── tools/linux/kmod/   # hassmic_rcpi.c + .ko (Wi-Fi motion)
│   └── docs/
├── secrets/             # KHÔNG có trên git: private key, token (local)
└── README.md
```

Chỉ cần thư mục `techo5-dot` để cài. `techo5` là source daemon, cần khi build bản mới.

---

## 7. Cài firmware (một lệnh)

Trong `techo5dot_mod\techo5-dot`:

### 7.1 Chạy thử khô (không ghi gì vào máy)

```powershell
python tools\install-dot.py --dry-run
```

Nó sẽ:

1. Tìm Dot 2 đang cắm.
2. Kiểm tra board (`biscuit`/`radar`/...), Fire OS, root adb/TWRP.
3. **Backup** các phân vùng boot quan trọng vào `backups/<serial>/` (preloader, kb, dkb, lk_a/b,
   tee1/2, expdb, misc, persist, boot_a/b, recovery).
4. Tải **release mới nhất** từ repo này, kiểm tra manifest bằng release key riêng, tải rootfs,
   kernel, rescue.
5. Build boot image cho đúng máy (từ recovery backup của chính máy).
6. In ra boot image/rootfs, **không ghi vào Echo**.

Nếu bước này báo lỗi, dừng lại và xử lý trước khi cài thật.

### 7.2 Cài thật

```powershell
python tools\install-dot.py
```

Hoặc chỉ định rõ bản và tên:

```powershell
python tools\install-dot.py --serial G090L91181330QUK --name "Echo Dot phòng khách" --release dcore-v2.0.2
```

Các tùy chọn hữu ích:

- `--release dcore-v2.0.2` — chọn bản (mặc định `latest` = bản mới nhất).
- `--name "Tên"` — tên Home Assistant cho máy chưa có identity.
- `--wifi "TEN_WIFI"` — nếu Fire OS chưa lưu Wi-Fi; sẽ hỏi mật khẩu.
- `--wifi-passphrase-file <file>` — đọc mật khẩu Wi-Fi từ file (cho script).
- `--ssh-key <file.pub>` — thêm SSH key (tùy chọn).
- `--serial <serial>` — chọn đúng máy khi cắm nhiều Echo.

Installer sẽ:

1. Backup (nếu chưa có) và kiểm tra md5.
2. Ghi boot image vào phân vùng **recovery**.
3. Ghi root filesystem vào **slot a**.
4. Giữ (hoặc tạo) identity Home Assistant: tên + key.
5. Reboot vào Dcore Linux, chờ console USB báo healthy.
6. In địa chỉ và (nếu có) key.

> **Lưu ý về key in ra:** bản mod này **mặc định API không dùng key**. Installer vẫn in key
> trong backup (identity cũ), nhưng khi thêm vào HA bạn **để trống key**. Chỉ dùng key đó nếu
> bạn bật encryption trên trang setup (xem mục 10).

### 7.3 Nếu installer báo "API port did not answer"

Một số mạng tách băng tần 2.4/5 GHz hoặc bật AP isolation: **PC không gọi được IP mới của loa**
dù loa đã lên. Installer vẫn đã ghi xong. Kiểm tra bằng console USB hoặc Home Assistant:

```powershell
# qua console USB (installer/techo5lib dùng được), hoặc xem trên HA
pidof echod
ifconfig wlan0
```

Nếu echod chạy và có IP, bỏ qua cảnh báo đó. Thêm máy vào HA theo mục 9.

---

## 8. Sau khi cài: máy đang ở đâu?

- Firmware chạy từ phân vùng recovery; Fire OS vẫn ở slot a/b, TWRP được giữ trong store
  (`to-twrp` đưa lại).
- Root filesystem ở slot a; có A/B để update online.
- Dữ liệu/thiết lập ở `/data/techo5-linux/`.
- Địa chỉ IP lấy từ DHCP; có thể đổi sau reboot hoặc đổi Wi-Fi.
- Tên mDNS dạng `echo-dot-...local` (tùy tên); trang setup ở cổng **8181**, ESPHome API ở
  cổng **6053**.

Hai máy hiện tại trong nhà (ví dụ):

| Máy | IP | Tên HA | API |
|---|---|---|---|
| Echo cũ | `192.168.1.154` | `Echo Dot phòng khách` | tắt (plaintext) |
| Echo mới | `192.168.1.150` | `phong_may` | tắt (plaintext) |

---

## 9. Thêm vào Home Assistant

1. HA → **Settings → Devices & services**.
2. Nếu có mục **Discovered** tên thiết bị (ESPHome) → **Add**.
3. Nếu không: **Add Integration → ESPHome**, nhập:
   - Host: IP của loa (ví dụ `192.168.1.154`)
   - Port: `6053`
   - Encryption key: **để trống** (vì API đang tắt)
4. Đặt tên/area cho thiết bị.
5. Vào entry ESPHome → **Configure** → bật **Allow the device to perform Home Assistant actions**
   (cần cho một số tính năng/automation).
6. Vào **Settings → Voice assistants**, chọn pipeline (STT/LLM/TTS) cho thiết bị; chọn wake word
   trên thiết bị (mặc định `Alexa`).

### Nếu HA đã có entry cũ

Bản mod tắt key, nên entry cũ còn key sẽ **không kết nối được** (log Dot báo
`wire: bad frame indicator byte`). Cách sửa:

1. HA → Devices & services → ESPHome → entry cũ → **Delete**.
2. **Add Integration → ESPHome** lại với **key trống** như trên.
3. Không cần xóa dữ liệu trên loa.

### Nếu loa tự báo cần key dù đang để tắt

Một Home Assistant/ESPHome client khác từng thêm loa **có key** sẽ provision key lên loa.
Log echod có `encryption key provisioned`, mDNS chuyển `key=set`; HA sau đó thấy thiết bị cần key
và hỏi. Cách đưa về plaintext:

1. Vào setup page → **Network → Home Assistant API** → tắt **Encrypt the API with a key** → Save.
2. Hoặc khởi động lại echod (rút/cắm điện hoặc `killall echod` qua USB console).
3. Kiểm tra log có `plaintext api: no encryption` và `advertising over mdns ... key=none`.
4. Xóa entry ESPHome cũ trong HA rồi Add lại với **key trống**; đừng dán key trong
   `backups/<serial>/home-assistant.key`.

Nếu một HA khác vẫn còn entry của loa với key, nó có thể provision lại; xóa entry ở HA đó.

---

## 10. API key: bật/tắt và đổi key

### Mặc định

- **Tắt** (`Encrypt = false`): API là **plaintext**. Ai trong LAN cũng điều khiển được loa.
- Key cũ vẫn được giữ trong file `/data/misc/echolocal/psk` (và trong backup), để bật lại dùng
  tiếp hoặc đổi.

### Bật/tắt/đổi trên loa

1. Giữ nút **Action khoảng 1 giây** → mở `http://<IP-loa>:8181/setup`.
2. Bấm **Action** một lần nữa để cho trình duyệt vào (trang hỏi).
3. Vào tab **Network** → mục **Home Assistant API**.
4. Chọn:
   - **Encrypt the API with a key**: bật/tắt.
   - **Key (base64, 32 bytes)**: key hiện tại; có thể sửa thành key bạn muốn.
   - Bật mà để trống → loa tự tạo key mới và hiện trên trang.
5. **Save**. Loa sẽ reconnect API.
6. Trong HA: xóa entry ESPHome cũ và Add lại:
   - Nếu key bật: nhập key đang hiện trên trang setup.
   - Nếu key tắt: để trống.

### Lưu ý bảo mật

- Trang setup là HTTP thường; chỉ mở khi đang đứng cạnh loa và bấm nút. Không mở ra Internet.
- Key/private key không bao giờ đưa lên git. Token GitHub cũng vậy.
- Nếu bật key, HA phải có đúng key; nếu đổi key, phải sửa entry HA (hoặc xóa/add lại).

---

## 10.1. Chạy trực tiếp với dịch vụ STT / TTS / AI

Ngoài Home Assistant Assist, loa có thể tự chạy cả lượt nói chuyện: **STT → AI → TTS**.
Không cần HA cho phần voice (HA vẫn cần nếu muốn điều khiển entity của HA).

Vào **Voice → Voice assistant → Answered by** = `Speech and a chat model, directly`, rồi điền:

| Phần | Provider | Endpoint / Model / Voice |
|---|---|---|
| STT | Wyoming | `IP:10300` (faster-whisper) |
| STT | OpenAI | `https://api.openai.com/v1`, model `whisper-1` |
| STT | Groq | `https://api.groq.com/openai/v1`, model `whisper-large-v3-turbo` |
| STT | Google Cloud | `https://speech.googleapis.com`, key Google Cloud |
| STT | ElevenLabs | `https://api.elevenlabs.io`, model `scribe_v1` |
| STT | Custom | Endpoint OpenAI-compatible của bạn |
| TTS | Wyoming | `IP:10200` (Piper), voice `vi_VN-...` nếu có |
| TTS | OpenAI | `https://api.openai.com/v1`, model `tts-1`, voice `alloy` |
| TTS | Groq | `https://api.groq.com/openai/v1`, model `playai-tts` (nếu tài khoản có) |
| TTS | Google Cloud | `https://texttospeech.googleapis.com`, voice `vi-VN-Standard-A` |
| TTS | ElevenLabs | `https://api.elevenlabs.io`, Voice ID (trống = Rachel), model `eleven_multilingual_v2` |
| TTS | Custom | Endpoint OpenAI-compatible của bạn |
| AI | OpenAI | `https://api.openai.com/v1`, model như `gpt-4o-mini` |
| AI | Groq | `https://api.groq.com/openai/v1`, model như `llama-3.3-70b-versatile` |
| AI | Google Gemini | `https://generativelanguage.googleapis.com/v1beta/openai`, model như `gemini-2.5-flash` |
| AI | Custom | Endpoint OpenAI-compatible, ví dụ Ollama/llama.cpp/LiteLLM |

- **Chỉ cần chọn Provider, dán key, chọn Language.** Endpoint/Model/Voice để trống là tự chọn.
- **Language**: điền `vi` cho tiếng Việt. Google tự đổi thành `vi-VN`; OpenAI/Groq/ElevenLabs nhận `vi`.
- **Nhiều key**: dán mỗi dòng một key (hoặc cách nhau bằng dấu phẩy). Khi key đầu hết quota/bị từ chối
  (401, 402, 403), bị rate limit (429) hoặc lỗi 5xx, loa tự thử key kế tiếp. Có thể dán cả key của
  nhiều tài khoản khác nhau. Key lưu trên loa, không hiện lại sau khi Save.
- **Model mặc định khi để trống**:
  - STT: OpenAI `whisper-1`, Groq `whisper-large-v3-turbo`, ElevenLabs `scribe_v1`; Google không cần model.
  - TTS: OpenAI `tts-1` + voice `alloy`, Groq `playai-tts` + `Fritz-PlayAI`, ElevenLabs
    `eleven_multilingual_v2` + voice Rachel, Google tự chọn voice theo Language.
  - AI: OpenAI `gpt-4o-mini`, Groq `llama-3.3-70b-versatile`, Gemini `gemini-2.5-flash`.
- **Custom**: dùng API OpenAI-compatible (`/audio/transcriptions`, `/audio/speech`, `/chat/completions`).
  Có thể dán đầy đủ endpoint hoặc base URL; loa tự nối path.
- **Model** phải hỗ trợ **tool calling** nếu muốn AI tự đặt timer/alarm, mở radio, chỉnh volume,
  gọi máy khác. Không hỗ trợ tool thì vẫn trả lời, nhưng không điều khiển được loa.
- **Google/ElevenLabs** ở đây là API cloud chính thức; cần bật billing/API key tương ứng.
- **Groq TTS** phụ thuộc model/tài khoản Groq; nếu tài khoản không có TTS, dùng OpenAI/ElevenLabs
  hoặc custom endpoint.
- Không chạy STT/TTS/LLM local ngay trên Dot 2 được; hãy đặt Wyoming/LLM trên HA, mini PC,
  Raspberry Pi hoặc dùng cloud.

### Realtime voice (một key AI, không cần STT/TTS riêng)

Vào **Voice → More → Realtime voice**:

- Provider: **OpenAI**, **xAI (Grok)** hoặc **Google Gemini Live**.
- **API keys (one per line)**: dán một hoặc **nhiều key**, mỗi dòng một key hoặc cách nhau bằng dấu
  phẩy. Khi key trước hết quota/bị từ chối (401/402/403), bị giới hạn tốc độ (429) hoặc lỗi 5xx,
  loa tự thử key kế tiếp. Đổi provider hoặc relay thì key cũ bị xóa để không gửi sang nơi khác —
  hãy chọn lại provider/relay trước rồi mới dán key.
- **Voice**: bấm vào ô sẽ thấy danh sách giọng của từng provider — Google Gemini Live có 30 giọng
  (mặc định **Puck**, còn có Kore, Charon, Fenrir, Aoede, Leda, Orus, Zephyr, ...); OpenAI có marin
  (mặc định), alloy, ash, ballad, coral, echo, sage, shimmer, verse, cedar; xAI có Ara (mặc định),
  Eve, Leo, Rex, Sal. Có thể gõ tay tên giọng mới nếu provider thêm giọng sau này.
- **Model**: để trống dùng mặc định (`gemini-2.5-flash-native-audio-latest` cho Gemini Live,
  `gpt-realtime` cho OpenAI, `grok-voice` cho xAI) hoặc gõ tên model khác.
- Tick wake word muốn dùng realtime voice → **Save**.
- Loa gửi audio trực tiếp lên provider và nhận giọng nói về; mặc định giới hạn **30 phút/ngày**.
- Muốn AI điều khiển Home Assistant: thêm **MCP Server** trong HA, tạo token user không admin rồi
  dán vào ô **Home Assistant token for its MCP server**.

### Điền key và chọn giọng ngay trong Home Assistant (không cần mở web)

Trong Home Assistant, mở thiết bị ESPHome của loa → trang con **Voice assistant** (HA hiển thị tên
dạng `Echo Dot ... voice assistant`). Các thực thể ở đó dùng cùng thiết lập với trang setup:

| Thực thể | Ý nghĩa |
|---|---|
| **Answered by** | `Home Assistant` hoặc `Direct` (STT → AI → TTS trực tiếp) |
| **Speech-to-text provider / endpoint / model** | Chọn provider, endpoint, model; để trống endpoint/model là dùng mặc định |
| **Speech-to-text API keys (comma-separated)** | Dán một hoặc nhiều key, cách nhau bằng dấu phẩy; trạng thái chỉ hiện `N keys saved`, không hiện key |
| **Text-to-speech provider / endpoint / model / voice** | Chọn provider, endpoint, model, giọng đọc; tiếng Việt gợi ý `vi-VN-Standard-A`/`vi-VN-Neural2-A` cho Google |
| **Text-to-speech API keys (comma-separated)** | Nhiều key, tự xoay khi hết quota/bị từ chối |
| **Chat provider / endpoint / model** | OpenAI, Groq, Google Gemini hoặc endpoint OpenAI-compatible (Ollama/llama.cpp) |
| **Chat API keys (comma-separated)** | Nhiều key cho AI, tự xoay |
| **Realtime provider** | `Google Gemini Live`, `OpenAI`, `xAI (Grok)` hoặc `Off` |
| **Realtime API keys (comma-separated)** | Nhiều key cho Gemini Live/OpenAI/xAI, tự xoay |
| **Realtime voice** | Chọn giọng từ danh sách (Gemini Live: Puck, Kore, Charon, Fenrir...; có nhãn `Google Gemini · ...`) |
| **Realtime model / Realtime relay** | Để trống dùng mặc định; relay chỉ nhận `wss://` |
| **Realtime minutes a day** | Giới hạn phút realtime mỗi ngày |
| **Home Assistant MCP token** | Token cho AI điều khiển HA (hiển thị `saved` khi đã lưu; xóa trắng để bỏ) |

Trên trang con **Assistant 1 / Assistant 2** có switch **Realtime voice**: bật lên thì wake word đó
sẽ được trả lời bằng realtime voice (Gemini Live/OpenAI/xAI) thay vì pipeline thường.

Lưu ý khi điền trên HA:

- Ô key chỉ hiện số lượng (`2 keys saved`), **không hiện lại key**; nhập danh sách mới sẽ **thay toàn
  bộ** key cũ. Muốn xóa hết thì để trống ô rồi Set.
- Đổi provider hoặc endpoint sẽ tự xóa key cũ của dịch vụ đó (bảo mật); hãy chọn provider/endpoint
  trước rồi dán key sau.
- Trang setup web vẫn dùng được bình thường và đồng bộ cùng cấu hình; ô key trên web cho nhập mỗi
  dòng một key.

---

## 11. Trang setup

- Giữ **Action ~1 giây** → `http://<IP>:8181/setup`.
- Bấm **Action** một lần nữa để cho browser vào.
- Các tab: **Status**, **Alarms & Timers**, **Sound**, **Voice**, **Screen**, **Cameras**,
  **Network**, **Privacy**, **System**.
- Mục hay dùng:
  - **Voice → Voice assistant**: chọn HA Assist hoặc STT/TTS/AI trực tiếp.
  - **Voice → More → Realtime voice**: OpenAI/xAI/Google Gemini Live, nhiều key, danh sách giọng.
  - **Network → Wi-Fi**: đổi/quét Wi-Fi.
  - **Network → Home Assistant API**: bật/tắt/đổi key.
  - **System → Action button**: phím tắt 2/3 lần.
  - **System → Ring**: đèn ring tự giảm khi tối, walk khi khởi động.
  - **System → Wi-Fi motion**: bật cảm biến chuyển động Wi-Fi.
  - **System → Updates**: kênh update, tự cài.
  - **Privacy → Setup page**: bật/tắt trang setup.

Trang chỉ mở khi được yêu cầu (giữ nút hoặc switch trên HA); không phải web server luôn mở.

---

## 12. Đổi Wi-Fi

### Cách 1 — Trang setup (đang còn mạng cũ)

1. Giữ Action → mở `http://<IP>:8181/setup` → bấm Action để vào.
2. **Network → Wi-Fi → Scan for networks** → chọn mạng → nhập mật khẩu → **Add network**.
3. Nó giữ mạng cũ; nếu mạng mới trong tầm thì chuyển ngay, IP sẽ đổi. Tìm lại bằng mDNS
   (`echo-dot-...local`) hoặc trong HA.
4. Nếu mạng mới không trong tầm, nó lưu lại và tự vào khi bạn mang loa đến đó.

### Cách 2 — Qua USB (không cần mạng)

```powershell
cd D:\Projects\techo5dot_mod\techo5-dot
python tools\set-wifi.py --serial G090L91181330QUK --ssid "TEN_WIFI"
```

Nhập mật khẩu khi được hỏi (không hiện). Đợi ~1 phút; nó in IP mới.

Đổi mật khẩu cho mạng hiện tại: dùng đúng SSID và nhập mật khẩu mới.

### Cách 3 — Improv BLE (đã mất mạng cũ)

1. Giữ **Mute khoảng 5 giây** → ring chuyển **teal**.
2. Mở **Home Assistant** → Settings → Devices & services → **Improv via BLE** (mục Discovered),
   hoặc Chrome/Edge mở `https://www.improv-wifi.com/` (Web Bluetooth), hoặc ESPHome web tools.
3. Chọn loa → nhập Wi-Fi mới.
4. Lưu ý: **HA “Improv via BLE” không có nút scan**; muốn scan thì dùng **trang setup** (nếu còn
   mạng) hoặc **ESPHome web tools**/client có scan.

---

## 13. Các tính năng mod

### 13.1 Phím tắt nút Action

Cấu hình: **System → Action button**.

- **Two presses** — mặc định: **Radio on/off** (đài lưu trên máy). Có thể đổi:
  - Radio on/off
  - Next radio station
  - Play/pause
  - Next track / Previous track
  - LED ring on/off
  - Open setup page
  - Do not disturb on/off (intercom/call)
  - Bluetooth pairing on/off
  - Microphone mute on/off
  - Sleep in 30 minutes / 1 hour
  - Nothing
- **Three presses** — mặc định: Nothing. Chọn một hành động như trên.

Cách hoạt động:

- Lần nhấn đầu tiên vẫn có thể bắt đầu lượt trợ lý; khi shortcut chạy, nó **hủy lượt đó**.
- Nếu đặt hành động cho 3 lần nhấn, hành động 2 lần nhấn **chờ ~0,45 giây** để phân biệt 2 hay 3.
- HA vẫn nhận event `double_press`/`triple_press`; nếu có automation HA trùng thao tác, bỏ nó đi
  để tránh chạy hai lần.

### 13.2 Đèn ring tự giảm khi tối

- Mặc định **bật**.
- Dùng cảm biến ánh sáng của Dot:
  - Dot 2 Fire OS 6575: `/sys/bus/i2c/devices/0-0039/als_lux`
  - Dot 2 Fire OS 6574.1: `/sys/bus/iio/devices/iio:device0/illuminance0_input`
- Phòng tối (≤ 2 lux): ring còn **20%**; phòng sáng (≥ 200 lux): **100%**; ở giữa giảm dần.
- Áp dụng cho wake/listening/thinking/reply, lỗi và đèn ring HA.
- Tắt: **System → Ring → Dim the ring in a dark room** (bỏ tick) → Save.
- HA vẫn có thể hiển thị đèn ring 100% trong khi ring thực tế mờ — đó là bình thường.

### 13.3 Wi-Fi motion (cảm biến chuyển động bằng Wi-Fi)

Cấu hình: **System → Wi-Fi motion**.

- **Bật**: tick **Wi-Fi motion sensor (experimental)**.
- **Sensitivity**: 1–10 (mặc định 5).
  - 1 = chỉ khi ai đi ngang qua đường truyền.
  - 5 = mức đo trung bình.
  - 10 = rất nhạy (dễ báo giả).
- Nó dùng module kernel `hassmic_rcpi.ko` (có sẵn trong rootfs tại
  `/usr/local/lib/hassmic_rcpi.ko`). Module load lần đầu khi bật, nằm đến khi reboot.
- HA có:
  - Switch **Wi-Fi motion**
  - Number **Wi-Fi motion sensitivity**
  - Binary sensor **Motion** (device class motion)
- Đây là **chuyển động**, không phải hiện diện: ngồi yên không thấy. Motion giữ **30 giây** sau
  bước cuối.
- CHỈ dùng cho Dot 2/Echo 2nd gen (gen2 driver); **không** cho Dot 3/Donut.
- Nếu báo giả nhiều: hạ sensitivity (2–3). Nếu không thấy: tăng (6–8).
- Cảnh báo trong log:
  `addons: catalog not signed by the release key` — do catalog add-on chính thức ký bằng key
  gốc, không liên quan Wi-Fi motion; bỏ qua.

### 13.4 Các tính năng gốc vẫn còn

Media player, Assist, timer/alarm, radio, nhạc, Bluetooth, AirPlay, Spotify Connect, DLNA,
Sendspin, Snapcast, SIP call, Drop In, SSH, Tailscale/NetBird, light ring, EQ, volumes riêng.

### 13.5 Loa to hơn mặc định (fix lỗi loa nhỏ)

Từ **Dcore v2.0.2**, cấu hình mặc định đã bật sẵn:

- **Speaker gain = +6 dB** (mức tối đa của driver gain trên Dot 2; trước đây mặc định 0 dB).
- **Louder top volume** = bật (các bước âm lượng trên 16 to hơn tới +8 dB).
- **Louder speech** = bật (nén giọng nói/trả lời để phần nhỏ của từ nghe rõ hơn).

Nếu máy đang có file cấu hình cũ chưa có các mục này, OTA tự áp dụng mặc định mới; nếu bạn đã chủ
động chọn 0 dB hoặc tắt các switch đó thì giữ nguyên lựa chọn của bạn.

Chỉnh lại trong HA (thực thể thuộc trang **playback**) hoặc **Sound** trên trang setup:

- **Speaker gain** — giảm về 0 dB nếu tiếng bị rè ở âm lượng cao/bass mạnh.
- **Louder top volume** — tắt nếu không cần to ở các bước trên 16.
- **Louder speech** — tắt nếu không thích giọng nén, hoặc bật để lời nói rõ/to hơn.
- **Volume** / **Voice volume** — âm lượng tổng và mức riêng cho trả lời/thông báo.

---

## 14. Update online / OTA

- Bản này tự kiểm tra **release trên repo này** (`trankhanhduy2929-beep/techo5dot_mod`), xác
  minh manifest bằng release key riêng.
- Home Assistant hiện **Update card** khi có bản mới.
- Cài update: HA → entry thiết bị → **Update**; hoặc **Settings → System → Updates** trên
  trang setup.
- Update ghi vào slot còn trống, reboot thử; nếu không healthy sẽ **tự quay lại slot cũ**.
- **Auto install**: tùy chọn trên trang setup; mặc định tắt. Có thể bật beta/stable.
- Bản hiện tại `dcore-v2.0.2`; các bản sau chỉ cần tạo release mới cùng repo; không cần cài USB.
- Update online không mang boot image/kernel; chỉ root filesystem. Nếu cần đổi boot image
  (kernel), dùng `tools/update-boot.py` (xem docs gốc).

---

## 15. Backup và quay lại

### Backup

Installer tạo `backups/<serial>/` gồm:

- `preloader`, `kb`, `dkb`, `lk_a/b`, `tee1/2`, `expdb`, `misc`, `persist`, `boot_a/b`,
  `recovery`
- `home-assistant.key`, `techo5-dot-linux.img`

**Giữ thư mục này**. Ví dụ hiện tại:

- `D:\Projects\techo5-dot\backups\G090L91181330QUK`
- `D:\Projects\techo5-dot\backups\G090LF1180171017`

### Quay lại TWRP (khi Dcore đang chạy)

Bật SSH trong HA, rồi:

```sh
to-twrp --yes
```

Máy flash lại TWRP từ store và reboot vào TWRP. Từ TWRP quay lại Linux:

```sh
adb shell sh /cache/techo5/back-to-linux.sh
```

### Quay lại Fire OS/TWRP từ fastboot (khi không vào được Linux)

Từ amonet fastboot, dùng backup:

```sh
fastboot -s <serial> flash recovery backups/<serial>/recovery.img
fastboot -s <serial> flash misc     backups/<serial>/misc.img
fastboot -s <serial> reboot
```

### Rescue

Sau 5 lần boot không healthy, máy vào **rescue** với console USB/SSH. Trên console:

```sh
techo5-retry
```

Xem log/boot crumbs: `tools/linux/readmisc.sh` chạy trên máy qua adb (TWRP/Fire OS).

---

## 16. Troubleshooting

### Installer báo "API port did not answer"

- Loa đã lên nhưng PC không gọi được (khác băng tần/AP isolation). Kiểm tra console USB:
  `pidof echod`, `ifconfig wlan0`.
- Thử thêm vào HA bằng IP mới; nếu HA cũng không gọi được, kiểm tra firewall/router.
- Không cần chạy lại installer nếu rootfs đã ghi xong.

### HA không thấy thiết bị

- HA Docker mặc định không thấy mDNS → dùng `network_mode: host`, hoặc Add Integration thủ công
  bằng IP + port 6053 + key trống.
- Khác VLAN/subnet: bật mDNS reflector cho `_esphomelib._tcp`.
- HA entry cũ còn key: xóa và Add lại không key.

### HA báo lỗi handshake / bad frame

- Thiết bị đang plaintext, entry HA còn key cũ → xóa entry, add lại **không key**.

### Đèn ring

- Tự giảm khi tối: tắt ở **System → Ring**.
- Ring không sáng: kiểm tra HA light ring, nguồn, hoặc ring bị mute setting.

### Wi-Fi motion không chạy

- Chỉ Dot 2/Echo 2nd gen; Dot 3 không có.
- Kiểm tra switch/number trên HA; sensitivity.
- Log dot: `wifi motion: module loaded`; nếu không, xem `dmesg | grep hassmic`.
- Mạng 5 GHz vẫn dùng được; module đọc RCPI từ frame AP.

### Phím tắt

- 2 lần nhấn mặc định radio; 3 lần mặc định không làm gì.
- Nếu đặt 3 lần, 2 lần nhấn chờ 0,45 giây — bình thường.
- Nếu HA automation cũng chạy, bỏ automation đó.

### Wi-Fi

- Trang setup scan; USB `set-wifi.py`; Improv BLE.
- Sau khi đổi, IP đổi; dùng mDNS hoặc HA cập nhật.
- Nếu router tách 2.4/5 GHz, chọn đúng băng tần mà Dot bắt được.

### Loa nghe nhỏ / rè

- Bản v2.0.2 bật sẵn Speaker gain +6 dB, Louder top volume và Louder speech. Nếu vẫn nhỏ: kiểm tra
  **Volume** (0–30) và **Night volume** trong quiet hours; bật/tắt **Louder speech**; tăng **Volume**
  hoặc chọn **Voice volume** dương trên trang Sound/HA.
- Nếu rè ở âm lượng cao: giảm **Speaker gain** xuống 3–4 dB hoặc tắt **Louder top volume**; giảm
  **Bass**/**Treble** nếu đang tăng.

### Update online

- Kiểm tra trang setup → Updates → channel stable; HA update card.
- Nếu manifest báo sai chữ ký, kiểm tra release được ký bằng đúng private key trong
  `secrets/techo5dot_mod.release.key`.
- Bản chạy và bản offered phải cùng version; nếu lệch, HA sẽ hiện update mãi.

---

## 17. Build và phát hành bản mới (cho maintainer)

### 17.1 Source

- `techo5/echod`: daemon Go.
- `techo5-dot`: installer/rootfs/module/release.
- `secrets/` (local, git-ignored):
  - `techo5dot_mod.release.key` — private key ký release (KHÔNG commit).
  - `techo5dot_mod.release.pub` — public key.
  - `github_token.txt` — GitHub token (KHÔNG commit).

### 17.2 Build echod

```sh
export PATH=/path/to/go/bin:$PATH
export GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0
cd techo5/echod
go build -tags dot -trimpath \
  -ldflags "-s -w \
    -X 'github.com/HuskerMinion/techo5/echod/internal/layout.Version=v2.0.2' \
    -X 'github.com/HuskerMinion/techo5/echod/internal/layout.GitCommit=mod' \
    -X 'github.com/HuskerMinion/techo5/echod/internal/layout.BuildDate=2026-12-01T00:00:00Z'" \
  -o ../../dcore-arm-dot ./cmd/echod
```

### 17.3 Root filesystem

Có thể dùng rootfs chính thức của Dcore (cùng version) rồi thay:

- `/usr/local/bin/echod` = echod vừa build
- `/usr/local/lib/hassmic_rcpi.ko` = module Wi-Fi motion (nếu chưa có)
- `/etc/techo5-release` = `techo5-dot vX.Y.Z (mod)`

Hoặc build đầy đủ bằng `techo5-dot/tools/linux/build-dot-rootfs.py` và inputs
(`techo5-dot/docs/building.md`).

### 17.4 Manifest và ký

Từ `techo5/echod`:

```sh
go run ./cmd/mkmanifest \
  -version v2.0.2 \
  -title "Dcore v2.0.2 (mod)" \
  -notes "..." \
  -release-url "https://github.com/trankhanhduy2929-beep/techo5dot_mod/releases/tag/dcore-v2.0.2" \
  -from "https://github.com/trankhanhduy2929-beep/techo5dot_mod/releases/download/dcore-v2.0.2" \
  -arm-dot dcore-arm-dot \
  -rootfs-arm-dot dcore-rootfs-v2.0.2.tar.gz \
  -asset techo5-dot-kernel-bt.zImage-dtb \
  -asset techo5-dot-rescue-apks.tar \
  -out manifest.json \
  -sign-key ../secrets/techo5dot_mod.release.key
```

Manifest sẽ có `manifest.json` + `manifest.json.sig`.

### 17.5 GitHub release

Tạo release tag `dcore-v2.0.2` và upload:

- `manifest.json`, `manifest.json.sig`
- `dcore-rootfs-v2.0.2.tar.gz`
- `dcore-arm-dot`
- `techo5-dot-kernel-bt.zImage-dtb`
- `techo5-dot-rescue-apks.tar`
- `SHA256SUMS` (tùy chọn)

Dùng `gh release create` hoặc GitHub API; hoặc `techo5-dot/tools/release-dot.ps1` (đã trỏ repo
này). Sau đó HA update card sẽ thấy bản mới; máy A/B tự cài.

> **Quan trọng:** private key và token không bao giờ commit. Nếu mất private key, không thể ký
> bản update cho các máy đã cài (phải cài USB lại bằng bản mới).

---

## 18. Giấy phép và ghi công

- Dcore/Dcore: MIT, HuskerMinion.
- Daemon dựa trên EchoLocal (MIT, Yuri Gelfand).
- Module Wi-Fi motion `hassmic_rcpi.c`: GPL-2.0 (từ dự án hassmic), source trong
  `techo5-dot/tools/linux/kmod/`.
- Kernel Bluetooth: GPL-2.0, build từ Amazon GPL source.
- Unlock/amonet/kaeru: R0rt1z2 và k4y0z (không thuộc repo này).
- Xem `LICENSE`, `NOTICE` của repo và các file gốc.

---

## 19. Tóm tắt nhanh (TL;DR)

```powershell
# 1. Cắm Dot 2 vào PC, kiểm tra
adb devices -l

# 2. Tải repo
git clone https://github.com/trankhanhduy2929-beep/techo5dot_mod
cd techo5dot_mod\techo5-dot

# 3. Thử khô
python tools\install-dot.py --dry-run

# 4. Cài
python tools\install-dot.py --release dcore-v2.0.2

# 5. HA → Add ESPHome → IP loa, port 6053, key trống
# 6. Trang setup: http://<IP>:8181/setup (giữ Action 1s, bấm Action để vào)
#    Network → Home Assistant API: bật/tắt key
#    System → Action button, Ring, Wi-Fi motion
```

Nếu cần hỗ trợ, mở issue trên repo kèm: model, serial, bước đang làm, log (`boot.log` /
`echod.log`) và ảnh màn hình HA.

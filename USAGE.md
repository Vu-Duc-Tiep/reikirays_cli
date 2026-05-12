# Reikirays CLI — Hướng Dẫn Sử Dụng

CLI lấy và đọc bài viết từ [reikirays.com](https://reikirays.com) — blog Reiki với 4100+ bài viết.
Dữ liệu lấy qua WordPress REST API, lưu cache local bằng SQLite.

---

## Cài Đặt

### Trên Windows (build từ source)

```powershell
# Yêu cầu: Go 1.26+
cd reikirays-pp-cli
go build -o reikirays.exe ./cmd/reikirays-pp-cli/
```

### Cross-compile cho Ubuntu/Linux

```powershell
$env:GOOS = "linux"; $env:GOARCH = "amd64"
go build -o reikirays-linux-amd64 ./cmd/reikirays-pp-cli/
```

### Deploy lên Ubuntu Server

```bash
# Bước 1: Copy binary lên home directory (không cần sudo)
scp reikirays-linux-amd64 user@your-server:~/reikirays

# Bước 2: SSH vào server
ssh user@your-server

# Bước 3: Di chuyển vào /usr/local/bin (cần sudo)
sudo mv ~/reikirays /usr/local/bin/reikirays
sudo chmod +x /usr/local/bin/reikirays

# Kiểm tra
reikirays --version
```

> Nếu không có quyền sudo, đặt trong `~/bin/` và dùng đường dẫn `~/bin/reikirays` thay thế.

---

## Các Lệnh Chính

### `daily` — Briefing hàng ngày

Lấy các bài mới nhất với excerpt sạch, hiển thị dạng bản tin buổi sáng.

```bash
# 5 bài mới nhất (mặc định)
reikirays daily

# Tùy chỉnh số bài
reikirays daily --count 10

# Lọc theo category (dùng ID từ lệnh categories)
reikirays daily --category 6566

# Output JSON cho agent/script
reikirays daily --agent --count 5
```

**Output mẫu:**
```
=== Reiki Rays Daily Briefing — Tuesday, May 12, 2026 ===

1. The Rituals of Reiki: Embodied Practices for Healing and Transformation
   2026-05-09 | https://reikirays.com/131554/...
   Reiki is often spoken of as simple, natural, and effortless...

2. Blooming In Joy And Gratitude – Reiki Calendar May 2026
   2026-05-01 | https://reikirays.com/131504/...
   ...
```

---

### `posts list` — Danh sách bài viết

```bash
# Tất cả bài mới nhất (mặc định 20 bài)
reikirays posts list

# Lọc theo category ID
reikirays posts list --categories 6566

# Tìm kiếm theo từ khóa
reikirays posts list --search "chakra healing"

# Tùy chỉnh phân trang
reikirays posts list --categories 41 --page 2 --per-page 10

# Output gọn cho agent
reikirays posts list --categories 6566 --agent --per-page 5
```

---

### `posts read` — Đọc nội dung bài (plain text, không HTML)

```bash
# Đọc bài (giới hạn 5000 ký tự)
reikirays posts read 131554

# Đọc toàn bộ bài không giới hạn
reikirays posts read 131554 --full
```

**Output mẫu:**
```
# The Rituals of Reiki: Embodied Practices for Healing and Transformation
Date: 2026-05-09
URL:  https://reikirays.com/131554/...
────────────────────────────────────────────────────────────
Reiki is often spoken of as simple, natural, and effortless...
```

---

### `posts get` — Lấy raw JSON của bài

```bash
# JSON đầy đủ (bao gồm HTML content)
reikirays posts get 131554

# Chọn fields cụ thể
reikirays posts get 131554 --compact --select id,date,title,link
```

---

### `categories` — Danh sách categories

Agent có thể tự khám phá category ID bằng lệnh này — không cần hardcode.

```bash
# Xem tất cả categories sắp xếp theo số bài
reikirays categories

# Output gọn cho agent
reikirays categories --agent --compact
```

**Các category quan trọng** (agent tự lấy được khi chạy lệnh trên):

| ID   | Slug            | Tên               | Số bài |
|------|-----------------|-------------------|--------|
| 6    | articles        | Articles (tất cả) | 4100   |
| 6566 | practice        | Practice          | 261    |
| 41   | chakras         | Chakras           | 80     |
| 6559 | professional-practice | Professional Practice | 52 |
| 6548 | self-practice   | Self Practice     | 52     |
| 27   | symbols         | Symbols           | 46     |
| 6541 | new-to-reiki    | New to Reiki      | 36     |
| 6531 | archangels      | Archangels        | 34     |
| 6537 | crystals        | Crystals          | 32     |
| 6554 | shadow-work     | Shadow Work       | 26     |
| 6545 | meditations     | Meditations       | 21     |
| 6533 | guidance        | Guidance          | 21     |

---

### `tags` — Danh sách tags

```bash
reikirays tags --agent --compact
```

---

### `search` — Tìm kiếm trong local cache

Tìm kiếm full-text trên dữ liệu đã sync về local (cần chạy `sync` trước).

```bash
reikirays search "self healing" --data-source local --limit 10
```

---

### `sync` — Đồng bộ dữ liệu về local SQLite

Dữ liệu được lưu tại `~/.local/share/reikirays-pp-cli/data.db`.

```bash
# Sync bài mới nhất (nhanh, dùng hàng ngày)
reikirays sync --latest-only

# Sync tất cả resources
reikirays sync

# Sync với nhiều worker song song
reikirays sync --latest-only --concurrency 8

# Chỉ sync posts và categories
reikirays sync --resources posts,categories --latest-only

# Xem trạng thái local cache
reikirays workflow status
```

---

### `workflow archive` — Tải toàn bộ archive

```bash
# Sync toàn bộ 4100+ bài (lần đầu, mất nhiều thời gian)
reikirays workflow archive
```

---

## Global Flags (dùng được với mọi lệnh)

| Flag | Mô tả |
|------|--------|
| `--agent` | Bật tất cả agent-friendly defaults: JSON output, no color, no prompt |
| `--json` | Output dạng JSON |
| `--compact` | Chỉ trả về các fields quan trọng (id, name, date...) |
| `--select id,title,date` | Chọn fields cụ thể cần lấy |
| `--data-source auto` | `auto` (mặc định), `live` (chỉ API), `local` (chỉ cache) |
| `--per-page N` | Số kết quả mỗi trang |
| `--page N` | Số trang |
| `--dry-run` | Hiện request sẽ gửi mà không gửi thật |
| `--no-color` | Tắt màu sắc |
| `--timeout 30s` | Timeout cho request |

---

## Cách Dữ Liệu Hoạt Động

```
--data-source auto (mặc định)
        │
        ├─ Có local cache? ──► Đọc từ SQLite (nhanh, offline)
        │
        └─ Không có?       ──► Gọi API reikirays.com trực tiếp
```

Không cần chạy `sync` trước — CLI tự fallback về API nếu chưa có cache.

---

## Tích Hợp Với AI Agent (Openclaw)

### System Prompt tối giản

```
You have access to `reikirays` CLI tool on this server.

Core commands:
  reikirays daily --agent --count 5          # latest articles as JSON
  reikirays posts read <id> --full           # full article as plain text
  reikirays posts list --search "<q>" --agent  # search articles
  reikirays posts list --categories <id> --agent  # filter by category
  reikirays categories --agent --compact     # discover all category IDs

Always use --agent flag for JSON output on list/search commands.
Use posts read --full for readable plain text (no HTML, no JSON).
You do NOT need to run sync before fetching — the CLI handles this automatically.
```

### Workflow điển hình cho agent

**Tóm tắt bài hàng ngày:**
```
1. reikirays daily --agent --count 5
   → Nhận JSON danh sách bài mới nhất

2. reikirays posts read <id> --full  (cho từng bài quan tâm)
   → Nhận plain text đầy đủ

3. LLM tóm tắt và trình bày cho user
```

**Tìm bài theo chủ đề:**
```
1. reikirays categories --agent --compact
   → Tìm category ID phù hợp

2. reikirays posts list --categories <id> --agent --per-page 10
   → Danh sách bài trong category

3. reikirays posts read <id> --full
   → Đọc bài cụ thể
```

---

## Tự Động Hóa Trên Server (Cron Job)

Thêm vào crontab để sync bài mới mỗi sáng — agent không cần tự chạy sync:

```bash
crontab -e
```

```cron
# Sync bài mới nhất mỗi sáng 6h
0 6 * * * /usr/local/bin/reikirays sync --latest-only --concurrency 4 >> /var/log/reikirays-sync.log 2>&1
```

Sau khi cron chạy, agent có thể dùng `--data-source local` để đọc nhanh hơn:

```bash
reikirays daily --agent --count 5 --data-source local
```

---

## Doctor — Kiểm Tra Kết Nối

```bash
reikirays doctor
```

Kiểm tra kết nối API, trạng thái auth, và local database.

---

## Cấu Trúc Project

```
reikirays-pp-cli/
├── cmd/reikirays-pp-cli/main.go     # Entry point
├── internal/
│   ├── cli/
│   │   ├── daily.go                 # Lệnh daily (custom)
│   │   ├── posts_read.go            # Lệnh posts read với HTML stripping (custom)
│   │   ├── posts.go                 # Posts command group
│   │   ├── posts_list.go            # posts list
│   │   ├── posts_get.go             # posts get
│   │   ├── promoted_categories.go   # categories
│   │   ├── search.go                # search
│   │   ├── sync.go                  # sync
│   │   └── root.go                  # Root command + flag registration
│   ├── client/client.go             # HTTP client cho WordPress API
│   ├── store/store.go               # SQLite cache
│   └── cliutil/text.go              # HTML cleaning utilities
├── reikirays.exe                    # Windows binary
├── reikirays-linux-amd64            # Linux binary (deploy lên server)
├── reikirays-openapi.yaml           # OpenAPI spec nguồn
└── USAGE.md                         # File này
```

---

## Nguồn Dữ Liệu

- **API**: `https://reikirays.com/wp-json/wp/v2/`
- **Auth**: Không cần (public content)
- **Rate limit**: 2 requests/giây (mặc định, thay đổi bằng `--rate-limit`)
- **Local cache**: `~/.local/share/reikirays-pp-cli/data.db` (SQLite)

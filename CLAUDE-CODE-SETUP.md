# Setup Reikirays CLI với Claude Code

Hướng dẫn này dành cho việc dùng `reikirays-pp-cli` cùng **Claude Code CLI** (`claude`) trên một máy tính mới.

---

## Tổng Quan: 2 Cách Tích Hợp

| Cách | Mô tả | Khi nào dùng |
|------|--------|--------------|
| **Skill** (khuyến nghị) | Dùng `/pp-reikirays` làm slash command trong Claude Code | Muốn Claude tự động gọi CLI khi cần |
| **MCP Server** | Đăng ký CLI như một MCP tool | Muốn tích hợp sâu vào IDE (VS Code, Cursor...) |

---

## Yêu Cầu

- [ ] [Claude Code CLI](https://claude.ai/code) đã cài (`claude --version`)
- [ ] Go 1.26+ đã cài (`go version`) — **chỉ cần nếu build từ source**
- [ ] Node.js 18+ đã cài (`node --version`) — chỉ cần để dùng `npx`

---

## Chuẩn Bị Files

Bạn chỉ cần copy **thư mục `reikirays-pp-cli/`** sang máy mới. Các file quan trọng:

```
reikirays-pp-cli/
├── SKILL.md                  ← Bắt buộc: định nghĩa skill cho Claude Code
├── AGENTS.md                 ← Bắt buộc: hướng dẫn cho agent trong repo
├── USAGE.md                  ← Tham khảo: hướng dẫn sử dụng đầy đủ
├── cmd/reikirays-pp-cli/     ← Bắt buộc nếu build từ source
├── internal/                 ← Bắt buộc nếu build từ source
├── go.mod / go.sum           ← Bắt buộc nếu build từ source
└── reikirays-openapi.yaml    ← Tùy chọn: spec gốc để tái generate
```

> **Cách nhanh nhất**: Chỉ cần copy file binary + `SKILL.md` là đủ để dùng với Claude Code (không cần source code).

---

## Cách 1: Skill (Slash Command `/pp-reikirays`)

### Bước 1 — Build hoặc copy binary

**Option A: Build từ source trên máy mới**

```bash
# Clone hoặc copy thư mục reikirays-pp-cli về máy mới
cd reikirays-pp-cli

# Trên macOS/Linux
go build -o reikirays-pp-cli ./cmd/reikirays-pp-cli/
sudo mv reikirays-pp-cli /usr/local/bin/

# Trên Windows
go build -o reikirays-pp-cli.exe ./cmd/reikirays-pp-cli/
# Thêm thư mục chứa .exe vào PATH
```

**Option B: Copy binary đã build sẵn (không cần Go)**

```bash
# Từ máy hiện tại, copy binary sang máy mới
# Windows → Windows:
#   copy reikirays.exe sang máy mới, thêm vào PATH

# Windows → macOS/Linux:
#   Build trước trên Windows:
#   $env:GOOS="darwin"; $env:GOARCH="amd64"    ← macOS Intel
#   $env:GOOS="darwin"; $env:GOARCH="arm64"    ← macOS Apple Silicon
#   $env:GOOS="linux";  $env:GOARCH="amd64"    ← Linux
#   go build -o reikirays-macos ./cmd/reikirays-pp-cli/
#   Rồi copy sang máy mới và chmod +x
```

**Kiểm tra binary đã hoạt động:**

```bash
reikirays-pp-cli --version
# Kết quả: reikirays-pp-cli 1.0.0

reikirays-pp-cli doctor
# Kết quả: kết nối API thành công
```

### Bước 2 — Đăng ký Skill với Claude Code

```bash
# Di chuyển vào thư mục chứa SKILL.md
cd /path/to/reikirays-pp-cli

# Khởi động Claude Code với skill directory
claude --plugin-dir .
```

Hoặc đăng ký vĩnh viễn vào Claude Code config:

```bash
# Thêm vào global Claude Code settings
claude config add plugins /path/to/reikirays-pp-cli
```

### Bước 3 — Sử dụng trong Claude Code

Sau khi đăng ký, gõ trong Claude Code:

```
/pp-reikirays daily --count 5
/pp-reikirays posts list --search "meditation"
/pp-reikirays posts read 131554
/pp-reikirays categories
```

Claude Code sẽ tự đọc `SKILL.md`, biết CLI này làm gì và tự gọi lệnh phù hợp.

**Ví dụ chat tự nhiên:**
```
Bạn: Tóm tắt 3 bài mới nhất về chakra cho tôi
Claude: [tự chạy] reikirays-pp-cli posts list --categories 41 --agent --per-page 3
        [tự chạy] reikirays-pp-cli posts read <id> --full
        [trả lời] Đây là tóm tắt 3 bài mới nhất về chakra...
```

---

## Cách 2: MCP Server (Tích Hợp IDE)

MCP Server cho phép các IDE như VS Code, Cursor, Windsurf dùng CLI như một công cụ AI tool.

### Bước 1 — Build MCP binary

```bash
cd reikirays-pp-cli

# macOS/Linux
go build -o reikirays-pp-mcp ./cmd/reikirays-pp-mcp/
sudo mv reikirays-pp-mcp /usr/local/bin/

# Windows
go build -o reikirays-pp-mcp.exe ./cmd/reikirays-pp-mcp/
```

### Bước 2 — Đăng ký với Claude Code

```bash
claude mcp add reikirays-pp-mcp -- reikirays-pp-mcp

# Kiểm tra đã đăng ký
claude mcp list
```

### Bước 3 — Sử dụng

Claude Code tự động nhận diện MCP tools — không cần slash command, chỉ cần chat bình thường:

```
Bạn: Lấy danh sách bài về self-practice
Claude: [dùng MCP tool reikirays_posts_list với categories=6548]
```

---

## Cấu Hình PATH (Quan Trọng)

Binary phải có trong PATH để Claude Code tìm thấy. Kiểm tra:

```bash
which reikirays-pp-cli      # macOS/Linux
where reikirays-pp-cli.exe  # Windows
```

**macOS/Linux — thêm vào PATH:**

```bash
# Thêm vào ~/.zshrc hoặc ~/.bashrc
export PATH="$PATH:/usr/local/bin"
# hoặc nếu dùng ~/bin/
export PATH="$PATH:$HOME/bin"

source ~/.zshrc  # reload
```

**Windows — thêm vào PATH:**

```powershell
# Thêm thư mục chứa .exe vào System PATH
$env:PATH += ";C:\path\to\reikirays-pp-cli"

# Hoặc qua GUI: System Properties → Environment Variables → PATH
```

---

## Kiểm Tra Toàn Bộ Setup

Chạy theo thứ tự:

```bash
# 1. Binary hoạt động
reikirays-pp-cli --version

# 2. Kết nối API OK
reikirays-pp-cli doctor

# 3. Lấy dữ liệu thật
reikirays-pp-cli daily

# 4. Claude Code nhận skill
claude --plugin-dir /path/to/reikirays-pp-cli
# Gõ: /pp-reikirays --help
```

---

## Tóm Tắt Files Cần Copy

### Cách tối giản (binary + skill):
```
reikirays-pp-cli/
├── SKILL.md              ← Bắt buộc
├── AGENTS.md             ← Bắt buộc
└── reikirays-pp-cli      ← Binary đã build (chmod +x trên Linux/Mac)
```

### Cách đầy đủ (có source để rebuild):
```
reikirays-pp-cli/          ← Copy toàn bộ thư mục
```

---

## Troubleshooting

**Lỗi: `command not found: reikirays-pp-cli`**
→ Binary chưa trong PATH. Xem phần "Cấu Hình PATH" ở trên.

**Lỗi: `/pp-reikirays` không xuất hiện trong Claude Code**
→ Chưa chạy `claude --plugin-dir .` từ đúng thư mục chứa `SKILL.md`.

**Lỗi: `connection refused` khi chạy doctor**
→ Kiểm tra kết nối internet, reikirays.com có thể tạm thời down.

**Lỗi build: `go: command not found`**
→ Go chưa cài. Tải tại [go.dev/dl](https://go.dev/dl/) — cần Go 1.26+.

**macOS: `permission denied` khi chạy binary**
→ Cần cấp quyền: `chmod +x reikirays-pp-cli`
→ Nếu bị Gatekeeper chặn: `xattr -d com.apple.quarantine reikirays-pp-cli`

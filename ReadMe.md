# Scaling Schedule 🔧📅

**簡介**

此專案會讀取 MySQL 中的活動資料，並根據活動時程自動產生或更新雲端 Instance Group 的 Auto Scaling schedule（排程），以達到預先調整資源、節省成本並確保活動期間有充足效能。

**主要功能**

- 從 MySQL 讀取活動（event）資料與時間資訊
- 依活動時間產生 Auto Scaling 的排程（例如：GCP/其他雲端 provider 的 instance group schedule）
- 支援設定輪詢間隔與時區
- 可與 Terraform/其他基礎建設程式化工具整合（`scaling_schedule/` 目錄）

**專案結構（重點）**

- `schedule.go`：主要程式入口
- `config.yml`：設定檔（資料庫連線、輪詢間隔等）
- `ent/`：由 ent ORM 產生的資料層程式
- `scaling_schedule/`：Terraform 設定，用來管理 Instance Group 的 schedule
- `Dockerfile`：容器化設定

---

## 快速開始 ✅

### 先備條件

- Go (建議 1.20+)
- MySQL
- Terraform（如要套用 `scaling_schedule/`）

### 範例設定（`config.yml`）

```yaml
# config.yml 範例
database:
  dsn: "user:password@tcp(127.0.0.1:3306)/dbname?parseTime=true"
app:
  timezone: "Asia/Taipei"
  poll_interval_seconds: 300 # 每 5 分鐘檢查一次

# 其他 provider 或者 credentials 的設定可放在 scaling_schedule 下的 terraform 或 environment variables
```

### 本機執行

1. 設定 `config.yml`（或環境變數）連線到 MySQL
2. 在專案根目錄執行：

```bash
go run ./
```

或建立容器：

```bash
docker build -t scaling-schedule .
docker run -v $(pwd)/config.yml:/app/config.yml scaling-schedule
```

### 使用 Terraform（如果需要）

進入 `scaling_schedule/` 目錄，然後：

```bash
terraform init
terraform plan
terraform apply
```

> 注意：Terraform 設定可能需要額外的 provider 認證與變數，請在 `scaling_schedule/` 中檢查 `provider.tf` 與 `terraform.tfvars`。

---

## 開發者說明 🔧

- 資料模型與 migration 在 `ent/migrate` 中
- 若要修改 schema，請使用 ent 的 migration 流程
- 日誌設定與其他參數可在 `config.yml` 調整

---

## 注意事項 ⚠️

- 請妥善保護資料庫認證與雲端 provider 的金鑰（使用環境變數或秘密管理服務）。
- 測試時請在非正式環境驗證排程是否符合預期，避免誤觸生產資源。

---

## 授權 License 📄

本專案採用 **MIT License**（MIT），詳見專案根目錄的 `LICENSE` 檔案。

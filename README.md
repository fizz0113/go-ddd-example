# Go DDD Example

這是一個使用 Golang 實作的 Domain-Driven Design (DDD) 架構範例專案，模擬一個簡單的訂單系統，涵蓋訂單（Order）、付款（Payment）、退款（Refund）等核心功能，並整合：

- Postgres（資料儲存）
- Redis（快取 / 鎖）
- RabbitMQ（事件驅動）
- Gin（REST API）

---

## 📁 專案結構說明

```
.
├── cmd                                         # 多個可執行程式入口
│   ├── migrate                                 # 資料庫遷移工具
│   │   └── main.go                             # migrate 主程式
│   ├── order-worker                            # 訂單後台工作程序
│   │   └── main.go
│   ├── payment-worker                          # 付款後台工作程序
│   │   └── main.go
│   ├── refund-worker                           # 退款後台工作程序
│   │   └── main.go
│   └── rest-server                             # REST API 伺服器主程式
│       └── main.go
├── go.mod                                      # Go module 定義檔
├── go.sum                                      # 依賴版本鎖定檔
└── internal                                    # 專案內部程式碼，非公開 API
    ├── application                             # 應用層，協調 domain 與 infrastructure
    │   ├── event                               # 事件相關邏輯與實作 (RabbitMQ 等)
    │   │   └── rabbitmq.go
    │   ├── order.go                            # 訂單應用服務實作
    │   ├── payment.go                          # 付款應用服務實作
    │   └── refund.go                           # 退款應用服務實作
    ├── domain                                  # 領域層，核心業務邏輯與規則
    │   ├── common                              # 共用領域物件（如 Money）
    │   │   └── money.go
    │   ├── order                               # 訂單領域實體與服務
    │   │   ├── order.go
    │   │   └── service.go
    │   ├── payment                             # 付款領域實體與服務
    │   │   ├── entity.go
    │   │   └── service.go
    │   └── refund                              # 退款領域實體與服務
    │       ├── entity.go
    │       └── service.go
    ├── infrastructure                          # 基礎設施層，外部資源整合
    │   ├── eventbus                            # 事件（RabbitMQ 實作）
    │   │   └── rabbitmq.go
    │   ├── persistence                         # 持久層 (資料庫、Redis 等)
    │   │   ├── postgres
    │   │   │   ├── client.go                   # Postgres DB 連線設定
    │   │   │   ├── mapper                      # Entity 與 Model 轉換器
    │   │   │   │   ├── order.go
    │   │   │   │   ├── payment.go
    │   │   │   │   └── refund.go
    │   │   │   ├── model                       # 資料庫模型定義
    │   │   │   │   ├── order_model.go
    │   │   │   │   ├── payment_model.go
    │   │   │   │   └── refund_model.go
    │   │   │   ├── order_repository.go         # 訂單資料庫操作
    │   │   │   ├── payment_repository.go       # 付款資料庫操作
    │   │   │   └── refund_repository.go        # 退款資料庫操作
    │   │   └── redis
    │   │       ├── auth_repository.go          # Redis 快取、認證等
    │   │       └── client.go
    │   └── provider                            # 第三方服務整合（匯率、付款、退款）
    │       ├── exchange.go
    │       ├── payment.go
    │       └── refund.go
    └── interface                               # 外部介面層，HTTP REST API 等
        └── rest
            ├── dto                             # Request/Response 資料轉換物件
            │   ├── money_dto.go
            │   ├── order_dto.go
            │   ├── payment_dto.go
            │   └── refund_dto.go
            ├── handler.go                      # 共用 Handler 基底
            ├── order_handler.go
            ├── payment_handler.go
            ├── refund_handler.go
            └── routes.go                       # Gin 路由設定

```

---

## 📦 專案分層

| 層級             | DDD核心概念   | 角色與責任               |
| -------------- | --------- | ------------------- |
| Domain         | 核心領域模型與邏輯 | 定義業務規則、實體、聚合、領域事件   |
| Application    | 用例編排      | 協調領域模型完成業務流程        |
| Interface      | 外部系統輸入/輸出 | 轉換外部請求/響應，與使用者交互    |
| Infrastructure | 技術細節實作    | DB、MQ、API 實現，技術資源管理 |


```

+--------------------------------------------------+
|                   Interface 層                   |
|  (API, Web, CLI, UI - 負責與外部交互，轉換DTO)     |
+--------------------------------------------------+
                      ▲
                      │
                      │ 呼叫
                      │
+--------------------------------------------------+
|                  Application 層                  |
|    (Use Cases，協調領域與外部，編排業務流程)        |
+--------------------------------------------------+
                      ▲
                      │
                      │ 使用
                      │
+--------------------------------------------------+
|                     Domain 層                    |
|       (核心業務模型：Entity, Value Object,        |
|        聚合根, 領域事件, 領域服務等)               |
+--------------------------------------------------+
                      ▲
                      │
                      │ 依賴
                      │
+--------------------------------------------------+
|                Infrastructure 層                 |
|   (資料庫、MQ、外部API實作、技術細節封裝)           |
+--------------------------------------------------+
```


---

## 🔁 工作流程及服務間互動

```
rest-server
    │
    ├── RequestPay ──▶ rabbitMQ Queue "payment" ──▶ payment-worker*N
    │                         │
    │                         └─────────▶ after payment success/fail ──▶ order-worker*N (update order status)
    │
    └── RequestRefund ──▶ rabbitMQ Queue "refund" ──▶ refund-worker*N
                              │
                              └─────────▶ after refund complete/fail ──▶ order-worker*N (update order status)
```

- rest-server：接受外部 API 請求，將支付/退款請求送到對應 RabbitMQ 隊列。
- payment-worker：消費支付請求，呼叫支付服務完成交易，交易結果透過消息通知 order-worker。
- refund-worker：消費退款請求，呼叫退款服務完成退款，結果透過消息通知 order-worker。
- order-worker：根據支付/退款結果更新訂單狀態。


---


## 🐳 Docker 啟動方式

整合 Dockerfile 與 docker-compose.yml，可一鍵啟動 Go Gin API 與相關服務（如 Postgres、Redis）。

### 使用 Docker Compose

執行

```
docker compose up --build
```

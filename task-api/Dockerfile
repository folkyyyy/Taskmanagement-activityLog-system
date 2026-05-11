# Stage 1: Build the Go binary
FROM golang:1.26-alpine AS builder

# ติดตั้ง build-base สำหรับ CGO (ถ้าต้องใช้ sqlite หรือ lib อื่นๆ) 
# และ tzdata สำหรับจัดการ Timezone
RUN apk add --no-cache git build-base tzdata

WORKDIR /app

# Copy go.mod และ go.sum ก่อนเพื่อทำ Caching dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code ทั้งหมด
COPY . .

# Compile โปรเจกต์ (ชี้ไปที่ตำแหน่งไฟล์ main.go ของคุณ)
# -o main คือตั้งชื่อไฟล์ที่ compile ออกมาว่า main
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api/main.go

# Stage 2: Final image (เล็กและปลอดภัย)
FROM alpine:latest

# ติดตั้ง tzdata เพื่อให้ Go สามารถอ่าน Timezone Asia/Bangkok ได้ถูกต้อง
RUN apk add --no-cache tzdata
ENV TZ=Asia/Bangkok

WORKDIR /root/

# Copy ไฟล์ binary จาก builder stage มา
COPY --from=builder /app/main .

# เปิด Port ตามที่คุณตั้งไว้ใน main.go
EXPOSE 8080

# คำสั่งรันแอป
CMD ["./main"]
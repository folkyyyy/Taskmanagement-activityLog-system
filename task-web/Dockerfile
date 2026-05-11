FROM node:20-alpine AS builder

WORKDIR /app

# คัดลอก package.json และติดตั้ง dependencies
COPY package*.json ./
RUN npm install

# คัดลอกโค้ดทั้งหมดแล้วสั่ง build
COPY . .
RUN npm run build

# สร้าง Image ขั้นสุดท้าย (มีขนาดเล็กกว่าเพราะเอามาแค่ .output)
FROM node:20-alpine

WORKDIR /app

# คัดลอกโฟลเดอร์ .output ที่ได้จากการ build
COPY --from=builder /app/.output ./.output

EXPOSE 3000

ENV NUXT_HOST=0.0.0.0
ENV NUXT_PORT=3000

CMD ["node", ".output/server/index.mjs"]

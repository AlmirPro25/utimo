FROM node:20-alpine AS builder
WORKDIR /app

COPY package.json ./
RUN npm install --legacy-peer-deps
RUN npm install ajv@^8 ajv-keywords@^5 --legacy-peer-deps

COPY . .
RUN npm run build

FROM node:20-alpine
WORKDIR /app
RUN npm i -g serve

COPY --from=builder /app/build ./build

EXPOSE 3000
CMD ["serve", "-s", "build", "-l", "3000"]

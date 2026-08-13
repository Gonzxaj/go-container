# ---- dev stage: Vite dev server with HMR ----
FROM node:22-alpine AS dev

WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm install

EXPOSE 5173
CMD ["sh", "-c", "npm install && npm run dev -- --host"]

# ---- build stage: compile static assets ----
FROM node:22-alpine AS build

WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm install
COPY . .
RUN npm run build

# ---- runtime stage: serve the static build ----
FROM nginx:1.27-alpine

COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]

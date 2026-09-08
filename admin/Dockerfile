FROM node:22-alpine AS build
WORKDIR /app
COPY admin/package.json admin/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY admin/ .
RUN npm run build

FROM nginx:1.28.0-alpine3.21
COPY --from=build /app/dist /usr/share/nginx/html
COPY admin/public/tecnocable-logo.png /usr/share/nginx/html/tecnocable-logo.png
COPY admin/nginx.conf /etc/nginx/conf.d/default.conf

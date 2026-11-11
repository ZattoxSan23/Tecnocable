FROM node:22-alpine AS build
WORKDIR /src/admin
COPY admin/package.json admin/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY admin/ ./
COPY packages/tv-client/src/theme/tokens.css /src/packages/tv-client/src/theme/tokens.css
RUN npm run build

FROM nginx:1.28.0-alpine3.21
COPY --from=build /src/admin/dist /usr/share/nginx/html
COPY admin/public/tecnocable-logo.png /usr/share/nginx/html/tecnocable-logo.png
COPY admin/nginx.conf /etc/nginx/conf.d/default.conf

# La página ya compilada. Los datos no van en la imagen: los pone el recolector
# en la carpeta compartida /usr/share/nginx/html/datos.
FROM node:24-alpine AS compilar
WORKDIR /web
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY . .
RUN npm run build

FROM nginxinc/nginx-unprivileged:1.31-alpine-slim
USER root
RUN apk upgrade --no-cache
COPY --from=compilar /web/dist /usr/share/nginx/html
USER 101
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -q --spider http://127.0.0.1:8080/ || exit 1

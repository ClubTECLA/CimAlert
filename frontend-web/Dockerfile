FROM node:20-alpine AS base
RUN corepack enable && corepack prepare pnpm@9.0.0 --activate
WORKDIR /app

# --- Etapa 1: instalar dependencias ---
FROM base AS deps
COPY pnpm-workspace.yaml package.json pnpm-lock.yaml ./
COPY shared/package.json ./shared/package.json
COPY frontend-web/package.json ./frontend-web/package.json
RUN pnpm install --filter @cimalert/frontend-web... --frozen-lockfile

# --- Etapa 2: build ---
FROM base AS build
ARG VITE_API_URL
ENV VITE_API_URL=$VITE_API_URL
ARG VITE_GOOGLE_CLIENT_ID
ENV VITE_GOOGLE_CLIENT_ID=$VITE_GOOGLE_CLIENT_ID
# Cuenta administradora protegida en la web (se compila en el bundle). Deben
# coincidir con ADMIN_EMAIL/ADMIN_USERNAME del backend.
ARG ADMIN_EMAIL
ENV ADMIN_EMAIL=$ADMIN_EMAIL
ARG ADMIN_USERNAME
ENV ADMIN_USERNAME=$ADMIN_USERNAME
COPY --from=deps /app /app
COPY shared ./shared
COPY frontend-web ./frontend-web
RUN pnpm --filter @cimalert/frontend-web build

# --- Etapa 3: imagen final ---
FROM nginx:alpine
RUN apk upgrade --no-cache
COPY --from=build /app/frontend-web/dist /usr/share/nginx/html
COPY frontend-web/nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
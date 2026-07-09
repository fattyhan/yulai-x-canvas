# 构建 Next.js 前端产物。
FROM oven/bun:1.3.13 AS web-build

WORKDIR /app/web
COPY web/package.json web/bun.lock ./
RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile --cache-dir=/root/.bun/install/cache
COPY VERSION /app/VERSION
COPY CHANGELOG.md /app/CHANGELOG.md
COPY web ./
ARG NEXT_PUBLIC_BASE_PATH=
ARG NEXT_PUBLIC_API_BASE=
ARG NEXT_PUBLIC_GATEWAY_CONFIG_ENABLED=false
ARG NEXT_PUBLIC_GATEWAY_CONFIG_DEFAULT=local
ARG NEXT_PUBLIC_GATEWAY_TASK_POLLING_ENABLED=false
ENV NEXT_PUBLIC_BASE_PATH=$NEXT_PUBLIC_BASE_PATH
ENV NEXT_PUBLIC_API_BASE=$NEXT_PUBLIC_API_BASE
ENV NEXT_PUBLIC_GATEWAY_CONFIG_ENABLED=$NEXT_PUBLIC_GATEWAY_CONFIG_ENABLED
ENV NEXT_PUBLIC_GATEWAY_CONFIG_DEFAULT=$NEXT_PUBLIC_GATEWAY_CONFIG_DEFAULT
ENV NEXT_PUBLIC_GATEWAY_TASK_POLLING_ENABLED=$NEXT_PUBLIC_GATEWAY_TASK_POLLING_ENABLED
RUN bun node_modules/next/dist/bin/next build

# 运行镜像：只启动 Next.js，AI 请求由浏览器前台直连用户自己的接口。
FROM node:22-bookworm-slim

WORKDIR /app
COPY VERSION /app/VERSION
COPY CHANGELOG.md /app/CHANGELOG.md
COPY --from=web-build /app/web/.next/standalone /app
COPY --from=web-build /app/web/public /app/web/public
COPY --from=web-build /app/web/.next/static /app/web/.next/static
ENV NODE_ENV=production
ENV HOSTNAME=0.0.0.0
ENV PORT=3000
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

EXPOSE 3000
CMD ["sh", "-c", "cd /app/web && PORT=3000 node server.js"]

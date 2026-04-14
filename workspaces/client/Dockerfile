FROM node:22-alpine AS builder
WORKDIR /app

COPY workspaces/client/package.json ./workspaces/client/
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./

RUN corepack enable && pnpm install --frozen-lockfile --filter client...

COPY workspaces/client ./workspaces/client

ARG NUXT_PUBLIC_VK_CLIENT_ID
ARG NUXT_PUBLIC_API_URL
ARG NUXT_PUBLIC_WS_URL
ENV NUXT_PUBLIC_VK_CLIENT_ID=${NUXT_PUBLIC_VK_CLIENT_ID}
ENV NUXT_PUBLIC_API_URL=${NUXT_PUBLIC_API_URL}
ENV NUXT_PUBLIC_WS_URL=${NUXT_PUBLIC_WS_URL}

RUN pnpm --filter client run build

FROM busybox:1.36
WORKDIR /app
COPY --from=builder /app/workspaces/client/.output/public ./dist
CMD ["sh", "-c", "rm -rf /out/* && cp -r /app/dist/. /out/ && echo '[client] Static files deployed'"]

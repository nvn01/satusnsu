FROM node:22.15.0-alpine AS dependencies
WORKDIR /app
COPY package.json package-lock.json ./
# Alpine needs the musl compiler, including on native ARM64 Oracle builds.
# Fail here if an optional-package download was skipped instead of caching an
# incomplete dependency layer and falling back to unsupported WASM Turbopack.
RUN npm ci --include=optional --libc=musl \
    && node -e "require('node:module').createRequire(require.resolve('next/package.json'))('@next/swc-linux-' + process.arch + '-musl')"

FROM dependencies AS builder
WORKDIR /app
COPY . .
ARG API_INTERNAL_URL=http://satusnsu-api:8080
ENV API_INTERNAL_URL=$API_INTERNAL_URL
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build

FROM node:22.15.0-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
ENV HOSTNAME=0.0.0.0
ENV PORT=3000
RUN addgroup -S nodejs && adduser -S nextjs -G nodejs
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static
COPY --from=builder --chown=nextjs:nodejs /app/public ./public
USER nextjs
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/healthz >/dev/null || exit 1
CMD ["node", "server.js"]

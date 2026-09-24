FROM node:22.15.0-alpine
WORKDIR /database
COPY package.json package-lock.json ./
RUN npm ci
COPY prisma.config.ts schema.prisma ./
COPY migrations ./migrations
CMD ["npx", "prisma", "migrate", "deploy", "--config", "prisma.config.ts"]

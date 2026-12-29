FROM oven/bun:1.4.5-slim@sha256:b780593f3e10918cbdaec3d5a08d52224b9198069a65eb47812085c2ec007643 AS build
WORKDIR /app/docs/site
COPY docs/site/package.json docs/site/bun.lock docs/site/bunfig.toml ./
RUN bun install --frozen-lockfile
COPY docs/site ./
RUN bun run build

FROM oven/bun:1.4.5-slim@sha256:b780593f3e10918cbdaec3d5a08d52224b9198069a65eb47812085c2ec007643 AS deps
WORKDIR /app/docs/site
COPY docs/site/package.json docs/site/bun.lock docs/site/bunfig.toml ./
RUN bun install --frozen-lockfile --production

FROM oven/bun:1.4.5-slim@sha256:b780593f3e10918cbdaec3d5a08d52224b9198069a65eb47812085c2ec007643
WORKDIR /app/docs/site
COPY --from=deps /app/docs/site/node_modules node_modules
COPY --from=build /app/docs/site/package.json ./
COPY --from=build /app/docs/site/build build
COPY --from=build /app/docs/site/src src
COPY results /app/results
COPY cases /app/cases
COPY internal /app/internal
COPY recount/README.md /app/recount/
COPY .github/workflows/verify.yml /app/.github/workflows/
COPY skills /app/skills
COPY sessions/skills /app/sessions/skills
COPY sessions/short-outputs-again-result/result.json /app/sessions/short-outputs-again-result/
COPY sessions/new-forms-result/result.json /app/sessions/new-forms-result/
COPY sessions/short-outputs-result/result.json /app/sessions/short-outputs-result/
COPY docs/*.md docs/whole-*.json /app/docs/
ARG BENCH_REVISION=main
ENV NODE_ENV=production PORT=3000 BENCH_DATA=/app BENCH_REVISION=$BENCH_REVISION
USER bun
EXPOSE 3000
HEALTHCHECK CMD bun -e "fetch('http://localhost:3000/up').then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))"
CMD ["bun", "src/main.ts"]

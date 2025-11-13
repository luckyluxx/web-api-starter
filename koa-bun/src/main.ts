import Koa, { type Context } from "koa";
import { db } from "./plugins/database.connection";

import koaBody from "koa-body";
import { usersRouter } from "./modules/users/users.module";
import { authMiddleware } from "./modules/auth/auth.mid";
import { authRouter } from "./modules/auth/auth.module";
import logger from "./plugins/logger";
import Router from "@koa/router";

const app = new Koa();

const { connect } = db();
// connect db
connect();

const r = new Router();
// health
r.get("/", (ctx: Context) => {
  ctx.body = { status: 'Hello Koa Bun' }
  ctx.status = 200
})
r.get("/health", (ctx: Context) => {
  ctx.body = { status: "OK" };
  ctx.status = 200;
});

// use plugin
app.use(logger());
app.use(koaBody());

// un protected routes
app.use(r.routes());
app.use(r.allowedMethods());

app.use(authRouter.routes());
app.use(authRouter.allowedMethods());

// middleware
app.use(authMiddleware);

// protected routes
app.use(usersRouter.routes());
app.use(usersRouter.allowedMethods());

app.use(async (ctx) => {
  ctx.body = "Hello Koa mdfrirmkritk!";
});

app.listen(3000, () => {
  console.info("App run on port: 3000");
});

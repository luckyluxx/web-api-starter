import type { Context } from "koa";

const bodyChecker = (ctx: Context): Context => {
  const { username, password } = ctx.body;
  if (!username || !password) {
    return ctx.throw(400, "Invalid request body");
  }

  return ctx;
};

export { bodyChecker };

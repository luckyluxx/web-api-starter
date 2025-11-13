import type { Context } from "koa";

const generalError = (ctx: Context): Context => {
  ctx.status = 500;
  ctx.body = {
    success: false,
    error: "Internal Server Error",
  };

  return ctx;
};
const invalidAuthorizationError = (ctx: Context): Context => {
  ctx.status = 401;
  ctx.body = {
    success: false,
    error: "Invalid Authorization",
  };

  return ctx;
};

export { invalidAuthorizationError, generalError };

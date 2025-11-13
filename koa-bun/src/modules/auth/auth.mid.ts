import { invalidAuthorizationError } from "@/utils/utils";
import type { Context, Next } from "koa";

const authMiddleware = (ctx: Context, next: Next) => {
  if (!ctx.request.headers.authorization) {
    return invalidAuthorizationError(ctx);
  }

  return next();
};

const loginBodyValidator = (ctx: Context) => {
  const { username, password } = ctx.body;
  if (!username || !password) {
    return ctx.throw(400, "Invalid request body");
  }
};

export { authMiddleware };

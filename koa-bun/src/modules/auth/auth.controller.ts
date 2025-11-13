import type { Context } from "koa";
import type { AuthService } from "./auth.service";

export class AuthController {
  constructor(private authService: AuthService) {}

  login = async (ctx: Context) => {
    // TODO: implement middleware to check body request
    console.log(ctx);
    const { username, password } = ctx.request.body;

    const body = await this.authService.login({ username, password });
    ctx.body = body;
  };
}

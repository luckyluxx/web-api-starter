import type { Context } from "koa";
import type { UserService } from "./users.service";

export class UserController {
  constructor(private userService: UserService) {  }


  findAll = async (ctx: Context) => {
    // console.log(ctx)
    const u = this.userService.findAll()

    // return
    ctx.body = u || 'not found'
  }

  findOne = async (ctx: Context) => {
    
    const f = this.userService.findOne((ctx.params.id || ''))

    ctx.body = f || 'not found'
  }
}
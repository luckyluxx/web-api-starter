import type { User } from "./interfaces/users.types"
import { userRepository } from "./users.repository"

export class UserService {
  constructor(private readonly USER = userRepository()) {}
  

  findAll = async () => {
    return await this.USER.find()
  }

  findOne = async (id: User['id']) => {
    return await this.USER.findBy({id})
  }

  update = async (d: Partial<User>) => {
    const id = d.id
    if (!id)
      throw new Error(`ID not provided ${id}`)

    return await this.USER.update(String(id), d)
  }

  store = (d: User) => {
    return this.USER.create(d)
  }
}
interface IBaseId {
  id: string
}

interface IUser extends IBaseId {
  firstName: string
  lastName: string
  email: string
}

export type User = IUser
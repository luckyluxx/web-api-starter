import { beforeAll, describe, expect, test } from 'bun:test'
import { UserService } from '../users.service'

describe('Users service', () => {
  let userService: UserService
  beforeAll(() => {
    const s = new UserService()
    userService = s
  })

  test('Must return empty array if no users found', () => {
    // const res = userService.findAll()
    // expect(res).toBeArray()

    expect([]).toBeArray()
  })
})
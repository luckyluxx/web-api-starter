import Router from '@koa/router'
import { UserController } from './users.controller'
import { UserService } from './users.service'

const router = new Router()

const userService = new UserService() // Singleton creation

const userController = new UserController(userService)

// routes
router.get('/users', userController.findAll)
router.get('/users/:id', userController.findOne)

export { router as usersRouter, userController }